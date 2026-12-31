// Package child starts other programs. It is used in place of os/exec, whose way
// of starting one on a Mac can hang for good: os/exec makes a copy of this
// process first, and Apple's libraries, once this process has used the network
// in some setups, wait in that copy for something that never comes
// (go.dev/issue/33565, go.dev/issue/56784). On a Mac the system is asked to
// start the program directly instead, so no copy is ever made.
package child

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"sync"
	"time"
)

// Cmd is the part of exec.Cmd that Atrilo needs, and works the same.
type Cmd struct {
	Path   string
	Args   []string
	Env    []string // nil is this process's own
	Stdin  io.Reader
	Stdout io.Writer
	Stderr io.Writer
	// WaitDelay is how long the pipes may stay open once the program has ended
	// or been stopped. Zero is no limit.
	WaitDelay time.Duration
	Process   *os.Process

	ctx     context.Context
	theirs  []*os.File // closed once started
	ours    []*os.File // closed once ended
	copies  []func() error
	copied  chan error
	ended   chan struct{}
	stopped chan struct{}
}

// ExitError is a program that ended badly, with what it said to Stderr if Output
// was asked for.
type ExitError struct {
	*os.ProcessState
	Stderr []byte
}

func (e *ExitError) Error() string { return e.ProcessState.String() }

// Command is a program and what it is given. The path is used as it is, unless
// it is a bare name.
func Command(path string, args ...string) *Cmd {
	return CommandContext(context.Background(), path, args...)
}

// CommandContext is Command for a program that is ended when ctx is.
func CommandContext(ctx context.Context, path string, args ...string) *Cmd {
	c := &Cmd{Path: path, Args: append([]string{path}, args...), ctx: ctx}
	if found, err := exec.LookPath(path); err == nil {
		c.Path = found
	}
	return c
}

// StdinPipe is a pipe to the program's input. Close it to end the input.
func (c *Cmd) StdinPipe() (io.WriteCloser, error) {
	r, w, err := os.Pipe()
	if err != nil {
		return nil, err
	}
	c.Stdin = r
	c.theirs, c.ours = append(c.theirs, r), append(c.ours, w)
	return &once{File: w}, nil
}

// StdoutPipe is a pipe from the program's output. Read it to its end before Wait.
func (c *Cmd) StdoutPipe() (io.ReadCloser, error) {
	r, w, err := os.Pipe()
	if err != nil {
		return nil, err
	}
	c.Stdout = w
	c.theirs, c.ours = append(c.theirs, w), append(c.ours, r)
	return r, nil
}

// once lets both the caller and Wait close the pipe.
type once struct {
	*os.File
	sync.Once
	err error
}

func (o *once) Close() error {
	o.Do(func() { o.err = o.File.Close() })
	return o.err
}

func (c *Cmd) input() (*os.File, error) {
	switch in := c.Stdin.(type) {
	case nil:
		f, err := os.Open(os.DevNull)
		if err == nil {
			c.theirs = append(c.theirs, f)
		}
		return f, err
	case *os.File:
		return in, nil
	}
	r, w, err := os.Pipe()
	if err != nil {
		return nil, err
	}
	c.theirs, c.ours = append(c.theirs, r), append(c.ours, w)
	c.copies = append(c.copies, func() error {
		_, err := io.Copy(w, c.Stdin)
		w.Close()
		if gone(err) {
			return nil // it had read all it wanted
		}
		return err
	})
	return r, nil
}

func (c *Cmd) output(to io.Writer) (*os.File, error) {
	switch out := to.(type) {
	case nil:
		f, err := os.OpenFile(os.DevNull, os.O_WRONLY, 0)
		if err == nil {
			c.theirs = append(c.theirs, f)
		}
		return f, err
	case *os.File:
		return out, nil
	}
	r, w, err := os.Pipe()
	if err != nil {
		return nil, err
	}
	c.theirs, c.ours = append(c.theirs, w), append(c.ours, r)
	c.copies = append(c.copies, func() error {
		_, err := io.Copy(to, r)
		return err
	})
	return w, nil
}

func closeAll(files []*os.File) {
	for _, f := range files {
		f.Close()
	}
}

// Start starts the program. Wait must follow.
func (c *Cmd) Start() error {
	err := c.start()
	closeAll(c.theirs)
	if err != nil {
		closeAll(c.ours)
	}
	return err
}

func (c *Cmd) start() error {
	if c.Process != nil {
		return errors.New("already started")
	}
	if c.ctx.Err() != nil {
		return c.ctx.Err()
	}
	in, err := c.input()
	if err != nil {
		return err
	}
	out, err := c.output(c.Stdout)
	if err != nil {
		return err
	}
	said, err := c.output(c.Stderr)
	if err != nil {
		return err
	}
	if c.Process, err = spawn(c.Path, c.Args, c.Environ(), [3]*os.File{in, out, said}); err != nil {
		return &fs.PathError{Op: "start", Path: c.Path, Err: err}
	}
	c.copied = make(chan error, len(c.copies))
	for _, f := range c.copies {
		go func() { c.copied <- f() }()
	}
	c.ended, c.stopped = make(chan struct{}), make(chan struct{})
	go func() {
		defer close(c.stopped)
		select {
		case <-c.ended:
		case <-c.ctx.Done():
			c.Process.Kill()
		}
	}()
	return nil
}

// Wait waits for the program to end and for all it said.
func (c *Cmd) Wait() error {
	if c.Process == nil {
		return errors.New("not started")
	}
	state, err := c.Process.Wait()
	close(c.ended)
	<-c.stopped
	if err == nil && !state.Success() {
		err = &ExitError{ProcessState: state}
	}
	if c.ctx.Err() != nil && err != nil {
		err = c.ctx.Err()
	}
	var late <-chan time.Time
	if c.WaitDelay > 0 {
		t := time.NewTimer(c.WaitDelay)
		defer t.Stop()
		late = t.C
	}
	for n := len(c.copies); n > 0; n-- {
		select {
		case cerr := <-c.copied:
			if err == nil {
				err = cerr
			}
		case <-late:
			// Something else holds a pipe open. Closing our end stops the copying.
			closeAll(c.ours)
			late = nil
			n++
			if err == nil {
				err = exec.ErrWaitDelay
			}
		}
	}
	closeAll(c.ours)
	return err
}

// Run is Start and Wait.
func (c *Cmd) Run() error {
	if err := c.Start(); err != nil {
		return err
	}
	return c.Wait()
}

// Output is Run, giving what the program wrote.
func (c *Cmd) Output() ([]byte, error) {
	var out, said bytes.Buffer
	c.Stdout = &out
	keep := c.Stderr == nil
	if keep {
		c.Stderr = &said
	}
	err := c.Run()
	var exit *ExitError
	if keep && errors.As(err, &exit) {
		exit.Stderr = said.Bytes()
	}
	return out.Bytes(), err
}

// Environ is what the program will find in its environment.
func (c *Cmd) Environ() []string {
	if c.Env != nil {
		return c.Env
	}
	return os.Environ()
}

func (c *Cmd) String() string { return fmt.Sprint(c.Args) }

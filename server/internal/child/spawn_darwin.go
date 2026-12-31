package child

import (
	"errors"
	"os"
	"runtime"
	"sync"
	"syscall"
	"unsafe"

	"github.com/ebitengine/purego"
)

func gone(err error) bool { return errors.Is(err, syscall.EPIPE) }

// From spawn.h.
const (
	setSigDef      = 0x0004
	setSigMask     = 0x0008
	cloexecDefault = 0x4000 // the program gets the three files named and no others
)

var (
	posixSpawn                  func(pid *int32, path *byte, actions, attr *uintptr, argv, envp **byte) int32
	actionsInit, actionsDestroy func(*uintptr) int32
	addDup2                     func(actions *uintptr, from, to int32) int32
	attrInit, attrDestroy       func(*uintptr) int32
	attrFlags                   func(attr *uintptr, flags int16) int32
	attrDefault, attrMask       func(attr *uintptr, set *uint32) int32
	load                        = sync.OnceValue(bind)
)

func bind() error {
	lib, err := purego.Dlopen("/usr/lib/libSystem.B.dylib", purego.RTLD_NOW|purego.RTLD_GLOBAL)
	if err != nil {
		return err
	}
	for name, f := range map[string]any{
		"posix_spawn":                      &posixSpawn,
		"posix_spawn_file_actions_init":    &actionsInit,
		"posix_spawn_file_actions_destroy": &actionsDestroy,
		"posix_spawn_file_actions_adddup2": &addDup2,
		"posix_spawnattr_init":             &attrInit,
		"posix_spawnattr_destroy":          &attrDestroy,
		"posix_spawnattr_setflags":         &attrFlags,
		"posix_spawnattr_setsigdefault":    &attrDefault,
		"posix_spawnattr_setsigmask":       &attrMask,
	} {
		purego.RegisterLibFunc(f, lib, name)
	}
	return nil
}

func spawn(path string, args, env []string, files [3]*os.File) (*os.Process, error) {
	if err := load(); err != nil {
		return nil, err
	}
	var pin runtime.Pinner
	defer pin.Unpin()
	text := func(s string) (*byte, error) {
		p, err := syscall.BytePtrFromString(s)
		if err == nil {
			pin.Pin(p)
		}
		return p, err
	}
	list := func(of []string) (**byte, error) {
		out := make([]*byte, len(of)+1)
		for i, s := range of {
			p, err := text(s)
			if err != nil {
				return nil, err
			}
			out[i] = p
		}
		pin.Pin(unsafe.SliceData(out))
		return unsafe.SliceData(out), nil
	}
	name, err := text(path)
	if err != nil {
		return nil, err
	}
	argv, err := list(args)
	if err != nil {
		return nil, err
	}
	envp, err := list(env)
	if err != nil {
		return nil, err
	}

	// The first error of a run of calls that each give an errno.
	try := func(codes ...int32) error {
		for _, c := range codes {
			if c != 0 {
				return syscall.Errno(c)
			}
		}
		return nil
	}
	actions, attr := new(uintptr), new(uintptr)
	pin.Pin(actions)
	pin.Pin(attr)
	if err := try(actionsInit(actions)); err != nil {
		return nil, err
	}
	defer actionsDestroy(actions)
	if err := try(attrInit(attr)); err != nil {
		return nil, err
	}
	defer attrDestroy(attr)

	// Copied clear of 0, 1 and 2 first, so that setting one cannot undo another.
	for i, f := range files {
		fd, err := above(f)
		if err != nil {
			return nil, err
		}
		defer syscall.Close(fd)
		if err := try(addDup2(actions, int32(fd), int32(i))); err != nil {
			return nil, err
		}
	}
	every, none := new(uint32), new(uint32)
	*every = ^uint32(0)
	pin.Pin(every)
	pin.Pin(none)
	if err := try(attrDefault(attr, every), attrMask(attr, none), attrFlags(attr, setSigDef|setSigMask|cloexecDefault)); err != nil {
		return nil, err
	}
	pid := new(int32)
	pin.Pin(pid)
	if err := try(posixSpawn(pid, name, actions, attr, argv, envp)); err != nil {
		return nil, err
	}
	return os.FindProcess(int(*pid))
}

// above copies f to a number of 3 or more, which a program waits on as usual:
// Go's own pipes do not wait. The two ends of a pipe are set apart, so ours stays
// as it is.
func above(f *os.File) (int, error) {
	raw, err := f.SyscallConn()
	if err != nil {
		return 0, err
	}
	fd := -1
	var ferr error
	err = raw.Control(func(from uintptr) {
		r, _, e := syscall.Syscall(syscall.SYS_FCNTL, from, syscall.F_DUPFD_CLOEXEC, 3)
		if e != 0 {
			ferr = e
			return
		}
		fd = int(r)
	})
	if err = errors.Join(err, ferr); err != nil {
		return 0, err
	}
	if info, err := f.Stat(); err == nil && info.Mode()&os.ModeNamedPipe != 0 {
		syscall.SetNonblock(fd, false)
	}
	return fd, nil
}

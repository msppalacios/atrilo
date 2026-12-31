package main

// Only one server can hold a library. A desktop app can be left with the server
// of an earlier copy still running, so the new one stops it and carries on.

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"time"

	"atrilo/internal/child"
	"atrilo/internal/store"
)

// takeOver opens a library that is in use, stopping the servers of desktop apps
// that hold it. A server someone started themselves is left alone.
func takeOver(dir string) (*store.Store, error) {
	for try := 0; ; try++ {
		// Asked to stop first; ended if it has not after eight seconds.
		if try == 0 || try == 32 {
			for _, pid := range appServers(filepath.Join(dir, "lock")) {
				sig := syscall.SIGTERM
				if try > 0 {
					sig = syscall.SIGKILL
				}
				syscall.Kill(pid, sig)
			}
		}
		st, err := store.Open(dir)
		if !errors.Is(err, store.ErrInUse) || try >= 48 {
			return st, err
		}
		time.Sleep(250 * time.Millisecond)
	}
}

// appServers lists the other processes that have the file open and were started
// by a desktop app.
func appServers(file string) []int {
	var out []int
	for _, pid := range holders(file) {
		if pid != os.Getpid() && slices.Contains(arguments(pid), "-stop-with-stdin") {
			out = append(out, pid)
		}
	}
	return out
}

func holders(file string) []int {
	var out []int
	if runtime.GOOS == "darwin" {
		list, _ := child.Command("/usr/sbin/lsof", "-t", "--", file).Output()
		for _, f := range strings.Fields(string(list)) {
			if pid, err := strconv.Atoi(f); err == nil {
				out = append(out, pid)
			}
		}
		return out
	}
	want, err := os.Stat(file)
	if err != nil {
		return nil
	}
	open, _ := filepath.Glob("/proc/[0-9]*/fd/*")
	for _, fd := range open {
		if got, err := os.Stat(fd); err == nil && os.SameFile(got, want) {
			if pid, err := strconv.Atoi(strings.Split(fd, "/")[2]); err == nil {
				out = append(out, pid)
			}
		}
	}
	return out
}

func arguments(pid int) []string {
	if runtime.GOOS == "darwin" {
		line, _ := child.Command("/bin/ps", "-ww", "-o", "command=", "-p", strconv.Itoa(pid)).Output()
		return strings.Fields(string(line))
	}
	line, _ := os.ReadFile("/proc/" + strconv.Itoa(pid) + "/cmdline")
	return strings.Split(string(line), "\x00")
}

// plain is what a desktop app shows when its server cannot start. The full
// error goes to the system's log.
func plain(err error) string {
	switch {
	case errors.Is(err, store.ErrInUse):
		return "Atrilo is already running on this computer. Restart the computer, then open Atrilo again."
	case errors.Is(err, syscall.ENOSPC):
		return "There is not enough free space. Free some and try again."
	}
	return "Atrilo could not start. Restart the computer, then open Atrilo again."
}

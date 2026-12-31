//go:build !darwin

package child

import (
	"errors"
	"os"
	"syscall"
)

func spawn(path string, args, env []string, files [3]*os.File) (*os.Process, error) {
	return os.StartProcess(path, args, &os.ProcAttr{Env: env, Files: files[:]})
}

func gone(err error) bool { return errors.Is(err, syscall.EPIPE) }

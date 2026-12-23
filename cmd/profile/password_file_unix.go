//go:build !windows

package profile

import (
	"os"
	"syscall"

	"github.com/gildas/go-errors"
)

// openPrivateFile opens a file that only the current user can access
//
// The checks are done on the opened file, so it cannot be swapped between the checks and the read.
func openPrivateFile(path string) (*os.File, error) {
	// O_NONBLOCK: do not hang if the path is a FIFO
	file, err := os.OpenFile(path, os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0)
	if errors.Is(err, syscall.ELOOP) {
		return nil, errors.Errorf("Password file %s must not be a symbolic link", path)
	} else if err != nil {
		return nil, errors.Wrap(err, "Failed to open password file")
	}
	if err := checkPrivateFile(path, file); err != nil {
		_ = file.Close()
		return nil, err
	}
	return file, nil
}

func checkPrivateFile(path string, file *os.File) error {
	info, err := file.Stat()
	if err != nil {
		return errors.Wrap(err, "Failed to check password file")
	}
	if err := checkRegularFile(path, info); err != nil {
		return err
	}
	stat, ok := info.Sys().(*syscall.Stat_t)
	if !ok {
		return errors.Errorf("Failed to find the owner of password file %s", path)
	}
	if int(stat.Uid) != os.Geteuid() {
		return errors.Errorf("Password file %s does not belong to you", path)
	}
	if info.Mode().Perm()&0077 != 0 {
		return errors.Errorf("Password file %s can be accessed by other users (mode %04o), run: chmod 600 %s", path, info.Mode().Perm(), path)
	}
	return nil
}

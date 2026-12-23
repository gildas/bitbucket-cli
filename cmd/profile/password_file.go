package profile

import (
	"io"
	"os"
	"strings"
	"unicode"

	"github.com/gildas/go-errors"
)

// maxPasswordFileSize is the maximum size of a password file, API tokens are much smaller than that
const maxPasswordFileSize = 4096

// readPasswordFile reads a password (or an API token) from a private file
//
// The file must be a regular file (not a symbolic link), belong to the current user,
// be inaccessible to anybody else, and contain a single line.
//
// The errors never contain the content of the file.
func readPasswordFile(path string) (password string, err error) {
	file, err := openPrivateFile(path)
	if err != nil {
		return "", err
	}
	defer func() { _ = file.Close() }()

	data, err := io.ReadAll(io.LimitReader(file, maxPasswordFileSize+1))
	if err != nil {
		return "", errors.Errorf("Failed to read password file %s", path)
	}
	if len(data) > maxPasswordFileSize {
		return "", errors.Errorf("Password file %s is too big (maximum: %d bytes)", path, maxPasswordFileSize)
	}
	password = strings.TrimSpace(string(data))
	if len(password) == 0 {
		return "", errors.Errorf("Password file %s is empty", path)
	}
	if strings.ContainsFunc(password, func(r rune) bool { return unicode.IsSpace(r) || unicode.IsControl(r) }) {
		return "", errors.Errorf("Password file %s must contain only the password, on a single line", path)
	}
	return password, nil
}

// checkRegularFile checks the given file is a regular file
func checkRegularFile(path string, info os.FileInfo) error {
	if !info.Mode().IsRegular() {
		return errors.Errorf("Password file %s is not a regular file", path)
	}
	return nil
}

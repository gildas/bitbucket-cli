//go:build windows

package profile

import (
	"os"

	"github.com/gildas/go-errors"
)

// openPrivateFile is not supported on Windows, where the file mode does not tell who can access a file
func openPrivateFile(path string) (*os.File, error) {
	return nil, errors.New("Password files are not supported on Windows, use the Windows Credential Manager instead")
}

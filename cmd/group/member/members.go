package member

import (
	"github.com/gildas/bitbucket-cli/cmd/user"
	"github.com/spf13/cobra"
)

// Members represents the members of a group
type Members []user.User

// GetHeaders gets the headers for a table
//
// implements common.Tableables
func (members Members) GetHeaders(cmd *cobra.Command) []string {
	return user.User{}.GetHeaders(cmd)
}

// GetRowAt gets the row for a table
//
// implements common.Tableables
func (members Members) GetRowAt(index int, headers []string) []string {
	if index < 0 || index >= len(members) {
		return []string{}
	}
	return members[index].GetRow(headers)
}

// Size gets the number of elements
//
// implements common.Tableables
func (members Members) Size() int {
	return len(members)
}

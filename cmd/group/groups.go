package group

import "github.com/spf13/cobra"

type Groups []Group

// GetHeaders gets the headers for the list command
//
// implements common.Tableables
func (groups Groups) GetHeaders(cmd *cobra.Command) []string {
	return Group{}.GetHeaders(cmd)
}

// GetRowAt gets the row for the list command
//
// implements common.Tableables
func (groups Groups) GetRowAt(index int, headers []string) []string {
	if index < 0 || index >= len(groups) {
		return []string{}
	}
	return groups[index].GetRow(headers)
}

// Size gets the number of elements
//
// implements common.Tableables
func (groups Groups) Size() int {
	return len(groups)
}

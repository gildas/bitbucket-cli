package common

import "strings"

// QuoteQueryValue quotes a string value for a Bitbucket filter query (BBQL)
//
// The backslashes and double quotes in the value are escaped, so they cannot break the query.
func QuoteQueryValue(value string) string {
	return `"` + strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(value) + `"`
}

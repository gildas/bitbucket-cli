package common

import (
	"bufio"
	"io"
	"os"
	"strings"

	"github.com/gildas/go-errors"
	"github.com/spf13/cobra"
)

// WithExpandedArgs wraps a cobra RunE function, so it gets its arguments expanded by ExpandArgs
//
// The command reads @- from its input (cmd.InOrStdin()).
//
// Example:
//
//	var deleteCmd = &cobra.Command{
//		Use:  "delete [flags] <slug...>",
//		Args: cobra.MinimumNArgs(1),
//		RunE: common.WithExpandedArgs(deleteProcess),
//	}
func WithExpandedArgs(run func(cmd *cobra.Command, args []string) error) func(cmd *cobra.Command, args []string) error {
	return func(cmd *cobra.Command, args []string) error {
		expanded, err := ExpandArgs(args, cmd.InOrStdin())
		if err != nil {
			return err
		}
		return run(cmd, expanded)
	}
}

// ExpandArgs replaces the arguments that start with @ by the lines of the file they designate
//
// The rules are:
//   - @path is replaced by the lines of the file at path
//   - @- is replaced by the lines read from stdin (only once per command, as stdin can be read only once)
//   - @@value is the literal argument @value, for the rare values that start with @
//
// In files, the lines are trimmed, and the empty lines and the lines starting with # are skipped.
//
// It is an error if the arguments were given but none is left after the expansion (e.g. an empty file),
// so a command does not silently do nothing.
//
// Example:
//
//	bb repo delete @repositories.txt
//	cat repositories.txt | bb repo delete @-
func ExpandArgs(args []string, stdin io.Reader) (expanded []string, err error) {
	stdinUsed := false

	expanded = make([]string, 0, len(args))
	for _, arg := range args {
		switch {
		case strings.HasPrefix(arg, "@@"):
			expanded = append(expanded, arg[1:])
		case arg == "@":
			return nil, errors.ArgumentInvalid.With("argument", arg)
		case arg == "@-":
			if stdinUsed {
				return nil, errors.ArgumentInvalid.With("argument", "@- (stdin can be read only once)")
			}
			stdinUsed = true
			lines, err := readArgLines(stdin)
			if err != nil {
				return nil, errors.Join(errors.Errorf("Failed to read the arguments from stdin"), err)
			}
			expanded = append(expanded, lines...)
		case strings.HasPrefix(arg, "@"):
			lines, err := readArgFile(arg[1:])
			if err != nil {
				return nil, err
			}
			expanded = append(expanded, lines...)
		default:
			expanded = append(expanded, arg)
		}
	}
	if len(args) > 0 && len(expanded) == 0 {
		return nil, errors.Join(errors.Errorf("The given files contain no argument"), errors.ArgumentMissing.With("argument"))
	}
	return expanded, nil
}

// readArgFile reads the arguments from the file at path
func readArgFile(path string) (lines []string, err error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, errors.Join(errors.Errorf("Failed to read the arguments from %s", path), err)
	}
	defer func() { _ = file.Close() }()

	if lines, err = readArgLines(file); err != nil {
		return nil, errors.Join(errors.Errorf("Failed to read the arguments from %s", path), err)
	}
	return lines, nil
}

// readArgLines reads the arguments from a reader, one per line
//
// The lines are trimmed, and the empty lines and the lines starting with # are skipped.
func readArgLines(reader io.Reader) (lines []string, err error) {
	if reader == nil {
		return []string{}, nil
	}
	scanner := bufio.NewScanner(reader)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if len(line) == 0 || strings.HasPrefix(line, "#") {
			continue
		}
		lines = append(lines, line)
	}
	return lines, scanner.Err()
}

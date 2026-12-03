package common

import (
	"bufio"
	"io"
	"os"
	"path/filepath"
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
//   - @~/path is relative to the home directory (shells do not expand ~ after @)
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
//
// A path starting with ~/ is relative to the home directory, as shells do not expand ~ in @~/path.
func readArgFile(path string) (lines []string, err error) {
	file, err := os.Open(expandHome(path))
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

// expandHome replaces a leading ~/ (or ~ alone) in path with the home directory
func expandHome(path string) string {
	if path != "~" && !strings.HasPrefix(path, "~/") && !strings.HasPrefix(path, "~"+string(os.PathSeparator)) {
		return path
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return path
	}
	return filepath.Join(home, path[1:])
}

// WithArgsFileCompletion wraps a cobra ValidArgsFunction, so the arguments starting with @ are completed with file names
//
// The other arguments are completed by validArgs. If validArgs is nil, they are completed with file names by the shell.
//
// Example:
//
//	var deleteCmd = &cobra.Command{
//		Use:               "delete [flags] <slug...>",
//		ValidArgsFunction: common.WithArgsFileCompletion(deleteValidArgs),
//		RunE:              common.WithExpandedArgs(deleteProcess),
//	}
func WithArgsFileCompletion(validArgs cobra.CompletionFunc) cobra.CompletionFunc {
	return func(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
		if strings.HasPrefix(toComplete, "@") && !strings.HasPrefix(toComplete, "@@") {
			return CompleteArgsFile(toComplete)
		}
		if len(args) > 0 && args[len(args)-1] == "@" {
			// bash splits words on the characters of COMP_WORDBREAKS, which contains @ by default,
			// so "@rep" reaches us as the argument "@" followed by "rep" to complete.
			// bash replaces only "rep" on the command line, so the completions must not repeat the @.
			// (A lone @ is never a valid argument, see ExpandArgs)
			completions, directive := CompleteArgsFile("@" + toComplete)
			for index, completion := range completions {
				completions[index] = strings.TrimPrefix(completion, "@")
			}
			return completions, directive
		}
		if validArgs == nil {
			return nil, cobra.ShellCompDirectiveDefault
		}
		return validArgs(cmd, args, toComplete)
	}
}

// CompleteArgsFile completes an @path argument with the names of the files and folders matching path
//
// The completions keep the @ and the folder as typed, folders end with a path separator so the completion can continue
// in them. Hidden files are proposed only when the name being completed starts with a dot.
func CompleteArgsFile(toComplete string) ([]string, cobra.ShellCompDirective) {
	typed := strings.TrimPrefix(toComplete, "@")
	lastSeparator := strings.LastIndexAny(typed, "/"+string(os.PathSeparator))
	folder, prefix := typed[:lastSeparator+1], typed[lastSeparator+1:]

	searchFolder := expandHome(folder)
	if len(searchFolder) == 0 {
		searchFolder = "."
	}
	entries, err := os.ReadDir(searchFolder)
	if err != nil {
		return []string{}, cobra.ShellCompDirectiveNoFileComp
	}

	directive := cobra.ShellCompDirectiveNoFileComp
	completions := make([]string, 0, len(entries))
	for _, entry := range entries {
		name := entry.Name()
		if !strings.HasPrefix(name, prefix) || (strings.HasPrefix(name, ".") && !strings.HasPrefix(prefix, ".")) {
			continue
		}
		if isFolder(searchFolder, entry) {
			completions = append(completions, "@"+folder+name+string(os.PathSeparator))
			directive |= cobra.ShellCompDirectiveNoSpace // so the completion can continue in the folder
		} else {
			completions = append(completions, "@"+folder+name)
		}
	}
	return completions, directive
}

// isFolder tells if the entry is a folder, following symbolic links
func isFolder(folder string, entry os.DirEntry) bool {
	if entry.IsDir() {
		return true
	}
	if entry.Type()&os.ModeSymlink != 0 {
		if info, err := os.Stat(filepath.Join(folder, entry.Name())); err == nil {
			return info.IsDir()
		}
	}
	return false
}

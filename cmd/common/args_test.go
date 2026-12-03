package common_test

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing/iotest"

	"github.com/gildas/bitbucket-cli/cmd/common"
	"github.com/gildas/go-errors"
	"github.com/spf13/cobra"
)

func (suite *CommonSuite) writeArgsFile(content string) string {
	path := filepath.Join(suite.T().TempDir(), "args.txt")
	suite.Require().NoError(os.WriteFile(path, []byte(content), 0600))
	return path
}

func (suite *CommonSuite) TestCanExpandArgsWithoutFiles() {
	args, err := common.ExpandArgs([]string{"one", "two"}, nil)
	suite.Require().NoError(err)
	suite.Assert().Equal([]string{"one", "two"}, args)

	args, err = common.ExpandArgs([]string{}, nil)
	suite.Require().NoError(err, "no arguments is not an error, the command decides")
	suite.Assert().Empty(args)
}

func (suite *CommonSuite) TestCanExpandArgsFromFile() {
	path := suite.writeArgsFile("# repositories to delete\nrepo2\n\n  repo3  \n# the end\n")
	args, err := common.ExpandArgs([]string{"repo1", "@" + path, "repo4"}, nil)
	suite.Require().NoError(err)
	suite.Assert().Equal([]string{"repo1", "repo2", "repo3", "repo4"}, args, "the file lines should replace the @file argument, in place")
}

func (suite *CommonSuite) TestCanExpandArgsFromFileWithCRLF() {
	path := suite.writeArgsFile("repo1\r\nrepo2\r\n")
	args, err := common.ExpandArgs([]string{"@" + path}, nil)
	suite.Require().NoError(err)
	suite.Assert().Equal([]string{"repo1", "repo2"}, args)
}

func (suite *CommonSuite) TestCanExpandArgsFromStdin() {
	args, err := common.ExpandArgs([]string{"@-", "repo3"}, strings.NewReader("repo1\nrepo2\n"))
	suite.Require().NoError(err)
	suite.Assert().Equal([]string{"repo1", "repo2", "repo3"}, args)
}

func (suite *CommonSuite) TestCanEscapeArgsStartingWithAt() {
	args, err := common.ExpandArgs([]string{"@@release.zip", "@@-"}, nil)
	suite.Require().NoError(err)
	suite.Assert().Equal([]string{"@release.zip", "@-"}, args)
}

func (suite *CommonSuite) TestShouldFailToExpandArgsFromMissingFile() {
	_, err := common.ExpandArgs([]string{"@/does/not/exist.txt"}, nil)
	suite.Require().Error(err)
	suite.Assert().Contains(err.Error(), "/does/not/exist.txt", "the error should tell which file could not be read")
}

func (suite *CommonSuite) TestShouldFailToExpandArgsFromEmptyFiles() {
	path := suite.writeArgsFile("# nothing to do\n\n")
	_, err := common.ExpandArgs([]string{"@" + path}, nil)
	suite.Assert().ErrorIs(err, errors.ArgumentMissing, "an empty file should not make the command silently do nothing")

	_, err = common.ExpandArgs([]string{"@-"}, strings.NewReader(""))
	suite.Assert().ErrorIs(err, errors.ArgumentMissing)

	_, err = common.ExpandArgs([]string{"@-"}, nil)
	suite.Assert().ErrorIs(err, errors.ArgumentMissing)
}

func (suite *CommonSuite) TestShouldFailToExpandArgsWithBareAt() {
	_, err := common.ExpandArgs([]string{"@"}, nil)
	suite.Assert().ErrorIs(err, errors.ArgumentInvalid)
}

func (suite *CommonSuite) TestShouldFailToReadStdinTwice() {
	_, err := common.ExpandArgs([]string{"@-", "@-"}, strings.NewReader("repo1\n"))
	suite.Assert().ErrorIs(err, errors.ArgumentInvalid)
}

func (suite *CommonSuite) TestShouldFailToExpandArgsWhenReadingFails() {
	_, err := common.ExpandArgs([]string{"@-"}, iotest.ErrReader(errors.New("broken pipe")))
	suite.Require().Error(err)
	suite.Assert().Contains(err.Error(), "broken pipe")
}

func (suite *CommonSuite) TestShouldFailToExpandArgsFromFolder() {
	folder := suite.T().TempDir()
	_, err := common.ExpandArgs([]string{"@" + folder}, nil)
	suite.Require().Error(err, "a folder is not a file of arguments")
	suite.Assert().Contains(err.Error(), folder)
}

func (suite *CommonSuite) TestCanRunCommandWithExpandedArgs() {
	var received []string
	cmd := &cobra.Command{
		Use:  "delete",
		Args: cobra.MinimumNArgs(1),
		RunE: common.WithExpandedArgs(func(cmd *cobra.Command, args []string) error {
			received = args
			return nil
		}),
	}
	path := suite.writeArgsFile("repo2\nrepo3\n")
	cmd.SetIn(strings.NewReader("repo4\n"))
	cmd.SetArgs([]string{"repo1", "@" + path, "@-"})
	suite.Require().NoError(cmd.Execute())
	suite.Assert().Equal([]string{"repo1", "repo2", "repo3", "repo4"}, received)
}

func (suite *CommonSuite) TestShouldNotRunCommandWhenArgsCannotBeExpanded() {
	ran := false
	cmd := &cobra.Command{
		Use:           "delete",
		SilenceUsage:  true,
		SilenceErrors: true,
		RunE: common.WithExpandedArgs(func(cmd *cobra.Command, args []string) error {
			ran = true
			return nil
		}),
	}
	cmd.SetArgs([]string{"@/does/not/exist.txt"})
	suite.Require().Error(cmd.Execute())
	suite.Assert().False(ran, "the command should not run with arguments that could not be expanded")
}

// useArgsFolder creates a folder with some files, makes it the current folder, and returns it
func (suite *CommonSuite) useArgsFolder() string {
	folder := suite.T().TempDir()
	for _, name := range []string{"repositories.txt", "repos-old.txt", "groups.txt", ".hidden.txt", filepath.Join("lists", "tags.txt")} {
		path := filepath.Join(folder, name)
		suite.Require().NoError(os.MkdirAll(filepath.Dir(path), 0700))
		suite.Require().NoError(os.WriteFile(path, []byte("one\n"), 0600))
	}
	suite.T().Chdir(folder)
	return folder
}

func (suite *CommonSuite) TestCanCompleteArgsFile() {
	_ = suite.useArgsFolder()
	sep := string(os.PathSeparator)

	completions, directive := common.CompleteArgsFile("@rep")
	suite.Assert().ElementsMatch([]string{"@repositories.txt", "@repos-old.txt"}, completions)
	suite.Assert().Equal(cobra.ShellCompDirectiveNoFileComp, directive, "files should be followed by a space")

	completions, directive = common.CompleteArgsFile("@")
	suite.Assert().ElementsMatch([]string{"@repositories.txt", "@repos-old.txt", "@groups.txt", "@lists" + sep}, completions, "hidden files should not be proposed")
	suite.Assert().NotZero(directive&cobra.ShellCompDirectiveNoSpace, "a folder should not be followed by a space")

	completions, _ = common.CompleteArgsFile("@lists/")
	suite.Assert().Equal([]string{"@lists/tags.txt"}, completions, "the folder should be kept as typed")

	completions, _ = common.CompleteArgsFile("@.")
	suite.Assert().Equal([]string{"@.hidden.txt"}, completions, "hidden files should be proposed when the name starts with a dot")

	completions, _ = common.CompleteArgsFile("@nothing")
	suite.Assert().Empty(completions)

	completions, directive = common.CompleteArgsFile("@does-not-exist/")
	suite.Assert().Empty(completions)
	suite.Assert().Equal(cobra.ShellCompDirectiveNoFileComp, directive)
}

func (suite *CommonSuite) TestCanCompleteArgsFileWithAbsolutePath() {
	folder := suite.useArgsFolder()
	completions, _ := common.CompleteArgsFile("@" + filepath.Join(folder, "lists") + string(os.PathSeparator))
	suite.Assert().Equal([]string{"@" + filepath.Join(folder, "lists", "tags.txt")}, completions)
}

func (suite *CommonSuite) TestCanCompleteArgsFileInSymlinkedFolder() {
	folder := suite.useArgsFolder()
	suite.Require().NoError(os.Symlink(filepath.Join(folder, "lists"), filepath.Join(folder, "linked")))
	completions, directive := common.CompleteArgsFile("@lin")
	suite.Assert().Equal([]string{"@linked" + string(os.PathSeparator)}, completions, "a link to a folder should be completed as a folder")
	suite.Assert().NotZero(directive & cobra.ShellCompDirectiveNoSpace)

	suite.Require().NoError(os.Symlink(filepath.Join(folder, "groups.txt"), filepath.Join(folder, "linked-file.txt")))
	completions, _ = common.CompleteArgsFile("@linked-")
	suite.Assert().Equal([]string{"@linked-file.txt"}, completions, "a link to a file should be completed as a file")
}

func (suite *CommonSuite) TestCanCompleteAndExpandArgsFileInHome() {
	_ = suite.useTemporaryCacheDir() // also sets the home directory to a temporary folder
	home, err := os.UserHomeDir()
	suite.Require().NoError(err)
	suite.Require().NoError(os.WriteFile(filepath.Join(home, "home-args.txt"), []byte("repo1\nrepo2\n"), 0600))

	completions, _ := common.CompleteArgsFile("@~/home-")
	suite.Assert().Equal([]string{"@~/home-args.txt"}, completions, "the ~ should be kept as typed")

	args, err := common.ExpandArgs([]string{"@~/home-args.txt"}, nil)
	suite.Require().NoError(err, "a completed @~/path should also be expanded")
	suite.Assert().Equal([]string{"repo1", "repo2"}, args)
}

func (suite *CommonSuite) TestCanWrapValidArgsWithFileCompletion() {
	_ = suite.useArgsFolder()
	validArgs := func(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
		return []string{"repo1", "repo2"}, cobra.ShellCompDirectiveNoFileComp
	}
	complete := common.WithArgsFileCompletion(validArgs)

	completions, _ := complete(nil, nil, "re")
	suite.Assert().Equal([]string{"repo1", "repo2"}, completions, "regular arguments should be completed by the command")

	completions, _ = complete(nil, nil, "@gro")
	suite.Assert().Equal([]string{"@groups.txt"}, completions, "@ arguments should be completed with file names")

	completions, _ = complete(nil, nil, "@@gro")
	suite.Assert().Equal([]string{"repo1", "repo2"}, completions, "escaped @@ arguments are not files")

	completions, directive := common.WithArgsFileCompletion(nil)(nil, nil, "re")
	suite.Assert().Nil(completions)
	suite.Assert().Equal(cobra.ShellCompDirectiveDefault, directive, "without a ValidArgsFunction, the shell should complete file names")
}

func (suite *CommonSuite) TestShouldKeepTildeWithoutHome() {
	if runtime.GOOS == "windows" || runtime.GOOS == "plan9" {
		suite.T().Skip("the home directory does not come from $HOME on this platform")
	}
	suite.T().Setenv("HOME", "")
	_, err := common.ExpandArgs([]string{"@~/home-args.txt"}, nil)
	suite.Require().Error(err)
	suite.Assert().Contains(err.Error(), "~/home-args.txt", "without a home directory, the path should be used as is")
}

func (suite *CommonSuite) TestCanCompleteArgsFileWhenBashSplitsTheAt() {
	_ = suite.useArgsFolder()
	complete := common.WithArgsFileCompletion(func(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
		return []string{"repo1"}, cobra.ShellCompDirectiveNoFileComp
	})

	// With @ in COMP_WORDBREAKS, bash gives "@rep" as the argument "@" and "rep" to complete
	completions, _ := complete(nil, []string{"repo0", "@"}, "rep")
	suite.Assert().ElementsMatch([]string{"repositories.txt", "repos-old.txt"}, completions, "bash replaces only the word after the @")

	completions, directive := complete(nil, []string{"@"}, "")
	suite.Assert().ElementsMatch([]string{"repositories.txt", "repos-old.txt", "groups.txt", "lists" + string(os.PathSeparator)}, completions)
	suite.Assert().NotZero(directive & cobra.ShellCompDirectiveNoSpace)

	completions, _ = complete(nil, []string{"@other"}, "rep")
	suite.Assert().Equal([]string{"repo1"}, completions, "only a lone @ comes from bash splitting the word")
}

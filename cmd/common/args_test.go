package common_test

import (
	"os"
	"path/filepath"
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

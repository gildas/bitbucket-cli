package common_test

import (
	"context"
	"strings"

	"github.com/gildas/bitbucket-cli/cmd/common"
	"github.com/gildas/go-errors"
)

const gitConfigPayload = `
[core]
	bare = false
[remote "origin"]
	url = git@bitbucket.org:myworkspace/bitbucket-cli.git
[bitbucket "cli"]
	profile = myprofile
`

func (suite *CommonSuite) TestCanGetGitSection() {
	section, err := common.GetGitSection(context.Background(), strings.NewReader(gitConfigPayload), `bitbucket "cli"`)
	suite.Require().NoError(err)
	suite.Assert().Equal("myprofile", section.Key("profile").String())
}

func (suite *CommonSuite) TestShouldFailToGetMissingGitSection() {
	section, err := common.GetGitSection(context.Background(), strings.NewReader(gitConfigPayload), `remote "nope"`)
	suite.Require().ErrorIs(err, errors.NotFound, "a missing section should be reported as not found, not created empty")
	suite.Assert().Nil(section)
}

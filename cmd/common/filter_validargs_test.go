package common_test

import "github.com/gildas/bitbucket-cli/cmd/common"

func (suite *CommonSuite) TestCanFilterValidArgsCaseInsensitive() {
	valid := []string{"Alice", "alfred", "Bob"}

	suite.Assert().Equal([]string{"Alice", "alfred"}, common.FilterValidArgsCaseInsensitive(valid, nil, "al"))
	suite.Assert().Equal([]string{"Alice", "alfred"}, common.FilterValidArgsCaseInsensitive(valid, nil, "AL"))
	suite.Assert().Equal([]string{"alfred", "Bob"}, common.FilterValidArgsCaseInsensitive(valid, []string{"alice"}, ""))
	suite.Assert().Equal(valid, common.FilterValidArgsCaseInsensitive(valid, nil, ""))
	suite.Assert().Equal([]string{"Alice", "alfred", "Bob"}, valid, "the original slice must not be modified")
}

func (suite *CommonSuite) TestFilterValidArgsIsCaseSensitive() {
	suite.Assert().Empty(common.FilterValidArgs([]string{"Alice"}, nil, "al"))
}

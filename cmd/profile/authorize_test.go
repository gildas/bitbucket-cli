package profile_test

import (
	"net/url"
	"os"

	"github.com/gildas/bitbucket-cli/cmd/profile"
)

func fakeBrowserEnvironment(goos string, wsl bool, wslConf string, vars map[string]string) profile.BrowserEnvironment {
	return profile.BrowserEnvironment{
		GOOS: goos,
		LookupEnv: func(key string) (string, bool) {
			value, found := vars[key]
			return value, found
		},
		IsWSL: func() bool { return wsl },
		ReadFile: func(path string) ([]byte, error) {
			if path == "/etc/wsl.conf" && len(wslConf) > 0 {
				return []byte(wslConf), nil
			}
			return nil, os.ErrNotExist
		},
	}
}

var authorizeURL = url.URL{Scheme: "https", Host: "bitbucket.org", Path: "/site/oauth2/authorize", RawQuery: "client_id=1234&response_type=code"}

func (suite *ProfileSuite) TestBrowserCommand_Linux() {
	cmd, args, err := profile.BrowserCommand(fakeBrowserEnvironment("linux", false, "", nil), authorizeURL)
	suite.Require().NoError(err)
	suite.Assert().Equal("xdg-open", cmd)
	suite.Assert().Equal([]string{authorizeURL.String()}, args)
}

func (suite *ProfileSuite) TestBrowserCommand_LinuxOverSSHWithX11Forwarding() {
	env := fakeBrowserEnvironment("linux", false, "", map[string]string{"SSH_CONNECTION": "10.0.0.1 22 10.0.0.2 22", "DISPLAY": "localhost:10.0"})
	cmd, args, err := profile.BrowserCommand(env, authorizeURL)
	suite.Require().NoError(err)
	suite.Assert().Equal("xdg-open", cmd)
	suite.Assert().Equal([]string{authorizeURL.String()}, args)
}

func (suite *ProfileSuite) TestBrowserCommand_LinuxOverSSHWithWayland() {
	env := fakeBrowserEnvironment("linux", false, "", map[string]string{"SSH_CONNECTION": "10.0.0.1 22 10.0.0.2 22", "WAYLAND_DISPLAY": "wayland-0"})
	cmd, _, err := profile.BrowserCommand(env, authorizeURL)
	suite.Require().NoError(err)
	suite.Assert().Equal("xdg-open", cmd)
}

func (suite *ProfileSuite) TestBrowserCommand_LinuxOverSSHWithoutDisplay() {
	env := fakeBrowserEnvironment("linux", false, "", map[string]string{"SSH_CONNECTION": "10.0.0.1 22 10.0.0.2 22", "DISPLAY": ""})
	_, _, err := profile.BrowserCommand(env, authorizeURL)
	suite.Require().Error(err)
	suite.Assert().Contains(err.Error(), "SSH session")
}

func (suite *ProfileSuite) TestBrowserCommand_WSL() {
	env := fakeBrowserEnvironment("linux", true, "", map[string]string{"DISPLAY": ":0", "WAYLAND_DISPLAY": "wayland-0"})
	cmd, args, err := profile.BrowserCommand(env, authorizeURL)
	suite.Require().NoError(err)
	suite.Assert().Equal("cmd.exe", cmd)
	suite.Assert().Equal([]string{"/C", "start", `"` + authorizeURL.String() + `"`}, args)
}

func (suite *ProfileSuite) TestBrowserCommand_WSLWithInteropEnabled() {
	env := fakeBrowserEnvironment("linux", true, "[interop]\nenabled=true\n", nil)
	cmd, _, err := profile.BrowserCommand(env, authorizeURL)
	suite.Require().NoError(err)
	suite.Assert().Equal("cmd.exe", cmd)
}

func (suite *ProfileSuite) TestBrowserCommand_WSLWithInteropDisabled() {
	env := fakeBrowserEnvironment("linux", true, "[interop]\nenabled=false\n", nil)
	_, _, err := profile.BrowserCommand(env, authorizeURL)
	suite.Require().Error(err)
	suite.Assert().Contains(err.Error(), "interop")
}

func (suite *ProfileSuite) TestBrowserCommand_WSLOverSSH() {
	// Even with a display (WSLg), cmd.exe would open the browser on the Windows host, not on the user's computer
	env := fakeBrowserEnvironment("linux", true, "", map[string]string{"SSH_CONNECTION": "10.0.0.1 22 10.0.0.2 22", "DISPLAY": ":0"})
	_, _, err := profile.BrowserCommand(env, authorizeURL)
	suite.Require().Error(err)
	suite.Assert().Contains(err.Error(), "SSH session")
}

func (suite *ProfileSuite) TestBrowserCommand_Darwin() {
	cmd, args, err := profile.BrowserCommand(fakeBrowserEnvironment("darwin", false, "", nil), authorizeURL)
	suite.Require().NoError(err)
	suite.Assert().Equal("open", cmd)
	suite.Assert().Equal([]string{authorizeURL.String()}, args)
}

func (suite *ProfileSuite) TestBrowserCommand_Windows() {
	cmd, args, err := profile.BrowserCommand(fakeBrowserEnvironment("windows", false, "", nil), authorizeURL)
	suite.Require().NoError(err)
	suite.Assert().Equal("rundll32", cmd)
	suite.Assert().Equal([]string{"url.dll,FileProtocolHandler", authorizeURL.String()}, args)
}

func (suite *ProfileSuite) TestBrowserCommand_UnsupportedPlatform() {
	_, _, err := profile.BrowserCommand(fakeBrowserEnvironment("plan9", false, "", nil), authorizeURL)
	suite.Require().Error(err)
}

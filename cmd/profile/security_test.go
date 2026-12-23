//go:build !windows

package profile

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gildas/go-logger"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
	"github.com/spf13/viper"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/zalando/go-keyring"
)

const (
	fakeUser  = "someone@example.com"
	fakeToken = "FAKE-token-for-tests-0123456789"
)

func quietContext() context.Context {
	return logger.Create("test", &logger.NilStream{}).ToContext(context.Background())
}

func writeTokenFile(t *testing.T, content string, mode os.FileMode) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "token")
	require.NoError(t, os.WriteFile(path, []byte(content), 0600))
	require.NoError(t, os.Chmod(path, mode))
	return path
}

// setupProfiles writes a configuration in an empty home folder
func setupProfiles(t *testing.T, list ...*Profile) (configFile string) {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	t.Setenv("XDG_CACHE_HOME", filepath.Join(home, ".cache"))
	viper.Reset()
	oldProfiles, oldCurrent := Profiles, Current
	t.Cleanup(func() { Profiles, Current = oldProfiles, oldCurrent; viper.Reset() })
	if len(list) > 0 {
		Profiles = list
		require.NoError(t, saveProfiles(quietContext()))
	}
	return filepath.Join(home, ".config", "bitbucket", "config-cli.yml")
}

// runProfile runs a bb profile subcommand with the configuration written by setupProfiles, like a new process would
func runProfile(t *testing.T, args ...string) (output string, err error) {
	t.Helper()
	Profiles, Current = nil, nil
	viper.Reset()
	oldCreate, oldUpdate, oldGet, oldList := createOptions, updateOptions, getOptions, listOptions
	defer func() { createOptions, updateOptions, getOptions, listOptions = oldCreate, oldUpdate, oldGet, oldList }()
	for _, command := range Command.Commands() {
		command.Flags().VisitAll(func(flag *pflag.Flag) { flag.Changed = false })
	}

	root := &cobra.Command{Use: "bb", SilenceUsage: true, SilenceErrors: true}
	root.PersistentFlags().String("profile", "", "")
	root.PersistentFlags().StringP("output", "o", "", "")
	for _, name := range []string{"dry-run", "stop-on-error", "warn-on-error", "ignore-errors"} {
		root.PersistentFlags().Bool(name, false, "")
	}
	root.AddCommand(Command)
	defer root.RemoveCommand(Command)
	root.SetArgs(append([]string{"profile"}, args...))

	stdout := os.Stdout
	capture, err := os.Create(filepath.Join(t.TempDir(), "stdout"))
	require.NoError(t, err)
	os.Stdout = capture
	defer func() { os.Stdout = stdout }()
	err = root.ExecuteContext(quietContext())
	require.NoError(t, capture.Close())
	content, rerr := os.ReadFile(capture.Name())
	require.NoError(t, rerr)
	return string(content), err
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	content, err := os.ReadFile(path)
	require.NoError(t, err)
	return string(content)
}

// savedProfile loads the profile from the configuration, like a new process would
func savedProfile(t *testing.T) *Profile {
	t.Helper()
	Profiles, Current = nil, nil
	viper.Reset()
	require.NoError(t, Profiles.Load(quietContext(), &cobra.Command{}))
	require.Len(t, Profiles, 1)
	return Profiles[0]
}

func TestReadPasswordFile(t *testing.T) {
	password, err := readPasswordFile(writeTokenFile(t, fakeToken+"\n", 0600))
	require.NoError(t, err)
	assert.Equal(t, fakeToken, password)

	_, err = readPasswordFile(writeTokenFile(t, fakeToken, 0400))
	require.NoError(t, err)

	link := filepath.Join(t.TempDir(), "link")
	require.NoError(t, os.Symlink(writeTokenFile(t, fakeToken, 0600), link))

	for name, path := range map[string]string{
		"readable by the group": writeTokenFile(t, fakeToken, 0640),
		"readable by others":    writeTokenFile(t, fakeToken, 0604),
		"empty":                 writeTokenFile(t, " \n", 0600),
		"several lines":         writeTokenFile(t, fakeToken+"\nmore", 0600),
		"too big":               writeTokenFile(t, strings.Repeat("a", maxPasswordFileSize+1), 0600),
		"symbolic link":         link,
		"folder":                t.TempDir(),
		"missing":               filepath.Join(t.TempDir(), "nothing"),
	} {
		t.Run(name, func(t *testing.T) {
			password, err := readPasswordFile(path)
			require.Error(t, err)
			assert.Empty(t, password)
			assert.NotContains(t, err.Error(), fakeToken)
		})
	}
}

func TestGetPassword_FailsWhenThereIsNoPassword(t *testing.T) {
	keyring.MockInitWithError(errors.New("no vault"))
	profile := &Profile{Name: "test", User: fakeUser, VaultKey: "bitbucket-cli"}
	password, err := profile.GetPassword(quietContext())
	require.Error(t, err)
	assert.Empty(t, password)

	_, err = (&Profile{Name: "test", ClientID: "id", VaultKey: "bitbucket-cli"}).GetClientSecret(quietContext())
	require.Error(t, err)
}

func TestGetPassword_PasswordFileIsNeverReplacedByTheVault(t *testing.T) {
	keyring.MockInit()
	require.NoError(t, keyring.Set("bitbucket-cli", fakeUser, "other"))
	profile := &Profile{Name: "test", User: fakeUser, VaultKey: "bitbucket-cli", PasswordFile: writeTokenFile(t, fakeToken, 0644)}
	password, err := profile.GetPassword(quietContext())
	require.Error(t, err)
	assert.Empty(t, password)
}

func TestCreate_FailsWithoutSavingWhenTheVaultFails(t *testing.T) {
	keyring.MockInitWithError(errors.New("no vault"))
	configFile := setupProfiles(t)
	_, err := runProfile(t, "create", "--name", "vault", "--user", fakeUser, "--password", fakeToken)
	require.ErrorContains(t, err, "Failed to store the user password in the vault")
	assert.NotContains(t, err.Error(), fakeToken)
	assert.NoFileExists(t, configFile)
}

func TestCreate_PasswordFile(t *testing.T) {
	keyring.MockInitWithError(errors.New("no vault"))
	tokenFile := writeTokenFile(t, fakeToken, 0600)
	configFile := setupProfiles(t)
	_, err := runProfile(t, "create", "--name", "file", "--user", fakeUser, "--password-file", tokenFile)
	require.NoError(t, err)
	content, err := os.ReadFile(configFile)
	require.NoError(t, err)
	assert.Contains(t, string(content), tokenFile)
	assert.NotContains(t, string(content), fakeToken)
}

func TestCreate_PasswordFileMustBePrivate(t *testing.T) {
	configFile := setupProfiles(t)
	_, err := runProfile(t, "create", "--name", "file", "--user", fakeUser, "--password-file", writeTokenFile(t, fakeToken, 0644))
	require.ErrorContains(t, err, "can be accessed by other users")
	assert.NoFileExists(t, configFile)
}

func TestSaveProfiles_ConfigurationIsPrivate(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	viper.Reset()
	oldProfiles := Profiles
	defer func() { Profiles = oldProfiles; viper.Reset() }()
	Profiles = profiles{{Name: "test", User: fakeUser, PasswordFile: "/somewhere/token"}}
	configFile := filepath.Join(home, ".config", "bitbucket", "config-cli.yml")

	require.NoError(t, saveProfiles(quietContext()))
	info, err := os.Stat(configFile)
	require.NoError(t, err)
	assert.Equal(t, os.FileMode(0600), info.Mode().Perm())
	assert.NoFileExists(t, filepath.Join(home, ".bitbucket-cli"))

	require.NoError(t, os.Chmod(configFile, 0644))
	require.NoError(t, saveProfiles(quietContext()))
	info, err = os.Stat(configFile)
	require.NoError(t, err)
	assert.Equal(t, os.FileMode(0600), info.Mode().Perm())
}

func TestSend_CredentialsAreNotLogged(t *testing.T) {
	var received string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		received = r.Header.Get("Authorization")
		_ = json.NewEncoder(w).Encode(map[string]string{"id": "1"})
	}))
	defer server.Close()
	apiRoot, err := url.Parse(server.URL)
	require.NoError(t, err)

	logFile := filepath.Join(t.TempDir(), "trace.log")
	log := logger.Create("test", &logger.FileStream{Path: logFile, Unbuffered: true, FilterLevels: logger.NewLevelSet(logger.TRACE)})

	basic := base64.StdEncoding.EncodeToString([]byte(fakeUser + ":" + fakeToken))
	for name, test := range map[string]struct {
		Profile  *Profile
		Expected string
	}{
		"basic":  {&Profile{Name: "test", APIRoot: apiRoot, User: fakeUser, PasswordFile: writeTokenFile(t, fakeToken, 0600)}, "Basic " + basic},
		"bearer": {&Profile{Name: "test", APIRoot: apiRoot, AccessToken: fakeToken}, "Bearer " + fakeToken},
	} {
		t.Run(name, func(t *testing.T) {
			require.NoError(t, test.Profile.Get(log.ToContext(context.Background()), &cobra.Command{}, "/user", nil))
			assert.Equal(t, test.Expected, received)
		})
	}
	log.Flush()
	content, err := os.ReadFile(logFile)
	require.NoError(t, err)
	assert.Contains(t, string(content), "Request Headers", "the log should be at TRACE level")
	assert.NotContains(t, string(content), fakeToken)
	assert.NotContains(t, string(content), basic)
}

func TestSend_CredentialsStayOnTheAPIServer(t *testing.T) {
	calls, leaked := 0, ""
	other := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		leaked += r.Header.Get("Authorization")
		_, _ = w.Write([]byte("{}"))
	}))
	defer other.Close()
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/2.0/redirect" {
			http.Redirect(w, r, other.URL+"/file", http.StatusFound)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"values": []string{}, "next": other.URL + "/2.0/list?page=2"})
	}))
	defer api.Close()
	apiRoot, err := url.Parse(api.URL)
	require.NoError(t, err)
	profile := &Profile{Name: "test", APIRoot: apiRoot, AccessToken: fakeToken}

	// both servers are on 127.0.0.1, only the port differs: net/http alone would send the header
	require.NoError(t, profile.Get(quietContext(), &cobra.Command{}, "/redirect", nil))
	assert.Equal(t, 1, calls)
	assert.Empty(t, leaked)

	oldCurrent := Current
	defer func() { Current = oldCurrent }()
	Current = profile
	_, err = GetAllWithLimit[string](quietContext(), &cobra.Command{}, "/list", 0)
	require.Error(t, err)
	assert.Equal(t, 1, calls, "the next page must not be requested on another server")
}

func TestCheckAPIRoot(t *testing.T) {
	for uri, valid := range map[string]bool{
		"https://api.bitbucket.org": true,
		"http://127.0.0.1:8080":     true,
		"http://[::1]:8080":         true,
		"http://api.bitbucket.org":  false,
		"http://localhost:8080":     false,
		"ftp://api.bitbucket.org":   false,
		"api.bitbucket.org":         false,
		"https:///2.0":              false,
	} {
		root, err := url.Parse(uri)
		require.NoError(t, err)
		if err = checkAPIRoot(root); valid {
			assert.NoError(t, err, uri)
		} else {
			assert.Error(t, err, uri)
		}
	}
}

func TestSameOrigin(t *testing.T) {
	api := &url.URL{Scheme: "https", Host: "api.bitbucket.org"}
	for uri, expected := range map[string]bool{
		"https://api.bitbucket.org/2.0/user":      true,
		"https://API.bitbucket.org:443/":          true,
		"http://api.bitbucket.org/":               false,
		"https://api.bitbucket.org:8443/":         false,
		"https://api.bitbucket.org.example.com/":  false,
		"https://api.bitbucket.org@example.com/":  false,
		"https://bitbucket.org/":                  false,
		"https://sub.api.bitbucket.org/something": false,
	} {
		other, err := url.Parse(uri)
		require.NoError(t, err)
		assert.Equal(t, expected, sameOrigin(api, other), uri)
	}
}

func TestWithoutSecrets(t *testing.T) {
	profile := &Profile{Name: "test", User: fakeUser, Password: fakeToken, ClientSecret: fakeToken, AccessToken: fakeToken}
	data, err := json.Marshal(profile.withoutSecrets())
	require.NoError(t, err)
	assert.NotContains(t, string(data), fakeToken)
	assert.Equal(t, fakeToken, profile.Password, "the original profile must not change")
}

func TestGetDownloadFilename(t *testing.T) {
	for header, expected := range map[string]string{
		`attachment; filename="report.zip"`:            "report.zip",
		`attachment; filename="../../.ssh/authorized"`: "authorized",
		`attachment; filename="..\\..\\evil.txt"`:      "evil.txt",
		`attachment; filename=".."`:                    "file.txt",
		`attachment; filename="/"`:                     "file.txt",
		``:                                             "file.txt",
		`garbage; ; =`:                                 "file.txt",
	} {
		filename, err := getDownloadFilename(header, "/repositories/x/y/downloads/file.txt?a=/b/c")
		require.NoError(t, err)
		assert.Equal(t, expected, filename, header)
	}
	_, err := getDownloadFilename("", "/downloads/..")
	require.Error(t, err)
}

func TestCodeGrantCallback_ChecksTheState(t *testing.T) {
	results := make(chan error, 1)
	handler := (&Profile{Name: "test", ClientID: "id"}).CodeGrantCallback("expected", results)
	for _, query := range []string{"code=abc", "code=abc&state=", "code=abc&state=wrong"} {
		recorder := httptest.NewRecorder()
		handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/?"+query, nil).WithContext(quietContext()))
		body, _ := io.ReadAll(recorder.Body)
		assert.Equal(t, http.StatusBadRequest, recorder.Code)
		assert.Contains(t, string(body), "Invalid state")
		assert.Empty(t, results, "an invalid callback must not end the authorization")
	}
}

func TestCreate_EmptyPasswordFileIsAnError(t *testing.T) {
	keyring.MockInit()
	require.NoError(t, keyring.Set("bitbucket-cli", fakeUser, "other"))
	configFile := setupProfiles(t)
	_, err := runProfile(t, "create", "--name", "test", "--user", fakeUser, "--password-file", "")
	require.Error(t, err)
	assert.NoFileExists(t, configFile)
}

func TestUpdate_EmptyPasswordFileIsAnError(t *testing.T) {
	setupProfiles(t, &Profile{Name: "test", User: fakeUser, PasswordFile: writeTokenFile(t, fakeToken, 0600)})
	_, err := runProfile(t, "update", "test", "--password-file", "")
	require.Error(t, err)
}

func TestUpdate_FailsWithoutSavingWhenTheVaultFails(t *testing.T) {
	keyring.MockInitWithError(errors.New("no vault"))
	for name, args := range map[string][]string{
		"password":      {"--user", fakeUser, "--password", fakeToken},
		"client secret": {"--client-id", "id", "--client-secret", fakeToken},
		"access token":  {"--access-token", fakeToken},
	} {
		t.Run(name, func(t *testing.T) {
			configFile := setupProfiles(t, &Profile{Name: "test", User: fakeUser, VaultKey: "bitbucket-cli"})
			before := readFile(t, configFile)
			_, err := runProfile(t, append([]string{"update", "test"}, args...)...)
			require.ErrorContains(t, err, "nothing was saved")
			assert.Equal(t, before, readFile(t, configFile))
		})
	}
}

func TestUpdate_PasswordFileReplacesOtherCredentials(t *testing.T) {
	keyring.MockInit()
	tokenFile := writeTokenFile(t, fakeToken, 0600)
	for name, profile := range map[string]*Profile{
		"password":      {Name: "test", User: fakeUser, Password: "OLD-secret"},
		"client secret": {Name: "test", ClientID: "id", ClientSecret: "OLD-secret"},
		"access token":  {Name: "test", AccessToken: "OLD-secret"},
	} {
		t.Run(name, func(t *testing.T) {
			configFile := setupProfiles(t, profile)
			_, err := runProfile(t, "update", "test", "--user", fakeUser, "--password-file", tokenFile)
			require.NoError(t, err)
			assert.NotContains(t, readFile(t, configFile), "OLD-secret")
			assert.NotContains(t, readFile(t, configFile), fakeToken)
			saved := savedProfile(t)
			assert.Empty(t, saved.ClientID)
			password, err := saved.GetPassword(quietContext())
			require.NoError(t, err)
			assert.Equal(t, fakeToken, password)
		})
	}
}

func TestUpdate_NewCredentialsReplaceThePasswordFile(t *testing.T) {
	keyring.MockInit()
	require.NoError(t, keyring.Set("bitbucket-cli", fakeUser, "OLD-secret"))
	tokenFile := writeTokenFile(t, "OLD-secret", 0600)

	setupProfiles(t, &Profile{Name: "test", User: fakeUser, PasswordFile: tokenFile})
	_, err := runProfile(t, "update", "test", "--access-token", fakeToken)
	require.NoError(t, err)
	saved := savedProfile(t)
	assert.Empty(t, saved.User)
	assert.Empty(t, saved.PasswordFile)
	authorization, err := saved.authorize(quietContext())
	require.NoError(t, err)
	assert.Equal(t, "Bearer "+fakeToken, authorization)

	setupProfiles(t, &Profile{Name: "test", User: fakeUser, PasswordFile: tokenFile})
	_, err = runProfile(t, "update", "test", "--client-id", "id", "--client-secret", fakeToken)
	require.NoError(t, err)
	saved = savedProfile(t)
	assert.Empty(t, saved.User)
	assert.Empty(t, saved.PasswordFile)
	assert.Equal(t, "id", saved.ClientID)

	configFile := setupProfiles(t, &Profile{Name: "test", User: fakeUser, Password: "OLD-secret"})
	_, err = runProfile(t, "update", "test", "--access-token", fakeToken)
	require.NoError(t, err)
	assert.NotContains(t, readFile(t, configFile), "OLD-secret")
}

func TestUpdate_ForgetsTheCachedToken(t *testing.T) {
	keyring.MockInit()
	setupProfiles(t, &Profile{Name: "test", ClientID: "id"})
	_, err := (&Profile{Name: "test"}).saveAccessToken(quietContext(), []byte(`{"access_token": "OLD-secret", "expires_in": 3600}`))
	require.NoError(t, err)
	_, err = runProfile(t, "update", "test", "--access-token", fakeToken)
	require.NoError(t, err)
	authorization, err := savedProfile(t).authorize(quietContext())
	require.NoError(t, err)
	assert.Equal(t, "Bearer "+fakeToken, authorization)
}

func TestUpdate_ChangingTheUserKeepsThePasswordFile(t *testing.T) {
	tokenFile := writeTokenFile(t, fakeToken, 0600)
	setupProfiles(t, &Profile{Name: "test", User: fakeUser, PasswordFile: tokenFile})
	_, err := runProfile(t, "update", "test", "--user", "new@example.com")
	require.NoError(t, err)
	saved := savedProfile(t)
	assert.Equal(t, "new@example.com", saved.User)
	assert.Equal(t, tokenFile, saved.PasswordFile)
}

func TestUpdate_SavesTheVaultKey(t *testing.T) {
	keyring.MockInit()
	configFile := setupProfiles(t, &Profile{Name: "test", User: fakeUser, Password: fakeToken})
	_, err := runProfile(t, "update", "test", "--to-vault", "--vault-key", "other-key")
	require.NoError(t, err)
	assert.NotContains(t, readFile(t, configFile), fakeToken)
	password, err := savedProfile(t).GetPassword(quietContext())
	require.NoError(t, err)
	assert.Equal(t, fakeToken, password)
}

func TestUpdate_DoesNotSaveTheVaultTokenInPlainText(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "Bearer "+fakeToken, r.Header.Get("Authorization"))
		_, _ = w.Write([]byte(`{"values": [{"workspace": {"slug": "ws"}}]}`))
	}))
	defer server.Close()
	apiRoot, err := url.Parse(server.URL)
	require.NoError(t, err)
	keyring.MockInit()
	require.NoError(t, keyring.Set("bitbucket-cli", "test", fakeToken))
	configFile := setupProfiles(t, &Profile{Name: "test", APIRoot: apiRoot, VaultKey: "bitbucket-cli"})
	_, err = runProfile(t, "update", "test", "--default-workspace", "ws") // validating the workspace needs the token
	require.NoError(t, err)
	assert.Equal(t, "ws", savedProfile(t).DefaultWorkspace)
	assert.NotContains(t, readFile(t, configFile), fakeToken)
}

func TestDisplay_HidesSecrets(t *testing.T) {
	for _, profile := range []*Profile{
		{Name: "test", User: fakeUser, Password: fakeToken},
		{Name: "test", ClientID: "id", ClientSecret: fakeToken},
		{Name: "test", AccessToken: fakeToken},
	} {
		setupProfiles(t, profile)
		for _, args := range [][]string{{"which"}, {"get", "--current"}, {"get", "test"}, {"list"}} {
			for _, format := range []string{"json", "yaml", "table"} {
				output, err := runProfile(t, append(args, "-o", format)...)
				require.NoError(t, err)
				assert.Contains(t, output, "test", args)
				assert.NotContains(t, output, fakeToken, args)
			}
		}
		output, err := runProfile(t, "get", "--current", "--show-secrets", "-o", "json")
		require.NoError(t, err)
		assert.Contains(t, output, fakeToken)
	}
}

func TestOAuth_SecretsAreNotLogged(t *testing.T) {
	keyring.MockInit()
	setupProfiles(t)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _, ok := r.BasicAuth()
		assert.True(t, ok)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"access_token": "FAKE-access", "refresh_token": "FAKE-refresh-new", "expires_in": 3600}`))
	}))
	defer server.Close()
	oldURL := tokenURL
	defer func() { tokenURL = oldURL }()
	var err error
	tokenURL, err = url.Parse(server.URL)
	require.NoError(t, err)

	logFile := filepath.Join(t.TempDir(), "trace.log")
	log := logger.Create("test", &logger.FileStream{Path: logFile, Unbuffered: true, FilterLevels: logger.NewLevelSet(logger.TRACE)})
	ctx := log.ToContext(context.Background())

	refresh := &Profile{Name: "refresh", ClientID: "id", ClientSecret: fakeToken, token: &Token{AccessToken: "FAKE-old", RefreshToken: "FAKE-refresh"}}
	authorization, err := refresh.authorize(ctx)
	require.NoError(t, err)
	assert.Equal(t, "Bearer FAKE-access", authorization)

	results := make(chan error, 1)
	callback := (&Profile{Name: "callback", ClientID: "id", ClientSecret: fakeToken}).newCallbackServer(log, "state", results)
	assert.True(t, strings.HasPrefix(callback.Addr, "127.0.0.1:"), callback.Addr)
	recorder := httptest.NewRecorder()
	callback.Handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/?code=FAKE-code&state=state", nil))
	require.NoError(t, <-results)
	log.Flush()
	content := readFile(t, logFile)
	assert.Contains(t, content, "Request Headers", "the log should be at TRACE level")
	assert.NotContains(t, content, "FAKE-")
	assert.NotContains(t, content, base64.StdEncoding.EncodeToString([]byte("id:"+fakeToken)))
}

func TestSend_PasswordFileNeedsAUser(t *testing.T) {
	profile := &Profile{Name: "test", PasswordFile: writeTokenFile(t, fakeToken, 0600)}
	require.ErrorContains(t, profile.Get(quietContext(), &cobra.Command{}, "/user", nil), "no user")
}

func TestGetRaw_ReportsErrorsWithoutPanic(t *testing.T) {
	profile := &Profile{Name: "test", User: fakeUser, PasswordFile: "/does/not/exist"}
	_, err := profile.GetRaw(quietContext(), &cobra.Command{}, "/file")
	require.Error(t, err)
}

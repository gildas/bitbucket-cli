package profile

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gildas/go-core"
	"github.com/gildas/go-logger"
	"github.com/gofrs/flock"
	"github.com/zalando/go-keyring"
)

func tokenTestContext() context.Context {
	return logger.Create("token-test", &logger.NilStream{}).ToContext(context.Background())
}

func tokenTestCache(t *testing.T) {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("XDG_CACHE_HOME", dir)
	t.Setenv("HOME", dir)
	t.Setenv("LocalAppData", dir)
}

func tokenTestWrite(t *testing.T, profile *Profile, token Token) {
	t.Helper()
	filename, err := profile.tokenCacheFile()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(filename), 0700); err != nil {
		t.Fatal(err)
	}
	data, err := json.Marshal(token)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filename, data, 0600); err != nil {
		t.Fatal(err)
	}
}

func tokenTestTransport(address string) func() {
	old := http.DefaultTransport
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.Proxy = nil
	transport.DialTLSContext = func(ctx context.Context, network, _ string) (net.Conn, error) {
		return (&net.Dialer{}).DialContext(ctx, network, address)
	}
	http.DefaultTransport = transport
	return func() {
		transport.CloseIdleConnections()
		http.DefaultTransport = old
	}
}

func TestVaultAccessTokenIgnoresOAuthCache(t *testing.T) {
	for _, cache := range []string{"corrupt", "unreadable", "valid"} {
		t.Run(cache, func(t *testing.T) {
			tokenTestCache(t)
			keyring.MockInit()
			defer keyring.MockRestore()
			profile := &Profile{Name: "vault-profile", VaultKey: "token-test"}
			if err := keyring.Set(profile.VaultKey, profile.Name, "vault-token"); err != nil {
				t.Fatal(err)
			}
			filename, err := profile.tokenCacheFile()
			if err != nil {
				t.Fatal(err)
			}
			if err := os.MkdirAll(filepath.Dir(filename), 0700); err != nil {
				t.Fatal(err)
			}
			switch cache {
			case "corrupt":
				err = os.WriteFile(filename, []byte("{"), 0600)
			case "unreadable":
				err = os.Mkdir(filename, 0700)
			case "valid":
				tokenTestWrite(t, profile, Token{
					AccessToken: "oauth-token", RefreshToken: "refresh",
					ExpiresOn: core.Timestamp(time.Now().Add(time.Hour)),
				})
			}
			if err != nil {
				t.Fatal(err)
			}
			authorization, err := profile.authorize(tokenTestContext())
			if err != nil || authorization != "Bearer vault-token" {
				t.Fatalf("got %q, %v", authorization, err)
			}
		})
	}
}

func TestVaultAccessTokenFailureIsReported(t *testing.T) {
	tokenTestCache(t)
	keyring.MockInitWithError(fmt.Errorf("vault unavailable"))
	defer keyring.MockRestore()
	profile := &Profile{Name: "vault-profile", VaultKey: "token-test"}
	tokenTestWrite(t, profile, Token{
		AccessToken: "oauth-token", ExpiresOn: core.Timestamp(time.Now().Add(time.Hour)),
	})
	if _, err := profile.authorize(tokenTestContext()); err == nil || !strings.Contains(err.Error(), "vault unavailable") {
		t.Fatalf("expected vault error, got %v", err)
	}
}

func TestOAuthProfileDoesNotUseVaultAccessToken(t *testing.T) {
	tokenTestCache(t)
	keyring.MockInit()
	defer keyring.MockRestore()
	profile := &Profile{Name: "oauth-profile", VaultKey: "token-test", ClientID: "client", ClientSecret: "secret"}
	if err := keyring.Set(profile.VaultKey, profile.Name, "vault-token"); err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil || r.Form.Get("grant_type") != "client_credentials" {
			http.Error(w, "unexpected grant type", http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprint(w, `{"access_token":"oauth-token","expires_in":3600}`)
	}))
	defer server.Close()
	defer tokenTestTransport(server.Listener.Addr().String())()
	authorization, err := profile.authorize(tokenTestContext())
	if err != nil || authorization != "Bearer oauth-token" {
		t.Fatalf("got %q, %v", authorization, err)
	}
}

func TestTokenProcessHelper(t *testing.T) {
	address := os.Getenv("BB_TOKEN_TEST_SERVER")
	if address == "" {
		return
	}
	defer tokenTestTransport(address)()
	profile := &Profile{Name: "concurrent", ClientID: "client", ClientSecret: "secret"}
	ctx := tokenTestContext()
	if err := profile.loadAccessToken(ctx); err != nil {
		t.Fatal(err)
	}
	fmt.Println("ready")
	authorization, err := profile.authorize(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if authorization != "Bearer new-access" {
		t.Fatalf("unexpected authorization %q", authorization)
	}
}

func TestConcurrentRefreshAcrossProcesses(t *testing.T) {
	tokenTestCache(t)
	profile := &Profile{Name: "concurrent"}
	tokenTestWrite(t, profile, Token{
		AccessToken: "old-access", RefreshToken: "old-refresh",
		ExpiresOn: core.Timestamp(time.Now().Add(-time.Hour)),
	})
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		if err := r.ParseForm(); err != nil || r.Form.Get("refresh_token") != "old-refresh" {
			http.Error(w, "unexpected refresh token", http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprint(w, `{"access_token":"new-access","refresh_token":"new-refresh","expires_in":3600}`)
	}))
	defer server.Close()

	filename, err := profile.tokenLockFile()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(filename), 0700); err != nil {
		t.Fatal(err)
	}
	lock := flock.New(filename)
	if err := lock.Lock(); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = lock.Unlock() }()

	const processes = 4
	commands := make([]*exec.Cmd, 0, processes)
	for range processes {
		cmd := exec.Command(os.Args[0], "-test.run=^TestTokenProcessHelper$")
		cmd.Env = append(os.Environ(), "BB_TOKEN_TEST_SERVER="+server.Listener.Addr().String())
		stdout, err := cmd.StdoutPipe()
		if err != nil {
			t.Fatal(err)
		}
		cmd.Stderr = os.Stderr
		if err := cmd.Start(); err != nil {
			t.Fatal(err)
		}
		commands = append(commands, cmd)
		line, err := bufio.NewReader(stdout).ReadString('\n')
		if err != nil || strings.TrimSpace(line) != "ready" {
			t.Fatalf("child did not load stale token: %q, %v", line, err)
		}
	}
	if err := lock.Unlock(); err != nil {
		t.Fatal(err)
	}
	for _, cmd := range commands {
		if err := cmd.Wait(); err != nil {
			t.Fatal(err)
		}
	}
	if got := requests.Load(); got != 1 {
		t.Fatalf("got %d refresh requests, want 1", got)
	}
	if err := profile.reloadCachedAccessToken(); err != nil {
		t.Fatal(err)
	}
	if profile.token.RefreshToken != "new-refresh" {
		t.Fatal("rotated refresh token was not persisted")
	}
}

func TestInvalidRefreshReloadsNewerToken(t *testing.T) {
	for _, newer := range []bool{false, true} {
		t.Run(fmt.Sprint(newer), func(t *testing.T) {
			tokenTestCache(t)
			profile := &Profile{Name: "recover", ClientID: "client", ClientSecret: "secret"}
			tokenTestWrite(t, profile, Token{
				AccessToken: "old-access", RefreshToken: "old-refresh",
				ExpiresOn: core.Timestamp(time.Now().Add(-time.Hour)),
			})
			filename, err := profile.tokenCacheFile()
			if err != nil {
				t.Fatal(err)
			}
			newToken, err := json.Marshal(Token{
				AccessToken: "new-access", RefreshToken: "new-refresh",
				ExpiresOn: core.Timestamp(time.Now().Add(time.Hour)),
			})
			if err != nil {
				t.Fatal(err)
			}
			writeErr := make(chan error, 1)
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if newer {
					writeErr <- os.WriteFile(filename, newToken, 0600)
				}
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusBadRequest)
				_, _ = fmt.Fprint(w, `{"error":"unauthorized_client","error_description":"refresh_token is invalid"}`)
			}))
			defer server.Close()
			defer tokenTestTransport(server.Listener.Addr().String())()
			authorization, err := profile.authorize(tokenTestContext())
			if newer {
				if err := <-writeErr; err != nil {
					t.Fatal(err)
				}
				if err != nil || authorization != "Bearer new-access" {
					t.Fatalf("got %q, %v", authorization, err)
				}
			} else if err == nil || !strings.Contains(err.Error(), "bb profile authorize recover") {
				t.Fatalf("expected reauthorization guidance, got %v", err)
			}
		})
	}
}

func TestMissingRotatedRefreshTokenPreservesCache(t *testing.T) {
	tokenTestCache(t)
	profile := &Profile{Name: "missing-refresh"}
	tokenTestWrite(t, profile, Token{
		AccessToken: "old-access", RefreshToken: "old-refresh",
		ExpiresOn: core.Timestamp(time.Now().Add(-time.Hour)),
	})
	if _, err := profile.saveAccessToken(tokenTestContext(), []byte(`{"access_token":"new","expires_in":3600}`), true); err == nil {
		t.Fatal("expected missing refresh token error")
	}
	if err := profile.reloadCachedAccessToken(); err != nil {
		t.Fatal(err)
	}
	if profile.token.RefreshToken != "old-refresh" {
		t.Fatal("invalid response replaced the cached refresh token")
	}
}

func TestTokenCacheReadersSeeCompleteFiles(t *testing.T) {
	tokenTestCache(t)
	profile := &Profile{Name: "atomic"}
	tokenTestWrite(t, profile, Token{
		AccessToken: "initial", RefreshToken: "refresh",
		ExpiresOn: core.Timestamp(time.Now().Add(time.Hour)),
	})
	filename, err := profile.tokenCacheFile()
	if err != nil {
		t.Fatal(err)
	}
	done := make(chan struct{})
	readErrors := make(chan error, 1)
	go func() {
		for {
			select {
			case <-done:
				readErrors <- nil
				return
			default:
			}
			data, err := os.ReadFile(filename)
			if err != nil {
				readErrors <- err
				return
			}
			var token Token
			if err := json.Unmarshal(data, &token); err != nil || token.AccessToken == "" {
				readErrors <- fmt.Errorf("incomplete token cache: %s (%v)", data, err)
				return
			}
		}
	}()
	ctx := tokenTestContext()
	for i := range 30 {
		payload := fmt.Appendf(nil, `{"access_token":"access-%d","refresh_token":"refresh","expires_in":3600}`, i)
		if _, err := profile.saveAccessToken(ctx, payload, true); err != nil {
			close(done)
			rerr := <-readErrors
			t.Fatal(err, rerr)
		}
	}
	close(done)
	if err := <-readErrors; err != nil {
		t.Fatal(err)
	}
}

func TestRefreshUsesLatestExpiredToken(t *testing.T) {
	tokenTestCache(t)
	profile := &Profile{Name: "stale", ClientID: "client", ClientSecret: "secret", token: &Token{
		AccessToken: "old-access", RefreshToken: "old-refresh",
		ExpiresOn: core.Timestamp(time.Now().Add(-2 * time.Hour)),
	}}
	tokenTestWrite(t, profile, Token{
		AccessToken: "newer-access", RefreshToken: "newer-refresh",
		ExpiresOn: core.Timestamp(time.Now().Add(-time.Hour)),
	})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil || r.Form.Get("refresh_token") != "newer-refresh" {
			http.Error(w, "unexpected refresh token", http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprint(w, `{"access_token":"latest","refresh_token":"latest-refresh","expires_in":3600}`)
	}))
	defer server.Close()
	defer tokenTestTransport(server.Listener.Addr().String())()
	authorization, err := profile.authorize(tokenTestContext())
	if err != nil || authorization != "Bearer latest" {
		t.Fatalf("got %q, %v", authorization, err)
	}
}

func TestAuthorizationCodeWaitsForTokenLock(t *testing.T) {
	tokenTestCache(t)
	profile := &Profile{Name: "callback", ClientID: "client", ClientSecret: "secret"}
	filename, err := profile.tokenLockFile()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(filename), 0700); err != nil {
		t.Fatal(err)
	}
	lock := flock.New(filename)
	if err := lock.Lock(); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = lock.Unlock() }()
	requested := make(chan struct{}, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requested <- struct{}{}
		w.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprint(w, `{"access_token":"authorized","refresh_token":"refresh","expires_in":3600}`)
	}))
	defer server.Close()
	defer tokenTestTransport(server.Listener.Addr().String())()
	results := make(chan error, 1)
	done := make(chan struct{})
	go func() {
		defer close(done)
		request := httptest.NewRequest(http.MethodGet, "/?code=test", nil).WithContext(tokenTestContext())
		profile.CodeGrantCallback(results).ServeHTTP(httptest.NewRecorder(), request)
	}()
	select {
	case <-requested:
		t.Fatal("authorization code exchanged while token lock was held")
	case <-time.After(150 * time.Millisecond):
	}
	if err := lock.Unlock(); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-results:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("authorization did not finish")
	}
	<-done
	if err := profile.reloadCachedAccessToken(); err != nil || profile.token == nil || profile.token.AccessToken != "authorized" {
		t.Fatalf("authorization was not saved: %v", err)
	}
}

func TestTokenCacheWriteFailureAndCorruption(t *testing.T) {
	tokenTestCache(t)
	ctx := tokenTestContext()
	profile := &Profile{Name: "broken"}
	filename, err := profile.tokenCacheFile()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filename, 0700); err != nil {
		t.Fatal(err)
	}
	if _, err := profile.saveAccessToken(ctx, []byte(`{"access_token":"new","expires_in":3600}`), false); err == nil {
		t.Fatal("expected replacement error")
	}
	if profile.token != nil {
		t.Fatal("failed save installed an in-memory token")
	}
	entries, err := os.ReadDir(filepath.Dir(filename))
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		if strings.HasPrefix(entry.Name(), ".token-") {
			t.Fatal("temporary token was not removed")
		}
	}

	profile.Name = "corrupt"
	profile.ClientID = "client"
	filename, err = profile.tokenCacheFile()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filename, []byte("{"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := profile.authorize(ctx); err == nil || !strings.Contains(err.Error(), "parse token cache") {
		t.Fatalf("expected corrupt cache error, got %v", err)
	}
}

func TestTokenLockHonorsCancellation(t *testing.T) {
	tokenTestCache(t)
	profile := &Profile{Name: "locked"}
	locked := make(chan struct{})
	release := make(chan struct{})
	done := make(chan error, 1)
	go func() {
		done <- profile.withTokenLock(context.Background(), func() error {
			close(locked)
			<-release
			return nil
		})
	}()
	<-locked
	defer func() {
		close(release)
		if err := <-done; err != nil {
			t.Error(err)
		}
	}()
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	if err := profile.withTokenLock(ctx, func() error {
		t.Error("action ran while the lock was held")
		return nil
	}); err == nil {
		t.Fatal("expected cancellation error")
	}
}

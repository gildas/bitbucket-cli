package profile

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/gildas/go-core"
	"github.com/gildas/go-errors"
	"github.com/gildas/go-logger"
	"github.com/gofrs/flock"
)

type Token struct {
	TokenType    string         `json:"token_type"`
	AccessToken  string         `json:"access_token"`
	RefreshToken string         `json:"refresh_token"`
	ExpiresOn    core.Timestamp `json:"expires_on"`
	Scope        string         `json:"scope"`
}

// loadAccessToken loads the access token from the cache
func (profile *Profile) loadAccessToken(ctx context.Context) (err error) {

	log := logger.Must(logger.FromContext(ctx)).Child("profile", "loadAccessToken")

	if profile.token != nil {
		log.Debugf("Access token already loaded in memory for profile %s", profile.Name)
		return nil
	}

	if len(profile.AccessToken) > 0 {
		log.Debugf("Repository/Project/Workspace Access token for profile %s", profile.Name)
		profile.token = &Token{
			AccessToken: profile.AccessToken,
			ExpiresOn:   core.Timestamp(time.Now().Add(100 * 365 * 24 * time.Hour)), // Loaded Access Tokens never expire
		}
		return nil
	}

	if err := profile.reloadCachedAccessToken(); err != nil {
		return err
	}
	if profile.token != nil {
		log.Infof("Loaded access token from cache for profile %s", profile.Name)
		log.Record("token", *profile.token).Debugf("Access token details for profile %s", profile.Name)
		return nil
	}
	// Load the access token from the vault in case this is an API Token.
	log.Debugf("Looking for access token in the vault for profile %s", profile.Name)
	if credential, err := profile.GetCredentialFromVault(profile.VaultKey, profile.Name); err == nil {
		profile.AccessToken = credential.Password
		log.Infof("Loaded Repository/Project/Workspace Access Token for profile %s from the vault", profile.Name)
		profile.token = &Token{
			AccessToken: profile.AccessToken,
			ExpiresOn:   core.Timestamp(time.Now().Add(100 * 365 * 24 * time.Hour)),
		}
	} else {
		log.Debugf("No access token found in the vault for profile %s: %v", profile.Name, err)
	}
	return nil
}

func (profile *Profile) tokenCacheFile() (string, error) {
	dir, err := os.UserCacheDir()
	if err != nil {
		return "", fmt.Errorf("locate token cache for profile %s: %w", profile.Name, err)
	}
	return filepath.Join(dir, "bitbucket", "access-token-"+profile.Name), nil
}

func (profile *Profile) tokenLockFile() (string, error) {
	filename, err := profile.tokenCacheFile()
	if err != nil {
		return "", err
	}
	return filepath.Join(filepath.Dir(filename), ".token-locks", filepath.Base(filename)), nil
}

func (profile *Profile) reloadCachedAccessToken() error {
	filename, err := profile.tokenCacheFile()
	if err != nil {
		return err
	}
	data, err := os.ReadFile(filename)
	if os.IsNotExist(err) {
		profile.token = nil
		return nil
	}
	if err != nil {
		return fmt.Errorf("read token cache for profile %s: %w", profile.Name, err)
	}
	var token Token
	if err := json.Unmarshal(data, &token); err != nil {
		return fmt.Errorf("parse token cache for profile %s: %w", profile.Name, err)
	}
	if token.AccessToken == "" {
		return fmt.Errorf("token cache for profile %s has no access token", profile.Name)
	}
	profile.token = &token
	return nil
}

func (profile *Profile) withTokenLock(ctx context.Context, action func() error) (err error) {
	filename, err := profile.tokenLockFile()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(filename), 0700); err != nil {
		return fmt.Errorf("create token cache directory: %w", err)
	}
	lock := flock.New(filename)
	if _, err := lock.TryLockContext(ctx, 50*time.Millisecond); err != nil {
		return fmt.Errorf("lock token cache for profile %s: %w", profile.Name, err)
	}
	defer func() {
		if unlockErr := lock.Unlock(); unlockErr != nil {
			err = errors.Join(errors.New("failed to run action"), err, errors.Errorf("unlock token cache for profile %s", profile.Name), unlockErr)
		}
	}()
	return action()
}

// saveAccessToken saves the access token to the cache
func (profile *Profile) saveAccessToken(ctx context.Context, data []byte, requireRefresh bool) (accessToken string, err error) {
	log := logger.Must(logger.FromContext(ctx)).Child("profile", "saveAccessToken")

	token, err := UnmarshalTokenFromBitbucketData(data)
	if err != nil {
		log.Errorf("Failed to unmarshal access token data for profile %s: %v", profile.Name, err)
		return "", err
	}

	if token.AccessToken == "" {
		return "", fmt.Errorf("token response for profile %s has no access token", profile.Name)
	}
	if requireRefresh && token.RefreshToken == "" {
		return "", fmt.Errorf("token response for profile %s has no refresh token", profile.Name)
	}
	filename, err := profile.tokenCacheFile()
	if err != nil {
		return "", err
	}
	payload, err := json.Marshal(token)
	if err != nil {
		return "", fmt.Errorf("encode token for profile %s: %w", profile.Name, err)
	}
	file, err := os.CreateTemp(filepath.Dir(filename), ".token-*")
	if err != nil {
		return "", fmt.Errorf("create token cache for profile %s: %w", profile.Name, err)
	}
	defer func() {
		if removeErr := os.Remove(file.Name()); removeErr != nil && !os.IsNotExist(removeErr) {
			log.Warnf("Failed to remove temporary token cache for profile %s: %v", profile.Name, removeErr)
		}
	}()
	if _, err = file.Write(payload); err == nil {
		err = file.Sync()
	}
	if closeErr := file.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return "", fmt.Errorf("write token cache for profile %s: %w", profile.Name, err)
	}
	if err = os.Rename(file.Name(), filename); err != nil {
		return "", fmt.Errorf("replace token cache for profile %s: %w", profile.Name, err)
	}
	profile.token = token
	return token.AccessToken, nil
}

// Redact redacts sensitive information from the token
//
// implements logger.Redactable
func (token Token) Redact() any {
	redacted := token
	if len(redacted.AccessToken) > 0 {
		redacted.AccessToken = logger.RedactWithHash(redacted.AccessToken)
	}
	if len(redacted.RefreshToken) > 0 {
		redacted.RefreshToken = logger.RedactWithHash(redacted.RefreshToken)
	}
	return redacted
}

// IsExpired tells if the token is expired
func (token *Token) IsExpired() bool {
	return time.Time(token.ExpiresOn).Before(time.Now())
}

// GetExpiresOn returns the expiration time of the token
func (token *Token) GetExpiresOn() time.Time {
	return time.Time(token.ExpiresOn)
}

// GetExpiresIn returns the duration until the token expires
func (token *Token) GetExpiresIn() time.Duration {
	return time.Until(time.Time(token.ExpiresOn))
}

// GetExpiredSince returns the duration since the token expired
func (token *Token) GetExpiredSince() time.Duration {
	if !token.IsExpired() {
		return 0
	}
	return time.Since(time.Time(token.ExpiresOn))
}

// GetScopes returns the scopes of the token
func (token *Token) GetScopes() []string {
	return strings.Split(token.Scope, " ")
}

// UnmarshalTokenFromBitbucketData unmarshals the token data from the BitBucket response
func UnmarshalTokenFromBitbucketData(data []byte) (token *Token, err error) {
	var result struct {
		TokenType    string `json:"token_type"`
		State        string `json:"state"`
		AccessToken  string `json:"access_token"`
		RefreshToken string `json:"refresh_token"`
		ExpiresIn    int64  `json:"expires_in"`
		Scopes       string `json:"scopes"`
	}
	if err = json.Unmarshal(data, &result); err == nil {
		token = &Token{
			TokenType:    result.TokenType,
			AccessToken:  result.AccessToken,
			RefreshToken: result.RefreshToken,
			ExpiresOn:    core.Timestamp(time.Now().Add(time.Duration(result.ExpiresIn) * time.Second)),
			Scope:        result.Scopes,
		}
	}
	return token, errors.JSONUnmarshalError.WrapIfNotMe(err)
}

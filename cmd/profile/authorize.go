package profile

import (
	"bytes"
	"context"
	"crypto/rand"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"time"

	"github.com/briandowns/spinner"
	"github.com/gildas/bitbucket-cli/cmd/common"
	"github.com/gildas/go-errors"
	"github.com/gildas/go-logger"
	"github.com/spf13/cobra"
	"gopkg.in/ini.v1"
)

var authorizeCmd = &cobra.Command{
	Use:               "authorize",
	Short:             "authorize an Authorization Code Grant profile",
	ValidArgsFunction: ValidProfileNames,
	PreRunE:           disableUnsupportedFlags,
	RunE:              authorizeProcess,
}

func init() {
	Command.AddCommand(authorizeCmd)
	authorizeCmd.SetHelpFunc(hideUnsupportedFlags)
}

func authorizeProcess(cmd *cobra.Command, args []string) (err error) {
	log := logger.Must(logger.FromContext(cmd.Context())).Child(cmd.Parent().Name(), "authorize")
	ctx := log.ToContext(cmd.Context())

	if len(args) == 0 {
		return errors.ArgumentMissing.With("profile")
	}

	_, err = GetProfileFromCommand(ctx, cmd)
	if errors.Is(err, errors.Empty) || len(Profiles) == 0 {
		return errors.Errorf("No profiles found")
	}
	if err != nil {
		return err
	}

	log.Infof("Authorizing profile %s (Valid names: %v)", args[0], Profiles.Names())
	profile, found := Profiles.Find(args[0])
	if !found {
		return errors.NotFound.With("profile", args[0])
	}
	if profile.CallbackPort == 0 {
		return errors.Join(errors.Errorf("Profile %s does not support Authorization Code Grant", profile.Name), errors.ArgumentInvalid.With("profile", profile.Name))
	}

	if !common.WhatIf(ctx, cmd, fmt.Sprintf("Authorizing profile %s", args[0])) {
		return nil
	}
	// Start a web server to listen for the Authorization Code Grant
	state := rand.Text()
	resultchan := make(chan error)
	server := profile.newCallbackServer(log, state, resultchan)

	go func() {
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Errorf("Failed to start server: %v", err)
			resultchan <- err
		}
	}()

	// Open the browser to the Authorization Code Grant URL
	fmt.Fprintf(cmd.OutOrStdout(), "Opening browser to authorize profile %s...\n", profile.Name)
	spinner := spinner.New(spinner.CharSets[11], 100*time.Millisecond)
	bitbucketAuthURL := url.URL{
		Scheme: "https",
		Host:   "bitbucket.org",
		Path:   "/site/oauth2/authorize",
		RawQuery: url.Values{
			"response_type": {"code"},
			"client_id":     {profile.ClientID},
			"state":         {state},
		}.Encode(),
	}
	fmt.Fprintf(cmd.OutOrStdout(), "\nIf you are not redirected automatically, please open the following URL in your browser:\n%s\n\n", bitbucketAuthURL.String())
	spinner.Reverse()
	_ = spinner.Color("blue", "bold")
	spinner.Start()
	defer spinner.Stop()

	err = openBrowser(ctx, bitbucketAuthURL)
	if err != nil {
		log.Errorf("Failed to open browser", err)
		return err
	}

	// Wait until the user stops the server by pressing Ctrl+C
	results := <-resultchan

	log.Infof("Received results, shutting down server...")
	if err := server.Shutdown(ctx); err != nil {
		log.Errorf("Failed to shut down server: %v", err)
	}

	if results != nil {
		log.Errorf("Authorization process failed: %v", results)
		return results
	}
	spinner.FinalMSG = "Authorization process completed successfully\n"
	return nil
}

// newCallbackServer creates the web server that receives the Authorization Code Grant
//
// It listens on the loopback address only, other computers must not reach it.
func (profile *Profile) newCallbackServer(log *logger.Logger, state string, resultchan chan error) *http.Server {
	return &http.Server{
		Addr:              fmt.Sprintf("127.0.0.1:%d", profile.CallbackPort),
		Handler:           log.HttpHandler()(profile.CodeGrantCallback(state, resultchan)),
		ReadHeaderTimeout: 10 * time.Second,
	}
}

// openBrowser opens the specified URL in the default web browser
func openBrowser(ctx context.Context, url url.URL) error {
	log := logger.Must(logger.FromContext(ctx)).Child("authorize", "openBrowser")
	var cmd string
	var args []string

	switch runtime.GOOS {
	case "linux":
		cmd = "xdg-open"
		if _, exists := os.LookupEnv("SSH_CONNECTION"); exists {
			return errors.New("Cannot open browser in SSH session")
		}
		if common.IsWSL() {
			// If the flag interop=true is not set in /etc/wsl.conf, return an error
			if content, err := os.ReadFile("/etc/wsl.conf"); err == nil {
				if data, err := ini.Load(content); err == nil {
					if section, err := data.GetSection("interop"); err == nil {
						if key, err := section.GetKey("enabled"); err == nil {
							if strings.ToLower(key.String()) != "true" {
								return errors.New("Cannot open browser in WSL without interop enabled")
							}
						}
					}
				}
			}
			cmd = "cmd.exe"
			args = append(args, "/C", "start")
			args = append(args, `"`+url.String()+`"`)
		} else {
			args = append(args, url.String())
		}
	case "windows":
		cmd = "rundll32"
		args = append(args, "url.dll,FileProtocolHandler")
		args = append(args, url.String())
	case "darwin":
		cmd = "open"
		args = append(args, url.String())
	default:
		return fmt.Errorf("unsupported platform")
	}

	log.Infof("Opening browser with command: %s %s", cmd, strings.Join(args, " "))
	command := exec.Command(cmd, args...)
	var stderr bytes.Buffer
	command.Stderr = &stderr
	if err := command.Run(); err != nil {
		if stderr.Len() > 0 {
			return errors.Errorf("browser command failed: %s", strings.TrimSpace(stderr.String()))
		}
		return err
	}
	return nil
}

package profile

import (
	"bytes"
	"context"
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
	resultchan := make(chan error)
	server := &http.Server{
		Addr:    fmt.Sprintf(":%d", profile.CallbackPort),
		Handler: log.HttpHandler()(profile.CodeGrantCallback(resultchan)),
	}

	go func() {
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Errorf("Failed to start server: %v", err)
			resultchan <- err
		}
	}()

	// Open the browser to the Authorization Code Grant URL
	bitbucketAuthURL := url.URL{
		Scheme: "https",
		Host:   "bitbucket.org",
		Path:   "/site/oauth2/authorize",
		RawQuery: url.Values{
			"response_type": {"code"},
			"client_id":     {profile.ClientID},
		}.Encode(),
	}
	_, _ = fmt.Fprintf(cmd.OutOrStdout(), "Opening browser to authorize profile %s...\n", profile.Name)
	if err := openBrowser(ctx, bitbucketAuthURL); err != nil {
		// Not being able to open a browser is not fatal, the user can still open the URL manually
		log.Warnf("Failed to open browser: %v", err)
		_, _ = fmt.Fprintf(cmd.ErrOrStderr(), "Could not open a browser: %v\n", err)
	}
	_, _ = fmt.Fprintf(cmd.OutOrStdout(), "\nIf you are not redirected automatically, please open the following URL in your browser:\n%s\n\n", bitbucketAuthURL.String())
	if _, isSSH := os.LookupEnv("SSH_CONNECTION"); isSSH {
		_, _ = fmt.Fprintf(cmd.OutOrStdout(), "You are connected via SSH. If your browser runs on your local computer, Bitbucket will redirect it to http://localhost:%d on that computer,\n", profile.CallbackPort)
		_, _ = fmt.Fprintf(cmd.OutOrStdout(), "so forward that port to this host first, e.g.: ssh -L %d:localhost:%d <this-host>\n\n", profile.CallbackPort, profile.CallbackPort)
	}
	_, _ = fmt.Fprintf(cmd.OutOrStdout(), "Waiting for Bitbucket to call back on port %d (press Ctrl+C to abort)...\n", profile.CallbackPort)
	spinner := spinner.New(spinner.CharSets[11], 100*time.Millisecond)
	spinner.Reverse()
	_ = spinner.Color("blue", "bold")
	spinner.Start()
	defer spinner.Stop()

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

// openBrowser opens the specified URL in the default web browser
func openBrowser(ctx context.Context, url url.URL) error {
	log := logger.Must(logger.FromContext(ctx)).Child("authorize", "openBrowser")

	cmd, args, err := browserCommand(browserEnvironment{
		GOOS:      runtime.GOOS,
		LookupEnv: os.LookupEnv,
		IsWSL:     common.IsWSL,
		ReadFile:  os.ReadFile,
	}, url)
	if err != nil {
		return err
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

// browserEnvironment describes the environment browserCommand runs in
type browserEnvironment struct {
	GOOS      string
	LookupEnv func(key string) (string, bool)
	IsWSL     func() bool
	ReadFile  func(path string) ([]byte, error)
}

// browserCommand computes the command and arguments to open the given URL in a browser
func browserCommand(env browserEnvironment, url url.URL) (cmd string, args []string, err error) {
	switch env.GOOS {
	case "linux":
		_, isSSH := env.LookupEnv("SSH_CONNECTION")
		if env.IsWSL() {
			if isSSH {
				// cmd.exe would open the browser on the Windows host, not on the user's computer
				return "", nil, errors.New("Cannot open browser in SSH session")
			}
			// If the flag interop=true is not set in /etc/wsl.conf, return an error
			if content, err := env.ReadFile("/etc/wsl.conf"); err == nil {
				if data, err := ini.Load(content); err == nil {
					if section, err := data.GetSection("interop"); err == nil {
						if key, err := section.GetKey("enabled"); err == nil {
							if strings.ToLower(key.String()) != "true" {
								return "", nil, errors.New("Cannot open browser in WSL without interop enabled")
							}
						}
					}
				}
			}
			return "cmd.exe", []string{"/C", "start", `"` + url.String() + `"`}, nil
		}
		if isSSH && !hasDisplay(env) {
			// Without X11 forwarding or Wayland, there is no way to show a browser
			return "", nil, errors.New("Cannot open browser in SSH session without a display")
		}
		return "xdg-open", []string{url.String()}, nil
	case "windows":
		return "rundll32", []string{"url.dll,FileProtocolHandler", url.String()}, nil
	case "darwin":
		return "open", []string{url.String()}, nil
	default:
		return "", nil, fmt.Errorf("unsupported platform")
	}
}

// hasDisplay tells if a graphical display (X11 or Wayland) is available
func hasDisplay(env browserEnvironment) bool {
	for _, key := range []string{"DISPLAY", "WAYLAND_DISPLAY"} {
		if value, found := env.LookupEnv(key); found && len(value) > 0 {
			return true
		}
	}
	return false
}

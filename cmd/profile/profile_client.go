package profile

import (
	"context"
	"crypto/subtle"
	"fmt"
	"io"
	"mime"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/gildas/go-errors"
	"github.com/gildas/go-logger"
	"github.com/gildas/go-request"
	"github.com/schollz/progressbar/v3"
	"github.com/spf13/cobra"
)

// tokenURL is the URL to get the OAuth 2.0 tokens
var tokenURL = &url.URL{Scheme: "https", Host: "bitbucket.org", Path: "/site/oauth2/access_token"}

type PaginatedResources[T any] struct {
	Values   []T    `json:"values"`
	Page     int    `json:"page"`
	PageSize int    `json:"pagelen"`
	Size     int    `json:"size"`
	Next     string `json:"next"`
	Previous string `json:"previous"`
}

// Post posts a resource
func (profile *Profile) Post(ctx context.Context, cmd *cobra.Command, uripath string, body interface{}, response interface{}) (err error) {
	options := &request.Options{Method: http.MethodPost, Payload: body}
	_, err = profile.send(ctx, cmd, options, uripath, response)
	return
}

// PostWithResult posts a resource and returns the raw result
func (profile *Profile) PostWithResult(ctx context.Context, cmd *cobra.Command, uripath string, body interface{}) (result *request.Content, err error) {
	options := &request.Options{Method: http.MethodPost, Payload: body}
	return profile.send(ctx, cmd, options, uripath, nil)
}

// Get gets a resource
func (profile *Profile) Get(ctx context.Context, cmd *cobra.Command, uripath string, response interface{}) (err error) {
	options := &request.Options{Method: http.MethodGet}
	_, err = profile.send(ctx, cmd, options, uripath, response)
	return
}

// GetRaw gets a resource without unmarshaling it
func (profile *Profile) GetRaw(ctx context.Context, cmd *cobra.Command, uripath string) (raw io.Reader, err error) {
	options := &request.Options{
		Method: http.MethodGet,
		Accept: "*/*",
	}
	result, err := profile.send(ctx, cmd, options, uripath, nil)
	if err != nil {
		return nil, err // there might be no result at all
	}
	return result.Reader(), nil
}

// Put puts/updates a resource
func (profile *Profile) Put(ctx context.Context, cmd *cobra.Command, uripath string, body interface{}, response interface{}) (err error) {
	options := &request.Options{Method: http.MethodPut, Payload: body}
	_, err = profile.send(ctx, cmd, options, uripath, response)
	return
}

// Delete deletes a resource
func (profile *Profile) Delete(ctx context.Context, cmd *cobra.Command, uripath string, response interface{}) (err error) {
	options := &request.Options{Method: http.MethodDelete}
	_, err = profile.send(ctx, cmd, options, uripath, response)
	return
}

// Patch patches a resource
func (profile *Profile) Patch(ctx context.Context, cmd *cobra.Command, uripath string, body interface{}, response interface{}) (err error) {
	options := &request.Options{Method: http.MethodPatch, Payload: body}
	_, err = profile.send(ctx, cmd, options, uripath, response)
	return
}

// GetAllResources gets all resources of the given type
//
// The Current profile will be set to the profile of the command
func GetAll[T any](ctx context.Context, cmd *cobra.Command, uripath string) (resources []T, err error) {
	log := logger.Must(logger.FromContext(ctx)).Child(nil, "getall")

	limit := 0
	if cmd != nil && cmd.Flag("limit") != nil && cmd.Flag("limit").Changed {
		if l, err := cmd.Flags().GetInt("limit"); err == nil && l > 0 {
			limit = l
			log.Debugf("Using limit of %d from the command line flags", limit)
		}
	}

	return GetAllWithLimit[T](ctx, cmd, uripath, limit)
}

func GetAllWithLimit[T any](ctx context.Context, cmd *cobra.Command, uripath string, limit int) (resources []T, err error) {
	log := logger.Must(logger.FromContext(ctx)).Child(nil, "getall")

	profile, err := GetProfileFromCommand(ctx, cmd)
	if err != nil {
		log.Errorf("Failed to get profile.", err)
		return nil, err
	}
	Current = profile // Make sure the current profile is set

	pageLength := Current.DefaultPageLength

	if cmd != nil && cmd.Flag("page-length") != nil && cmd.Flag("page-length").Changed {
		if length, err := cmd.Flags().GetInt("page-length"); err == nil && length > 0 {
			pageLength = length
			log.Debugf("Using page length of %d from the command line flags", pageLength)
		}
	}

	if limit > 0 && (pageLength == 0 || limit < pageLength) {
		pageLength = limit
	}

	if !strings.Contains(uripath, "pagelen") && pageLength > 0 {
		if strings.Contains(uripath, "?") {
			uripath = fmt.Sprintf("%s&pagelen=%d", uripath, pageLength)
		} else {
			uripath = fmt.Sprintf("%s?pagelen=%d", uripath, pageLength)
		}
	}

	originalQuery := url.Values{}
	if parsed, err := url.Parse(uripath); err == nil {
		originalQuery = parsed.Query()
	}

	if limit > 0 {
		log.Infof("Getting up to %d resources for profile %s (%d at a time)", limit, profile.Name, pageLength)
	} else {
		log.Infof("Getting all resources for profile %s (%d at a time)", profile.Name, pageLength)
	}
	for {
		var paginated PaginatedResources[T]

		err = profile.Get(
			ctx,
			cmd,
			uripath,
			&paginated,
		)
		if err != nil {
			return nil, err
		}
		resources = append(resources, paginated.Values...)
		if limit > 0 && len(resources) >= limit {
			resources = resources[:limit]
			break
		}
		log.Debugf("Got %d resources (total: %d)", len(paginated.Values), len(resources))
		log.Debugf("Next page:     %s", paginated.Next)
		log.Debugf("Previous page: %s", paginated.Previous)
		if len(paginated.Next) == 0 {
			break
		}

		nextURL, parseErr := url.Parse(paginated.Next)
		if parseErr != nil {
			return nil, parseErr
		}
		nextQuery := nextURL.Query()
		for key, values := range originalQuery {
			if _, exists := nextQuery[key]; !exists {
				for _, value := range values {
					nextQuery.Add(key, value)
				}
			}
		}
		if limit > 0 {
			remaining := limit - len(resources)
			if remaining < pageLength {
				// Adjust pagelen on the next URL to only fetch what we still need
				nextQuery.Set("pagelen", fmt.Sprintf("%d", remaining))
			}
		}
		nextURL.RawQuery = nextQuery.Encode()
		uripath = nextURL.String()
	}
	return resources, nil
}

// Download downloads a resource to a destination folder
//
// # The destination folder is the current folder if not specified
//
// If the profile has its Progress flag set to true, it will show a progress bar.
// Otherwise, if the command has a flag --progress, it will show a progress bar.
func (profile *Profile) Download(ctx context.Context, cmd *cobra.Command, uripath, destination string) (err error) {
	log := logger.Must(logger.FromContext(ctx)).Child(nil, "download")

	if len(destination) == 0 {
		destination = "."
	}
	if !strings.HasSuffix(destination, "/") {
		destination += "/"
	}
	if err = os.MkdirAll(destination, 0755); err != nil {
		return errors.RuntimeError.Wrap(err)
	}
	writer, err := os.CreateTemp(destination, "artifact-")
	if err != nil {
		return errors.RuntimeError.Wrap(err)
	}

	log.Debugf("Downloading data to %s", writer.Name())
	options := &request.Options{
		Method:              http.MethodGet,
		Timeout:             15 * time.Minute,
		ResponseBodyLogSize: -1, // we are not interested in the file content
	}
	showProgress := profile.Progress
	if cmd != nil && cmd.Flags().Changed("progress") {
		showProgress, _ = cmd.Flags().GetBool("progress")
	}
	if showProgress {
		options.ProgressWriter = profile.getProgressWriter(1, "Downloading")
	}
	result, err := profile.send(ctx, cmd, options, uripath, writer)
	if err != nil {
		_ = writer.Close()
		_ = os.Remove(writer.Name())
		return err
	}
	if err = writer.Close(); err != nil {
		fmt.Fprintf(os.Stderr, "Failed to close file %s: %s\n", writer.Name(), err)
		log.Errorf("Failed to close file %s: %s", writer.Name(), err)
	}
	log.Debugf("Downloaded %d bytes", result.Length)

	filename, err := getDownloadFilename(result.Headers.Get("Content-Disposition"), uripath)
	if err != nil {
		_ = os.Remove(writer.Name())
		return err
	}
	log.Infof("Renaming %s  into %s", writer.Name(), filepath.Join(destination, filename))
	return errors.RuntimeError.Wrap(os.Rename(writer.Name(), filepath.Join(destination, filename)))
}

// getDownloadFilename gets the name of the file to write from the Content-Disposition header or the path of the request
//
// The header comes from the server, so the folders it contains are ignored.
func getDownloadFilename(contentDisposition, uripath string) (string, error) {
	candidates := []string{}
	if _, params, err := mime.ParseMediaType(contentDisposition); err == nil {
		candidates = append(candidates, params["filename"])
	}
	path, _, _ := strings.Cut(uripath, "?")
	candidates = append(candidates, path)

	for _, candidate := range candidates {
		candidate = strings.ReplaceAll(candidate, "\\", "/")
		candidate = candidate[strings.LastIndex(candidate, "/")+1:]
		if len(candidate) > 0 && candidate != "." && candidate != ".." && !strings.ContainsAny(candidate, ":\x00") {
			return candidate, nil
		}
	}
	return "", errors.Errorf("Failed to find a valid filename for the download of %s", path)
}

// Upload uploads a resource from a source file
//
// If the profile has its Progress flag set to true, it will show a progress bar.
// Otherwise, if the command has a flag --progress, it will show a progress bar.
func (profile *Profile) Upload(ctx context.Context, cmd *cobra.Command, uripath, source string) (err error) {
	reader, err := os.Open(source)
	if err != nil {
		return errors.RuntimeError.Wrap(err)
	}
	defer reader.Close()

	options := &request.Options{
		Method: http.MethodPost,
		Payload: map[string]string{
			">files": filepath.Base(source),
		},
		Attachment:         reader,
		Timeout:            15 * time.Minute,
		RequestBodyLogSize: -1, // we are not interested in the file content
	}
	showProgress := profile.Progress
	if cmd != nil && cmd.Flags().Changed("progress") {
		showProgress, _ = cmd.Flags().GetBool("progress")
	}
	if showProgress {
		var size int64 = -1
		if stat, err := reader.Stat(); err == nil {
			size = stat.Size()
		}
		options.ProgressWriter = profile.getProgressWriter(size, "Upoading")
	}
	_, err = profile.send(ctx, cmd, options, uripath, nil)
	return
}

func (profile *Profile) getProgressWriter(size int64, description string) *progressbar.ProgressBar {
	return progressbar.NewOptions64(
		size,
		progressbar.OptionSetDescription("[cyan]"+description+"[reset] "),
		progressbar.OptionSetWriter(os.Stderr),
		progressbar.OptionShowBytes(true),
		progressbar.OptionSetWidth(10),
		progressbar.OptionThrottle(65*time.Millisecond),
		progressbar.OptionShowCount(),
		progressbar.OptionSpinnerType(14),
		progressbar.OptionFullWidth(),
		progressbar.OptionSetRenderBlankState(true),
		progressbar.OptionClearOnFinish(),
		progressbar.OptionEnableColorCodes(true),
		progressbar.OptionOnCompletion(func() { fmt.Fprint(os.Stderr, "\n") }),
		progressbar.OptionSetTheme(progressbar.Theme{
			Saucer:        "[green]=[reset]",
			SaucerHead:    "[green]>[reset]",
			SaucerPadding: " ",
			BarStart:      "[",
			BarEnd:        "]",
		}),
	)
}

// CodeGrantCallback handles the callback of the Authorization Code Grant
//
// The callback must have the state that was sent to BitBucket, otherwise it does not come from our authorization request.
func (profile *Profile) CodeGrantCallback(state string, resultchan chan error) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log := logger.Must(logger.FromContext(r.Context())).Child(nil, nil, "profile", profile.Name)

		if r.Method != http.MethodGet {
			http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
			return
		}
		if r.URL.Path == "/favicon.ico" {
			_, _ = w.Write([]byte{})
			return
		}

		log.Infof("Received callback from BitBucket")
		if len(state) == 0 || subtle.ConstantTimeCompare([]byte(r.URL.Query().Get("state")), []byte(state)) != 1 {
			log.Errorf("Invalid state in the callback")
			http.Error(w, "Invalid state in the callback", http.StatusBadRequest)
			return
		}
		code := r.URL.Query().Get("code")
		if len(code) == 0 {
			log.Errorf("No code in the callback")
			http.Error(w, "No code in the callback", http.StatusBadRequest)
			return
		}

		// Get the client secret from the vault if it is empty
		clientSecret, err := profile.GetClientSecret(r.Context())
		if err != nil {
			log.Errorf("Failed to get client secret for profile %s: %v", profile.Name, err)
			http.Error(w, "Failed to get client secret for profile "+profile.Name+": "+err.Error(), http.StatusUnauthorized)
			resultchan <- err
			return
		}

		log.Infof("Requesting authorization token for profile %s", profile.Name)
		result, err := request.Send(&request.Options{
			Method:              http.MethodPost,
			URL:                 tokenURL,
			Payload:             map[string]string{"grant_type": "authorization_code", "code": code},
			Timeout:             30 * time.Second,
			Transport:           newAuthorizedTransport(tokenURL, request.BasicAuthorization(profile.ClientID, clientSecret)),
			RequestBodyLogSize:  -1, // the body contains the code or the refresh token
			ResponseBodyLogSize: -1, // the body contains the tokens
			Logger:              log,
		}, nil)
		if err != nil {
			if result != nil {
				var errorResponse struct {
					Error            string `json:"error"`
					ErrorDescription string `json:"error_description"`
				}
				if jerr := result.UnmarshalContentJSON(&errorResponse); jerr == nil {
					var details *errors.Error
					status := http.StatusInternalServerError
					if errors.As(err, &details) {
						status = details.Code
					}
					http.Error(w, errorResponse.ErrorDescription, status)
				}
			} else {
				http.Error(w, err.Error(), http.StatusInternalServerError)
			}
			resultchan <- err
			return
		}
		if _, err := profile.saveAccessToken(r.Context(), result.Data); err != nil {
			log.Errorf("Failed to save access token for profile %s: %v", profile.Name, err)
			if errors.Is(err, errors.JSONUnmarshalError) {
				http.Error(w, "Failed to parse access token response from BitBucket: "+err.Error(), http.StatusBadRequest)
			} else {
				http.Error(w, "Failed to save access token for profile "+profile.Name+": "+err.Error(), http.StatusInternalServerError)
			}
			resultchan <- err
			return
		}
		_, _ = w.Write([]byte("Authorization Code received. You can close this window."))
		resultchan <- nil
	})
}

func (profile *Profile) authorize(ctx context.Context) (authorization string, err error) {
	log := logger.Must(logger.FromContext(ctx)).Child("profile", "authorize")

	// loadAccessToken does not fail when no token is found (e.g. after "bb cache clear"), so we check we have a token
	if err := profile.loadAccessToken(ctx); err == nil && profile.token != nil {
		if !profile.isTokenExpired() {
			log.Infof("Using access token for profile %s", profile.Name)
			log.Debugf("Token expires on %s in %s", profile.token.GetExpiresOn().Format(time.RFC3339), profile.token.GetExpiresIn())
			return request.BearerAuthorization(profile.token.AccessToken), nil
		}
	}

	payload := map[string]string{}
	if profile.token != nil && len(profile.token.RefreshToken) > 0 {
		log.Warnf("Access token for profile %s expired %s ago and we have a refresh token", profile.Name, profile.token.GetExpiredSince())
		payload["grant_type"] = "refresh_token"
		payload["refresh_token"] = profile.token.RefreshToken
	} else {
		if profile.token != nil {
			log.Warnf("Access token for profile %s expired %s ago but we don't have a refresh token", profile.Name, profile.token.GetExpiredSince())
		} else {
			log.Warnf("No access token found for profile %s, we need to authorize the profile", profile.Name)
		}
		payload["grant_type"] = "client_credentials"
	}

	// Get the client secret from the vault if it is empty
	clientSecret, err := profile.GetClientSecret(ctx)
	if err != nil {
		return "", err
	}
	log.Infof("Authorizing profile %s", profile.Name)
	result, err := request.Send(&request.Options{
		Method:              http.MethodPost,
		URL:                 tokenURL,
		Payload:             payload,
		Timeout:             30 * time.Second,
		Transport:           newAuthorizedTransport(tokenURL, request.BasicAuthorization(profile.ClientID, clientSecret)),
		RequestBodyLogSize:  -1, // the body contains the code or the refresh token
		ResponseBodyLogSize: -1, // the body contains the tokens
		Logger:              log,
	}, nil)
	if err != nil {
		if result != nil {
			var errorResponse struct {
				Error            string `json:"error"`
				ErrorDescription string `json:"error_description"`
			}
			if jerr := result.UnmarshalContentJSON(&errorResponse); jerr == nil {
				var details *errors.Error
				if errors.As(err, &details) {
					return "", errors.NewSentinel(details.Code, errorResponse.Error, errorResponse.ErrorDescription)
				}
				return "", errors.NewSentinel(500, errorResponse.Error, errorResponse.ErrorDescription)
			}
		}
		return
	}
	accessToken, err := profile.saveAccessToken(ctx, result.Data)
	if err != nil {
		return "", err
	}
	return request.BearerAuthorization(accessToken), err
}

func (profile *Profile) send(ctx context.Context, cmd *cobra.Command, options *request.Options, uripath string, response any) (result *request.Content, err error) {
	log := logger.Must(logger.FromContext(ctx)).Child(nil, strings.ToLower(options.Method))

	apiRoot := profile.APIRoot
	if apiRoot == nil {
		apiRoot = &url.URL{Scheme: "https", Host: "api.bitbucket.org"}
	}
	if err = checkAPIRoot(apiRoot); err != nil {
		return nil, err
	}

	if strings.HasPrefix(uripath, "/") {
		components := strings.Split(uripath, "?")
		if strings.HasPrefix(components[0], "/1.0/") {
			// Some endpoints (e.g. groups) are only available in the deprecated 1.0 API
			options.URL = apiRoot.JoinPath(components[0])
		} else {
			options.URL = apiRoot.JoinPath("2.0", components[0])
		}
		if len(components) > 1 {
			options.URL.RawQuery = components[1]
		}
	} else {
		// Absolute URLs come from the API responses (e.g. the next page), they must stay on the API server
		if options.URL, err = url.Parse(uripath); err != nil {
			return nil, err
		}
		if !sameOrigin(apiRoot, options.URL) {
			return nil, errors.Errorf("Refusing to send a request to %s://%s, it is not the API server %s://%s", options.URL.Scheme, options.URL.Host, apiRoot.Scheme, apiRoot.Host)
		}
	}

	// Do not use options.Authorization, go-request would write it in the logs at TRACE level
	var authorization string
	if len(profile.PasswordFile) > 0 && len(profile.User) == 0 {
		return nil, errors.Errorf("Profile %s has a password file but no user", profile.Name)
	}
	if len(profile.User) > 0 {
		password, err := profile.GetPassword(ctx)
		if err != nil {
			return nil, err
		}
		authorization = request.BasicAuthorization(profile.User, password)
	} else if authorization, err = profile.authorize(ctx); err != nil {
		return nil, err
	}
	options.Transport = newAuthorizedTransport(apiRoot, authorization)

	if options.Timeout == 0 {
		options.Timeout = 30 * time.Second
	}
	if options.Logger == nil {
		options.Logger = log
	}
	if options.RequestBodyLogSize == 0 {
		options.RequestBodyLogSize = 16 * 1024
	}
	if options.ResponseBodyLogSize == 0 {
		options.ResponseBodyLogSize = 16 * 1024
	}
	if options.ProgressWriter != nil {
		log.Warnf("[B] We have a ProgressWriter for uploading content")
	}
	log.Infof("Sending %s request to %s", options.Method, options.URL)
	result, err = request.Send(options, response)
	if err != nil {
		if errors.Is(err, errors.JSONUnmarshalError) {
			return result, err
		}
		if result != nil {
			var bberr *BitBucketError
			if jerr := result.UnmarshalContentJSON(&bberr); jerr == nil {
				log.Warnf("We have a BitBucketError: %#+v", bberr)
				return result, bberr
			} else {
				log.Debugf("the Error %s is not a bitbucket error: %s", err.Error(), jerr.Error())
			}
		}
	}
	return
}

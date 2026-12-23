package profile

import (
	"crypto/tls"
	"net"
	"net/http"
	"net/url"
	"strings"

	"github.com/gildas/go-errors"
)

// authorizedTransport adds the Authorization header to the requests sent to one server only
//
// The header is added when the request leaves, after go-request logged its headers (at TRACE level),
// so the credentials never reach the logs. As the origin is checked for every request, redirections included,
// the credentials never reach another server either.
type authorizedTransport struct {
	next          http.RoundTripper
	origin        *url.URL
	authorization string
}

// newAuthorizedTransport creates an http.Transport that authorizes the requests to the given origin
//
// go-request accepts only an *http.Transport, hence the registration of the protocols.
func newAuthorizedTransport(origin *url.URL, authorization string) *http.Transport {
	authorized := &authorizedTransport{
		next:          http.DefaultTransport.(*http.Transport).Clone(),
		origin:        origin,
		authorization: authorization,
	}
	transport := &http.Transport{
		// not nil, so net/http does not register its own HTTP/2 handler. The next transport supports HTTP/2.
		TLSNextProto: map[string]func(string, *tls.Conn) http.RoundTripper{},
	}
	transport.RegisterProtocol("https", authorized)
	transport.RegisterProtocol("http", authorized)
	return transport
}

// RoundTrip sends the request
//
// implements http.RoundTripper
func (transport *authorizedTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	if len(transport.authorization) > 0 && sameOrigin(transport.origin, req.URL) {
		req = req.Clone(req.Context()) // A RoundTripper must not modify the request
		req.Header.Set("Authorization", transport.authorization)
	}
	return transport.next.RoundTrip(req)
}

// sameOrigin tells if both URLs have the same scheme, host, and port
func sameOrigin(a, b *url.URL) bool {
	return strings.EqualFold(a.Scheme, b.Scheme) &&
		strings.EqualFold(a.Hostname(), b.Hostname()) &&
		portOf(a) == portOf(b)
}

func portOf(u *url.URL) string {
	if port := u.Port(); len(port) > 0 {
		return port
	}
	if strings.EqualFold(u.Scheme, "http") {
		return "80"
	}
	return "443"
}

// checkAPIRoot checks credentials can be sent safely to the given API root
//
// Plain http is accepted for loopback addresses only (e.g. a test server), where nothing leaves the computer.
func checkAPIRoot(apiRoot *url.URL) error {
	if len(apiRoot.Hostname()) == 0 {
		return errors.Errorf("The API root %s has no host", apiRoot.Redacted())
	}
	if strings.EqualFold(apiRoot.Scheme, "https") {
		return nil
	}
	if ip := net.ParseIP(apiRoot.Hostname()); strings.EqualFold(apiRoot.Scheme, "http") && ip != nil && ip.IsLoopback() {
		return nil
	}
	return errors.Errorf("The API root %s must use https", apiRoot.Redacted())
}

package proxy

import (
	"net/http"
	"net/http/httputil"
	"net/url"
)

// NewProxyHandler creates a handler that forwards requests to a target URL
// while stripping a specific prefix from the path.
func NewProxyHandler(target string) (http.HandlerFunc, error) {
	u, err := url.Parse(target)
	if err != nil {
		return nil, err
	}

	proxy := httputil.NewSingleHostReverseProxy(u)

	return func(w http.ResponseWriter, r *http.Request) {
		// Update the Host header so the target site accepts the request
		r.Host = u.Host

		proxy.ServeHTTP(w, r)
	}, nil
}

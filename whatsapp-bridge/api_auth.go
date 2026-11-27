package main

// REST API authentication: every endpoint answers 401 without a valid bearer token, except on a
// loopback bind with no full-access token configured, where a local MCP server keeps working
// unchanged. A second, restricted token (WHATSAPP_REMOTE_TOKEN) marks requests made on behalf of a
// remote client; the send guardrails and the listener endpoints read that profile from the request
// context. Token values are never logged.

import (
	"context"
	"crypto/subtle"
	"fmt"
	"net"
	"net/http"
	"strings"
)

// minRemoteTokenLength is the shortest WHATSAPP_REMOTE_TOKEN accepted at start-up
const minRemoteTokenLength = 32

// authProfile is what a request may do
type authProfile int

const (
	profileNone   authProfile = iota // not authenticated
	profileFull                      // full access: the local MCP server or a full-access token
	profileRemote                    // restricted: a remote client (WHATSAPP_REMOTE_TOKEN)
)

// apiAuthConfig holds the tokens and the address the API is bound to
type apiAuthConfig struct {
	apiToken    string // WHATSAPP_API_TOKEN, or WEBHOOK_ADMIN_TOKEN as an alias
	remoteToken string // WHATSAPP_REMOTE_TOKEN
	bindAddr    string
}

// apiAuthCfg is loaded once in main and read by the HTTP handlers
var apiAuthCfg apiAuthConfig

// loadAPIAuthConfig reads and validates the token settings; an error means the bridge must not start
func loadAPIAuthConfig(getenv func(string) string, bindAddr string) (apiAuthConfig, error) {
	api := strings.TrimSpace(getenv("WHATSAPP_API_TOKEN"))
	legacy := strings.TrimSpace(getenv("WEBHOOK_ADMIN_TOKEN"))
	if api != "" && legacy != "" && api != legacy {
		return apiAuthConfig{}, fmt.Errorf("WHATSAPP_API_TOKEN and WEBHOOK_ADMIN_TOKEN are both set to different values; set only WHATSAPP_API_TOKEN")
	}
	if api == "" {
		api = legacy
	}
	remote := strings.TrimSpace(getenv("WHATSAPP_REMOTE_TOKEN"))
	if remote != "" && len(remote) < minRemoteTokenLength {
		return apiAuthConfig{}, fmt.Errorf("WHATSAPP_REMOTE_TOKEN must be at least %d characters", minRemoteTokenLength)
	}
	if remote != "" && remote == api {
		return apiAuthConfig{}, fmt.Errorf("WHATSAPP_REMOTE_TOKEN must differ from WHATSAPP_API_TOKEN")
	}
	if !isLoopbackHost(bindAddr) && api == "" {
		return apiAuthConfig{}, fmt.Errorf("BIND_ADDR=%s is not loopback and WHATSAPP_API_TOKEN is not set: refusing to serve the API without authentication", bindAddr)
	}
	return apiAuthConfig{apiToken: api, remoteToken: remote, bindAddr: bindAddr}, nil
}

// isWildcardAddr reports whether an address listens on every interface
func isWildcardAddr(addr string) bool {
	ip := net.ParseIP(strings.Trim(addr, "[]"))
	return addr == "" || (ip != nil && ip.IsUnspecified())
}

func presence(token string) string {
	if token == "" {
		return "absent"
	}
	return "present"
}

// String describes the settings for the start-up line, never including a token
func (c apiAuthConfig) String() string {
	return fmt.Sprintf("bind=%s api_token=%s remote_token=%s", c.bindAddr, presence(c.apiToken), presence(c.remoteToken))
}

func tokenMatches(given, want string) bool {
	return want != "" && subtle.ConstantTimeCompare([]byte(given), []byte(want)) == 1
}

// profileFor decides what a request may do; ok is false when it must be answered 401
func (c apiAuthConfig) profileFor(r *http.Request) (authProfile, bool) {
	header := r.Header.Get("Authorization")
	if header == "" {
		if c.apiToken == "" && isLoopbackHost(c.bindAddr) {
			return profileFull, true
		}
		return profileNone, false
	}
	token, ok := strings.CutPrefix(header, "Bearer ")
	if !ok {
		return profileNone, false
	}
	switch {
	case tokenMatches(token, c.apiToken):
		return profileFull, true
	case tokenMatches(token, c.remoteToken):
		return profileRemote, true
	}
	return profileNone, false
}

type authProfileKey struct{}

// requestProfile returns the profile requireAuth stored on the request (profileNone if none)
func requestProfile(r *http.Request) authProfile {
	if p, ok := r.Context().Value(authProfileKey{}).(authProfile); ok {
		return p
	}
	return profileNone
}

func withProfile(r *http.Request, p authProfile) *http.Request {
	return r.WithContext(context.WithValue(r.Context(), authProfileKey{}, p))
}

// requireAuth wraps the whole API: no request reaches a route without a profile
func requireAuth(cfg apiAuthConfig, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		profile, ok := cfg.profileFor(r)
		if !ok {
			w.Header().Set("WWW-Authenticate", `Bearer realm="whatsapp-bridge"`)
			writeAPIError(w, http.StatusUnauthorized, "a valid bearer token is required")
			return
		}
		next.ServeHTTP(w, withProfile(r, profile))
	})
}

package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	waLog "go.mau.fi/whatsmeow/util/log"
)

const (
	testAPIToken    = "full-access-token-for-tests"
	testRemoteToken = "remote-token-for-tests-0123456789abcdef"
)

func envOf(m map[string]string) func(string) string {
	return func(k string) string { return m[k] }
}

func TestLoadAPIAuthConfig(t *testing.T) {
	cases := []struct {
		name    string
		env     map[string]string
		bind    string
		wantErr string
		api     string
		remote  string
	}{
		{name: "nothing set on loopback", bind: "127.0.0.1"},
		{name: "api token", env: map[string]string{"WHATSAPP_API_TOKEN": testAPIToken}, bind: "127.0.0.1", api: testAPIToken},
		{name: "legacy variable is an alias", env: map[string]string{"WEBHOOK_ADMIN_TOKEN": testAPIToken}, bind: "127.0.0.1", api: testAPIToken},
		{name: "both variables equal", env: map[string]string{"WHATSAPP_API_TOKEN": testAPIToken, "WEBHOOK_ADMIN_TOKEN": testAPIToken}, bind: "127.0.0.1", api: testAPIToken},
		{name: "both variables differ", env: map[string]string{"WHATSAPP_API_TOKEN": testAPIToken, "WEBHOOK_ADMIN_TOKEN": "other"}, bind: "127.0.0.1", wantErr: "different values"},
		{name: "LAN bind without a token", bind: "0.0.0.0", wantErr: "BIND_ADDR=0.0.0.0"},
		{name: "tailnet bind without a token", bind: "100.64.0.10", wantErr: "WHATSAPP_API_TOKEN"},
		{name: "tailnet bind with a token", env: map[string]string{"WHATSAPP_API_TOKEN": testAPIToken}, bind: "100.64.0.10", api: testAPIToken},
		{name: "remote token alone is not enough beyond loopback", env: map[string]string{"WHATSAPP_REMOTE_TOKEN": testRemoteToken}, bind: "100.64.0.10", wantErr: "WHATSAPP_API_TOKEN"},
		{name: "remote token too short", env: map[string]string{"WHATSAPP_REMOTE_TOKEN": "short-remote-token-16"}, bind: "127.0.0.1", wantErr: "at least 32"},
		{name: "remote token equal to the api token", env: map[string]string{"WHATSAPP_API_TOKEN": testRemoteToken, "WHATSAPP_REMOTE_TOKEN": testRemoteToken}, bind: "127.0.0.1", wantErr: "must differ"},
		{name: "remote token on loopback", env: map[string]string{"WHATSAPP_REMOTE_TOKEN": testRemoteToken}, bind: "127.0.0.1", remote: testRemoteToken},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			cfg, err := loadAPIAuthConfig(envOf(c.env), c.bind)
			if c.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), c.wantErr) {
					t.Fatalf("error = %v, want one containing %q", err, c.wantErr)
				}
				for _, tok := range c.env {
					if tok != "" && strings.Contains(err.Error(), tok) {
						t.Errorf("the error message leaks a token value: %q", err)
					}
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if cfg.apiToken != c.api || cfg.remoteToken != c.remote {
				t.Errorf("tokens = (%q, %q), want (%q, %q)", cfg.apiToken, cfg.remoteToken, c.api, c.remote)
			}
		})
	}
}

func TestAPIAuthConfigString(t *testing.T) {
	cfg := apiAuthConfig{apiToken: testAPIToken, remoteToken: testRemoteToken, bindAddr: "100.64.0.10"}
	line := cfg.String()
	if line != "bind=100.64.0.10 api_token=present remote_token=present" {
		t.Errorf("start-up line = %q", line)
	}
	if strings.Contains(line, testAPIToken) || strings.Contains(line, testRemoteToken) {
		t.Errorf("start-up line leaks a token: %q", line)
	}
	if got := (apiAuthConfig{bindAddr: "127.0.0.1"}).String(); got != "bind=127.0.0.1 api_token=absent remote_token=absent" {
		t.Errorf("empty config line = %q", got)
	}
}

func TestIsWildcardAddr(t *testing.T) {
	for addr, want := range map[string]bool{"0.0.0.0": true, "::": true, "[::]": true, "": true, "127.0.0.1": false, "100.64.0.10": false} {
		if got := isWildcardAddr(addr); got != want {
			t.Errorf("isWildcardAddr(%q) = %v, want %v", addr, got, want)
		}
	}
}

func TestRequireAuthProfiles(t *testing.T) {
	var seen authProfile
	inner := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seen = requestProfile(r)
		w.WriteHeader(http.StatusNoContent)
	})
	call := func(cfg apiAuthConfig, header string) int {
		seen = profileNone
		req := httptest.NewRequest("POST", "http://127.0.0.1:8080/api/send", strings.NewReader("{}"))
		if header != "" {
			req.Header.Set("Authorization", header)
		}
		rr := httptest.NewRecorder()
		requireAuth(cfg, inner).ServeHTTP(rr, req)
		if rr.Code == http.StatusUnauthorized && rr.Header().Get("WWW-Authenticate") == "" {
			t.Errorf("401 without WWW-Authenticate")
		}
		return rr.Code
	}
	full := apiAuthConfig{apiToken: testAPIToken, remoteToken: testRemoteToken, bindAddr: "127.0.0.1"}

	if code := call(full, ""); code != 401 {
		t.Errorf("send without a token: %d", code)
	}
	if code := call(full, "Bearer wrong"); code != 401 {
		t.Errorf("wrong token: %d", code)
	}
	if code := call(full, testAPIToken); code != 401 {
		t.Errorf("token without the Bearer prefix: %d", code)
	}
	if code := call(full, "Bearer "+testAPIToken); code != 204 || seen != profileFull {
		t.Errorf("valid token: %d profile %v", code, seen)
	}
	if code := call(full, "Bearer "+testRemoteToken); code != 204 || seen != profileRemote {
		t.Errorf("remote token: %d profile %v", code, seen)
	}

	open := apiAuthConfig{bindAddr: "127.0.0.1"}
	if code := call(open, ""); code != 204 || seen != profileFull {
		t.Errorf("local request with no configuration: %d profile %v", code, seen)
	}
	if code := call(open, "Bearer anything"); code != 401 {
		t.Errorf("unknown token with no configuration: %d", code)
	}

	remoteOnly := apiAuthConfig{remoteToken: testRemoteToken, bindAddr: "127.0.0.1"}
	if code := call(remoteOnly, "Bearer "+testRemoteToken); code != 204 || seen != profileRemote {
		t.Errorf("remote token on loopback with no full-access token: %d profile %v", code, seen)
	}
	if code := call(remoteOnly, ""); code != 204 || seen != profileFull {
		t.Errorf("local request without a token next to a remote token: %d profile %v", code, seen)
	}

	lan := apiAuthConfig{bindAddr: "0.0.0.0"}
	if code := call(lan, ""); code != 401 {
		t.Errorf("no token on a non-loopback bind: %d", code)
	}
}

// TestEveryRouteNeedsToken walks the bridge's real routes: with a token set, none answers without it
func TestEveryRouteNeedsToken(t *testing.T) {
	saved := apiAuthCfg
	t.Cleanup(func() { apiAuthCfg = saved })
	apiAuthCfg = apiAuthConfig{apiToken: testAPIToken, remoteToken: testRemoteToken, bindAddr: "127.0.0.1"}
	handler := newRESTHandler(nil, openTestStore(t), 8080, waLog.Noop)

	routes := []struct{ method, path string }{
		{"POST", "/api/send"},
		{"POST", "/api/download"},
		{"POST", "/api/history/backfill"},
		{"GET", "/api/history/backfill"},
		{"GET", "/api/listeners"},
		{"POST", "/api/listeners"},
		{"POST", "/api/listeners/validate"},
		{"GET", "/api/listeners/1"},
		{"PATCH", "/api/listeners/1"},
		{"DELETE", "/api/listeners/1"},
		{"POST", "/api/listeners/1/test"},
		{"GET", "/api/listeners/1/deliveries"},
		{"GET", "/api/not-a-route"},
	}
	for _, rt := range routes {
		req := httptest.NewRequest(rt.method, "http://127.0.0.1:8080"+rt.path, strings.NewReader("{}"))
		req.Header.Set("Content-Type", "application/json")
		rr := httptest.NewRecorder()
		handler.ServeHTTP(rr, req)
		if rr.Code != http.StatusUnauthorized {
			t.Errorf("%s %s without a token: %d, want 401", rt.method, rt.path, rr.Code)
		}
	}

	// The remote token reaches media download (a malformed request is refused by the handler, not by auth)
	req := httptest.NewRequest("POST", "http://127.0.0.1:8080/api/download", strings.NewReader("not json"))
	req.Header.Set("Authorization", "Bearer "+testRemoteToken)
	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, req)
	if rr.Code != http.StatusBadRequest {
		t.Errorf("remote token on /api/download: %d, want the handler's 400", rr.Code)
	}
}

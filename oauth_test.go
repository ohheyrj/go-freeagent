package freeagent

import (
	"net/http"
	"net/url"
	"reflect"
	"testing"
)

func TestAuthorizationURL(t *testing.T) {
	const redirect = "https://app.example.test/callback?from=a%2Bb&x=1"
	const state = "abc +&=/雪"
	cfg := Config{ClientID: "id+&", ClientSecret: "secret", AccessToken: "access", RefreshToken: "refresh"}
	got, err := AuthorizationURL(cfg, redirect, state)
	if err != nil {
		t.Fatal(err)
	}
	u, err := url.Parse(got)
	if err != nil {
		t.Fatal(err)
	}
	want := url.Values{"client_id": {cfg.ClientID}, "response_type": {"code"}, "redirect_uri": {redirect}, "state": {state}}
	if !reflect.DeepEqual(u.Query(), want) {
		t.Errorf("unexpected authorization parameters: %v", u.Query())
	}
	u.RawQuery = ""
	if u.String() != DefaultBaseURL+"/approve_app" {
		t.Errorf("unexpected authorization endpoint: %s", u)
	}
}

func TestAuthorizationURLCustomBase(t *testing.T) {
	cfg := Config{ClientID: "id", BaseURL: "https://sandbox.example.test/v2/"}
	got, err := AuthorizationURL(cfg, "app:/callback", "")
	const want = "https://sandbox.example.test/v2/approve_app?client_id=id&redirect_uri=app%3A%2Fcallback&response_type=code"
	if err != nil || got != want {
		t.Fatalf("AuthorizationURL = %q, %v; want %q", got, err, want)
	}
}

func TestAuthorizationURLInvalidInput(t *testing.T) {
	for _, tc := range []struct{ id, base, redirect string }{
		{" ", "", "https://app.example.test/callback"},
		{"id", "", ""},
		{"id", "", "/relative"},
		{"id", "", "https://app.example.test/%zz"},
		{"id", "", "https://app.example.test/callback#fragment"},
		{"id", "invalid", "https://app.example.test/callback"},
	} {
		if got, err := AuthorizationURL(Config{ClientID: tc.id, BaseURL: tc.base}, tc.redirect, "state"); err == nil || got != "" {
			t.Errorf("accepted invalid input %+v", tc)
		}
	}
}

func checkTokenRequest(t *testing.T, r *http.Request, grant string) {
	t.Helper()
	if r.Method != "POST" || r.URL.String() != DefaultBaseURL+"/token_endpoint" {
		t.Fatalf("unexpected token request: %s %s", r.Method, r.URL)
	}
	if got := r.UserAgent(); got != "freeagent-sdk-go" {
		t.Errorf("%s User-Agent = %q, want freeagent-sdk-go", grant, got)
	}
	id, secret, ok := r.BasicAuth()
	if !ok || id != "id" || secret != "secret" {
		t.Fatal("invalid client authentication")
	}
	defer r.Body.Close()
	if err := r.ParseForm(); err != nil {
		t.Fatal(err)
	}
	if r.PostForm.Get("grant_type") != grant {
		t.Errorf("expected %s grant", grant)
	}
}

func TestExchangeAuthorizationCode(t *testing.T) {
	const redirect = "https://app.example.test/callback?source=api"
	for _, tc := range []struct {
		name    string
		status  int
		body    string
		wantErr bool
	}{
		{"success", 200, `{"access_token":"access","refresh_token":"refresh"}`, false},
		{"rejected", 400, `{"error":"invalid_grant"}`, true},
		{"malformed", 200, "{", true},
		{"missing access token", 200, `{}`, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			httpClient := &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
				checkTokenRequest(t, r, "authorization_code")
				if r.PostForm.Get("code") != "a+b&c" || r.PostForm.Get("redirect_uri") != redirect {
					t.Error("incorrect code or redirect URI")
				}
				return response(tc.status, tc.body), nil
			})}
			cfg := Config{HTTPClient: httpClient, ClientID: "id", ClientSecret: "secret", TokenStore: saveFunc(func(Tokens) error { t.Fatal("exchange must not persist tokens"); return nil })}
			got, err := ExchangeAuthorizationCode(t.Context(), cfg, "a+b&c", redirect)
			if (err != nil) != tc.wantErr {
				t.Fatalf("exchange error = %v", err)
			}
			var want Tokens
			if !tc.wantErr {
				want = Tokens{AccessToken: "access", RefreshToken: "refresh"}
			}
			if got != want {
				t.Fatal("unexpected exchanged tokens")
			}
		})
	}
}

func TestExchangeRejectsInvalidConfiguration(t *testing.T) {
	for _, cfg := range []Config{{}, {ClientID: "id", ClientSecret: "secret", BaseURL: "/relative"}} {
		cfg.HTTPClient = &http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) { t.Fatal("unexpected token request"); return nil, nil })}
		if tokens, err := ExchangeAuthorizationCode(t.Context(), cfg, "code", "https://app.example/callback"); err == nil || tokens != (Tokens{}) {
			t.Error("expected no tokens and a configuration error")
		}
	}
}

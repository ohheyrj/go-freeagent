//go:build integration

package integration_test

import (
	"errors"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/ohheyrj/go-freeagent"
	"github.com/ohheyrj/go-freeagent/internal/testutil"
)

const sandboxURL = "https://api.sandbox.freeagent.com/v2"

// OAuth refresh is the only permitted non-GET request.
type sandboxTransport struct {
	next    http.RoundTripper
	refresh bool
}

func (s sandboxTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	if s.refresh && r.Method == http.MethodPost && r.URL.String() == sandboxURL+"/token_endpoint" &&
		r.Header.Get("Content-Type") == "application/x-www-form-urlencoded" {
		return s.next.RoundTrip(r)
	}
	// FreeAgent's payroll mark_as_unpaid action uses GET despite changing state.
	if r.Method != http.MethodGet || r.URL.Scheme != "https" || r.URL.Host != "api.sandbox.freeagent.com" || r.URL.User != nil ||
		!strings.HasPrefix(r.URL.Path, "/v2/") || strings.Contains(r.URL.Path, "/mark_as_") || strings.Contains(r.URL.Path, "/income_tax") {
		if r.Body != nil {
			r.Body.Close()
		}
		return nil, errors.New("integration tests only allow GET requests to the FreeAgent sandbox")
	}
	return s.next.RoundTrip(r)
}

func sandboxClient(t *testing.T) *freeagent.Client {
	t.Helper()
	cfg := freeagent.Config{AccessToken: strings.TrimSpace(os.Getenv("FREEAGENT_SANDBOX_ACCESS_TOKEN"))}
	if os.Getenv("FREEAGENT_SANDBOX_REFRESH") == "1" {
		var err error
		cfg, err = refreshConfig("../.envrc")
		if err != nil {
			t.Fatal(err)
		}
	} else if cfg.AccessToken == "" {
		t.Skip("set FREEAGENT_SANDBOX_ACCESS_TOKEN to run live sandbox checks")
	}
	c, err := newSandboxClient(cfg, fieldChecker{t: t, next: http.DefaultTransport})
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func newSandboxClient(cfg freeagent.Config, next http.RoundTripper) (*freeagent.Client, error) {
	cfg.BaseURL = sandboxURL
	cfg.HTTPClient = &http.Client{
		Timeout:       30 * time.Second,
		Transport:     sandboxTransport{next: next, refresh: cfg.RefreshToken != ""},
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	return freeagent.NewClient(cfg)
}

func TestSandboxTransport(t *testing.T) {
	calls := 0
	transport := sandboxTransport{next: testutil.Transport(func(*http.Request) (*http.Response, error) {
		calls++
		return &http.Response{StatusCode: http.StatusOK, Body: http.NoBody}, nil
	})}
	for _, tc := range []struct{ method, url string }{
		{"GET", freeagent.DefaultBaseURL + "/company"},
		{"GET", "http://api.sandbox.freeagent.com/v2/company"},
		{"GET", "https://user@api.sandbox.freeagent.com/v2/company"},
		{"GET", sandboxURL + "/payroll/2026/payments/2026-01-01/mark_as_unpaid"},
		{"GET", sandboxURL + "/users/1/income_tax"},
		{"POST", sandboxURL + "/contacts"},
		{"POST", freeagent.DefaultBaseURL + "/token_endpoint"},
		{"POST", sandboxURL + "/token_endpoint?redirect=1"},
		{"POST", sandboxURL + "/token_endpoint/"},
		{"POST", sandboxURL + "/token_endpoint"},
		{"PUT", sandboxURL + "/invoices/1"},
		{"DELETE", sandboxURL + "/notes/1"},
	} {
		r, err := http.NewRequest(tc.method, tc.url, nil)
		if err != nil {
			t.Fatal(err)
		}
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		for _, enabled := range []bool{false, true} {
			if enabled && tc.url == sandboxURL+"/token_endpoint" {
				continue
			}
			transport.refresh = enabled
			if _, err := transport.RoundTrip(r); err == nil || calls != 0 {
				t.Fatalf("allowed %s %s with refresh=%t", tc.method, tc.url, enabled)
			}
		}
	}
	r, err := http.NewRequest(http.MethodGet, sandboxURL+"/company", nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := transport.RoundTrip(r); err != nil || calls != 1 {
		t.Fatalf("sandbox GET: calls=%d, err=%v", calls, err)
	}
}

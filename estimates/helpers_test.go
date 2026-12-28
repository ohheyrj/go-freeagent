package estimates

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"reflect"
	"strings"
	"testing"

	"github.com/ohheyrj/go-freeagent"
	"github.com/ohheyrj/go-freeagent/internal/testutil"
)

// mock expects one request and returns the given response. An empty payload
// means the request must have no body.
func mock(t *testing.T, method, path, payload string, status int, location, body string) *freeagent.Client {
	t.Helper()
	calls := 0
	t.Cleanup(func() {
		if calls != 1 {
			t.Errorf("made %d HTTP requests, want 1", calls)
		}
	})
	return &freeagent.Client{HTTPClient: &http.Client{Transport: testutil.Transport(func(r *http.Request) (*http.Response, error) {
		calls++
		if r.Method != method || r.URL.String() != freeagent.DefaultBaseURL+path {
			t.Fatalf("request = %s %s, want %s %s", r.Method, r.URL, method, path)
		}
		if payload == "" {
			if r.Body != nil {
				t.Error("request included a body")
			}
		} else {
			var got, want any
			if err := json.NewDecoder(r.Body).Decode(&got); err != nil {
				t.Fatal(err)
			}
			if err := json.Unmarshal([]byte(payload), &want); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("payload = %v, want %v", got, want)
			}
		}
		header := http.Header{}
		if location != "" {
			header.Set("Location", location)
		}
		return &http.Response{StatusCode: status, Header: header, Body: io.NopCloser(strings.NewReader(body))}, nil
	})}}
}

// checkForbidden verifies that call preserves a typed HTTP 403 error.
func checkForbidden(t *testing.T, method string, call func(*freeagent.Client) error) {
	t.Helper()
	c := &freeagent.Client{HTTPClient: &http.Client{Transport: testutil.Transport(func(*http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: http.StatusForbidden, Body: http.NoBody}, nil
	})}}
	err := call(c)
	var apiErr *freeagent.APIError
	if !errors.As(err, &apiErr) || apiErr.StatusCode != http.StatusForbidden || apiErr.Method != method {
		t.Errorf("expected HTTP 403 %s APIError, got %v", method, err)
	}
}

func checkError(t *testing.T, err error, want string) {
	t.Helper()
	if err == nil || !strings.Contains(err.Error(), want) {
		t.Errorf("got error %v, want one containing %q", err, want)
	}
}

var invalidIDs = []string{"", "0", "-1", "1/2", "1?all=true", freeagent.DefaultBaseURL + "/estimates/1"}

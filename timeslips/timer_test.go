package timeslips

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/ohheyrj/go-freeagent"
	"github.com/ohheyrj/go-freeagent/internal/testutil"
)

func TestTimer(t *testing.T) {
	for method, action := range map[string]func(context.Context, *freeagent.Client, string) (Timeslip, error){
		http.MethodPost:   StartTimer,
		http.MethodDelete: StopTimer,
	} {
		t.Run(method, func(t *testing.T) {
			if _, err := action(t.Context(), testutil.NoRequests(t), "bad"); err == nil {
				t.Fatal("accepted invalid timeslip ID")
			}
			for _, tc := range []struct {
				name   string
				status int
				body   string
			}{
				{"updated", 200, `{"timeslip":{"url":"/timeslips/42","hours":"1.25"}}`},
				{"missing", 200, `{}`},
				{"malformed", 200, `{`},
				{"forbidden", 403, ""},
			} {
				t.Run(tc.name, func(t *testing.T) {
					calls := 0
					c := &freeagent.Client{HTTPClient: &http.Client{Transport: testutil.Transport(func(r *http.Request) (*http.Response, error) {
						calls++
						if r.Method != method || r.URL.String() != freeagent.DefaultBaseURL+"/timeslips/42/timer" || r.Body != nil {
							t.Fatalf("expected bodyless %s, got %s %s with body %v", method, r.Method, r.URL, r.Body)
						}
						return &http.Response{StatusCode: tc.status, Body: io.NopCloser(strings.NewReader(tc.body))}, nil
					})}}
					got, err := action(t.Context(), c, "42")
					if calls != 1 {
						t.Fatalf("got %d requests, want 1", calls)
					}
					if tc.name == "updated" {
						if err != nil || got.URL != "/timeslips/42" || got.Hours != "1.25" {
							t.Fatalf("got %+v, %v", got, err)
						}
					} else if err == nil {
						t.Fatal("expected error")
					} else if tc.status == http.StatusForbidden {
						var apiErr *freeagent.APIError
						if !errors.As(err, &apiErr) || apiErr.StatusCode != tc.status {
							t.Fatalf("expected API error 403, got %v", err)
						}
					}
				})
			}
		})
	}
}

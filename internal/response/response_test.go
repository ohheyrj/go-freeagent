package response_test

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/ohheyrj/go-freeagent"
	"github.com/ohheyrj/go-freeagent/internal/response"
	"github.com/ohheyrj/go-freeagent/internal/testutil"
)

func TestGetPDF(t *testing.T) {
	if _, err := response.GetPDF(t.Context(), testutil.NoRequests(t), "item", "/items", "1/pdf"); err == nil {
		t.Fatal("accepted invalid ID")
	}
	for _, body := range []string{`{}`, `{"pdf":null}`, `{"pdf":{}}`, `{"pdf":{"content":""}}`, `{"pdf":{"content":"!"}}`} {
		c := testutil.MockSingleGET(t, "/items/1/pdf", body)
		if got, err := response.GetPDF(t.Context(), c, "item", "/items", "1"); err == nil || got != nil {
			t.Errorf("%s: got %q, %v", body, got, err)
		}
	}
	c := testutil.MockSingleGET(t, "/items/1/pdf", `{"pdf":{"content":"JVBERg=="}}`)
	if got, err := response.GetPDF(t.Context(), c, "item", "/items", "1"); err != nil || string(got) != "%PDF" {
		t.Fatalf("got %q, %v", got, err)
	}
}

func TestPut(t *testing.T) {
	c := &freeagent.Client{HTTPClient: &http.Client{Transport: testutil.Transport(func(r *http.Request) (*http.Response, error) {
		if r.Method != http.MethodPut || r.URL.String() != freeagent.DefaultBaseURL+"/items/1" || r.Body == nil || r.Header.Get("If-Match") != "v1" {
			t.Fatalf("unexpected request: %s %s, If-Match %q", r.Method, r.URL, r.Header.Get("If-Match"))
		}
		var payload map[string]string
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil || payload["name"] != "updated" {
			t.Fatalf("payload = %v, error = %v", payload, err)
		}
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(`{"item":{"id":1}}`))}, nil
	})}}
	type item struct {
		ID int `json:"id"`
	}
	got, err := response.Put[item](t.Context(), c, "/items/1", "item", map[string]string{"name": "updated"}, map[string]string{"If-Match": "v1"})
	if err != nil || got.ID != 1 {
		t.Fatalf("got %+v, %v", got, err)
	}
}

func TestPutRequiresResponse(t *testing.T) {
	c := &freeagent.Client{HTTPClient: &http.Client{Transport: testutil.Transport(func(r *http.Request) (*http.Response, error) {
		if r.Method != http.MethodPut || r.Body != nil {
			t.Fatal("expected a bodyless PUT")
		}
		return &http.Response{StatusCode: http.StatusNoContent, Body: http.NoBody}, nil
	})}}
	if _, err := response.Put[int](t.Context(), c, "/items/1", "item", nil); err == nil {
		t.Error("accepted an empty response")
	}
}

func TestGetCollection(t *testing.T) {
	for _, body := range []string{"", `{`, `null`, `{}`, `{"items":null}`, `{"items":[1,"bad"]}`} {
		c := testutil.MockSingleGET(t, "/items", body)
		if got, err := response.Get[[]int](t.Context(), c, "/items", "items"); err == nil || got != nil {
			t.Errorf("%q: got %v, %v", body, got, err)
		}
	}
	c := testutil.MockSingleGET(t, "/items", `{"items":[],"meta":{"count":0}}`)
	if got, err := response.Get[[]int](t.Context(), c, "/items", "items"); err != nil || got == nil || len(got) != 0 {
		t.Errorf("got %v, %v", got, err)
	}
}

func TestGetPreservesAPIError(t *testing.T) {
	c := &freeagent.Client{HTTPClient: &http.Client{Transport: testutil.Transport(func(*http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: http.StatusNotFound, Body: http.NoBody}, nil
	})}}
	_, err := response.Get[struct{}](t.Context(), c, "/items/1", "item")
	var apiErr *freeagent.APIError
	if !errors.As(err, &apiErr) || apiErr.StatusCode != http.StatusNotFound {
		t.Fatalf("got %v", err)
	}
}

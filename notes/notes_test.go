package notes

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"reflect"
	"strings"
	"testing"

	"github.com/ohheyrj/go-freeagent"
	"github.com/ohheyrj/go-freeagent/internal/testutil"
)

const base = "https://sandbox.example.test/v2"
const text = "  Café \n\"next\"  "
const noteJSON = `{"url":"https://sandbox.example.test/v2/notes/42","note":"Hello","parent_url":"https://sandbox.example.test/v2/contacts/7","author":"Jo","created_at":"2025-01-01T00:00:00Z","updated_at":"2025-01-02T00:00:00Z"}`

func TestGet(t *testing.T) {
	c := testutil.MockSingleGET(t, "/notes/42", `{"note":`+noteJSON+`}`)
	got, err := Get(t.Context(), c, "42")
	want := Note{URL: base + "/notes/42", Note: "Hello", ParentURL: base + "/contacts/7", Author: "Jo", CreatedAt: "2025-01-01T00:00:00Z", UpdatedAt: "2025-01-02T00:00:00Z"}
	if err != nil || got != want {
		t.Fatalf("Get = %+v, %v; want %+v", got, err, want)
	}
	if id, err := got.ID(); err != nil || id != "42" {
		t.Fatalf("ID = %q, %v", id, err)
	}
	if _, err := (Note{URL: base + "/notes/0"}).ID(); err == nil {
		t.Error("accepted zero ID")
	}
	testutil.CheckGETByIDErrors(t, Get, "/notes", "note")
}

func TestDelete(t *testing.T) { testutil.CheckDelete(t, Delete, "note", "42", "/notes/42") }

type exchange struct {
	method, path string
	status       int
	body         string
	headers      http.Header
}

func mock(t *testing.T, steps ...exchange) *freeagent.Client {
	t.Helper()
	calls := 0
	t.Cleanup(func() {
		if calls != len(steps) {
			t.Errorf("got %d requests, want %d", calls, len(steps))
		}
	})
	h := &http.Client{Transport: testutil.Transport(func(r *http.Request) (*http.Response, error) {
		if calls >= len(steps) {
			t.Fatalf("extra request: %s", r.URL)
		}
		s := steps[calls]
		calls++
		if r.Method != s.method || r.URL.String() != base+s.path {
			t.Fatalf("got %s %s, want %s %s", r.Method, r.URL, s.method, base+s.path)
		}
		if s.method == "GET" {
			if r.Body != nil {
				t.Fatal("unexpected GET body")
			}
		} else {
			if r.Body == nil {
				t.Fatal("missing body")
			}
			defer r.Body.Close()
			var body any
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(body, map[string]any{"note": map[string]any{"note": text}}) {
				t.Fatalf("unexpected payload: %#v", body)
			}
		}
		return &http.Response{StatusCode: s.status, Header: s.headers, Body: io.NopCloser(strings.NewReader(s.body))}, nil
	})}
	c, err := freeagent.NewClient(freeagent.Config{AccessToken: "access", BaseURL: base, HTTPClient: h})
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestParentOperations(t *testing.T) {
	for _, tc := range []struct {
		key    string
		parent Parent
		path   string
	}{
		{"contact", Parent{ContactID: "7"}, "/contacts/7"}, {"project", Parent{ProjectID: "8"}, "/projects/8"},
	} {
		t.Run(tc.key, func(t *testing.T) {
			q := url.Values{tc.key: {base + tc.path}}
			createPath := "/notes?" + q.Encode()
			page := func(n string) string { q.Set("page", n); q.Set("per_page", "100"); return "/notes?" + q.Encode() }
			c := mock(t, exchange{"GET", page("1"), 200, `{"notes":[{"note":"first"}]}`, http.Header{"X-Total-Count": {"101"}}}, exchange{"GET", page("2"), 200, `{"notes":[{"note":"second"}]}`, nil}, exchange{"POST", createPath, 200, `{"note":{"url":"` + base + `/notes/42","parent_url":"` + base + tc.path + `"}}`, nil})
			got, err := List(t.Context(), c, tc.parent)
			if err != nil || !reflect.DeepEqual(got, []Note{{Note: "first"}, {Note: "second"}}) {
				t.Fatalf("List = %+v, %v", got, err)
			}
			n, err := Create(t.Context(), c, tc.parent, text)
			if err != nil || n.URL != base+"/notes/42" || n.ParentURL != base+tc.path {
				t.Fatalf("Create = %+v, %v", n, err)
			}
		})
	}
}

func TestWrites(t *testing.T) {
	parent := Parent{ContactID: "7"}
	path := "/notes?contact=" + url.QueryEscape(base+"/contacts/7")
	c := mock(t, exchange{"POST", path, 201, "", http.Header{"Location": {base + "/notes/42"}}}, exchange{"PUT", "/notes/42", 200, `{"note":` + noteJSON + `}`, nil})
	got, err := Create(t.Context(), c, parent, text)
	if err != nil || got != (Note{URL: base + "/notes/42"}) {
		t.Fatalf("Create = %+v, %v", got, err)
	}
	got, err = Update(t.Context(), c, "42", text)
	want := Note{URL: base + "/notes/42", Note: "Hello", ParentURL: base + "/contacts/7", Author: "Jo", CreatedAt: "2025-01-01T00:00:00Z", UpdatedAt: "2025-01-02T00:00:00Z"}
	if err != nil || got != want {
		t.Fatalf("Update = %+v, %v; want %+v", got, err, want)
	}
	for _, body := range []string{"{", "{}", `{"note":null}`} {
		if _, err := Create(t.Context(), mock(t, exchange{"POST", path, 200, body, nil}), parent, text); err == nil {
			t.Errorf("accepted %s", body)
		}
	}
	c = mock(t, exchange{"POST", path, 422, "", nil}, exchange{"PUT", "/notes/42", 422, "", nil})
	_, err = Create(t.Context(), c, parent, text)
	_, updateErr := Update(t.Context(), c, "42", text)
	for _, e := range []error{err, updateErr} {
		var apiErr *freeagent.APIError
		if !errors.As(e, &apiErr) || apiErr.StatusCode != 422 {
			t.Errorf("want APIError 422, got %v", e)
		}
	}
}

func TestUpdateMalformedResponses(t *testing.T) {
	for _, body := range []string{"", "{", "{}", `{"note":null}`, `{"note":[]}`, `{"note":{"author":"Jo","note":42}}`} {
		c := mock(t, exchange{"PUT", "/notes/42", 200, body, nil})
		got, err := Update(t.Context(), c, "42", text)
		if err == nil || got != (Note{}) {
			t.Errorf("Update with response %q = %+v, %v; want zero note and error", body, got, err)
		}
	}
}

func TestListResponses(t *testing.T) {
	path := "/notes?contact=" + url.QueryEscape(base+"/contacts/7") + "&page=1&per_page=100"
	parent := Parent{ContactID: "7"}
	got, err := List(t.Context(), mock(t, exchange{"GET", path, 200, `{"notes":[]}`, nil}), parent)
	if err != nil || got == nil || len(got) != 0 {
		t.Fatalf("empty List = %#v, %v", got, err)
	}
	for _, body := range []string{"{", "{}", `{"notes":null}`, `{"notes":{}}`} {
		if _, err := List(t.Context(), mock(t, exchange{"GET", path, 200, body, nil}), parent); err == nil {
			t.Errorf("accepted %s", body)
		}
	}
}

func TestValidation(t *testing.T) {
	c := testutil.NoRequests(t)
	ctx := t.Context()
	for _, p := range []Parent{{}, {ContactID: "1", ProjectID: "2"}, {ContactID: "0"}, {ProjectID: "1?all=true"}, {ContactID: base + "/contacts/7"}} {
		if _, err := List(ctx, c, p); err == nil {
			t.Errorf("List accepted %+v", p)
		}
		if _, err := Create(ctx, c, p, text); err == nil {
			t.Errorf("Create accepted %+v", p)
		}
	}
	for _, s := range []string{"", " \t\n"} {
		if _, err := Create(ctx, c, Parent{ProjectID: "8"}, s); err == nil {
			t.Error("Create accepted blank text")
		}
		if _, err := Update(ctx, c, "42", s); err == nil {
			t.Error("Update accepted blank text")
		}
	}
	for _, id := range []string{"", "0", "-1", "1/2"} {
		if _, err := Update(ctx, c, id, text); err == nil {
			t.Errorf("Update accepted %q", id)
		}
	}
}

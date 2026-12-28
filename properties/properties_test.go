package properties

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

func TestList(t *testing.T) {
	const path = "/properties?page=1&per_page=100"
	c := testutil.MockSingleGET(t, path, `{"properties":[
		{"url":"/properties/4","address1":"Apartment 1901","address2":"Elliott Bay Towers","town":"Seattle","region":"Washington","postcode":"98101","country":"United Kingdom"},
		{"url":"/properties/5","address1":"Sherlock Holmes Museum","address2":null,"address3":null,"town":null,"region":null,"postcode":null,"country":"United Kingdom"}
	]}`)
	got, err := List(t.Context(), c)
	want := []Property{
		{URL: "/properties/4", Address1: "Apartment 1901", Address2: "Elliott Bay Towers", Town: "Seattle", Region: "Washington", Postcode: "98101", Country: "United Kingdom"},
		{URL: "/properties/5", Address1: "Sherlock Holmes Museum", Country: "United Kingdom"},
	}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, %v; want %+v", got, err, want)
	}
	testutil.CheckGETErrors(t, List, path, "properties")
}

func TestListPaginates(t *testing.T) {
	calls := 0
	c := &freeagent.Client{HTTPClient: &http.Client{Transport: testutil.Transport(func(r *http.Request) (*http.Response, error) {
		calls++
		page := map[int]string{1: "1", 2: "2"}[calls]
		if r.Method != http.MethodGet || page == "" || r.URL.String() != freeagent.DefaultBaseURL+"/properties?page="+page+"&per_page=100" {
			t.Fatalf("unexpected request %d: %s %s", calls, r.Method, r.URL)
		}
		return &http.Response{
			StatusCode: http.StatusOK,
			Header:     http.Header{"X-Total-Count": {"101"}},
			Body:       io.NopCloser(strings.NewReader(`{"properties":[{"url":"/properties/` + page + `"}]}`)),
		}, nil
	})}}
	got, err := List(t.Context(), c)
	if err != nil || calls != 2 || !reflect.DeepEqual(got, []Property{{URL: "/properties/1"}, {URL: "/properties/2"}}) {
		t.Errorf("made %d requests and got %+v, %v; want one property from each of two pages", calls, got, err)
	}
}

func TestGet(t *testing.T) {
	for _, tc := range []struct {
		name, body string
		want       Property
	}{
		{
			"all attributes",
			`{"property":{"url":"/properties/3","address1":"Wayne Manor","address2":"Wayne Manor Estate","address3":"1007 Mountain Drive","town":"Gotham City","region":"New Jersey","postcode":"12345","country":"United Kingdom"}}`,
			Property{URL: "/properties/3", Address1: "Wayne Manor", Address2: "Wayne Manor Estate", Address3: "1007 Mountain Drive", Town: "Gotham City", Region: "New Jersey", Postcode: "12345", Country: "United Kingdom"},
		},
		{
			"documented name",
			`{"property":{"url":"/properties/3","name":"Wayne Manor","address2":"Wayne Manor Estate","address3":null,"country":"United Kingdom"}}`,
			Property{URL: "/properties/3", Name: "Wayne Manor", Address2: "Wayne Manor Estate", Country: "United Kingdom"},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := Get(t.Context(), testutil.MockSingleGET(t, "/properties/3", tc.body), "3")
			if err != nil || got != tc.want {
				t.Errorf("got %+v, %v; want %+v", got, err, tc.want)
			}
		})
	}
	testutil.CheckGETByIDErrors(t, Get, "/properties", "property")
}

func TestPropertyID(t *testing.T) {
	if id, err := (Property{URL: "https://api.freeagent.com/v2/properties/3"}).ID(); err != nil || id != "3" {
		t.Errorf("ID = %q, %v; want 3 and no error", id, err)
	}
	for _, raw := range []string{"", "/properties/", "/properties/0", "/properties/abc"} {
		if id, err := (Property{URL: raw}).ID(); err == nil || id != "" {
			t.Errorf("ID for %q = %q, %v; want empty ID and error", raw, id, err)
		}
	}
}

func mockWrite(t *testing.T, method, path string, fields map[string]any, status int, body, location string) *freeagent.Client {
	t.Helper()
	calls := 0
	t.Cleanup(func() {
		if calls != 1 {
			t.Errorf("made %d requests, want 1", calls)
		}
	})
	return &freeagent.Client{HTTPClient: &http.Client{Transport: testutil.Transport(func(r *http.Request) (*http.Response, error) {
		calls++
		if r.Method != method || r.URL.String() != freeagent.DefaultBaseURL+path || r.Body == nil {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL)
		}
		var got map[string]map[string]any
		if err := json.NewDecoder(r.Body).Decode(&got); err != nil {
			t.Fatal(err)
		}
		if want := map[string]map[string]any{"property": fields}; !reflect.DeepEqual(got, want) {
			t.Errorf("payload = %v, want %v", got, want)
		}
		header := make(http.Header)
		if location != "" {
			header.Set("Location", location)
		}
		return &http.Response{StatusCode: status, Header: header, Body: io.NopCloser(strings.NewReader(body))}, nil
	})}}
}

func TestCreate(t *testing.T) {
	c := mockWrite(t, http.MethodPost, "/properties", map[string]any{
		"address1": "Sherlock Holmes Museum", "address2": "221B Baker Street", "address3": "Marylebone",
		"town": "London", "region": "City of London", "postcode": "NW1 6XE",
	}, http.StatusCreated, `{"property":{"url":"/properties/6","address1":"Sherlock Holmes Museum","country":"United Kingdom"}}`, "")
	got, err := Create(t.Context(), c, CreateOptions{
		Address1: "Sherlock Holmes Museum", Address2: "221B Baker Street", Address3: "Marylebone",
		Town: "London", Region: "City of London", Postcode: "NW1 6XE",
	})
	if err != nil || got != (Property{URL: "/properties/6", Address1: "Sherlock Holmes Museum", Country: "United Kingdom"}) {
		t.Errorf("created property: %+v, %v", got, err)
	}
}

func TestCreateResponses(t *testing.T) {
	for _, tc := range []struct{ name, body, location string }{
		{"location only", "", "https://api.freeagent.com/v2/properties/6"},
		{"empty", "", ""},
		{"missing property", "{}", ""},
		{"null property", `{"property":null}`, ""},
		{"malformed JSON", "{", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			// Empty optional fields must be omitted.
			c := mockWrite(t, http.MethodPost, "/properties", map[string]any{"address1": "Wayne Manor"}, http.StatusCreated, tc.body, tc.location)
			got, err := Create(t.Context(), c, CreateOptions{Address1: "Wayne Manor"})
			if tc.location == "" {
				if err == nil {
					t.Error("accepted invalid creation response")
				}
				return
			}
			if err != nil || got != (Property{URL: tc.location}) {
				t.Errorf("Location fallback: %+v, %v", got, err)
			}
		})
	}
}

func TestUpdate(t *testing.T) {
	const body = `{"property":{"url":"/properties/6","address1":"Wayne Manor","address2":null,"country":"United Kingdom"}}`
	want := Property{URL: "/properties/6", Address1: "Wayne Manor", Country: "United Kingdom"}
	value, blank := "Wayne Manor", ""
	for _, tc := range []struct {
		name   string
		opts   UpdateOptions
		fields map[string]any
	}{
		{"single field", UpdateOptions{Address1: &value}, map[string]any{"address1": value}},
		{
			"clear optional fields",
			UpdateOptions{Address2: &blank, Address3: &blank, Town: &blank, Region: &blank, Postcode: &blank},
			map[string]any{"address2": "", "address3": "", "town": "", "region": "", "postcode": ""},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := mockWrite(t, http.MethodPut, "/properties/6", tc.fields, http.StatusOK, body, "")
			got, err := Update(t.Context(), c, "6", tc.opts)
			if err != nil || got != want {
				t.Errorf("updated property: %+v, %v; want %+v", got, err, want)
			}
		})
	}
	for _, body := range []string{"", "{", "{}", `{"property":null}`, `{"property":[]}`} {
		c := mockWrite(t, http.MethodPut, "/properties/6", map[string]any{"address1": value}, http.StatusOK, body, "")
		if _, err := Update(t.Context(), c, "6", UpdateOptions{Address1: &value}); err == nil {
			t.Errorf("accepted response %q", body)
		}
	}
}

func TestWriteAPIErrors(t *testing.T) {
	address := "Wayne Manor"
	fields := map[string]any{"address1": address}
	for _, method := range []string{http.MethodPost, http.MethodPut} {
		var err error
		if method == http.MethodPost {
			c := mockWrite(t, method, "/properties", fields, http.StatusForbidden, "", "")
			_, err = Create(t.Context(), c, CreateOptions{Address1: address})
		} else {
			c := mockWrite(t, method, "/properties/6", fields, http.StatusForbidden, "", "")
			_, err = Update(t.Context(), c, "6", UpdateOptions{Address1: &address})
		}
		var apiErr *freeagent.APIError
		if !errors.As(err, &apiErr) || apiErr.StatusCode != http.StatusForbidden || apiErr.Method != method {
			t.Errorf("%s: expected HTTP 403 APIError, got %v", method, err)
		}
	}
}

func TestDelete(t *testing.T) {
	testutil.CheckDelete(t, Delete, "property ID", "42", "/properties/42")
}

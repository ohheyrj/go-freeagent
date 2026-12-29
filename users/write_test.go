package users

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

func mockUserWrite(t *testing.T, method, path, payload string, status int, body, location string) *freeagent.Client {
	t.Helper()
	calls := 0
	t.Cleanup(func() {
		if calls != 1 {
			t.Errorf("%s %s: got %d requests, want 1", method, path, calls)
		}
	})
	return &freeagent.Client{HTTPClient: &http.Client{Transport: testutil.Transport(func(r *http.Request) (*http.Response, error) {
		calls++
		if r.Method != method || r.URL.String() != freeagent.DefaultBaseURL+path {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL)
		}
		if r.Body == nil {
			t.Fatal("missing request body")
		}
		defer r.Body.Close()
		var got, want map[string]any
		if err := json.NewDecoder(r.Body).Decode(&got); err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal([]byte(payload), &want); err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("payload = %#v, want %s", got, payload)
		}
		header := make(http.Header)
		if location != "" {
			header.Set("Location", location)
		}
		return &http.Response{StatusCode: status, Header: header, Body: io.NopCloser(strings.NewReader(body))}, nil
	})}}
}

func newUserOptions() CreateOptions {
	return CreateOptions{FirstName: "Jo", LastName: "Smith", Email: "jo@example.com", Role: RoleEmployee, OpeningMileage: "0"}
}

func TestCreate(t *testing.T) {
	const location = freeagent.DefaultBaseURL + "/users/42"
	const minimal = `{"user":{"first_name":"Jo","last_name":"Smith","email":"jo@example.com","role":"Employee","opening_mileage":0}}`
	c := mockUserWrite(t, http.MethodPost, "/users", minimal, http.StatusCreated, "", location)
	got, err := Create(t.Context(), c, newUserOptions())
	if err != nil || got != (User{URL: location}) {
		t.Fatalf("Location-only response: %+v, %v", got, err)
	}

	opts := newUserOptions()
	opts.PermissionLevel = new(0)
	opts.SendInvitation = new(false)
	opts.Role = RoleCompanySecretary
	opts.UniqueTaxReference = "0123456789"
	opts.NINumber = "QQ123456C"
	opts.OpeningMileage = "12.5"
	const payload = `{"user":{"first_name":"Jo","last_name":"Smith","email":"jo@example.com","role":"Company Secretary","opening_mileage":12.5,"permission_level":0,"send_invitation":false,"unique_tax_reference":"0123456789","ni_number":"QQ123456C"}}`
	c = mockUserWrite(t, http.MethodPost, "/users", payload, http.StatusCreated, payload, location)
	got, err = Create(t.Context(), c, opts)
	if err != nil || got.URL != location || got.Email != opts.Email || got.Role != string(opts.Role) || got.OpeningMileage != opts.OpeningMileage || got.UniqueTaxReference != opts.UniqueTaxReference {
		t.Fatalf("Create = %+v, %v", got, err)
	}
	for _, body := range []string{"", `{`, `{}`, `{"user":null}`} {
		c = mockUserWrite(t, http.MethodPost, "/users", minimal, http.StatusCreated, body, "")
		if _, err := Create(t.Context(), c, newUserOptions()); err == nil {
			t.Errorf("accepted bad response %q", body)
		}
	}
	c = mockUserWrite(t, http.MethodPost, "/users", minimal, http.StatusForbidden, "", "")
	_, err = Create(t.Context(), c, newUserOptions())
	checkForbiddenWrite(t, err)
}

func checkForbiddenWrite(t *testing.T, err error) {
	t.Helper()
	var apiErr *freeagent.APIError
	if !errors.As(err, &apiErr) || apiErr.StatusCode != http.StatusForbidden {
		t.Fatalf("expected API error 403, got %v", err)
	}
}

func TestUserUpdates(t *testing.T) {
	for _, tc := range []struct {
		path, payload string
		call          func(*freeagent.Client) error
	}{
		{"/users/42", `{"user":{"permission_level":0,"opening_mileage":0,"send_invitation":false,"unique_tax_reference":""}}`, func(c *freeagent.Client) error {
			return Update(t.Context(), c, "42", UpdateOptions{PermissionLevel: new(0), OpeningMileage: new(json.Number("0")), SendInvitation: new(false), UniqueTaxReference: new("")})
		}},
		{"/users/me", `{"user":{"first_name":"Jo"}}`, func(c *freeagent.Client) error {
			return UpdateCurrent(t.Context(), c, UpdateOptions{FirstName: new("Jo")})
		}},
	} {
		t.Run(tc.path, func(t *testing.T) {
			if err := tc.call(mockUserWrite(t, http.MethodPut, tc.path, tc.payload, http.StatusOK, "", "")); err != nil {
				t.Fatal(err)
			}
			checkForbiddenWrite(t, tc.call(mockUserWrite(t, http.MethodPut, tc.path, tc.payload, http.StatusForbidden, "", "")))
		})
	}
}

func TestInvalidUserWrites(t *testing.T) {
	c := testutil.NoRequests(t)
	for name, change := range map[string]func(*CreateOptions){
		"email":         func(o *CreateOptions) { o.Email = " " },
		"first name":    func(o *CreateOptions) { o.FirstName = "" },
		"last name":     func(o *CreateOptions) { o.LastName = "\t" },
		"role":          func(o *CreateOptions) { o.Role = "Unknown" },
		"mileage":       func(o *CreateOptions) { o.OpeningMileage = "" },
		"permission":    func(o *CreateOptions) { o.PermissionLevel = new(-1) },
		"tax reference": func(o *CreateOptions) { o.UniqueTaxReference = "123456789X" },
	} {
		opts := newUserOptions()
		change(&opts)
		if _, err := Create(t.Context(), c, opts); err == nil {
			t.Errorf("accepted invalid %s", name)
		}
	}
	if err := Update(t.Context(), c, "me", UpdateOptions{FirstName: new("Jo")}); err == nil {
		t.Error("accepted non-numeric ID")
	}
	for _, opts := range []UpdateOptions{{}, {Email: new("")}, {Role: new(Role(""))}, {PermissionLevel: new(9)}, {OpeningMileage: new(json.Number(""))}} {
		if err := Update(t.Context(), c, "42", opts); err == nil {
			t.Error("accepted invalid user update")
		}
		if err := UpdateCurrent(t.Context(), c, opts); err == nil {
			t.Error("accepted invalid profile update")
		}
	}
}

package tasks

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

const taskBase = "https://sandbox.example.test/v2"

func mockTaskWrite(t *testing.T, method, path, payload string, status int, body, location string) *freeagent.Client {
	t.Helper()
	calls := 0
	t.Cleanup(func() {
		if calls != 1 {
			t.Errorf("%s %s: got %d requests, want 1", method, path, calls)
		}
	})
	h := &http.Client{Transport: testutil.Transport(func(r *http.Request) (*http.Response, error) {
		calls++
		if r.Method != method || r.URL.String() != taskBase+path {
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
	})}
	c, err := freeagent.NewClient(freeagent.Config{AccessToken: "access", BaseURL: taskBase, HTTPClient: h})
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestCreate(t *testing.T) {
	const project = taskBase + "/projects/17"
	const location = taskBase + "/tasks/42"
	path := "/tasks?project=" + url.QueryEscape(project)
	opts := CreateOptions{Name: "Planning", Status: StatusActive, IsBillable: new(true), BillingRate: "75.50", BillingPeriod: BillingHour}
	const payload = `{"task":{"name":"Planning","status":"Active","is_billable":true,"billing_rate":75.50,"billing_period":"hour"}}`
	const body = `{"task":{"name":"Planning","project":"` + project + `","status":"Active","currency":"GBP","is_billable":true,"billing_rate":"75.50","billing_period":"hour","is_deletable":true,"created_at":"2026-01-01T00:00:00Z","updated_at":"2026-01-02T00:00:00Z"}}`
	c := mockTaskWrite(t, http.MethodPost, path, payload, http.StatusCreated, body, location)
	got, err := Create(t.Context(), c, "17", opts)
	want := Task{URL: location, ProjectURL: project, Name: "Planning", Status: "Active", Currency: "GBP", IsBillable: true, BillingRate: "75.50", BillingPeriod: BillingHour, IsDeletable: true, CreatedAt: "2026-01-01T00:00:00Z", UpdatedAt: "2026-01-02T00:00:00Z"}
	if err != nil || got != want {
		t.Fatalf("Create = %+v, %v; want %+v", got, err, want)
	}

	minimal := CreateOptions{Name: "Review"}
	const nameOnly = `{"task":{"name":"Review"}}`
	c = mockTaskWrite(t, http.MethodPost, path, nameOnly, http.StatusCreated, "", location)
	got, err = Create(t.Context(), c, "17", minimal)
	if err != nil || got != (Task{URL: location}) {
		t.Fatalf("Location-only response = %+v, %v", got, err)
	}
	for _, invalid := range []string{"", `{`, `{}`, `{"task":null}`} {
		c = mockTaskWrite(t, http.MethodPost, path, nameOnly, http.StatusCreated, invalid, "")
		if _, err := Create(t.Context(), c, "17", minimal); err == nil {
			t.Errorf("accepted invalid response %q", invalid)
		}
	}
	c = mockTaskWrite(t, http.MethodPost, path, nameOnly, http.StatusUnprocessableEntity, "", "")
	_, err = Create(t.Context(), c, "17", minimal)
	checkWriteError(t, err)
}

func TestUpdate(t *testing.T) {
	opts := UpdateOptions{Status: new(StatusCompleted), IsBillable: new(false), BillingRate: new(json.Number("0"))}
	const payload = `{"task":{"status":"Completed","is_billable":false,"billing_rate":0}}`
	c := mockTaskWrite(t, http.MethodPut, "/tasks/42", payload, http.StatusOK, "", "")
	if err := Update(t.Context(), c, "42", opts); err != nil {
		t.Fatal(err)
	}
	c = mockTaskWrite(t, http.MethodPut, "/tasks/42", payload, http.StatusUnprocessableEntity, "", "")
	checkWriteError(t, Update(t.Context(), c, "42", opts))
}

func checkWriteError(t *testing.T, err error) {
	t.Helper()
	var apiErr *freeagent.APIError
	if !errors.As(err, &apiErr) || apiErr.StatusCode != http.StatusUnprocessableEntity {
		t.Fatalf("expected API error 422, got %v", err)
	}
}

func TestInvalidWrites(t *testing.T) {
	c := testutil.NoRequests(t)
	if _, err := Create(t.Context(), c, "", CreateOptions{Name: "Review"}); err == nil {
		t.Error("accepted missing project ID")
	}
	if _, err := Create(t.Context(), c, "17", CreateOptions{}); err == nil {
		t.Error("accepted empty task")
	}
	if err := Update(t.Context(), c, "bad", UpdateOptions{Name: new("Review")}); err == nil {
		t.Error("accepted invalid task ID")
	}
	if err := Update(t.Context(), c, "42", UpdateOptions{}); err == nil {
		t.Error("accepted empty update")
	}
	if err := Update(t.Context(), c, "42", UpdateOptions{BillingRate: new(json.Number(""))}); err == nil {
		t.Error("accepted empty billing_rate")
	}
}

package projects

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

func mockProjectWrite(t *testing.T, method, path, payload string, status int, body, location string) *freeagent.Client {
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

func TestCreate(t *testing.T) {
	const url = freeagent.DefaultBaseURL + "/projects/17"
	opts := CreateOptions{
		Name: "Consulting", ContactURL: freeagent.DefaultBaseURL + "/contacts/23",
		Status: StatusActive, Currency: "GBP", BudgetUnits: BudgetMonetary,
	}
	const payload = `{"project":{"name":"Consulting","contact":"` + freeagent.DefaultBaseURL + `/contacts/23","status":"Active","currency":"GBP","budget_units":"Monetary"}}`
	for _, tc := range []struct {
		name, body, location string
		want                 Project
	}{
		{"body", `{"project":{"url":"` + url + `","name":"Consulting"}}`, "", Project{URL: url, Name: "Consulting"}},
		{"location fallback", `{"project":{"name":"Consulting","budget":0,"billing_period":"hour"}}`, url, Project{URL: url, Name: "Consulting", Budget: "0", BillingPeriod: BillingHour}},
		{"location only", "", url, Project{URL: url}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := mockProjectWrite(t, http.MethodPost, "/projects", payload, http.StatusCreated, tc.body, tc.location)
			got, err := Create(t.Context(), c, opts)
			if err != nil || got != tc.want {
				t.Fatalf("Create = %+v, %v; want %+v", got, err, tc.want)
			}
		})
	}
	for _, body := range []string{"", `{`, `{}`, `{"project":null}`} {
		c := mockProjectWrite(t, http.MethodPost, "/projects", payload, http.StatusCreated, body, "")
		if _, err := Create(t.Context(), c, opts); err == nil {
			t.Errorf("accepted incomplete response %q", body)
		}
	}
	c := mockProjectWrite(t, http.MethodPost, "/projects", payload, http.StatusUnprocessableEntity, "", "")
	_, err := Create(t.Context(), c, opts)
	checkWriteError(t, err)
}

func TestUpdate(t *testing.T) {
	opts := UpdateOptions{
		Status: new(StatusCompleted), Budget: new(json.Number("0")),
		EndsOn: new(""), IncludeUnbilledTimeInProfitability: new(false),
	}
	const payload = `{"project":{"status":"Completed","budget":0,"ends_on":"","include_unbilled_time_in_profitability":false}}`
	c := mockProjectWrite(t, http.MethodPut, "/projects/17", payload, http.StatusOK, "", "")
	if err := Update(t.Context(), c, "17", opts); err != nil {
		t.Fatal(err)
	}
	c = mockProjectWrite(t, http.MethodPut, "/projects/17", payload, http.StatusUnprocessableEntity, "", "")
	checkWriteError(t, Update(t.Context(), c, "17", opts))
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
	if _, err := Create(t.Context(), c, CreateOptions{}); err == nil {
		t.Error("accepted empty project")
	}
	if err := Update(t.Context(), c, "bad", UpdateOptions{Name: new("Consulting")}); err == nil {
		t.Error("accepted invalid project ID")
	}
	if err := Update(t.Context(), c, "17", UpdateOptions{}); err == nil {
		t.Error("accepted empty update")
	}
	for field, opts := range map[string]UpdateOptions{
		"budget":              {Budget: new(json.Number(""))},
		"hours_per_day":       {HoursPerDay: new(json.Number(""))},
		"normal_billing_rate": {NormalBillingRate: new(json.Number(""))},
	} {
		if err := Update(t.Context(), c, "17", opts); err == nil {
			t.Errorf("accepted empty %s", field)
		}
	}
}

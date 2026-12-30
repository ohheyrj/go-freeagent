package payrollprofiles

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/ohheyrj/go-freeagent"
	"github.com/ohheyrj/go-freeagent/internal/testutil"
)

const listPath = "/payroll_profiles/2026?page=1&per_page=100"

func TestList(t *testing.T) {
	c := testutil.MockSingleGET(t, listPath, `{"profiles":[{
		"user":"https://api.freeagent.com/v2/users/107","payroll_reference":"EMP001",
		"address_line_1":"12 Example Road","address_line_2":"Flat 1",
		"address_line_3":"Edinburgh","address_line_4":"City of Edinburgh",
		"postcode":"EH3 9QJ","country":"United Kingdom","title":"Dr","gender":"Female",
		"date_of_birth":"1990-08-17","total_pay_in_previous_employment":"1000.50",
		"total_tax_in_previous_employment":200,"employment_starts_on":"2025-05-01",
		"employment_ends_on":"2026-01-30","pension_contribution_selection":"making_contributions",
		"created_at":"2025-05-01T12:00:00Z","updated_at":"2026-01-30T12:00:00Z"
	}]}`)
	got, err := List(t.Context(), c, ListOptions{Year: 2026})
	want := Profile{
		UserURL: freeagent.DefaultBaseURL + "/users/107", PayrollReference: "EMP001",
		AddressLine1: "12 Example Road", AddressLine2: "Flat 1", AddressLine3: "Edinburgh",
		AddressLine4: "City of Edinburgh", Postcode: "EH3 9QJ", Country: "United Kingdom",
		Title: "Dr", Gender: "Female", DateOfBirth: "1990-08-17",
		TotalPayInPreviousEmployment: "1000.50", TotalTaxInPreviousEmployment: "200",
		EmploymentStartsOn: "2025-05-01", EmploymentEndsOn: "2026-01-30",
		PensionContributionSelection: MakingContributions,
		CreatedAt:                    "2025-05-01T12:00:00Z", UpdatedAt: "2026-01-30T12:00:00Z",
	}
	if err != nil || len(got) != 1 || got[0] != want {
		t.Fatalf("List = %+v, %v; want [%+v]", got, err, want)
	}
}

func TestListUserFilterAcrossPages(t *testing.T) {
	const base = "https://sandbox.example.test/v2"
	calls := 0
	h := &http.Client{Transport: testutil.Transport(func(r *http.Request) (*http.Response, error) {
		calls++
		want := fmt.Sprintf("%s/payroll_profiles/2026?page=%d&per_page=100&user=%s", base, calls, url.QueryEscape(base+"/users/107"))
		if calls > 2 || r.Method != http.MethodGet || r.URL.String() != want || r.Body != nil {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL)
		}
		body := `{"profiles":[{"user":"https://sandbox.example.test/v2/users/107","pension_contribution_selection":"opted_out"}]}`
		if calls == 2 {
			body = `{"profiles":[]}`
		}
		return &http.Response{StatusCode: http.StatusOK, Header: http.Header{"X-Total-Count": {"101"}}, Body: io.NopCloser(strings.NewReader(body))}, nil
	})}
	c, err := freeagent.NewClient(freeagent.Config{AccessToken: "test", BaseURL: base, HTTPClient: h})
	if err != nil {
		t.Fatal(err)
	}
	got, err := List(t.Context(), c, ListOptions{Year: 2026, UserID: "107"})
	if err != nil || calls != 2 || len(got) != 1 || got[0].UserURL != base+"/users/107" || got[0].PensionContributionSelection != OptedOut {
		t.Fatalf("List = %+v, %v; requests = %d", got, err, calls)
	}
}

func TestListEmpty(t *testing.T) {
	c := testutil.MockSingleGET(t, listPath, `{"profiles":[]}`)
	if got, err := List(t.Context(), c, ListOptions{Year: 2026}); err != nil || len(got) != 0 {
		t.Fatalf("expected empty list, got %+v, %v", got, err)
	}
}

func TestListErrors(t *testing.T) {
	for _, opts := range []ListOptions{{}, {Year: 999}, {Year: 10000}, {Year: 2026, UserID: "0"}, {Year: 2026, UserID: freeagent.DefaultBaseURL + "/users/107"}} {
		if _, err := List(t.Context(), testutil.NoRequests(t), opts); err == nil {
			t.Errorf("accepted invalid options %+v", opts)
		}
	}
	testutil.CheckGETErrors(t, func(ctx context.Context, c *freeagent.Client) ([]Profile, error) {
		return List(ctx, c, ListOptions{Year: 2026})
	}, listPath, "profiles")
}

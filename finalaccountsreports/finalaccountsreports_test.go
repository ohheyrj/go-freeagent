package finalaccountsreports

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/ohheyrj/go-freeagent"
	"github.com/ohheyrj/go-freeagent/internal/testutil"
)

const reportPath = "/final_accounts_reports/2024-12-31"

func TestList(t *testing.T) {
	calls := 0
	c := &freeagent.Client{HTTPClient: &http.Client{Transport: testutil.Transport(func(r *http.Request) (*http.Response, error) {
		calls++
		want := fmt.Sprintf("%s/final_accounts_reports?page=%d&per_page=100", freeagent.DefaultBaseURL, calls)
		if calls > 2 || r.Method != http.MethodGet || r.URL.String() != want || r.Body != nil {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL)
		}
		body := fmt.Sprintf(`{"final_accounts_reports":[{"period_ends_on":"%d-12-31"}]}`, 2022+calls)
		return &http.Response{StatusCode: http.StatusOK, Header: http.Header{"X-Total-Count": {"101"}}, Body: io.NopCloser(strings.NewReader(body))}, nil
	})}}
	got, err := List(t.Context(), c)
	if err != nil || calls != 2 || len(got) != 2 || got[0].PeriodEndsOn != "2023-12-31" || got[1].PeriodEndsOn != "2024-12-31" {
		t.Fatalf("List = %+v, %v; requests = %d", got, err, calls)
	}
}

func TestListResponses(t *testing.T) {
	const path = "/final_accounts_reports?page=1&per_page=100"
	c := testutil.MockSingleGET(t, path, `{"final_accounts_reports":[]}`)
	if got, err := List(t.Context(), c); err != nil || len(got) != 0 {
		t.Fatalf("expected empty list, got %+v, %v", got, err)
	}
	testutil.CheckGETErrors(t, List, path, "final_accounts_reports")
}

func TestGet(t *testing.T) {
	c := testutil.MockSingleGET(t, reportPath, `{"final_accounts_report":{
		"url":"https://api.freeagent.com/v2/final_accounts_reports/2024-12-31",
		"period_starts_on":"2024-01-01","period_ends_on":"2024-12-31",
		"filing_due_on":"2025-09-30","filing_status":"filed",
		"filed_at":"2025-06-01T12:30:00Z","filed_reference":"00123"}}`)
	got, err := Get(t.Context(), c, "2024-12-31")
	want := Report{URL: freeagent.DefaultBaseURL + reportPath, PeriodStartsOn: "2024-01-01", PeriodEndsOn: "2024-12-31", FilingDueOn: "2025-09-30", FilingStatus: "filed", FiledAt: "2025-06-01T12:30:00Z", FiledReference: "00123"}
	if err != nil || got != want {
		t.Fatalf("Get = %+v, %v; want %+v", got, err, want)
	}
	testutil.CheckGETErrors(t, func(ctx context.Context, c *freeagent.Client) (Report, error) {
		return Get(ctx, c, "2024-12-31")
	}, reportPath, "final_accounts_report")
}

func TestInvalidInput(t *testing.T) {
	c := testutil.NoRequests(t)
	for _, date := range []string{"", "2025-02-29", "2024-12-31/extra"} {
		if _, err := Get(t.Context(), c, date); err == nil {
			t.Errorf("Get accepted %q", date)
		}
		if _, err := SetFilingStatus(t.Context(), c, date, MarkAsFiled); err == nil {
			t.Errorf("SetFilingStatus accepted %q", date)
		}
	}
	for _, status := range []FilingStatus{"", "filed", "marked_as_filed", "unfiled"} {
		if _, err := SetFilingStatus(t.Context(), c, "2024-12-31", status); err == nil {
			t.Errorf("accepted action %q", status)
		}
	}
}

func mockFiling(t *testing.T, path string, status int, body string) *freeagent.Client {
	t.Helper()
	calls := 0
	t.Cleanup(func() {
		if calls != 1 {
			t.Errorf("got %d requests, want 1", calls)
		}
	})
	return &freeagent.Client{HTTPClient: &http.Client{Transport: testutil.Transport(func(r *http.Request) (*http.Response, error) {
		calls++
		if r.Method != http.MethodPut || r.URL.String() != freeagent.DefaultBaseURL+path || r.Body != nil {
			t.Fatalf("expected bodyless PUT %s, got %s %s", path, r.Method, r.URL)
		}
		return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader(body))}, nil
	})}}
}

func TestSetFilingStatus(t *testing.T) {
	for _, tc := range []struct {
		action       FilingStatus
		path, status string
	}{
		{MarkAsFiled, reportPath + "/mark_as_filed", "marked_as_filed"},
		{MarkAsUnfiled, reportPath + "/mark_as_unfiled", "unfiled"},
	} {
		t.Run(string(tc.action), func(t *testing.T) {
			body := `{"final_accounts_report":{"period_ends_on":"2024-12-31","filing_status":"` + tc.status + `"}}`
			c := mockFiling(t, tc.path, http.StatusOK, body)
			got, err := SetFilingStatus(t.Context(), c, "2024-12-31", tc.action)
			if err != nil || got != (Report{PeriodEndsOn: "2024-12-31", FilingStatus: tc.status}) {
				t.Fatalf("SetFilingStatus = %+v, %v", got, err)
			}
		})
	}
}

func TestSetFilingStatusErrors(t *testing.T) {
	const path = reportPath + "/mark_as_filed"
	for _, body := range []string{"", `{`, `{}`, `{"final_accounts_report":null}`} {
		c := mockFiling(t, path, http.StatusOK, body)
		if _, err := SetFilingStatus(t.Context(), c, "2024-12-31", MarkAsFiled); err == nil {
			t.Errorf("accepted invalid response %q", body)
		}
	}
	c := mockFiling(t, path, http.StatusForbidden, "")
	_, err := SetFilingStatus(t.Context(), c, "2024-12-31", MarkAsFiled)
	var apiErr *freeagent.APIError
	if !errors.As(err, &apiErr) || apiErr.StatusCode != http.StatusForbidden {
		t.Fatalf("expected API error 403, got %v", err)
	}
}

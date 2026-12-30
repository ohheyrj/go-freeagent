package tax

import (
	"errors"
	"io"
	"net/http"
	"reflect"
	"strings"
	"testing"

	"github.com/ohheyrj/go-freeagent"
	"github.com/ohheyrj/go-freeagent/internal/testutil"
)

const mtdPath = "/users/123/income_tax/mtd/2026-04-05"

func TestListIncomeTaxReturns(t *testing.T) {
	c := testutil.MockSingleGET(t, "/users/123/income_tax?page=1&per_page=100", `{"income_tax_returns":[
 {"url":"/users/123/income_tax/self_assessment/2025-04-05","period_starts_on":"2024-04-06","period_ends_on":"2025-04-05","total_tax_due":"-12.00"},
 {"url":"/users/123/income_tax/mtd/2026-04-05","estimated_total_tax_due":"0.00"},
 {"period_ends_on":"2027-04-05"}]}`)
	got, err := ListIncomeTaxReturns(t.Context(), c, "123")
	want := []IncomeTaxReturnSummary{
		{URL: "/users/123/income_tax/self_assessment/2025-04-05", PeriodStartsOn: "2024-04-06", PeriodEndsOn: "2025-04-05", TotalTaxDue: "-12.00"},
		{URL: mtdPath, EstimatedTotalTaxDue: "0.00"}, {PeriodEndsOn: "2027-04-05"},
	}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v, %v; want %+v", got, err, want)
	}
}

func TestListMTDIncomeTaxReturns(t *testing.T) {
	c := testutil.MockSingleGET(t, "/users/123/income_tax/mtd?page=1&per_page=100", `{"income_tax_returns":[{
 "period_ends_on":"2026-04-05","estimated_total_tax_due":"-10.50","quarterly_period_type":"calendar",
 "payments":[{"label":"Payment","due_on":"2027-01-31","amount_due":"-10.50"}],
 "submission_deadlines":[{"type":"q1_update","label":"Q1 update","accounting_period_starts_on":"2025-04-01",
 "accounting_period_ends_on":"2025-06-30","filing_starts_on":"2025-07-01","filing_due_on":"2025-08-05",
 "prepared_at":"2025-07-01T12:00:00Z","approved_at":"2025-07-02T12:00:00Z","status":"pending","status_label":"Processing"}]}]}`)
	got, err := ListMTDIncomeTaxReturns(t.Context(), c, "123")
	want := []MTDIncomeTaxReturn{{IncomeTaxReturnSummary: IncomeTaxReturnSummary{PeriodEndsOn: "2026-04-05", EstimatedTotalTaxDue: "-10.50"}, QuarterlyPeriodType: "calendar",
		Payments:            []MTDIncomeTaxPayment{{Label: "Payment", DueOn: "2027-01-31", AmountDue: "-10.50"}},
		SubmissionDeadlines: []MTDSubmissionDeadline{{Type: "q1_update", Label: "Q1 update", AccountingPeriodStartsOn: "2025-04-01", AccountingPeriodEndsOn: "2025-06-30", FilingStartsOn: "2025-07-01", FilingDueOn: "2025-08-05", PreparedAt: "2025-07-01T12:00:00Z", ApprovedAt: "2025-07-02T12:00:00Z", Status: "pending", StatusLabel: "Processing"}},
	}}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v, %v; want %+v", got, err, want)
	}
}

func TestGetMTDIncomeTaxReturn(t *testing.T) {
	c := testutil.MockSingleGET(t, mtdPath, `{"income_tax_return":{"total_tax_due":"123.40",
 "current_submission":{"status":"failed","status_label":"Failed","submitted_by_url":"/users/123","type":"update","label":"Q2","accounts_dated_to":"2025-10-05","error_type":"new_error","error_notice_type":"negative","error_title_html":"Failed","error_message_html":"<p>Retry</p>"},
 "current_approval":{"prepared_at":"2025-10-06T12:00:00Z","prepared_by_name":"A","prepared_by_url":"/users/1","approved_at":"2025-10-07T12:00:00Z","approved_by_name":"B","approved_by_url":"/users/2"},
 "current_calculation":{"type":"in_year","status":"errored","timestamp":"2025-10-08T12:00:00Z","error_count":1,"messages":[{"hmrc_reference":"E1","type":"error","text":"Invalid"}]}}}`)
	got, err := GetMTDIncomeTaxReturn(t.Context(), c, "123", "2026-04-05")
	want := MTDIncomeTaxReturn{IncomeTaxReturnSummary: IncomeTaxReturnSummary{TotalTaxDue: "123.40"},
		CurrentSubmission:  &MTDSubmission{Status: "failed", StatusLabel: "Failed", SubmittedByURL: "/users/123", Type: "update", Label: "Q2", AccountsDatedTo: "2025-10-05", ErrorType: "new_error", ErrorNoticeType: "negative", ErrorTitleHTML: "Failed", ErrorMessageHTML: "<p>Retry</p>"},
		CurrentApproval:    &MTDApproval{PreparedAt: "2025-10-06T12:00:00Z", PreparedByName: "A", PreparedByURL: "/users/1", ApprovedAt: "2025-10-07T12:00:00Z", ApprovedByName: "B", ApprovedByURL: "/users/2"},
		CurrentCalculation: &MTDCalculation{Type: "in_year", Status: "errored", Timestamp: "2025-10-08T12:00:00Z", ErrorCount: 1, Messages: []MTDCalculationMessage{{HMRCReference: "E1", Type: "error", Text: "Invalid"}}},
	}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v, %v; want %+v", got, err, want)
	}
}

func TestMTDIncomeTaxActions(t *testing.T) {
	for _, tc := range []struct {
		path              string
		payment           PaymentStatus
		filing            FilingStatus
		date, paid, filed string
	}{
		{"/payments/2027-01-31/mark_as_paid", MarkAsPaid, "", "2027-01-31", "marked_as_paid", "filed"},
		{"/payments/2027-01-31/mark_as_unpaid", MarkAsUnpaid, "", "2027-01-31", "unpaid", "filed"},
		{"/submissions/update/2025-10-05/mark_as_filed", "", MarkAsFiled, "2025-10-05", "unpaid", "marked_as_filed"},
		{"/submissions/update/2026-01-05/mark_as_unfiled", "", MarkAsUnfiled, "2026-01-05", "unpaid", "unfiled"},
	} {
		t.Run(tc.path, func(t *testing.T) {
			calls := 0
			c := &freeagent.Client{HTTPClient: &http.Client{Transport: testutil.Transport(func(r *http.Request) (*http.Response, error) {
				calls++
				if r.Method != http.MethodPut || r.URL.String() != freeagent.DefaultBaseURL+mtdPath+tc.path || r.Body != nil {
					t.Fatalf("unexpected request %s %s body=%v", r.Method, r.URL, r.Body)
				}
				body := `{"income_tax_return":{"period_ends_on":"2026-04-05","payments":[{"status":"` + tc.paid + `"}],"submission_deadlines":[{"status":"` + tc.filed + `"}],"current_calculation":{"total_income_tax_and_nics_due":"34.50"}}}`
				return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body))}, nil
			})}}
			var got MTDIncomeTaxReturn
			var err error
			if tc.payment != "" {
				got, err = SetMTDIncomeTaxPaymentStatus(t.Context(), c, "123", "2026-04-05", tc.date, tc.payment)
			} else {
				got, err = SetMTDIncomeTaxQuarterlyUpdateStatus(t.Context(), c, "123", "2026-04-05", tc.date, tc.filing)
			}
			want := MTDIncomeTaxReturn{IncomeTaxReturnSummary: IncomeTaxReturnSummary{PeriodEndsOn: "2026-04-05"}, Payments: []MTDIncomeTaxPayment{{Status: tc.paid}}, SubmissionDeadlines: []MTDSubmissionDeadline{{Status: tc.filed}}, CurrentCalculation: &MTDCalculation{TotalIncomeTaxAndNICsDue: "34.50"}}
			if calls != 1 || err != nil || !reflect.DeepEqual(got, want) {
				t.Fatalf("got %+v, %v (%d calls); want %+v", got, err, calls, want)
			}
		})
	}
}

func TestMTDValidation(t *testing.T) {
	c := testutil.NoRequests(t)
	ctx := t.Context()
	const period = "2026-04-05"
	check := func(_ any, err error) {
		t.Helper()
		if err == nil {
			t.Error("accepted invalid input")
		}
	}
	for _, id := range []string{"", "0", "../1"} {
		check(ListIncomeTaxReturns(ctx, c, id))
		check(ListMTDIncomeTaxReturns(ctx, c, id))
		check(GetMTDIncomeTaxReturn(ctx, c, id, period))
		check(SetMTDIncomeTaxPaymentStatus(ctx, c, id, period, "2027-01-31", MarkAsPaid))
		check(SetMTDIncomeTaxQuarterlyUpdateStatus(ctx, c, id, period, "2025-10-05", MarkAsFiled))
	}
	for _, date := range []string{"", "2026-02-30", "01/01/2026"} {
		check(GetMTDIncomeTaxReturn(ctx, c, "123", date))
		check(SetMTDIncomeTaxPaymentStatus(ctx, c, "123", date, "2027-01-31", MarkAsPaid))
		check(SetMTDIncomeTaxPaymentStatus(ctx, c, "123", period, date, MarkAsUnpaid))
		check(SetMTDIncomeTaxQuarterlyUpdateStatus(ctx, c, "123", date, "2025-10-05", MarkAsFiled))
		check(SetMTDIncomeTaxQuarterlyUpdateStatus(ctx, c, "123", period, date, MarkAsFiled))
		check(SetMTDIncomeTaxQuarterlyUpdateStatus(ctx, c, "123", period, date, MarkAsUnfiled))
	}
	check(SetMTDIncomeTaxPaymentStatus(ctx, c, "123", period, "2027-01-31", "paid"))
	check(SetMTDIncomeTaxQuarterlyUpdateStatus(ctx, c, "123", period, "2025-10-05", "filed"))
}

func TestMTDErrors(t *testing.T) {
	ctx := t.Context()
	const period = "2026-04-05"
	for _, tc := range []struct {
		name, method string
		code         int
		call         func(*freeagent.Client) error
	}{
		{"all", "GET", 403, func(c *freeagent.Client) error { _, err := ListIncomeTaxReturns(ctx, c, "123"); return err }},
		{"mtd", "GET", 403, func(c *freeagent.Client) error { _, err := ListMTDIncomeTaxReturns(ctx, c, "123"); return err }},
		{"detail", "GET", 404, func(c *freeagent.Client) error { _, err := GetMTDIncomeTaxReturn(ctx, c, "123", period); return err }},
		{"payment", "PUT", 400, func(c *freeagent.Client) error {
			_, err := SetMTDIncomeTaxPaymentStatus(ctx, c, "123", period, "2027-01-31", MarkAsPaid)
			return err
		}},
		{"quarter", "PUT", 422, func(c *freeagent.Client) error {
			_, err := SetMTDIncomeTaxQuarterlyUpdateStatus(ctx, c, "123", period, "2025-10-05", MarkAsUnfiled)
			return err
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, resp := range []struct {
				code int
				body string
			}{{tc.code, `{"errors":[]}`}, {200, `{"wrong":[]}`}, {200, `{`}} {
				c := &freeagent.Client{HTTPClient: &http.Client{Transport: testutil.Transport(func(*http.Request) (*http.Response, error) {
					return &http.Response{StatusCode: resp.code, Body: io.NopCloser(strings.NewReader(resp.body))}, nil
				})}}
				err := tc.call(c)
				if err == nil {
					t.Errorf("accepted HTTP %d %s", resp.code, resp.body)
				}
				var apiErr *freeagent.APIError
				if resp.code != 200 && (!errors.As(err, &apiErr) || apiErr.StatusCode != resp.code || apiErr.Method != tc.method) {
					t.Errorf("expected %s APIError %d, got %v", tc.method, resp.code, err)
				}
			}
		})
	}
}

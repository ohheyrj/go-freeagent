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

func TestVATStatus(t *testing.T) {
	const period, due = "2023-07-31", "2023-09-07"
	for _, tc := range []struct {
		path                    string
		filing                  FilingStatus
		payment                 PaymentStatus
		wantFiling, wantPayment string
	}{
		{path: "mark_as_filed", filing: MarkAsFiled, wantFiling: "marked_as_filed", wantPayment: "unpaid"},
		{path: "mark_as_unfiled", filing: MarkAsUnfiled, wantFiling: "unfiled", wantPayment: "unpaid"},
		{path: "payments/2023-09-07/mark_as_paid", payment: MarkAsPaid, wantFiling: "filed", wantPayment: "marked_as_paid"},
		{path: "payments/2023-09-07/mark_as_unpaid", payment: MarkAsUnpaid, wantFiling: "filed", wantPayment: "unpaid"},
	} {
		t.Run(tc.path, func(t *testing.T) {
			calls := 0
			c := &freeagent.Client{HTTPClient: &http.Client{Transport: testutil.Transport(func(r *http.Request) (*http.Response, error) {
				calls++
				want := freeagent.DefaultBaseURL + "/vat_returns/2023-07-31/" + tc.path
				if r.Method != http.MethodPut || r.URL.String() != want || r.Body != nil {
					t.Fatalf("got %s %s, body present: %t; want bodyless PUT %s", r.Method, r.URL, r.Body != nil, want)
				}
				body := `{"vat_return":{"period_ends_on":"2023-07-31","filing_status":"` + tc.wantFiling + `",
					"payments":[{"due_on":"2023-09-07","amount_due":"5450.91","status":"` + tc.wantPayment + `"}]}}`
				return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(body))}, nil
			})}}
			var got VATReturn
			var err error
			if tc.payment != "" {
				got, err = SetVATPaymentStatus(t.Context(), c, period, due, tc.payment)
			} else {
				got, err = SetVATFilingStatus(t.Context(), c, period, tc.filing)
			}
			want := VATReturn{PeriodEndsOn: period, FilingStatus: tc.wantFiling,
				Payments: []VATReturnPayment{{DueOn: due, AmountDue: "5450.91", Status: tc.wantPayment}},
			}
			if err != nil || calls != 1 || !reflect.DeepEqual(got, want) {
				t.Fatalf("got %+v, %v (%d requests), want %+v", got, err, calls, want)
			}
		})
	}
}

func TestVATStatusValidation(t *testing.T) {
	c := testutil.NoRequests(t)
	const period, due = "2023-07-31", "2023-09-07"
	for _, date := range []string{"", "2023-02-29", "31/07/2023"} {
		if _, err := SetVATPaymentStatus(t.Context(), c, period, date, MarkAsPaid); err == nil {
			t.Errorf("accepted payment date %q", date)
		}
		if _, err := SetVATFilingStatus(t.Context(), c, date, MarkAsFiled); err == nil {
			t.Errorf("accepted period end %q", date)
		}
	}
	if _, err := SetVATPaymentStatus(t.Context(), c, period, due, "mark_as_filed"); err == nil {
		t.Error("accepted filing action as payment")
	}
	if _, err := SetVATFilingStatus(t.Context(), c, period, "mark_as_paid"); err == nil {
		t.Error("accepted payment action as filing")
	}
}

func TestVATStatusErrors(t *testing.T) {
	for _, tc := range []struct {
		status int
		body   string
	}{
		{http.StatusOK, "{"}, {http.StatusOK, `{"self_assessment_return":{}}`},
		{http.StatusOK, `{"vat_return":null}`}, {http.StatusForbidden, ""},
	} {
		c := &freeagent.Client{HTTPClient: &http.Client{Transport: testutil.Transport(func(*http.Request) (*http.Response, error) {
			return &http.Response{StatusCode: tc.status, Body: io.NopCloser(strings.NewReader(tc.body))}, nil
		})}}
		_, err := SetVATFilingStatus(t.Context(), c, "2023-07-31", MarkAsFiled)
		if err == nil {
			t.Fatalf("accepted HTTP %d response %q", tc.status, tc.body)
		}
		var apiErr *freeagent.APIError
		if tc.status == http.StatusForbidden && (!errors.As(err, &apiErr) || apiErr.StatusCode != tc.status || apiErr.Method != http.MethodPut) {
			t.Errorf("expected HTTP 403 PUT APIError, got %v", err)
		}
	}
}

func TestListVATReturns(t *testing.T) {
	const fixture = `{"vat_returns":[{
		"url":"https://api.freeagent.com/v2/vat_returns/2023-07-31",
		"period_starts_on":"2023-05-01",
		"period_ends_on":"2023-07-31",
		"filing_due_on":"2023-09-07",
		"filing_status":"filed",
		"filed_at":"2023-10-10T10:32:49.000+00:00",
		"filed_reference":"00000000001",
		"payments":[{"label":"Payment Due","amount_due":"5450.91","due_on":"2023-09-07","status":"unpaid"}]
	},{
		"period_ends_on":"2023-10-31",
		"filing_status":"unfiled",
		"payments":[{"label":"Refund Due","amount_due":"-62.89","due_on":"2023-12-07"}]
	}]}`
	client := testutil.MockSingleGET(t, "/vat_returns?page=1&per_page=100", fixture)
	got, err := ListVATReturns(t.Context(), client)
	if err != nil {
		t.Fatal(err)
	}
	want := []VATReturn{
		{
			URL:            "https://api.freeagent.com/v2/vat_returns/2023-07-31",
			PeriodStartsOn: "2023-05-01",
			PeriodEndsOn:   "2023-07-31",
			FilingDueOn:    "2023-09-07",
			FilingStatus:   "filed",
			FiledAt:        "2023-10-10T10:32:49.000+00:00",
			FiledReference: "00000000001",
			Payments:       []VATReturnPayment{{Label: "Payment Due", AmountDue: "5450.91", DueOn: "2023-09-07", Status: "unpaid"}},
		},
		{
			PeriodEndsOn: "2023-10-31",
			FilingStatus: "unfiled",
			Payments:     []VATReturnPayment{{Label: "Refund Due", AmountDue: "-62.89", DueOn: "2023-12-07"}},
		},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestGetVATReturn(t *testing.T) {
	const fixture = `{"vat_return":{
		"period_ends_on":"2023-07-31",
		"breakdown":{
			"title":"VAT Return 01 May 23 to 31 Jul 23",
			"rows":[{"title":"VAT due on sales and other outputs","value":"9658.60","key":"vatDueSales","box_number":1}]
		}
	}}`
	client := testutil.MockSingleGET(t, "/vat_returns/2023-07-31", fixture)
	got, err := GetVATReturn(t.Context(), client, "2023-07-31")
	if err != nil {
		t.Fatal(err)
	}
	if got.PeriodEndsOn != "2023-07-31" {
		t.Errorf("got period end %q, want 2023-07-31", got.PeriodEndsOn)
	}
	want := &VATReturnBreakdown{
		Title: "VAT Return 01 May 23 to 31 Jul 23",
		Rows: []VATReturnBreakdownRow{{
			Title:     "VAT due on sales and other outputs",
			Value:     "9658.60",
			Key:       "vatDueSales",
			BoxNumber: 1,
		}},
	}
	if !reflect.DeepEqual(got.Breakdown, want) {
		t.Errorf("breakdown = %+v, want %+v", got.Breakdown, want)
	}
}

func TestGetVATReturnRejectsInvalidDate(t *testing.T) {
	client := testutil.NoRequests(t)

	for _, date := range []string{"", "2026-02-30", "30-02-2026"} {
		if _, err := GetVATReturn(t.Context(), client, date); err == nil {
			t.Errorf("GetVATReturn(%q) returned no error", date)
		}
	}
}

func TestGetVATReturnRejectsMalformedJSON(t *testing.T) {
	client := testutil.MockSingleGET(t, "/vat_returns/2024-04-05", "{")
	if _, err := GetVATReturn(t.Context(), client, "2024-04-05"); err == nil {
		t.Fatal("expected an error for malformed JSON")
	}
}

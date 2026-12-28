package tax

import (
	"errors"
	"io"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/ohheyrj/go-freeagent"
	"github.com/ohheyrj/go-freeagent/internal/testutil"
)

func TestCorpTaxStatus(t *testing.T) {
	const period = "2024-12-31"
	for _, tc := range []struct {
		action  string
		payment PaymentStatus
		filing  FilingStatus
		body    string
		want    CorpTaxReturn
	}{
		{action: "mark_as_paid", payment: MarkAsPaid, body: `{"corporation_tax_return":{"payment_status":"marked_as_paid"}}`, want: CorpTaxReturn{PaymentStatus: "marked_as_paid"}},
		{action: "mark_as_unpaid", payment: MarkAsUnpaid, body: `{"corporation_tax_return":{"payment_status":"unpaid"}}`, want: CorpTaxReturn{PaymentStatus: "unpaid"}},
		{action: "mark_as_filed", filing: MarkAsFiled, body: `{"corporation_tax_return":{"filing_status":"marked_as_filed"}}`, want: CorpTaxReturn{FilingStatus: "marked_as_filed"}},
		{action: "mark_as_unfiled", filing: MarkAsUnfiled, body: `{"corporation_tax_return":{"filing_status":"unfiled"}}`, want: CorpTaxReturn{FilingStatus: "unfiled"}},
	} {
		t.Run(tc.action, func(t *testing.T) {
			calls := 0
			c := &freeagent.Client{HTTPClient: &http.Client{Transport: testutil.Transport(func(r *http.Request) (*http.Response, error) {
				calls++
				want := freeagent.DefaultBaseURL + "/corporation_tax_returns/" + period + "/" + tc.action
				if r.Method != http.MethodPut || r.URL.String() != want || r.Body != nil {
					t.Fatalf("expected bodyless PUT %s, got %s %s", want, r.Method, r.URL)
				}
				return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(tc.body))}, nil
			})}}
			var got CorpTaxReturn
			var err error
			if tc.payment != "" {
				got, err = SetCorpTaxPaymentStatus(t.Context(), c, period, tc.payment)
			} else {
				got, err = SetCorpTaxFilingStatus(t.Context(), c, period, tc.filing)
			}
			if err != nil || got != tc.want || calls != 1 {
				t.Fatalf("got %+v, %v (%d requests), want %+v", got, err, calls, tc.want)
			}
		})
	}
}

func TestCorpTaxStatusValidation(t *testing.T) {
	c := testutil.NoRequests(t)
	if _, err := SetCorpTaxPaymentStatus(t.Context(), c, "2024-12-31", "mark_as_filed"); err == nil {
		t.Error("accepted filing action as payment")
	}
	if _, err := SetCorpTaxFilingStatus(t.Context(), c, "2024-12-31", "mark_as_paid"); err == nil {
		t.Error("accepted payment action as filing")
	}
	if _, err := SetCorpTaxPaymentStatus(t.Context(), c, "2024-02-30", MarkAsPaid); err == nil {
		t.Error("accepted invalid date")
	}
	if _, err := SetCorpTaxFilingStatus(t.Context(), c, "", MarkAsFiled); err == nil {
		t.Error("accepted missing date")
	}
}

func TestCorpTaxStatusErrors(t *testing.T) {
	for _, tc := range []struct {
		status int
		body   string
	}{
		{http.StatusOK, "{"}, {http.StatusOK, "{}"}, {http.StatusOK, `{"corporation_tax_return":null}`}, {http.StatusForbidden, ""},
	} {
		c := &freeagent.Client{HTTPClient: &http.Client{Transport: testutil.Transport(func(*http.Request) (*http.Response, error) {
			return &http.Response{StatusCode: tc.status, Body: io.NopCloser(strings.NewReader(tc.body))}, nil
		})}}
		_, err := SetCorpTaxFilingStatus(t.Context(), c, "2024-12-31", MarkAsFiled)
		if err == nil {
			t.Errorf("accepted HTTP %d body %q", tc.status, tc.body)
		}
		var apiErr *freeagent.APIError
		if tc.status == http.StatusForbidden && (!errors.As(err, &apiErr) || apiErr.StatusCode != tc.status) {
			t.Errorf("expected HTTP 403 APIError, got %v", err)
		}
	}
}

func TestCorpTaxReturns(t *testing.T) {
	const fixture = `{
		"url":"https://api.freeagent.com/v2/corporation_tax_returns/2023-12-31",
		"period_starts_on":"2023-01-01",
		"period_ends_on":"2023-12-31",
		"filing_due_on":"2024-12-31",
		"filing_status":"filed",
		"filed_at":"2024-09-10T10:30:00Z",
		"filed_reference":"00000000001",
		"amount_due":"2724.03",
		"payment_due_on":"2024-10-01",
		"payment_status":"unpaid"
	}`
	want := []CorpTaxReturn{{
		URL:            "https://api.freeagent.com/v2/corporation_tax_returns/2023-12-31",
		PeriodStartsOn: "2023-01-01",
		PeriodEndsOn:   "2023-12-31",
		FilingDueOn:    "2024-12-31",
		FilingStatus:   "filed",
		FiledAt:        "2024-09-10T10:30:00Z",
		FiledReference: "00000000001",
		AmountDue:      "2724.03",
		PaymentDueOn:   "2024-10-01",
		PaymentStatus:  "unpaid",
	}}

	t.Run("list", func(t *testing.T) {
		client := testutil.MockSingleGET(t, "/corporation_tax_returns?page=1&per_page=100", `{"corporation_tax_returns":[`+fixture+`]}`)
		got, err := ListCorpTaxReturns(t.Context(), client)
		if err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(got, want) {
			t.Errorf("got %+v; want %+v", got, want)
		}
	})

	t.Run("get", func(t *testing.T) {
		client := testutil.MockSingleGET(t, "/corporation_tax_returns/2023-12-31", `{"corporation_tax_return":`+fixture+`}`)
		got, err := GetCorpTaxReturn(t.Context(), client, "2023-12-31")
		if err != nil {
			t.Fatal(err)
		}
		if got != want[0] {
			t.Errorf("got %+v; want %+v", got, want[0])
		}
	})
}

func TestGetCorpTaxReturnRejectsInvalidDate(t *testing.T) {
	client := testutil.NoRequests(t)
	for _, date := range []string{"", "2026-02-30", "31-12-2023"} {
		if _, err := GetCorpTaxReturn(t.Context(), client, date); err == nil {
			t.Errorf("GetCorpTaxReturn(%q) returned no error", date)
		}
	}
}

func TestGetCorpTaxReturnRejectsMalformedJSON(t *testing.T) {
	client := testutil.MockSingleGET(t, "/corporation_tax_returns/2024-04-05", "{")
	if _, err := GetCorpTaxReturn(t.Context(), client, "2024-04-05"); err == nil {
		t.Fatal("expected an error for malformed JSON")
	}
}

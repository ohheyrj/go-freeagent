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

func TestSelfAssessmentStatus(t *testing.T) {
	const period = "2024-04-05"
	const due = "2024-01-31"
	for _, tc := range []struct {
		path                    string
		filing                  FilingStatus
		payment                 PaymentStatus
		wantFiling, wantPayment string
	}{
		{path: "mark_as_filed", filing: MarkAsFiled, wantFiling: "marked_as_filed", wantPayment: "unpaid"},
		{path: "mark_as_unfiled", filing: MarkAsUnfiled, wantFiling: "unfiled", wantPayment: "unpaid"},
		{path: "payments/2024-01-31/mark_as_paid", payment: MarkAsPaid, wantFiling: "filed", wantPayment: "marked_as_paid"},
		{path: "payments/2024-01-31/mark_as_unpaid", payment: MarkAsUnpaid, wantFiling: "filed", wantPayment: "unpaid"},
	} {
		t.Run(tc.path, func(t *testing.T) {
			calls := 0
			c := &freeagent.Client{HTTPClient: &http.Client{Transport: testutil.Transport(func(r *http.Request) (*http.Response, error) {
				calls++
				want := freeagent.DefaultBaseURL + "/users/119/self_assessment_returns/2024-04-05/" + tc.path
				if r.Method != http.MethodPut || r.URL.String() != want || r.Body != nil {
					t.Fatalf("got %s %s, body present: %t; want bodyless PUT %s", r.Method, r.URL, r.Body != nil, want)
				}
				body := `{"self_assessment_return":{"period_ends_on":"2024-04-05","filing_status":"` + tc.wantFiling + `",
					"payments":[{"due_on":"2024-01-31","amount_due":"3009.01","status":"` + tc.wantPayment + `"}]}}`
				return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(body))}, nil
			})}}
			var got SelfAssessmentReturn
			var err error
			if tc.payment != "" {
				got, err = SetSelfAssessmentPaymentStatus(t.Context(), c, "119", period, due, tc.payment)
			} else {
				got, err = SetSelfAssessmentFilingStatus(t.Context(), c, "119", period, tc.filing)
			}
			want := SelfAssessmentReturn{PeriodEndsOn: period, FilingStatus: tc.wantFiling,
				Payments: []SelfAssessmentPayment{{DueOn: due, AmountDue: "3009.01", Status: tc.wantPayment}},
			}
			if err != nil || calls != 1 || !reflect.DeepEqual(got, want) {
				t.Fatalf("got %+v, %v (%d requests), want %+v", got, err, calls, want)
			}
		})
	}
}

func TestSelfAssessmentStatusValidation(t *testing.T) {
	c := testutil.NoRequests(t)
	const period = "2024-04-05"
	for _, date := range []string{"", "2024-02-30", "31/01/2024"} {
		if _, err := SetSelfAssessmentPaymentStatus(t.Context(), c, "119", period, date, MarkAsPaid); err == nil {
			t.Errorf("accepted payment date %q", date)
		}
		if _, err := SetSelfAssessmentFilingStatus(t.Context(), c, "119", date, MarkAsFiled); err == nil {
			t.Errorf("accepted period end %q", date)
		}
	}
	if _, err := SetSelfAssessmentFilingStatus(t.Context(), c, "0", period, MarkAsFiled); err == nil {
		t.Error("accepted zero user ID")
	}
	if _, err := SetSelfAssessmentPaymentStatus(t.Context(), c, "119/1", period, "2024-01-31", MarkAsPaid); err == nil {
		t.Error("accepted invalid user ID")
	}
	if _, err := SetSelfAssessmentPaymentStatus(t.Context(), c, "119", period, "2024-01-31", "mark_as_filed"); err == nil {
		t.Error("accepted filing action as payment")
	}
	if _, err := SetSelfAssessmentFilingStatus(t.Context(), c, "119", period, "mark_as_paid"); err == nil {
		t.Error("accepted payment action as filing")
	}
}

func TestSelfAssessmentStatusErrors(t *testing.T) {
	for _, tc := range []struct {
		status int
		body   string
	}{
		{http.StatusOK, "{"}, {http.StatusOK, `{"corporation_tax_return":{}}`},
		{http.StatusOK, `{"self_assessment_return":null}`}, {http.StatusForbidden, ""},
	} {
		c := &freeagent.Client{HTTPClient: &http.Client{Transport: testutil.Transport(func(*http.Request) (*http.Response, error) {
			return &http.Response{StatusCode: tc.status, Body: io.NopCloser(strings.NewReader(tc.body))}, nil
		})}}
		_, err := SetSelfAssessmentPaymentStatus(t.Context(), c, "119", "2024-04-05", "2024-01-31", MarkAsPaid)
		if err == nil {
			t.Fatalf("accepted HTTP %d response %q", tc.status, tc.body)
		}
		var apiErr *freeagent.APIError
		if tc.status == http.StatusForbidden && (!errors.As(err, &apiErr) || apiErr.StatusCode != tc.status || apiErr.Method != http.MethodPut) {
			t.Errorf("expected HTTP 403 PUT APIError, got %v", err)
		}
	}
}

func TestSelfAssessmentReturns(t *testing.T) {
	const period = "2024-04-05"
	const endpoint = "/users/119/self_assessment_returns"
	const fixture = `{"period_ends_on":"2024-04-05","filing_status":"unfiled","payments":[
		{"label":"Payment on Account","amount_due":"3009.00","due_on":"2024-07-31","status":"unpaid"},
		{"label":"Balancing Payment","amount_due":"-6018.02","due_on":"2025-01-31"}
	]}`
	want := []SelfAssessmentReturn{{
		PeriodEndsOn: period,
		FilingStatus: "unfiled",
		Payments: []SelfAssessmentPayment{
			{Label: "Payment on Account", AmountDue: "3009.00", DueOn: "2024-07-31", Status: "unpaid"},
			{Label: "Balancing Payment", AmountDue: "-6018.02", DueOn: "2025-01-31"},
		},
	}}
	for _, tt := range []struct {
		name, path, body string
		list             bool
	}{
		{"list", endpoint + "?page=1&per_page=100", `{"self_assessment_returns":[` + fixture + `]}`, true},
		{"get", endpoint + "/" + period, `{"self_assessment_return":` + fixture + `}`, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			client := testutil.MockSingleGET(t, tt.path, tt.body)
			var got []SelfAssessmentReturn
			var err error
			if tt.list {
				got, err = ListSelfAssessmentReturns(t.Context(), client, "119")
			} else {
				var ret SelfAssessmentReturn
				ret, err = GetSelfAssessmentReturn(t.Context(), client, "119", period)
				got = []SelfAssessmentReturn{ret}
			}
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("got %+v, want %+v", got, want)
			}
		})
	}
}

func TestGetSelfAssessmentReturnRejectsInvalidDate(t *testing.T) {
	client := testutil.NoRequests(t)
	if _, err := GetSelfAssessmentReturn(t.Context(), client, "119", "2026-02-30"); err == nil {
		t.Error("expected an error for an invalid period-end date")
	}
}

func TestSelfAssessmentReturnsRejectInvalidUserID(t *testing.T) {
	client := testutil.NoRequests(t)
	for _, id := range []string{"", "0", "-1", "me", "119/returns", "18446744073709551616"} {
		if _, err := ListSelfAssessmentReturns(t.Context(), client, id); err == nil {
			t.Errorf("ListSelfAssessmentReturns accepted user ID %q", id)
		}
		if _, err := GetSelfAssessmentReturn(t.Context(), client, id, "2024-04-05"); err == nil {
			t.Errorf("GetSelfAssessmentReturn accepted user ID %q", id)
		}
	}
}

func TestGetSelfAssessmentReturnRejectsMalformedJSON(t *testing.T) {
	client := testutil.MockSingleGET(t, "/users/119/self_assessment_returns/2024-04-05", "{")
	if _, err := GetSelfAssessmentReturn(t.Context(), client, "119", "2024-04-05"); err == nil {
		t.Fatal("expected an error for malformed JSON")
	}
}

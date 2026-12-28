package invoices

import (
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/ohheyrj/go-freeagent"
	"github.com/ohheyrj/go-freeagent/internal/testutil"
)

func actionClient(t *testing.T, method, path, payload string, status int, body, location string) *freeagent.Client {
	t.Helper()
	calls := 0
	t.Cleanup(func() {
		if calls != 1 {
			t.Errorf("%s %s: got %d requests, want 1", method, path, calls)
		}
	})
	return &freeagent.Client{HTTPClient: &http.Client{Transport: testutil.Transport(func(r *http.Request) (*http.Response, error) {
		calls++
		if r.Method != method || r.URL.String() != freeagent.DefaultBaseURL+"/invoices"+path {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL)
		}
		var data []byte
		if r.Body != nil {
			defer r.Body.Close()
			var err error
			data, err = io.ReadAll(r.Body)
			if err != nil {
				t.Fatal(err)
			}
		}
		if strings.TrimSpace(string(data)) != payload {
			t.Fatalf("request body = %q, want %q", data, payload)
		}
		return &http.Response{StatusCode: status, Header: http.Header{"Location": {location}}, Body: io.NopCloser(strings.NewReader(body))}, nil
	})}}
}

func TestInvoiceActions(t *testing.T) {
	for _, tc := range []struct {
		name, method, path, payload string
		call                        func(*freeagent.Client) error
	}{
		{"sent", "PUT", "/7/transitions/mark_as_sent", "", func(c *freeagent.Client) error { return SetStatus(t.Context(), c, "7", MarkAsSent) }},
		{"scheduled", "PUT", "/7/transitions/mark_as_scheduled", "", func(c *freeagent.Client) error { return SetStatus(t.Context(), c, "7", MarkAsScheduled) }},
		{"draft", "PUT", "/7/transitions/mark_as_draft", "", func(c *freeagent.Client) error { return SetStatus(t.Context(), c, "7", MarkAsDraft) }},
		{"cancelled", "PUT", "/7/transitions/mark_as_cancelled", "", func(c *freeagent.Client) error { return SetStatus(t.Context(), c, "7", MarkAsCancelled) }},
		{"debit", "POST", "/7/direct_debit", "", func(c *freeagent.Client) error { return CollectByDirectDebit(t.Context(), c, "7") }},
		{"set text", "PUT", "/default_additional_text", `{"default_additional_text":"Pay now"}`, func(c *freeagent.Client) error { return SetDefaultAdditionalText(t.Context(), c, "Pay now") }},
		{"delete text", "DELETE", "/default_additional_text", "", func(c *freeagent.Client) error { return DeleteDefaultAdditionalText(t.Context(), c) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := tc.call(actionClient(t, tc.method, tc.path, tc.payload, 200, tc.payload, "")); err != nil {
				t.Fatal(err)
			}
			err := tc.call(actionClient(t, tc.method, tc.path, tc.payload, 422, "", ""))
			var apiErr *freeagent.APIError
			if !errors.As(err, &apiErr) || apiErr.StatusCode != 422 {
				t.Fatalf("expected API error 422, got %v", err)
			}
		})
	}
}

func TestInvoiceActionValidation(t *testing.T) {
	c := testutil.NoRequests(t)
	ctx := t.Context()
	if _, err := Duplicate(ctx, c, "bad"); err == nil {
		t.Error("accepted invalid duplicate ID")
	}
	if _, err := ConvertToCreditNote(ctx, c, "bad"); err == nil {
		t.Error("accepted invalid conversion ID")
	}
	if err := CollectByDirectDebit(ctx, c, "bad"); err == nil {
		t.Error("accepted invalid payment ID")
	}
	if err := SetStatus(ctx, c, "bad", MarkAsDraft); err == nil {
		t.Error("accepted invalid transition ID")
	}
	if err := SetStatus(ctx, c, "7", "unknown"); err == nil {
		t.Error("accepted invalid transition")
	}
}

func TestDuplicate(t *testing.T) {
	const path = "/7/duplicate"
	const url = freeagent.DefaultBaseURL + "/invoices/8"
	got, err := Duplicate(t.Context(), actionClient(t, "POST", path, "", 200, `{"invoice":{"url":"`+url+`","reference":"008"}}`, ""), "7")
	if err != nil || got.URL != url || got.Reference != "008" {
		t.Fatalf("duplicate: %+v, %v", got, err)
	}
	got, err = Duplicate(t.Context(), actionClient(t, "POST", path, "", 200, "", url), "7")
	if err != nil || got.URL != url {
		t.Fatalf("Location: %+v, %v", got, err)
	}
}

func TestConvertToCreditNote(t *testing.T) {
	const body = `{"credit_note":{"reference":"CN-1","total_value":"-12.00","credit_note_items":[{"position":1,"description":"Refund","price":"-10.00"}]}}`
	got, err := ConvertToCreditNote(t.Context(), actionClient(t, "PUT", "/7/transitions/convert_to_credit_note", "", 200, body, ""), "7")
	if err != nil || got.Reference != "CN-1" || got.TotalValue != "-12.00" || len(got.CreditNoteItems) != 1 || got.CreditNoteItems[0].Price != "-10.00" {
		t.Fatalf("conversion: %+v, %v", got, err)
	}
}

func TestInvoiceActionResponseErrors(t *testing.T) {
	for _, tc := range []struct {
		name, method, path string
		call               func(*freeagent.Client) error
	}{
		{"duplicate", "POST", "/7/duplicate", func(c *freeagent.Client) error { _, err := Duplicate(t.Context(), c, "7"); return err }},
		{"convert", "PUT", "/7/transitions/convert_to_credit_note", func(c *freeagent.Client) error { _, err := ConvertToCreditNote(t.Context(), c, "7"); return err }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, body := range []string{"", "{}", "{"} {
				if err := tc.call(actionClient(t, tc.method, tc.path, "", 200, body, "")); err == nil {
					t.Errorf("accepted response %q", body)
				}
			}
			err := tc.call(actionClient(t, tc.method, tc.path, "", 422, "", ""))
			var apiErr *freeagent.APIError
			if !errors.As(err, &apiErr) || apiErr.StatusCode != 422 {
				t.Fatalf("expected API error 422, got %v", err)
			}
		})
	}
}

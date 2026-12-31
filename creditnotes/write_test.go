package creditnotes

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

func TestCreditNoteUpdateFields(t *testing.T) {
	c := testutil.NoRequests(t)
	empty := new(json.Number)
	for _, opts := range []UpdateOptions{{DiscountPercent: empty}, {ExchangeRate: empty}} {
		if err := Update(t.Context(), c, "42", opts); err == nil {
			t.Errorf("accepted %+v", opts)
		}
	}
	for _, item := range []CreditNoteItemUpdate{
		{ID: 1, Price: empty}, {ID: 1, Quantity: empty}, {ID: 1, Position: empty},
		{ID: 1, SalesTaxRate: empty}, {ID: 1, SecondSalesTaxRate: empty},
		{ID: 1, Destroy: 1, Price: new(json.Number("0"))}, {ID: 1, Destroy: 1, Description: new("edit")},
		{Description: new("Note"), ItemType: new("Comment"), Price: empty},
	} {
		if err := Update(t.Context(), c, "42", UpdateOptions{CreditNoteItems: []CreditNoteItemUpdate{item}}); err == nil || !strings.Contains(err.Error(), "credit note item 1") {
			t.Errorf("item %+v: %v", item, err)
		}
	}
}

func mockWrite(t *testing.T, method, path, want string, status int, body, location string) *freeagent.Client {
	t.Helper()
	calls := 0
	t.Cleanup(func() {
		if calls != 1 {
			t.Errorf("%s %s: got %d requests, want 1", method, path, calls)
		}
	})
	return &freeagent.Client{HTTPClient: &http.Client{Transport: testutil.Transport(func(r *http.Request) (*http.Response, error) {
		calls++
		if r.Method != method || r.URL.String() != freeagent.DefaultBaseURL+"/credit_notes"+path {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL)
		}
		if want == "" {
			if r.Body != nil && r.Body != http.NoBody {
				t.Fatal("expected a bodyless request")
			}
		} else {
			if r.Body == nil {
				t.Fatal("missing request body")
			}
			defer r.Body.Close()
			var got, expected any
			if err := json.NewDecoder(r.Body).Decode(&got); err != nil {
				t.Fatal(err)
			}
			if err := json.Unmarshal([]byte(want), &expected); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, expected) {
				t.Fatalf("got %#v, want %s", got, want)
			}
		}
		h := make(http.Header)
		if location != "" {
			h.Set("Location", location)
		}
		return &http.Response{StatusCode: status, Header: h, Body: io.NopCloser(strings.NewReader(body))}, nil
	})}}
}

func TestCreate(t *testing.T) {
	const url = freeagent.DefaultBaseURL + "/credit_notes/42"
	opts := CreateOptions{ContactURL: "https://example.com/contacts/1", ProjectURL: "https://example.com/projects/2", DatedOn: "2026-01-01", DueOn: "2026-01-01", CreditNoteItems: []CreateItemOptions{{Description: "Refund", Quantity: "1", Price: "-10.00"}, {ItemType: "Comment", Description: "Thanks"}}}
	const payload = `{"credit_note":{"contact":"https://example.com/contacts/1","project":"https://example.com/projects/2","dated_on":"2026-01-01","due_on":"2026-01-01","payment_terms_in_days":0,"credit_note_items":[{"description":"Refund","quantity":1,"price":-10.00},{"item_type":"Comment","description":"Thanks"}]}}`
	for _, tc := range []struct{ name, body, location, reference string }{
		{"body", `{"credit_note":{"url":"` + url + `","reference":"001"}}`, "", "001"},
		{"location only", "", url, ""},
		{"location fallback", `{"credit_note":{"reference":"002"}}`, url, "002"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := Create(t.Context(), mockWrite(t, "POST", "", payload, 201, tc.body, tc.location), opts)
			if err != nil || got.URL != url || got.Reference != tc.reference {
				t.Fatalf("Create = %+v, %v", got, err)
			}
		})
	}
	for _, body := range []string{"", "{", `{"credit_note":null}`} {
		if _, err := Create(t.Context(), mockWrite(t, "POST", "", payload, 201, body, ""), opts); err == nil {
			t.Errorf("accepted %q", body)
		}
	}
	_, err := Create(t.Context(), mockWrite(t, "POST", "", payload, 422, "", ""), opts)
	checkAPIError(t, err)
}

func checkAPIError(t *testing.T, err error) {
	t.Helper()
	var apiErr *freeagent.APIError
	if !errors.As(err, &apiErr) || apiErr.StatusCode != 422 {
		t.Fatalf("want API error 422, got %v", err)
	}
}

func TestWrites(t *testing.T) {
	ctx := t.Context()
	for _, tc := range []struct {
		name, method, path, payload string
		call                        func(*freeagent.Client) error
	}{
		{"partial update", "PUT", "/42", `{"credit_note":{"comments":"","payment_terms_in_days":0,"omit_header":false}}`, func(c *freeagent.Client) error {
			return Update(ctx, c, "42", UpdateOptions{Comments: new(""), PaymentTermsInDays: new(0), OmitHeader: new(false)})
		}},
		{"change lines", "PUT", "/42", `{"credit_note":{"credit_note_items":[{"description":"Refund","price":-12},{"id":2,"quantity":0},{"id":3,"_destroy":1}]}}`, func(c *freeagent.Client) error {
			return Update(ctx, c, "42", UpdateOptions{CreditNoteItems: []CreditNoteItemUpdate{{Description: new("Refund"), Price: new(json.Number("-12"))}, {ID: 2, Quantity: new(json.Number("0"))}, {ID: 3, Destroy: 1}}})
		}},
		{"sent", "PUT", "/42/transitions/mark_as_sent", "", func(c *freeagent.Client) error { return SetStatus(ctx, c, "42", MarkAsSent) }},
		{"draft", "PUT", "/42/transitions/mark_as_draft", "", func(c *freeagent.Client) error { return SetStatus(ctx, c, "42", MarkAsDraft) }},
		{"template", "POST", "/42/send_email", `{"credit_note":{"email":{"use_template":true}}}`, func(c *freeagent.Client) error { return SendEmail(ctx, c, "42", EmailOptions{UseTemplate: true}) }},
		{"custom email", "POST", "/42/send_email", `{"credit_note":{"email":{"to":"a@example.com","from":"b@example.com","subject":"Credit","body":"Refund","email_to_sender":false,"attachments":[{"file_name":"a.csv","content_type":"text/csv","data":"AP8="}]}}}`, func(c *freeagent.Client) error {
			return SendEmail(ctx, c, "42", EmailOptions{To: "a@example.com", From: "b@example.com", Subject: "Credit", Body: "Refund", EmailToSender: new(false), Attachments: []EmailAttachment{{FileName: "a.csv", ContentType: "text/csv", Data: []byte{0, 255}}}})
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := tc.call(mockWrite(t, tc.method, tc.path, tc.payload, 200, "", "")); err != nil {
				t.Fatal(err)
			}
			checkAPIError(t, tc.call(mockWrite(t, tc.method, tc.path, tc.payload, 422, "", "")))
		})
	}
}

func TestInvalidWrites(t *testing.T) {
	c, ctx := testutil.NoRequests(t), t.Context()
	for name, err := range map[string]error{
		"status ID": SetStatus(ctx, c, "0", MarkAsSent), "transition": SetStatus(ctx, c, "42", "sent"),
		"update ID": Update(ctx, c, "bad", UpdateOptions{Comments: new("text")}), "email ID": SendEmail(ctx, c, "bad", EmailOptions{UseTemplate: true}),
	} {
		if err == nil {
			t.Errorf("accepted invalid %s", name)
		}
	}
	for _, tc := range []struct {
		name string
		opts CreateOptions
	}{
		{"blank contact", CreateOptions{ContactURL: " ", DatedOn: "2026-01-01"}},
		{"bad date", CreateOptions{ContactURL: "contact", DatedOn: "2026-02-30"}},
		{"missing price", CreateOptions{ContactURL: "contact", DatedOn: "2026-01-01", CreditNoteItems: []CreateItemOptions{{Description: "Refund"}}}},
		{"stock without item", CreateOptions{ContactURL: "contact", DatedOn: "2026-01-01", CreditNoteItems: []CreateItemOptions{{Description: "Stock", ItemType: "Stock", Price: "-5"}}}},
	} {
		if _, err := Create(ctx, c, tc.opts); err == nil {
			t.Errorf("accepted %s", tc.name)
		}
	}
	for _, opts := range []UpdateOptions{{}, {CreditNoteItems: []CreditNoteItemUpdate{}}, {ContactURL: new(" ")}, {PaymentTermsInDays: new(-1)}, {DueOn: new("invalid")}, {DatedOn: new("")}} {
		if err := Update(ctx, c, "42", opts); err == nil {
			t.Errorf("accepted update %+v", opts)
		}
	}
	for _, item := range []CreditNoteItemUpdate{{}, {ID: -1}, {Destroy: 1}, {ID: 1, Destroy: 2}, {ID: 1, Description: new(" ")}, {Description: new("No price")}} {
		if err := Update(ctx, c, "42", UpdateOptions{CreditNoteItems: []CreditNoteItemUpdate{item}}); err == nil {
			t.Errorf("accepted line %+v", item)
		}
	}
	for i, opts := range []EmailOptions{{}, {To: "a", From: "b", Subject: "c", Body: " "}, {UseTemplate: true, Attachments: []EmailAttachment{{}}}, {UseTemplate: true, Attachments: []EmailAttachment{{FileName: "a", ContentType: "text/plain", Data: make([]byte, 5_000_001)}}}} {
		if err := SendEmail(ctx, c, "42", opts); err == nil {
			t.Errorf("accepted invalid email case %d", i)
		}
	}
}

package invoices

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

func TestInvoiceWrites(t *testing.T) {
	empty, zero, off := "", 0, false
	desc, price := "Work", "10.00"
	for _, tc := range []struct {
		name, method, path, want string
		call                     func(*freeagent.Client) error
	}{
		{"update", "PUT", "/invoices/7", `{"invoice":{"comments":"","payment_terms_in_days":0,"send_reminder_emails":false,"invoice_items":[{"description":"Work","price":"10.00"},{"id":2,"price":"10.00"},{"id":3,"_destroy":1}]}}`, func(c *freeagent.Client) error {
			return Update(t.Context(), c, "7", UpdateOptions{Comments: &empty, PaymentTermsInDays: &zero, SendReminderEmails: &off, InvoiceItems: []InvoiceItemUpdate{{Description: &desc, Price: &price}, {ID: 2, Price: &price}, {ID: 3, Destroy: 1}}})
		}},
		{"template", "POST", "/invoices/7/send_email", `{"invoice":{"email":{"use_template":true}}}`, func(c *freeagent.Client) error {
			return SendEmail(t.Context(), c, "7", EmailOptions{UseTemplate: true})
		}},
		{"custom", "POST", "/invoices/7/send_email", `{"invoice":{"email":{"to":"a@example.com","from":"b@example.com","subject":"Bill","body":"Please pay","email_to_sender":false,"attach_expense_receipts":true,"attachments":[{"file_name":"a.txt","content_type":"text/plain","data":"aGk="}]}}}`, func(c *freeagent.Client) error {
			return SendEmail(t.Context(), c, "7", EmailOptions{To: "a@example.com", From: "b@example.com", Subject: "Bill", Body: "Please pay", EmailToSender: &off, AttachExpenseReceipts: true, Attachments: []EmailAttachment{{FileName: "a.txt", ContentType: "text/plain", Data: []byte("hi")}}})
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, status := range []int{200, 422} {
				calls := 0
				c := &freeagent.Client{HTTPClient: &http.Client{Transport: testutil.Transport(func(r *http.Request) (*http.Response, error) {
					calls++
					if r.Method != tc.method || r.URL.String() != freeagent.DefaultBaseURL+tc.path {
						t.Fatalf("unexpected %s %s", r.Method, r.URL)
					}
					var got, want any
					if err := json.NewDecoder(r.Body).Decode(&got); err != nil {
						t.Fatal(err)
					}
					if err := json.Unmarshal([]byte(tc.want), &want); err != nil {
						t.Fatal(err)
					}
					if !reflect.DeepEqual(got, want) {
						t.Fatalf("got %#v, want %s", got, tc.want)
					}
					return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader(""))}, nil
				})}}
				err := tc.call(c)
				var apiErr *freeagent.APIError
				if calls != 1 || (status == 200 && err != nil) || (status == 422 && !errors.As(err, &apiErr)) {
					t.Fatalf("status %d: calls=%d, err=%v", status, calls, err)
				}
			}
		})
	}
}

func TestInvalidInvoiceWrites(t *testing.T) {
	c := testutil.NoRequests(t)
	bad, neg := "", -1
	if err := Update(t.Context(), c, "bad", UpdateOptions{Comments: &bad}); err == nil {
		t.Error("accepted invalid update ID")
	}
	if err := SendEmail(t.Context(), c, "bad", EmailOptions{UseTemplate: true}); err == nil {
		t.Error("accepted invalid email ID")
	}
	for i, opts := range []UpdateOptions{{}, {Contact: &bad}, {DatedOn: &bad}, {DueOn: &bad}, {PaymentTermsInDays: &neg}, {InvoiceItems: []InvoiceItemUpdate{{Destroy: 1}}}, {InvoiceItems: []InvoiceItemUpdate{{ID: 1, Destroy: 2}}}, {InvoiceItems: []InvoiceItemUpdate{{}}}} {
		if err := Update(t.Context(), c, "7", opts); err == nil {
			t.Errorf("accepted invalid update %d", i)
		}
	}
	for i, opts := range []EmailOptions{{}, {UseTemplate: true, Attachments: []EmailAttachment{{}}}, {UseTemplate: true, Attachments: []EmailAttachment{{FileName: "a", ContentType: "text/plain", Data: make([]byte, 5_000_001)}}}} {
		if err := SendEmail(t.Context(), c, "7", opts); err == nil {
			t.Errorf("accepted invalid email %d", i)
		}
	}
}

package estimates

import (
	"net/http"
	"testing"

	"github.com/ohheyrj/go-freeagent"
	"github.com/ohheyrj/go-freeagent/internal/testutil"
)

func TestSetStatus(t *testing.T) {
	for status, path := range map[Status]string{
		MarkAsSent:     "mark_as_sent",
		MarkAsDraft:    "mark_as_draft",
		MarkAsApproved: "mark_as_approved",
		MarkAsRejected: "mark_as_rejected",
	} {
		// FreeAgent documents no body; one that appears anyway is ignored.
		for _, body := range []string{"", `{"estimate":{}}`} {
			c := mock(t, http.MethodPut, "/estimates/42/transitions/"+path, "", http.StatusOK, "", body)
			if err := SetStatus(t.Context(), c, "42", status); err != nil {
				t.Errorf("%s: %v", status, err)
			}
		}
	}
	for _, status := range []Status{"", "Sent", "convert_to_invoice", "../42"} {
		checkError(t, SetStatus(t.Context(), testutil.NoRequests(t), "42", status), "invalid estimate status")
	}
	for _, id := range invalidIDs {
		checkError(t, SetStatus(t.Context(), testutil.NoRequests(t), id, MarkAsSent), "invalid estimate ID")
	}
	checkForbidden(t, http.MethodPut, func(c *freeagent.Client) error { return SetStatus(t.Context(), c, "42", MarkAsSent) })
}

func TestConvertToInvoice(t *testing.T) {
	const path = "/estimates/42/transitions/convert_to_invoice"
	const invoice = freeagent.DefaultBaseURL + "/invoices/7"
	c := mock(t, http.MethodPut, path, "", http.StatusOK, "", `{"estimate":{"status":"Invoiced","invoice":"`+invoice+`"}}`)
	got, err := ConvertToInvoice(t.Context(), c, "42")
	if err != nil || got.Status != "Invoiced" || got.InvoiceURL != invoice {
		t.Errorf("got %+v, %v", got, err)
	}
	for _, body := range []string{
		"", "{", "{}", `{"estimate":null}`, `{"estimate":{}}`,
		`{"estimate":{"status":"Invoiced"}}`,
		`{"estimate":{"status":"Approved","invoice":"` + invoice + `"}}`,
	} {
		_, err := ConvertToInvoice(t.Context(), mock(t, http.MethodPut, path, "", http.StatusOK, "", body), "42")
		checkError(t, err, "check FreeAgent before retrying")
	}
	for _, id := range invalidIDs {
		_, err := ConvertToInvoice(t.Context(), testutil.NoRequests(t), id)
		checkError(t, err, "invalid estimate ID")
	}
	checkForbidden(t, http.MethodPut, func(c *freeagent.Client) error {
		_, err := ConvertToInvoice(t.Context(), c, "42")
		return err
	})
}

func TestSendEmail(t *testing.T) {
	csv := EmailAttachment{FileName: "testFile.csv", ContentType: "text/csv", Data: []byte("abc")}
	for _, tc := range []struct {
		name, payload string
		opts          EmailOptions
	}{
		{"template", `{"use_template":true}`, EmailOptions{UseTemplate: true}},
		{"template with attachment", `{"use_template":true,"attachments":[{"file_name":"testFile.csv","content_type":"text/csv","data":"YWJj"}]}`,
			EmailOptions{UseTemplate: true, Attachments: []EmailAttachment{csv}}},
		{"custom", `{"to":"a@example.com","from":"Jo <jo@example.com>","subject":"Quote","body":"Hello","email_to_sender":false}`,
			EmailOptions{To: "a@example.com", From: "Jo <jo@example.com>", Subject: "Quote", Body: "Hello", EmailToSender: new(false)}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := mock(t, http.MethodPost, "/estimates/42/send_email", `{"estimate":{"email":`+tc.payload+`}}`, http.StatusOK, "", "")
			if err := SendEmail(t.Context(), c, "42", tc.opts); err != nil {
				t.Error(err)
			}
		})
	}
}

func TestSendEmailErrors(t *testing.T) {
	complete := EmailOptions{To: "a@example.com", From: "jo@example.com", Subject: "Quote", Body: "Hello"}
	for name, change := range map[string]func(*EmailOptions){
		"to":      func(o *EmailOptions) { o.To = "" },
		"from":    func(o *EmailOptions) { o.From = " " },
		"subject": func(o *EmailOptions) { o.Subject = "" },
		"body":    func(o *EmailOptions) { o.Body = "" },
		"attachment only": func(o *EmailOptions) {
			*o = EmailOptions{Attachments: []EmailAttachment{{ContentType: "text/csv", FileName: "x", Data: []byte("x")}}}
		},
	} {
		t.Run(name, func(t *testing.T) {
			opts := complete
			change(&opts)
			checkError(t, SendEmail(t.Context(), testutil.NoRequests(t), "42", opts), "requires to, from, subject and body")
		})
	}
	for want, attachment := range map[string]EmailAttachment{
		"content_type": {Data: []byte("x"), FileName: "x"},
		"data":         {ContentType: "text/csv", FileName: "x"},
		"5 MB":         {ContentType: "text/csv", FileName: "x", Data: make([]byte, maxEmailAttachmentSize+1)},
		"file_name":    {ContentType: "text/csv", Data: make([]byte, maxEmailAttachmentSize)},
	} {
		opts := EmailOptions{UseTemplate: true, Attachments: []EmailAttachment{attachment}}
		checkError(t, SendEmail(t.Context(), testutil.NoRequests(t), "42", opts), want)
	}
	opts := EmailOptions{UseTemplate: true}
	for _, id := range invalidIDs {
		checkError(t, SendEmail(t.Context(), testutil.NoRequests(t), id, opts), "invalid estimate ID")
	}
	checkForbidden(t, http.MethodPost, func(c *freeagent.Client) error { return SendEmail(t.Context(), c, "42", opts) })
}

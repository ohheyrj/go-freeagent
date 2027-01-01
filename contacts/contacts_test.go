package contacts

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

func TestGetExtendedFields(t *testing.T) {
	for _, count := range []string{"3", `"3"`} {
		c := testutil.MockSingleGET(t, "/contacts/23", `{"contact":{
			"active_projects_count":`+count+`,"direct_debit_mandate_state":"active",
			"created_at":"2024-01-01T00:00:00Z","updated_at":"2024-02-01T00:00:00Z",
			"email":"sam@example.org","billing_email":"billing@example.org",
			"phone_number":"01234","mobile":"07000","address1":"1 Street","address2":"Floor 2",
			"address3":"Suite A","town":"York","region":"Yorkshire","postcode":"YO1","country":"UK",
			"uses_contact_invoice_sequence":true,"contact_name_on_invoices":true,
						"uses_contact_level_email_settings":true,"emails_invoices_automatically":true,
						"emails_payment_reminders":true,"emails_thank_you_notes":true,
			"charge_sales_tax":"Auto","sales_tax_registration_number":"GB123","status":"Hidden",
			"default_payment_terms_in_days":30,"locale":"en","is_cis_subcontractor":true,
			"cis_deduction_rate":"cis_standard","unique_tax_reference":"0123456789",
			"subcontractor_verification_number":"V0123456789AB","account_balance":"-100.00"
		}}`)
		got, err := Get(t.Context(), c, "23")
		if err != nil {
			t.Fatal(err)
		}
		want := Contact{
			ActiveProjectsCount: "3", DirectDebitMandateState: "active",
			CreatedAt: "2024-01-01T00:00:00Z", UpdatedAt: "2024-02-01T00:00:00Z",
			Email: "sam@example.org", BillingEmail: "billing@example.org", PhoneNumber: "01234", Mobile: "07000",
			Address1: "1 Street", Address2: "Floor 2", Address3: "Suite A", Town: "York", Region: "Yorkshire", Postcode: "YO1", Country: "UK",
			UsesContactInvoiceSequence: true, ContactNameOnInvoices: true, ChargeSalesTax: SalesTaxAuto,
			UsesContactLevelEmailSettings: true, EmailsInvoicesAutomatically: true,
			EmailsPaymentReminders: true, EmailsThankYouNotes: true,
			SalesTaxRegistrationNumber: "GB123", Status: StatusHidden, DefaultPaymentTermsInDays: 30, Locale: "en",
			IsCISSubcontractor: true, CISDeductionRate: CISStandard, UniqueTaxReference: "0123456789",
			SubcontractorVerificationNumber: "V0123456789AB", AccountBalance: "-100.00",
		}
		if got != want {
			t.Errorf("count %s: got %+v, want %+v", count, got, want)
		}
	}
}

func TestGet(t *testing.T) {
	const fixture = `{
		"contact": {
			"url": "https://api.freeagent.com/v2/contacts/23",
			"organisation_name": "Acme Ltd",
			"first_name": "Sam",
			"last_name": "Taylor"
		}
	}`

	client := testutil.MockSingleGET(t, "/contacts/23", fixture)
	got, err := Get(t.Context(), client, "23")
	if err != nil {
		t.Fatal(err)
	}
	want := Contact{
		URL:              "https://api.freeagent.com/v2/contacts/23",
		OrganisationName: "Acme Ltd",
		FirstName:        "Sam",
		LastName:         "Taylor",
	}
	if got != want {
		t.Errorf("contact = %+v, want %+v", got, want)
	}
}

func TestGetRejectsInvalidID(t *testing.T) {
	client := testutil.NoRequests(t)
	for _, id := range []string{"", "0", "-1", freeagent.DefaultBaseURL + "/contacts/23"} {
		if _, err := Get(t.Context(), client, id); err == nil {
			t.Errorf("Get(%q) returned no error", id)
		}
	}
}

func TestListPaginates(t *testing.T) {
	pages := []struct {
		number string
		body   string
	}{
		{"1", `{"contacts":[{"organisation_name":"Acme Ltd"}]}`},
		{"2", `{"contacts":[{"organisation_name":"Northwind Ltd"}]}`},
	}

	calls := 0
	client := &freeagent.Client{HTTPClient: &http.Client{
		Transport: testutil.Transport(func(req *http.Request) (*http.Response, error) {
			if calls >= len(pages) {
				t.Fatalf("unexpected extra request: %s", req.URL)
			}
			page := pages[calls]
			calls++

			query := req.URL.Query()
			endpoint, _, _ := strings.Cut(req.URL.String(), "?")
			if req.Method != http.MethodGet || endpoint != freeagent.DefaultBaseURL+"/contacts" ||
				query.Get("view") != "all" || query.Get("page") != page.number {
				t.Errorf("request = %s %s, want GET /contacts with view=all and page=%s",
					req.Method, req.URL, page.number)
			}

			return &http.Response{
				StatusCode: http.StatusOK,
				Header:     http.Header{"X-Total-Count": {"101"}},
				Body:       io.NopCloser(strings.NewReader(page.body)),
			}, nil
		}),
	}}

	got, err := List(t.Context(), client, ListOptions{View: "all"})
	if err != nil {
		t.Fatal(err)
	}
	if calls != 2 || len(got) != 2 ||
		got[0].OrganisationName != "Acme Ltd" ||
		got[1].OrganisationName != "Northwind Ltd" {
		t.Fatalf("made %d requests and got %+v; want one contact from each of two pages", calls, got)
	}
}

func TestListDefaultView(t *testing.T) {
	client := testutil.MockSingleGET(t, "/contacts?page=1&per_page=100", `{"contacts":[]}`)
	got, err := List(t.Context(), client, ListOptions{})
	if err != nil || len(got) != 0 {
		t.Fatalf("got %v, %v; want no contacts and no error", got, err)
	}
}

func TestListRejectsInvalidView(t *testing.T) {
	if _, err := List(t.Context(), testutil.NoRequests(t), ListOptions{View: "unknown"}); err == nil {
		t.Fatal("expected an error for invalid view")
	}
}

func TestGetRejectsMalformedJSON(t *testing.T) {
	client := testutil.MockSingleGET(t, "/contacts/23", "{")
	if _, err := Get(t.Context(), client, "23"); err == nil {
		t.Fatal("expected an error for malformed JSON")
	}
}

func TestContactID(t *testing.T) {
	for _, raw := range []string{"/contacts/23", "https://api.freeagent.com/v2/contacts/23/?source=list#details"} {
		if id, err := (Contact{URL: raw}).ID(); err != nil || id != "23" {
			t.Errorf("ID for %q = %q, %v; want 23 and no error", raw, id, err)
		}
	}
	for _, raw := range []string{"", "/contacts/", "/contacts/0", "/contacts/-1", "/contacts/abc", "/contacts/%zz", "/contacts/18446744073709551616"} {
		if id, err := (Contact{URL: raw}).ID(); err == nil || id != "" {
			t.Errorf("ID for %q = %q, %v; want empty ID and error", raw, id, err)
		}
	}
}

func mockContactWrite(t *testing.T, method, path string, fields map[string]any, status int, body, location string) *freeagent.Client {
	t.Helper()
	calls := 0
	t.Cleanup(func() {
		if calls != 1 {
			t.Errorf("made %d requests, want 1", calls)
		}
	})
	return &freeagent.Client{HTTPClient: &http.Client{Transport: testutil.Transport(func(r *http.Request) (*http.Response, error) {
		calls++
		if r.Method != method || r.URL.String() != freeagent.DefaultBaseURL+path || r.Body == nil {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL)
		}
		var got map[string]map[string]any
		if err := json.NewDecoder(r.Body).Decode(&got); err != nil {
			t.Fatal(err)
		}
		if want := map[string]map[string]any{"contact": fields}; !reflect.DeepEqual(got, want) {
			t.Errorf("payload = %v, want %v", got, want)
		}
		header := make(http.Header)
		if location != "" {
			header.Set("Location", location)
		}
		return &http.Response{StatusCode: status, Header: header, Body: io.NopCloser(strings.NewReader(body))}, nil
	})}}
}

func TestCreate(t *testing.T) {
	yes, no, zero := true, false, 0
	c := mockContactWrite(t, http.MethodPost, "/contacts", map[string]any{
		"first_name": "Sam", "last_name": "Taylor", "charge_sales_tax": "Never", "is_cis_subcontractor": true,
		"cis_deduction_rate": "cis_gross", "uses_contact_invoice_sequence": false, "default_payment_terms_in_days": float64(0),
	}, http.StatusCreated, `{"contact":{"url":"/contacts/23","first_name":"Sam","last_name":"Taylor","status":"Active"}}`, "")
	got, err := Create(t.Context(), c, CreateOptions{
		FirstName: "Sam", LastName: "Taylor", ChargeSalesTax: SalesTaxNever, IsCISSubcontractor: &yes,
		CISDeductionRate: CISGross, UsesContactInvoiceSequence: &no, DefaultPaymentTermsInDays: &zero,
	})
	if err != nil || got != (Contact{URL: "/contacts/23", FirstName: "Sam", LastName: "Taylor", Status: StatusActive}) {
		t.Fatalf("created contact: %+v, %v", got, err)
	}
}

func TestCreateOrganisationResponses(t *testing.T) {
	for _, tc := range []struct{ name, body, location string }{
		{"location only", "", "https://api.freeagent.com/v2/contacts/23"},
		{"missing contact", "{}", ""},
		{"null contact", `{"contact":null}`, ""},
		{"malformed JSON", "{", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := mockContactWrite(t, http.MethodPost, "/contacts", map[string]any{"organisation_name": "Acme"}, http.StatusCreated, tc.body, tc.location)
			got, err := Create(t.Context(), c, CreateOptions{OrganisationName: "Acme"})
			if tc.location == "" {
				if err == nil {
					t.Error("accepted invalid creation response")
				}
				return
			}
			if err != nil || got != (Contact{URL: tc.location}) {
				t.Errorf("Location fallback: %+v, %v", got, err)
			}
		})
	}
}

func TestUpdate(t *testing.T) {
	blank, disabled, days, status := "", false, 0, StatusHidden
	c := mockContactWrite(t, http.MethodPut, "/contacts/23", map[string]any{
		"billing_email": "", "contact_name_on_invoices": false, "default_payment_terms_in_days": float64(0), "status": "Hidden",
	}, http.StatusOK, "", "")
	err := Update(t.Context(), c, "23", UpdateOptions{BillingEmail: &blank, ContactNameOnInvoices: &disabled, DefaultPaymentTermsInDays: &days, Status: &status})
	if err != nil {
		t.Fatal(err)
	}
}

func TestInvalidWritesMakeNoRequests(t *testing.T) {
	c := testutil.NoRequests(t)
	if _, err := Create(t.Context(), c, CreateOptions{}); err == nil {
		t.Error("accepted unnamed contact")
	}
	if err := Update(t.Context(), c, "23", UpdateOptions{}); err == nil {
		t.Error("accepted empty update")
	}
	name := "Sam"
	if err := Update(t.Context(), c, "23/1", UpdateOptions{FirstName: &name}); err == nil {
		t.Error("accepted invalid ID")
	}
}

func TestWriteAPIErrors(t *testing.T) {
	name := "Acme"
	fields := map[string]any{"organisation_name": name}
	for _, method := range []string{http.MethodPost, http.MethodPut} {
		var err error
		if method == http.MethodPost {
			c := mockContactWrite(t, method, "/contacts", fields, http.StatusForbidden, "", "")
			_, err = Create(t.Context(), c, CreateOptions{OrganisationName: name})
		} else {
			c := mockContactWrite(t, method, "/contacts/23", fields, http.StatusForbidden, "", "")
			err = Update(t.Context(), c, "23", UpdateOptions{OrganisationName: &name})
		}
		var apiErr *freeagent.APIError
		if !errors.As(err, &apiErr) || apiErr.StatusCode != http.StatusForbidden || apiErr.Method != method {
			t.Errorf("%s: expected HTTP 403 APIError, got %v", method, err)
		}
	}
}

func TestDelete(t *testing.T) {
	testutil.CheckDelete(t, Delete, "contact ID", "42", "/contacts/42")
}

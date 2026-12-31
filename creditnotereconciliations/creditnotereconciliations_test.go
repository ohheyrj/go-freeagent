package creditnotereconciliations

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"reflect"
	"strings"
	"testing"

	"github.com/ohheyrj/go-freeagent"
	"github.com/ohheyrj/go-freeagent/internal/testutil"
)

const (
	path    = "/credit_note_reconciliations"
	invoice = "https://api.freeagent.com/v2/invoices/1"
	note    = "https://api.freeagent.com/v2/credit_notes/2"
	item    = `{"url":"https://api.freeagent.com/v2/credit_note_reconciliations/42","invoice":"` + invoice + `","credit_note":"` + note + `","gross_value":"100.00","exchange_rate":1.25,"currency":"GBP","dated_on":"2020-06-29","created_at":"2020-06-29T10:00:00Z","updated_at":"2020-06-30T11:00:00Z"}`
)

func TestList(t *testing.T) {
	calls := 0
	c := &freeagent.Client{HTTPClient: &http.Client{Transport: testutil.Transport(func(r *http.Request) (*http.Response, error) {
		calls++
		want := fmt.Sprintf(path+"?from_date=2020-06-01&page=%d&per_page=100&to_date=2020-06-30&updated_since=2020-06-01T09%%3A00%%3A00%%2B01%%3A00", calls)
		if calls > 2 || r.Method != "GET" || r.URL.String() != freeagent.DefaultBaseURL+want {
			t.Fatalf("unexpected request %s %s", r.Method, r.URL)
		}
		body := fmt.Sprintf(`{"credit_note_reconciliations":[{"gross_value":%d}]}`, calls)
		return &http.Response{StatusCode: 200, Header: http.Header{"X-Total-Count": {"101"}}, Body: io.NopCloser(strings.NewReader(body))}, nil
	})}}
	got, err := List(t.Context(), c, ListOptions{FromDate: "2020-06-01", ToDate: "2020-06-30", UpdatedSince: "2020-06-01T09:00:00+01:00"})
	if err != nil || len(got) != 2 || got[0].GrossValue != "1" || got[1].GrossValue != "2" {
		t.Fatalf("List = %+v, %v", got, err)
	}
	c = testutil.MockSingleGET(t, path+"?page=1&per_page=100", `{"credit_note_reconciliations":[]}`)
	if got, err := List(t.Context(), c, ListOptions{}); err != nil || len(got) != 0 {
		t.Fatalf("empty List = %v, %v", got, err)
	}
}

func TestGet(t *testing.T) {
	want := CreditNoteReconciliation{URL: freeagent.DefaultBaseURL + path + "/42", InvoiceURL: invoice, CreditNoteURL: note, GrossValue: "100.00", ExchangeRate: "1.25", Currency: "GBP", DatedOn: "2020-06-29", CreatedAt: "2020-06-29T10:00:00Z", UpdatedAt: "2020-06-30T11:00:00Z"}
	for _, k := range []string{"credit_note_reconciliation", "credit_note_reconciliations"} {
		c := testutil.MockSingleGET(t, path+"/42", `{"`+k+`":`+item+`}`)
		if got, err := Get(t.Context(), c, "42"); err != nil || got != want {
			t.Fatalf("%s: Get = %+v, %v", k, got, err)
		}
	}
}

func TestReadErrors(t *testing.T) {
	testutil.CheckGETErrors(t, func(ctx context.Context, c *freeagent.Client) ([]CreditNoteReconciliation, error) {
		return List(ctx, c, ListOptions{})
	}, path+"?page=1&per_page=100", "credit_note_reconciliations")
	testutil.CheckGETByIDErrors(t, Get, path, "credit_note_reconciliation")
	for _, body := range []string{`{"credit_note_reconciliations":null}`, `{"credit_note_reconciliations":[]}`, `{"credit_note_reconciliation":{"gross_value":"oops"}}`} {
		if _, err := Get(t.Context(), testutil.MockSingleGET(t, path+"/42", body), "42"); err == nil {
			t.Errorf("accepted %s", body)
		}
	}
	for _, opts := range []ListOptions{{FromDate: "2021-02-29"}, {ToDate: "bad"}} {
		if _, err := List(t.Context(), testutil.NoRequests(t), opts); err == nil {
			t.Errorf("accepted %+v", opts)
		}
	}
}

func TestDelete(t *testing.T) {
	testutil.CheckDelete(t, Delete, "credit note reconciliation", "42", path+"/42")
}

func mockWrite(t *testing.T, method, suffix, want string, status int, body, location string) *freeagent.Client {
	t.Helper()
	calls := 0
	t.Cleanup(func() {
		if calls != 1 {
			t.Errorf("got %d requests, want one", calls)
		}
	})
	return &freeagent.Client{HTTPClient: &http.Client{Transport: testutil.Transport(func(r *http.Request) (*http.Response, error) {
		calls++
		if r.Method != method || r.URL.String() != freeagent.DefaultBaseURL+path+suffix || r.Body == nil {
			t.Fatalf("unexpected request %s %s", r.Method, r.URL)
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
			t.Fatalf("payload %#v, want %s", got, want)
		}
		return &http.Response{StatusCode: status, Header: http.Header{"Location": {location}}, Body: io.NopCloser(strings.NewReader(body))}, nil
	})}}
}

const minimal = `{"credit_note_reconciliation":{"gross_value":100,"invoice":"` + invoice + `","credit_note":"` + note + `"}}`
const full = `{"credit_note_reconciliation":{"gross_value":100,"invoice":"` + invoice + `","credit_note":"` + note + `","dated_on":"2020-06-29","currency":"GBP","exchange_rate":1.25}}`

func TestCreateAndUpdate(t *testing.T) {
	opts := CreateOptions{InvoiceURL: invoice, CreditNoteURL: note, GrossValue: "100", Currency: "GBP", ExchangeRate: "1.25", DatedOn: "2020-06-29"}
	location := freeagent.DefaultBaseURL + path + "/43"
	c := mockWrite(t, "POST", "", full, 201, `{"credit_note_reconciliation":`+item+`}`, location)
	got, err := Create(t.Context(), c, opts)
	if err != nil || got.URL != freeagent.DefaultBaseURL+path+"/42" || got.GrossValue != "100.00" {
		t.Fatalf("Create = %+v, %v", got, err)
	}
	c = mockWrite(t, "POST", "", minimal, 201, "", location)
	got, err = Create(t.Context(), c, CreateOptions{InvoiceURL: invoice, CreditNoteURL: note, GrossValue: "100"})
	if err != nil || got != (CreditNoteReconciliation{URL: location}) {
		t.Fatalf("Location-only Create = %+v, %v", got, err)
	}
	c = mockWrite(t, "PUT", "/42", full, 200, "", "")
	if err := Update(t.Context(), c, "42", UpdateOptions{InvoiceURL: &opts.InvoiceURL, CreditNoteURL: &opts.CreditNoteURL, GrossValue: &opts.GrossValue, Currency: &opts.Currency, DatedOn: &opts.DatedOn, ExchangeRate: &opts.ExchangeRate}); err != nil {
		t.Fatal(err)
	}
	zero := json.Number("0")
	c = mockWrite(t, "PUT", "/42", `{"credit_note_reconciliation":{"gross_value":0}}`, 200, "", "")
	if err := Update(t.Context(), c, "42", UpdateOptions{GrossValue: &zero}); err != nil {
		t.Fatal(err)
	}
}

func TestWriteErrors(t *testing.T) {
	opts := CreateOptions{InvoiceURL: invoice, CreditNoteURL: note, GrossValue: "100"}
	for _, body := range []string{"", "{", "{}", `{"credit_note_reconciliation":null}`} {
		if _, err := Create(t.Context(), mockWrite(t, "POST", "", minimal, 201, body, ""), opts); err == nil {
			t.Errorf("accepted %q", body)
		}
	}
	_, err := Create(t.Context(), mockWrite(t, "POST", "", minimal, 422, "", ""), opts)
	var apiErr *freeagent.APIError
	if !errors.As(err, &apiErr) || apiErr.StatusCode != 422 {
		t.Errorf("Create error: %v", err)
	}
	c := mockWrite(t, "PUT", "/42", `{"credit_note_reconciliation":{"gross_value":100}}`, 403, "", "")
	err = Update(t.Context(), c, "42", UpdateOptions{GrossValue: &opts.GrossValue})
	if !errors.As(err, &apiErr) || apiErr.StatusCode != 403 {
		t.Errorf("Update error: %v", err)
	}
}

func TestWriteValidation(t *testing.T) {
	c := testutil.NoRequests(t)
	for _, opts := range []CreateOptions{{InvoiceURL: invoice, CreditNoteURL: note}, {GrossValue: "1", CreditNoteURL: note, InvoiceURL: " "}, {GrossValue: "1", InvoiceURL: invoice}, {GrossValue: "1", InvoiceURL: invoice, CreditNoteURL: note, DatedOn: "bad"}} {
		if _, err := Create(t.Context(), c, opts); err == nil {
			t.Errorf("accepted %+v", opts)
		}
	}
	blank := " "
	empty := json.Number("")
	for _, opts := range []UpdateOptions{{}, {InvoiceURL: &blank}, {CreditNoteURL: &blank}, {GrossValue: &empty}, {ExchangeRate: &empty}, {DatedOn: &blank}} {
		if err := Update(t.Context(), c, "42", opts); err == nil {
			t.Errorf("accepted %+v", opts)
		}
	}
	currency := "GBP"
	for _, id := range []string{"", "-1", "1/2", "1?x=y"} {
		if err := Update(t.Context(), c, id, UpdateOptions{Currency: &currency}); err == nil {
			t.Errorf("accepted id %q", id)
		}
	}
}

func TestCreditNoteReconciliationID(t *testing.T) {
	const base = "https://example.com/v2/credit_note_reconciliations/"
	got, err := (CreditNoteReconciliation{URL: base + "42"}).ID()
	if err != nil || got != "42" {
		t.Fatalf("ID() = %q, %v; want 42, nil", got, err)
	}
	if _, err := (CreditNoteReconciliation{URL: base + "invalid"}).ID(); err == nil {
		t.Error("ID() accepted a nonnumeric ID")
	}
}

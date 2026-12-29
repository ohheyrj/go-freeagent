package bank

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"reflect"
	"testing"

	"github.com/ohheyrj/go-freeagent"
	"github.com/ohheyrj/go-freeagent/internal/testutil"
)

func statementClient(t *testing.T, status int, check func(*http.Request)) *freeagent.Client {
	t.Helper()
	const base = "https://sandbox.example.test/v2"
	want := base + "/bank_transactions/statement?bank_account=" + url.QueryEscape(base+"/bank_accounts/17")
	calls := 0
	t.Cleanup(func() {
		if calls != 1 {
			t.Errorf("got %d requests, want 1", calls)
		}
	})
	h := &http.Client{Transport: testutil.Transport(func(r *http.Request) (*http.Response, error) {
		calls++
		if r.Method != http.MethodPost || r.URL.String() != want || r.Header.Get("Authorization") != "Bearer access" || r.Body == nil {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL)
		}
		defer r.Body.Close()
		if check != nil {
			check(r)
		}
		return &http.Response{StatusCode: status, Body: http.NoBody}, nil
	})}
	c, err := freeagent.NewClient(freeagent.Config{AccessToken: "access", BaseURL: base, HTTPClient: h})
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestUploadStatement(t *testing.T) {
	rows := []StatementTransaction{
		{DatedOn: "2026-04-06", Description: "Supplies", Amount: "-42.50", FITID: "0001", TransactionType: TransactionDebit},
		{DatedOn: "2026-04-06"},
	}
	c := statementClient(t, http.StatusOK, func(r *http.Request) {
		if got := r.Header.Get("Content-Type"); got != "application/json" {
			t.Fatalf("content type = %q", got)
		}
		dec := json.NewDecoder(r.Body)
		dec.UseNumber()
		var got map[string][]map[string]any
		if err := dec.Decode(&got); err != nil {
			t.Fatal(err)
		}
		want := map[string][]map[string]any{"statement": {
			{"dated_on": "2026-04-06", "description": "Supplies", "amount": json.Number("-42.50"), "fitid": "0001", "transaction_type": "DEBIT"},
			{"dated_on": "2026-04-06"},
		}}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("statement = %#v, want %#v", got, want)
		}
	})
	if err := UploadStatement(t.Context(), c, "17", rows); err != nil {
		t.Fatal(err)
	}
}

func TestUploadStatementFile(t *testing.T) {
	data := []byte("OFXHEADER:100\r\n\x00\xff")
	c := statementClient(t, http.StatusOK, func(r *http.Request) {
		reader, err := r.MultipartReader()
		if err != nil {
			t.Fatal(err)
		}
		part, err := reader.NextPart()
		if err != nil {
			t.Fatal(err)
		}
		got, err := io.ReadAll(part)
		if err != nil || !bytes.Equal(got, data) || part.FormName() != "statement" || part.FileName() != "April.ofx" {
			t.Fatalf("unexpected file part: %v, %v", part.Header, err)
		}
		if _, err := reader.NextPart(); err != io.EOF {
			t.Fatalf("expected end of form, got %v", err)
		}
	})
	if err := UploadStatementFile(t.Context(), c, "17", "April.ofx", data); err != nil {
		t.Fatal(err)
	}
}

func TestStatementErrors(t *testing.T) {
	ctx := t.Context()
	rows := []StatementTransaction{{DatedOn: "2026-04-06"}}
	for _, err := range []error{
		UploadStatement(ctx, statementClient(t, 406, nil), "17", rows),
		UploadStatementFile(ctx, statementClient(t, 406, nil), "17", "a.qif", []byte("test")),
	} {
		var apiErr *freeagent.APIError
		if !errors.As(err, &apiErr) || apiErr.StatusCode != 406 {
			t.Errorf("expected API error 406, got %v", err)
		}
	}
	c := testutil.NoRequests(t)
	for name, err := range map[string]error{
		"account":      UploadStatement(ctx, c, "0", rows),
		"file account": UploadStatementFile(ctx, c, "bad", "a.csv", []byte("test")),
		"empty rows":   UploadStatement(ctx, c, "17", nil),
		"bad date":     UploadStatement(ctx, c, "17", []StatementTransaction{rows[0], {DatedOn: "2026-02-29"}}),
		"type":         UploadStatement(ctx, c, "17", []StatementTransaction{{DatedOn: "2026-04-06", TransactionType: "invalid"}}),
		"amount":       UploadStatement(ctx, c, "17", []StatementTransaction{{DatedOn: "2026-04-06", Amount: "invalid"}}),
		"empty file":   UploadStatementFile(ctx, c, "17", "a.csv", nil),
		"filename":     UploadStatementFile(ctx, c, "17", "", []byte("test")),
	} {
		if err == nil {
			t.Errorf("accepted invalid %s", name)
		}
	}
}

package creditnotes

import (
	"testing"

	"github.com/ohheyrj/go-freeagent/internal/testutil"
)

func TestGet(t *testing.T) {
	c := testutil.MockSingleGET(t, "/credit_notes/42", `{"credit_note":{"reference":"001","refunded_value":"-10.00","credit_note_items":[{"price":"-10.00","quantity":"1.0"}]}}`)
	got, err := Get(t.Context(), c, "42")
	if err != nil || got.Reference != "001" || got.RefundedValue != "-10.00" || len(got.CreditNoteItems) != 1 || got.CreditNoteItems[0].Price != "-10.00" {
		t.Fatalf("Get returned %+v, %v", got, err)
	}
	testutil.CheckGETByIDErrors(t, Get, "/credit_notes", "credit_note")
}

func TestDelete(t *testing.T) {
	testutil.CheckDelete(t, Delete, "credit note ID", "42", "/credit_notes/42")
}

func TestGetPDF(t *testing.T) {
	c := testutil.MockSingleGET(t, "/credit_notes/42/pdf", `{"pdf":{"content":"JVBERi0xLjQKAP8="}}`)
	got, err := GetPDF(t.Context(), c, "42")
	if err != nil || string(got) != "%PDF-1.4\n\x00\xff" {
		t.Fatalf("GetPDF returned %q, %v", got, err)
	}
}

func TestList(t *testing.T) {
	const path = "/credit_notes?page=1&per_page=100"
	for _, tc := range []struct {
		opts  ListOptions
		query string
	}{
		{ListOptions{}, ""},
		{ListOptions{View: "all"}, ""},
		{ListOptions{View: "refunded", Sort: "created_at"}, "&sort=created_at&view=refunded"},
		{ListOptions{Sort: "-created_at"}, "&sort=-created_at"},
		{ListOptions{Sort: "updated_at"}, "&sort=updated_at"},
		{ListOptions{View: "last_12_months", Sort: "-updated_at", UpdatedSince: "2026-01-01T12:00:00+01:00"}, "&sort=-updated_at&updated_since=2026-01-01T12%3A00%3A00%2B01%3A00&view=last_12_months"},
	} {
		c := testutil.MockSingleGET(t, path+tc.query, `{"credit_notes":[{"reference":"001"}]}`)
		got, err := List(t.Context(), c, tc.opts)
		if err != nil || len(got) != 1 || got[0].Reference != "001" {
			t.Fatalf("List(%+v) = %+v, %v", tc.opts, got, err)
		}
	}
}

func TestListInvalidOptions(t *testing.T) {
	for _, opts := range []ListOptions{{View: "paid"}, {View: "last_0_months"}, {View: "last_01_months"}, {Sort: "dated_on"}} {
		if _, err := List(t.Context(), testutil.NoRequests(t), opts); err == nil {
			t.Errorf("accepted %+v", opts)
		}
	}
}

func TestCreditNoteID(t *testing.T) {
	const base = "https://example.com/v2/credit_notes/"
	got, err := (CreditNote{URL: base + "42"}).ID()
	if err != nil || got != "42" {
		t.Fatalf("ID() = %q, %v; want 42, nil", got, err)
	}
	if _, err := (CreditNote{URL: base + "invalid"}).ID(); err == nil {
		t.Error("ID() accepted a nonnumeric ID")
	}
}

func TestCreditNoteItemID(t *testing.T) {
	const base = "https://example.com/v2/credit_note_items/"
	got, err := (CreditNoteItem{URL: base + "42"}).ID()
	if err != nil || got != "42" {
		t.Fatalf("ID() = %q, %v; want 42, nil", got, err)
	}
	if _, err := (CreditNoteItem{URL: base + "invalid"}).ID(); err == nil {
		t.Error("ID() accepted a nonnumeric ID")
	}
}

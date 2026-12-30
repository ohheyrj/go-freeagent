// Package creditnotereconciliations manages amounts applied from credit notes to invoices.
// See https://dev.freeagent.com/docs/credit_note_reconciliations.
package creditnotereconciliations

import "encoding/json"

// CreditNoteReconciliation records an amount reconciled between a credit note and an invoice.
type CreditNoteReconciliation struct {
	URL           string      `json:"url"`
	GrossValue    json.Number `json:"gross_value"`
	DatedOn       string      `json:"dated_on"`
	ExchangeRate  json.Number `json:"exchange_rate"`
	Currency      string      `json:"currency"`
	InvoiceURL    string      `json:"invoice"`
	CreditNoteURL string      `json:"credit_note"`
	CreatedAt     string      `json:"created_at"`
	UpdatedAt     string      `json:"updated_at"`
}

// ListOptions filters reconciliations. Empty fields omit the corresponding filters.
type ListOptions struct {
	// UpdatedSince is an ISO 8601 timestamp.
	UpdatedSince string
	// FromDate and ToDate are calendar dates in YYYY-MM-DD format.
	FromDate string
	ToDate   string
}

// CreateOptions requires a gross value and the invoice and credit note resource URLs.
// DatedOn, if supplied, is a YYYY-MM-DD date.
type CreateOptions struct {
	GrossValue   json.Number `json:"gross_value"`
	Invoice      string      `json:"invoice"`
	CreditNote   string      `json:"credit_note"`
	DatedOn      string      `json:"dated_on,omitempty"`
	ExchangeRate json.Number `json:"exchange_rate,omitempty"`
	Currency     string      `json:"currency,omitempty"`
}

// UpdateOptions changes only non-nil fields. Invoice and CreditNote are resource URLs.
type UpdateOptions struct {
	GrossValue   *json.Number `json:"gross_value,omitempty"`
	Invoice      *string      `json:"invoice,omitempty"`
	CreditNote   *string      `json:"credit_note,omitempty"`
	DatedOn      *string      `json:"dated_on,omitempty"`
	ExchangeRate *json.Number `json:"exchange_rate,omitempty"`
	Currency     *string      `json:"currency,omitempty"`
}

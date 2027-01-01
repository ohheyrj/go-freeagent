package creditnotereconciliations

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/ohheyrj/go-freeagent"
	"github.com/ohheyrj/go-freeagent/internal/create"
	"github.com/ohheyrj/go-freeagent/internal/endpoint"
	"github.com/ohheyrj/go-freeagent/internal/resource"
	"github.com/ohheyrj/go-freeagent/internal/response"
	"github.com/ohheyrj/go-freeagent/internal/validate"
)

const (
	name       = "credit note reconciliation"
	key        = "credit_note_reconciliation"
	collection = "credit_note_reconciliations"
)

// List returns all pages of credit note reconciliations matching opts.
func List(ctx context.Context, c *freeagent.Client, opts ListOptions) ([]CreditNoteReconciliation, error) {
	q := url.Values{}
	if opts.UpdatedSince != "" {
		q.Set("updated_since", opts.UpdatedSince)
	}
	for field, date := range map[string]string{"from_date": opts.FromDate, "to_date": opts.ToDate} {
		if date != "" {
			if err := validate.Date(field, date); err != nil {
				return nil, err
			}
			q.Set(field, date)
		}
	}
	path := endpoint.CreditNoteReconciliations
	if len(q) > 0 {
		path += "?" + q.Encode()
	}
	return freeagent.Paginate[CreditNoteReconciliation](ctx, c, path, collection)
}

// Get fetches one credit note reconciliation by internal numeric ID.
func Get(ctx context.Context, c *freeagent.Client, id string) (CreditNoteReconciliation, error) {
	if err := validate.ID(name, id); err != nil {
		return CreditNoteReconciliation{}, err
	}
	_, body, err := c.DoRequest(ctx, http.MethodGet, endpoint.CreditNoteReconciliations+"/"+id, nil)
	if err != nil {
		return CreditNoteReconciliation{}, err
	}
	// The documented single GET uses a plural key, unlike the create response.
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(body, &fields); err != nil {
		return CreditNoteReconciliation{}, fmt.Errorf("decode credit note reconciliation: %w", err)
	}
	if _, ok := fields[key]; ok {
		return response.Decode[CreditNoteReconciliation](body, key)
	}
	return response.Decode[CreditNoteReconciliation](body, collection)
}

// Create returns the saved reconciliation, or just its URL for a Location-only response.
// Both documents must already be marked as sent. FreeAgent rejects drafts with
// HTTP 422; Create does not change either document's status.
func Create(ctx context.Context, c *freeagent.Client, opts CreateOptions) (CreditNoteReconciliation, error) {
	fields := UpdateOptions{GrossValue: &opts.GrossValue, InvoiceURL: &opts.InvoiceURL, CreditNoteURL: &opts.CreditNoteURL, ExchangeRate: nil}
	if opts.DatedOn != "" {
		fields.DatedOn = &opts.DatedOn
	}
	if err := fields.validate(); err != nil {
		return CreditNoteReconciliation{}, err
	}
	return create.Post[CreditNoteReconciliation](ctx, c, endpoint.CreditNoteReconciliations, key, map[string]CreateOptions{key: opts})
}

// Update changes the supplied fields of a reconciliation by internal numeric ID.
func Update(ctx context.Context, c *freeagent.Client, id string, opts UpdateOptions) error {
	if err := validate.ID(name, id); err != nil {
		return err
	}
	if err := opts.validate(); err != nil {
		return err
	}
	if err := c.APIRequest(ctx, http.MethodPut, endpoint.CreditNoteReconciliations+"/"+id, map[string]UpdateOptions{key: opts}, nil); err != nil {
		return fmt.Errorf("update credit note reconciliation: %w", err)
	}
	return nil
}

func (opts UpdateOptions) validate() error {
	if opts == (UpdateOptions{}) {
		return fmt.Errorf("at least one credit note reconciliation field is required")
	}
	if err := validate.OptionalDecimal("gross_value", opts.GrossValue); err != nil {
		return err
	}
	if opts.InvoiceURL != nil && strings.TrimSpace(*opts.InvoiceURL) == "" {
		return fmt.Errorf("invoice is required")
	}
	if opts.CreditNoteURL != nil && strings.TrimSpace(*opts.CreditNoteURL) == "" {
		return fmt.Errorf("credit_note is required")
	}
	if err := validate.OptionalDecimal("exchange_rate", opts.ExchangeRate); err != nil {
		return err
	}
	if opts.DatedOn != nil {
		return validate.Date("dated_on", *opts.DatedOn)
	}
	return nil
}

// Delete removes a credit note reconciliation by internal numeric ID.
func Delete(ctx context.Context, c *freeagent.Client, id string) error {
	return resource.Delete(ctx, c, name, endpoint.CreditNoteReconciliations, id)
}

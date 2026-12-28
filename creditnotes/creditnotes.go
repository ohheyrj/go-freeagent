package creditnotes

import (
	"context"
	"fmt"
	"net/http"
	"net/url"

	"github.com/ohheyrj/go-freeagent"
	"github.com/ohheyrj/go-freeagent/internal/create"
	"github.com/ohheyrj/go-freeagent/internal/endpoint"
	"github.com/ohheyrj/go-freeagent/internal/resource"
	"github.com/ohheyrj/go-freeagent/internal/response"
	"github.com/ohheyrj/go-freeagent/internal/validate"
)

// List returns all pages of credit notes matching opts.
func List(ctx context.Context, c *freeagent.Client, opts ListOptions) ([]CreditNote, error) {
	query := url.Values{}

	switch opts.View {
	case "", "all":
		// Use FreeAgent's default view.
	case "recent_open_or_overdue", "open", "overdue", "open_or_overdue", "draft", "refunded":
		query.Set("view", opts.View)
	default:
		if !validate.IsLastMonthsView(opts.View) {
			return nil, fmt.Errorf("invalid credit note view %q", opts.View)
		}
		query.Set("view", opts.View)
	}

	switch opts.Sort {
	case "":
		// Use FreeAgent's default ordering.
	case "created_at", "-created_at", "updated_at", "-updated_at":
		query.Set("sort", opts.Sort)
	default:
		return nil, fmt.Errorf("invalid credit note sort %q", opts.Sort)
	}
	if opts.UpdatedSince != "" {
		query.Set("updated_since", opts.UpdatedSince)
	}

	path := endpoint.CreditNotes
	if len(query) > 0 {
		path += "?" + query.Encode()
	}
	return freeagent.Paginate[CreditNote](ctx, c, path, "credit_notes")
}

// Get fetches a credit note and its lines by internal numeric ID, not reference.
func Get(ctx context.Context, c *freeagent.Client, creditNoteID string) (CreditNote, error) {
	if err := validate.ID("credit note", creditNoteID); err != nil {
		return CreditNote{}, err
	}

	return response.Get[CreditNote](ctx, c, endpoint.CreditNotes+"/"+creditNoteID, "credit_note")
}

// GetPDF returns the raw PDF bytes for a credit note by internal numeric ID.
func GetPDF(ctx context.Context, c *freeagent.Client, creditNoteID string) ([]byte, error) {
	return response.GetPDF(ctx, c, "credit note", endpoint.CreditNotes, creditNoteID)
}

// Create returns the saved credit note, or just its URL for a Location-only response.
func Create(ctx context.Context, c *freeagent.Client, opts CreateOptions) (CreditNote, error) {
	if err := validateCreate(opts); err != nil {
		return CreditNote{}, err
	}
	payload := map[string]CreateOptions{"credit_note": opts}
	return create.Post[CreditNote](ctx, c, endpoint.CreditNotes, "credit_note", payload)
}

// Update changes only the supplied fields and line items of a credit note.
func Update(ctx context.Context, c *freeagent.Client, creditNoteID string, opts UpdateOptions) error {
	if err := validate.ID("credit note", creditNoteID); err != nil {
		return err
	}
	if err := validateUpdate(opts); err != nil {
		return err
	}
	payload := map[string]UpdateOptions{"credit_note": opts}
	if err := c.APIRequest(ctx, http.MethodPut, endpoint.CreditNotes+"/"+creditNoteID, payload, nil); err != nil {
		return fmt.Errorf("update credit note: %w", err)
	}
	return nil
}

// SendEmail asks FreeAgent to email the credit note to the recipient.
func SendEmail(ctx context.Context, c *freeagent.Client, creditNoteID string, opts EmailOptions) error {
	if err := validate.ID("credit note", creditNoteID); err != nil {
		return err
	}
	if err := validateEmail(opts); err != nil {
		return err
	}
	payload := map[string]map[string]EmailOptions{"credit_note": {"email": opts}}
	path := endpoint.CreditNotes + "/" + creditNoteID + "/send_email"
	if err := c.APIRequest(ctx, http.MethodPost, path, payload, nil); err != nil {
		return fmt.Errorf("email credit note: %w", err)
	}
	return nil
}

// SetStatus marks a credit note as sent or draft without sending email.
func SetStatus(ctx context.Context, c *freeagent.Client, creditNoteID string, status CreditNoteStatus) error {
	if err := validate.ID("credit note", creditNoteID); err != nil {
		return err
	}
	if status != MarkAsSent && status != MarkAsDraft {
		return fmt.Errorf("invalid credit note status %q", status)
	}
	path := endpoint.CreditNotes + "/" + creditNoteID + "/transitions/" + string(status)
	if err := c.APIRequest(ctx, http.MethodPut, path, nil, nil); err != nil {
		return fmt.Errorf("set credit note status (%s): %w", status, err)
	}
	return nil
}

// Delete removes a credit note by internal numeric ID.
func Delete(ctx context.Context, c *freeagent.Client, creditNoteID string) error {
	return resource.Delete(ctx, c, "credit note", endpoint.CreditNotes, creditNoteID)
}

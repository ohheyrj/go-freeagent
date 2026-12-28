package estimates

import (
	"context"
	"fmt"
	"net/http"

	"github.com/ohheyrj/go-freeagent"
	"github.com/ohheyrj/go-freeagent/internal/endpoint"
	"github.com/ohheyrj/go-freeagent/internal/response"
	"github.com/ohheyrj/go-freeagent/internal/validate"
)

// SetStatus marks an estimate as sent, draft, approved or rejected by its
// internal numeric ID. To email an estimate, use SendEmail. FreeAgent documents
// no response body, so call Get to read the updated estimate.
func SetStatus(ctx context.Context, c *freeagent.Client, estimateID string, status Status) error {
	switch status {
	case MarkAsSent, MarkAsDraft, MarkAsApproved, MarkAsRejected:
	default:
		return fmt.Errorf("invalid estimate status %q", status)
	}
	if err := validate.ID("estimate", estimateID); err != nil {
		return err
	}
	path := endpoint.Estimates + "/" + estimateID + "/transitions/" + string(status)
	if err := c.APIRequest(ctx, http.MethodPut, path, nil, nil); err != nil {
		return fmt.Errorf("update estimate status (%s): %w", status, err)
	}
	return nil
}

// ConvertToInvoice creates an invoice from an estimate identified by its
// internal numeric ID. It returns the updated estimate, whose InvoiceURL
// identifies the new invoice.
func ConvertToInvoice(ctx context.Context, c *freeagent.Client, estimateID string) (Estimate, error) {
	if err := validate.ID("estimate", estimateID); err != nil {
		return Estimate{}, err
	}
	path := endpoint.Estimates + "/" + estimateID + "/transitions/convert_to_invoice"
	_, body, err := c.DoRequest(ctx, http.MethodPut, path, nil)
	if err != nil {
		return Estimate{}, fmt.Errorf("convert estimate to invoice: %w", err)
	}
	result, err := response.Decode[Estimate](body, "estimate")
	if err != nil {
		// The request succeeded, so the invoice may already exist.
		return Estimate{}, fmt.Errorf("decode converted estimate: %w; check FreeAgent before retrying", err)
	}
	if result.Status != "Invoiced" || result.InvoiceURL == "" {
		return Estimate{}, fmt.Errorf("incomplete converted estimate response; check FreeAgent before retrying")
	}
	return result, nil
}

// SendEmail sends a real email containing the estimate identified by its
// internal numeric ID. A sent email cannot be recalled, so check opts before
// calling and check FreeAgent before retrying after an error. FreeAgent also
// emails the sender unless EmailToSender points to false.
func SendEmail(ctx context.Context, c *freeagent.Client, estimateID string, opts EmailOptions) error {
	if err := validate.ID("estimate", estimateID); err != nil {
		return err
	}
	if err := validateEmail(opts); err != nil {
		return err
	}
	type email struct {
		Email EmailOptions `json:"email"`
	}
	payload := struct {
		Estimate email `json:"estimate"`
	}{Estimate: email{Email: opts}}
	if err := c.APIRequest(ctx, http.MethodPost, endpoint.Estimates+"/"+estimateID+"/send_email", payload, nil); err != nil {
		return fmt.Errorf("send estimate email: %w", err)
	}
	return nil
}

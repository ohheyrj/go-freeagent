package estimates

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

// List returns estimates matching opts with automatic pagination. Pass
// ListOptions{} for all estimates without nested items.
func List(ctx context.Context, c *freeagent.Client, opts ListOptions) ([]Estimate, error) {
	query := url.Values{}
	switch opts.View {
	case "":
		// Use FreeAgent's default view.
	case "all", "recent", "draft", "non_draft", "sent", "approved", "rejected", "invoiced":
		query.Set("view", opts.View)
	default:
		return nil, fmt.Errorf("invalid estimate view %q", opts.View)
	}

	for _, date := range []struct{ name, value string }{
		{"from_date", opts.FromDate},
		{"to_date", opts.ToDate},
	} {
		if date.value != "" {
			if err := validate.Date(date.name, date.value); err != nil {
				return nil, err
			}
			query.Set(date.name, date.value)
		}
	}
	if opts.UpdatedSince != "" {
		query.Set("updated_since", opts.UpdatedSince)
	}

	for _, filter := range []struct{ name, id, endpoint string }{
		{"contact", opts.ContactID, endpoint.Contacts},
		{"project", opts.ProjectID, endpoint.Projects},
		{"invoice", opts.InvoiceID, endpoint.Invoices},
	} {
		if filter.id != "" {
			if err := validate.ID(filter.name, filter.id); err != nil {
				return nil, err
			}
			query.Set(filter.name, c.ResourceURL(filter.endpoint+"/"+filter.id))
		}
	}
	if opts.NestedEstimateItems {
		query.Set("nested_estimate_items", "true")
	}

	path := endpoint.Estimates
	if len(query) > 0 {
		path += "?" + query.Encode()
	}
	return freeagent.Paginate[Estimate](ctx, c, path, "estimates")
}

// Get fetches an estimate and its items by its internal numeric ID, not its
// reference or URL.
func Get(ctx context.Context, c *freeagent.Client, estimateID string) (Estimate, error) {
	if err := validate.ID("estimate", estimateID); err != nil {
		return Estimate{}, err
	}
	result, err := response.Get[Estimate](ctx, c, endpoint.Estimates+"/"+estimateID, "estimate")
	if err != nil {
		return Estimate{}, fmt.Errorf("get estimate: %w", err)
	}
	return result, nil
}

// GetPDF returns the raw PDF bytes for an estimate identified by its
// internal numeric ID, not its reference or resource URL.
func GetPDF(ctx context.Context, c *freeagent.Client, estimateID string) ([]byte, error) {
	if err := validate.ID("estimate", estimateID); err != nil {
		return nil, err
	}

	var result struct {
		PDF struct {
			Content []byte `json:"content"`
		} `json:"pdf"`
	}
	path := endpoint.Estimates + "/" + estimateID + "/pdf"
	if err := c.APIRequest(ctx, http.MethodGet, path, nil, &result); err != nil {
		return nil, fmt.Errorf("get estimate PDF: %w", err)
	}
	if len(result.PDF.Content) == 0 {
		return nil, fmt.Errorf("no PDF content available for estimate %s", estimateID)
	}
	return result.PDF.Content, nil
}

// Create posts an estimate and returns the saved estimate. If FreeAgent returns
// only a Location header, the returned estimate contains just its URL.
func Create(ctx context.Context, c *freeagent.Client, opts CreateOptions) (Estimate, error) {
	if err := validateCreate(opts); err != nil {
		return Estimate{}, err
	}
	payload := struct {
		Estimate CreateOptions `json:"estimate"`
	}{Estimate: opts}
	return create.Post[Estimate](ctx, c, endpoint.Estimates, "estimate", payload)
}

// Update changes an estimate by its internal numeric ID. It sends only the
// supplied fields and does not fetch the estimate before or after the update.
func Update(ctx context.Context, c *freeagent.Client, estimateID string, opts UpdateOptions) error {
	if err := validate.ID("estimate", estimateID); err != nil {
		return err
	}
	if err := validateUpdate(opts); err != nil {
		return err
	}
	payload := struct {
		Estimate UpdateOptions `json:"estimate"`
	}{Estimate: opts}
	if err := c.APIRequest(ctx, http.MethodPut, endpoint.Estimates+"/"+estimateID, payload, nil); err != nil {
		return fmt.Errorf("update estimate: %w", err)
	}
	return nil
}

// Delete removes an estimate by its internal numeric ID without prompting for confirmation.
func Delete(ctx context.Context, c *freeagent.Client, estimateID string) error {
	return resource.Delete(ctx, c, "estimate", endpoint.Estimates, estimateID)
}

// Duplicate copies an estimate by its internal numeric ID and returns the new
// estimate. FreeAgent creates it as a draft dated today with the next reference
// in the sequence.
func Duplicate(ctx context.Context, c *freeagent.Client, estimateID string) (Estimate, error) {
	if err := validate.ID("estimate", estimateID); err != nil {
		return Estimate{}, err
	}
	result, err := create.Post[Estimate](ctx, c, endpoint.Estimates+"/"+estimateID+"/duplicate", "estimate", nil)
	if err != nil {
		return Estimate{}, fmt.Errorf("duplicate estimate: %w", err)
	}
	return result, nil
}

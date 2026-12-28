package estimates

import (
	"context"
	"fmt"
	"net/http"

	"github.com/ohheyrj/go-freeagent"
	"github.com/ohheyrj/go-freeagent/internal/create"
	"github.com/ohheyrj/go-freeagent/internal/endpoint"
	"github.com/ohheyrj/go-freeagent/internal/resource"
	"github.com/ohheyrj/go-freeagent/internal/validate"
)

// CreateItem adds a line to an estimate identified by its internal numeric ID,
// not its URL. If FreeAgent returns only a Location header, the returned item
// contains just its URL.
func CreateItem(ctx context.Context, c *freeagent.Client, estimateID string, opts CreateItemOptions) (EstimateItem, error) {
	if err := validate.ID("estimate", estimateID); err != nil {
		return EstimateItem{}, err
	}
	if err := validateNewItem(opts); err != nil {
		return EstimateItem{}, fmt.Errorf("estimate item: %w", err)
	}
	payload := struct {
		Estimate     string            `json:"estimate"`
		EstimateItem CreateItemOptions `json:"estimate_item"`
	}{Estimate: c.ResourceURL(endpoint.Estimates + "/" + estimateID), EstimateItem: opts}
	return create.Post[EstimateItem](ctx, c, endpoint.EstimateItems, "estimate_item", payload)
}

// UpdateItem changes only the supplied fields of an estimate item. itemID is
// the item's own internal numeric ID, not the estimate's.
func UpdateItem(ctx context.Context, c *freeagent.Client, itemID string, opts UpdateItemOptions) error {
	if err := validate.ID("estimate item", itemID); err != nil {
		return err
	}
	if opts == (UpdateItemOptions{}) {
		return fmt.Errorf("at least one estimate item field is required")
	}
	if err := validateItemFields(opts); err != nil {
		return fmt.Errorf("estimate item: %w", err)
	}
	payload := struct {
		EstimateItem UpdateItemOptions `json:"estimate_item"`
	}{EstimateItem: opts}
	if err := c.APIRequest(ctx, http.MethodPut, endpoint.EstimateItems+"/"+itemID, payload, nil); err != nil {
		return fmt.Errorf("update estimate item: %w", err)
	}
	return nil
}

// DeleteItem removes an estimate item by its own internal numeric ID without
// prompting for confirmation.
func DeleteItem(ctx context.Context, c *freeagent.Client, itemID string) error {
	return resource.Delete(ctx, c, "estimate item", endpoint.EstimateItems, itemID)
}

package cis

import (
	"context"
	"fmt"

	"github.com/ohheyrj/go-freeagent"
	"github.com/ohheyrj/go-freeagent/internal/endpoint"
	"github.com/ohheyrj/go-freeagent/internal/response"
)

// ListBands returns the CIS bands selected for the authenticated company.
// Bands change rarely, so FreeAgent suggests caching them, for example for a day.
func ListBands(ctx context.Context, c *freeagent.Client) ([]Band, error) {
	result, err := response.Get[[]Band](ctx, c, endpoint.CISBands, "available_bands")
	if err != nil {
		return nil, fmt.Errorf("fetch CIS bands: %w", err)
	}
	return result, nil
}

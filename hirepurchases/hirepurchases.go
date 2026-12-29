package hirepurchases

import (
	"context"
	"fmt"

	"github.com/ohheyrj/go-freeagent"
	"github.com/ohheyrj/go-freeagent/internal/endpoint"
	"github.com/ohheyrj/go-freeagent/internal/response"
	"github.com/ohheyrj/go-freeagent/internal/validate"
)

// List returns all pages of the company's hire purchases.
func List(ctx context.Context, c *freeagent.Client) ([]HirePurchase, error) {
	return freeagent.Paginate[HirePurchase](ctx, c, endpoint.HirePurchases, "hire_purchases")
}

// Get retrieves a hire purchase by its numeric ID, not the associated bill ID.
func Get(ctx context.Context, c *freeagent.Client, hirePurchaseID string) (HirePurchase, error) {
	if err := validate.ID("hire purchase", hirePurchaseID); err != nil {
		return HirePurchase{}, err
	}
	path := endpoint.HirePurchases + "/" + hirePurchaseID
	result, err := response.Get[HirePurchase](ctx, c, path, "hire_purchase")
	if err != nil {
		return HirePurchase{}, fmt.Errorf("fetch hire purchase: %w", err)
	}
	return result, nil
}

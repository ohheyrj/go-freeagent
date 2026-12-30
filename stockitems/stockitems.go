package stockitems

import (
	"context"
	"fmt"
	"net/url"

	"github.com/ohheyrj/go-freeagent"
	"github.com/ohheyrj/go-freeagent/internal/endpoint"
	"github.com/ohheyrj/go-freeagent/internal/response"
	"github.com/ohheyrj/go-freeagent/internal/validate"
)

// List returns all pages of stock items in the requested order.
func List(ctx context.Context, c *freeagent.Client, opts ListOptions) ([]StockItem, error) {
	path := endpoint.StockItems
	switch opts.Sort {
	case "":
		// Use FreeAgent's default ordering.
	case "created_at", "-created_at", "updated_at", "-updated_at", "description", "-description":
		query := url.Values{"sort": {opts.Sort}}
		path += "?" + query.Encode()
	default:
		return nil, fmt.Errorf("invalid stock item sort %q", opts.Sort)
	}

	return freeagent.Paginate[StockItem](ctx, c, path, "stock_items")
}

// Get retrieves a stock item by its internal numeric ID.
func Get(ctx context.Context, c *freeagent.Client, stockItemID string) (StockItem, error) {
	if err := validate.ID("stock item", stockItemID); err != nil {
		return StockItem{}, err
	}
	path := endpoint.StockItems + "/" + stockItemID
	result, err := response.Get[StockItem](ctx, c, path, "stock_item")
	if err != nil {
		return StockItem{}, fmt.Errorf("fetch stock item: %w", err)
	}
	return result, nil
}

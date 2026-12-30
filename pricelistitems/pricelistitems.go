// Package pricelistitems manages FreeAgent price list items for invoices and
// estimates. It requires Invoices, Estimates and Files access.
package pricelistitems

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

// List returns all pages of price list items in the requested order.
func List(ctx context.Context, c *freeagent.Client, opts ListOptions) ([]PriceListItem, error) {
	path := endpoint.PriceListItems
	switch opts.Sort {
	case "":
	case "code", "-code", "created_at", "-created_at", "updated_at", "-updated_at":
		path += "?" + url.Values{"sort": {opts.Sort}}.Encode()
	default:
		return nil, fmt.Errorf("invalid price list item sort %q", opts.Sort)
	}
	return freeagent.Paginate[PriceListItem](ctx, c, path, "price_list_items")
}

// Get retrieves a price list item by numeric ID, not its code or URL.
func Get(ctx context.Context, c *freeagent.Client, id string) (PriceListItem, error) {
	if err := validate.ID("price list item", id); err != nil {
		return PriceListItem{}, err
	}
	item, err := response.Get[PriceListItem](ctx, c, endpoint.PriceListItems+"/"+id, "price_list_item")
	if err != nil {
		return PriceListItem{}, fmt.Errorf("get price list item: %w", err)
	}
	return item, nil
}

// Create adds a price list item. If FreeAgent returns only a Location header,
// the returned item contains only its URL.
func Create(ctx context.Context, c *freeagent.Client, opts CreateOptions) (PriceListItem, error) {
	fields := UpdateOptions{Code: &opts.Code, Quantity: &opts.Quantity, ItemType: &opts.ItemType, Description: &opts.Description, Price: &opts.Price}
	if opts.VATStatus != "" {
		fields.VATStatus = &opts.VATStatus
	}
	if opts.SalesTaxRate != "" {
		fields.SalesTaxRate = &opts.SalesTaxRate
	}
	if opts.SecondSalesTaxRate != "" {
		fields.SecondSalesTaxRate = &opts.SecondSalesTaxRate
	}
	if err := validateFields(fields); err != nil {
		return PriceListItem{}, err
	}
	return create.Post[PriceListItem](ctx, c, endpoint.PriceListItems, "price_list_item", map[string]CreateOptions{"price_list_item": opts})
}

// Update changes only the supplied fields of the price list item with the given numeric ID.
func Update(ctx context.Context, c *freeagent.Client, id string, opts UpdateOptions) error {
	if err := validate.ID("price list item", id); err != nil {
		return err
	}
	if err := validateFields(opts); err != nil {
		return err
	}
	if err := c.APIRequest(ctx, http.MethodPut, endpoint.PriceListItems+"/"+id, map[string]UpdateOptions{"price_list_item": opts}, nil); err != nil {
		return fmt.Errorf("update price list item: %w", err)
	}
	return nil
}

// Delete removes a price list item by numeric ID.
func Delete(ctx context.Context, c *freeagent.Client, id string) error {
	return resource.Delete(ctx, c, "price list item", endpoint.PriceListItemDelete, id)
}

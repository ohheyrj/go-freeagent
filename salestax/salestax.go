// Package salestax looks up EC VAT MOSS rates by place of supply and transaction date.
package salestax

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strings"

	"github.com/ohheyrj/go-freeagent"
	"github.com/ohheyrj/go-freeagent/internal/endpoint"
	"github.com/ohheyrj/go-freeagent/internal/response"
	"github.com/ohheyrj/go-freeagent/internal/validate"
)

// Rate is a sales tax percentage and its band, such as Standard or Reduced.
type Rate struct {
	Percentage json.Number `json:"percentage"`
	Band       string      `json:"band"`
}

// List returns EC VAT MOSS rates for a country name (the place of supply)
// and a transaction date in YYYY-MM-DD format.
func List(ctx context.Context, c *freeagent.Client, country, date string) ([]Rate, error) {
	country = strings.TrimSpace(country)
	if country == "" {
		return nil, fmt.Errorf("country is required")
	}
	if err := validate.Date("date", date); err != nil {
		return nil, err
	}
	query := url.Values{"country": {country}, "date": {date}}
	rates, err := response.Get[[]Rate](ctx, c, endpoint.SalesTaxRates+"?"+query.Encode(), "sales_tax_rates")
	if err != nil {
		return nil, fmt.Errorf("fetch sales tax rates: %w", err)
	}
	return rates, nil
}

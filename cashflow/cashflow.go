package cashflow

import (
	"context"
	"fmt"
	"net/url"

	"github.com/ohheyrj/go-freeagent"
	"github.com/ohheyrj/go-freeagent/internal/endpoint"
	"github.com/ohheyrj/go-freeagent/internal/response"
	"github.com/ohheyrj/go-freeagent/internal/validate"
)

// Get returns historical cashflow totals and monthly breakdowns for a date range.
// Both dates must use YYYY-MM-DD. They may be equal, but fromDate must not
// follow toDate. FreeAgent returns zero totals for future periods, not forecasts.
func Get(ctx context.Context, c *freeagent.Client, fromDate, toDate string) (Summary, error) {
	if err := validate.Date("from_date", fromDate); err != nil {
		return Summary{}, err
	}
	if err := validate.Date("to_date", toDate); err != nil {
		return Summary{}, err
	}
	if fromDate > toDate {
		return Summary{}, fmt.Errorf("from date must be on or before to date")
	}

	query := url.Values{}
	query.Set("from_date", fromDate)
	query.Set("to_date", toDate)

	path := endpoint.Cashflow + "?" + query.Encode()

	result, err := response.Get[Summary](ctx, c, path, "cashflow")
	if err != nil {
		return Summary{}, fmt.Errorf("fetch cash flow summary: %w", err)
	}
	return result, nil
}

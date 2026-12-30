package transactions

import (
	"context"
	"fmt"
	"net/url"

	"github.com/ohheyrj/go-freeagent"
	"github.com/ohheyrj/go-freeagent/internal/endpoint"
	"github.com/ohheyrj/go-freeagent/internal/response"
	"github.com/ohheyrj/go-freeagent/internal/validate"
)

// List returns all pages of matching accounting transactions. Without date
// filters, FreeAgent returns entries from the current accounting period to today.
func List(ctx context.Context, c *freeagent.Client, opts ListOptions) ([]Transaction, error) {
	query := url.Values{}

	if opts.FromDate != "" {
		if err := validate.Date("from_date", opts.FromDate); err != nil {
			return nil, err
		}
		query.Set("from_date", opts.FromDate)
	}

	if opts.ToDate != "" {
		if err := validate.Date("to_date", opts.ToDate); err != nil {
			return nil, err
		}
		query.Set("to_date", opts.ToDate)
	}

	if opts.FromDate != "" && opts.ToDate != "" && opts.FromDate > opts.ToDate {
		return nil, fmt.Errorf("from date must be on or before to date")
	}

	if opts.NominalCode != "" {
		query.Set("nominal_code", opts.NominalCode)
	}

	path := endpoint.Transactions
	if len(query) > 0 {
		path += "?" + query.Encode()
	}

	return freeagent.Paginate[Transaction](ctx, c, path, "transactions")
}

// Get retrieves an accounting transaction by numeric ID, not the source item's ID.
func Get(ctx context.Context, c *freeagent.Client, transactionID string) (Transaction, error) {
	if err := validate.ID("transaction", transactionID); err != nil {
		return Transaction{}, err
	}
	path := endpoint.Transactions + "/" + transactionID
	result, err := response.Get[Transaction](ctx, c, path, "transaction")
	if err != nil {
		return Transaction{}, fmt.Errorf("fetch transaction: %w", err)
	}
	return result, nil
}

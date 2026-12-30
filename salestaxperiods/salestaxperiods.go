// Package salestaxperiods manages sales tax periods for US and Universal companies.
// Reading requires Estimates & Invoices access; writes require Full Access.
// See https://dev.freeagent.com/docs/sales_tax_periods.
package salestaxperiods

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"github.com/ohheyrj/go-freeagent"
	"github.com/ohheyrj/go-freeagent/internal/create"
	"github.com/ohheyrj/go-freeagent/internal/endpoint"
	"github.com/ohheyrj/go-freeagent/internal/resource"
	"github.com/ohheyrj/go-freeagent/internal/response"
	"github.com/ohheyrj/go-freeagent/internal/validate"
)

// List returns all sales tax periods, fetching all pages automatically.
func List(ctx context.Context, c *freeagent.Client) ([]SalesTaxPeriod, error) {
	return freeagent.Paginate[SalesTaxPeriod](ctx, c, endpoint.SalesTaxPeriods, "sales_tax_periods")
}

// Get fetches a sales tax period by positive numeric ID, not URL.
func Get(ctx context.Context, c *freeagent.Client, periodID string) (SalesTaxPeriod, error) {
	if err := validate.ID("sales tax period", periodID); err != nil {
		return SalesTaxPeriod{}, err
	}
	p, err := response.Get[SalesTaxPeriod](ctx, c, endpoint.SalesTaxPeriods+"/"+periodID, "sales_tax_period")
	if err != nil {
		return SalesTaxPeriod{}, fmt.Errorf("fetch sales tax period: %w", err)
	}
	return p, nil
}

// Create adds a sales tax period. If only Location is returned, only URL is populated.
func Create(ctx context.Context, c *freeagent.Client, opts CreateOptions) (SalesTaxPeriod, error) {
	if err := validateFields(&opts.SalesTaxName, &opts.SalesTaxRegistrationStatus, &opts.SalesTaxRate1, &opts.EffectiveDate); err != nil {
		return SalesTaxPeriod{}, err
	}
	return create.Post[SalesTaxPeriod](ctx, c, endpoint.SalesTaxPeriods, "sales_tax_period", map[string]CreateOptions{"sales_tax_period": opts})
}

// Update changes only the supplied fields of an unlocked period by numeric ID.
func Update(ctx context.Context, c *freeagent.Client, periodID string, opts UpdateOptions) error {
	if err := validate.ID("sales tax period", periodID); err != nil {
		return err
	}
	if opts == (UpdateOptions{}) {
		return fmt.Errorf("at least one sales tax period field is required")
	}
	if err := validateFields(opts.SalesTaxName, opts.SalesTaxRegistrationStatus, opts.SalesTaxRate1, opts.EffectiveDate); err != nil {
		return err
	}
	payload := map[string]UpdateOptions{"sales_tax_period": opts}
	if err := c.APIRequest(ctx, http.MethodPut, endpoint.SalesTaxPeriods+"/"+periodID, payload, nil); err != nil {
		return fmt.Errorf("update sales tax period: %w", err)
	}
	return nil
}

// Delete removes a period by numeric ID. FreeAgent rejects deletion of locked periods.
func Delete(ctx context.Context, c *freeagent.Client, periodID string) error {
	return resource.Delete(ctx, c, "sales tax period", endpoint.SalesTaxPeriods, periodID)
}

func validateFields(name *string, status *RegistrationStatus, rate, date *string) error {
	if name != nil && strings.TrimSpace(*name) == "" {
		return fmt.Errorf("sales_tax_name is required")
	}
	if status != nil && *status != RegistrationStatusRegistered && *status != RegistrationStatusNotRegistered {
		return fmt.Errorf("invalid sales_tax_registration_status %q", *status)
	}
	if rate != nil && strings.TrimSpace(*rate) == "" {
		return fmt.Errorf("sales_tax_rate_1 is required")
	}
	if date != nil {
		return validate.Date("effective_date", *date)
	}
	return nil
}

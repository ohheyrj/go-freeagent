package finalaccountsreports

import (
	"context"
	"fmt"

	"github.com/ohheyrj/go-freeagent"
	"github.com/ohheyrj/go-freeagent/internal/endpoint"
	"github.com/ohheyrj/go-freeagent/internal/response"
	"github.com/ohheyrj/go-freeagent/internal/validate"
)

// List returns all pages of the company's final accounts reports.
func List(ctx context.Context, c *freeagent.Client) ([]Report, error) {
	return freeagent.Paginate[Report](ctx, c, endpoint.FinalAccountsReports, "final_accounts_reports")
}

// Get fetches the report for the period ending on periodEndsOn (YYYY-MM-DD).
func Get(ctx context.Context, c *freeagent.Client, periodEndsOn string) (Report, error) {
	if err := validate.Date("period_ends_on", periodEndsOn); err != nil {
		return Report{}, err
	}
	path := endpoint.FinalAccountsReports + "/" + periodEndsOn
	result, err := response.Get[Report](ctx, c, path, "final_accounts_report")
	if err != nil {
		return Report{}, fmt.Errorf("fetch final accounts report: %w", err)
	}
	return result, nil
}

// SetFilingStatus marks a report as filed or unfiled for the period ending on
// periodEndsOn (YYYY-MM-DD). It returns the updated report without submitting
// accounts. It requires Full Access or, for practice-managed companies, Account Manager.
func SetFilingStatus(ctx context.Context, c *freeagent.Client, periodEndsOn string, status FilingStatus) (Report, error) {
	if err := validate.Date("period_ends_on", periodEndsOn); err != nil {
		return Report{}, err
	}
	if status != MarkAsFiled && status != MarkAsUnfiled {
		return Report{}, fmt.Errorf("invalid filing status %q", status)
	}

	path := endpoint.FinalAccountsReports + "/" + periodEndsOn + "/" + string(status)
	result, err := response.Put[Report](ctx, c, path, "final_accounts_report", nil)
	if err != nil {
		return Report{}, fmt.Errorf("update final accounts report (%s): %w", status, err)
	}
	return result, nil
}

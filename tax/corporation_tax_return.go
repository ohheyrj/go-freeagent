package tax

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/ohheyrj/go-freeagent"
	"github.com/ohheyrj/go-freeagent/internal/endpoint"
	"github.com/ohheyrj/go-freeagent/internal/response"
	"github.com/ohheyrj/go-freeagent/internal/validate"
)

// ListCorpTaxReturns lists Corporation Tax returns for the authenticated
// company with automatic pagination.
func ListCorpTaxReturns(ctx context.Context, c *freeagent.Client) ([]CorpTaxReturn, error) {
	return freeagent.Paginate[CorpTaxReturn](ctx, c, endpoint.CorporationTaxReturns, "corporation_tax_returns")
}

// GetCorpTaxReturn fetches one Corporation Tax return.
// Pass the period-end date in YYYY-MM-DD format.
func GetCorpTaxReturn(ctx context.Context, c *freeagent.Client, periodEndsOn string) (CorpTaxReturn, error) {
	if _, err := time.Parse(time.DateOnly, periodEndsOn); err != nil {
		return CorpTaxReturn{}, fmt.Errorf("invalid period-end date %q: %w", periodEndsOn, err)
	}
	path := endpoint.CorporationTaxReturns + "/" + periodEndsOn
	result, err := response.Get[CorpTaxReturn](ctx, c, path, "corporation_tax_return")
	if err != nil {
		return CorpTaxReturn{}, fmt.Errorf("fetch corporation tax return: %w", err)
	}
	return result, nil
}

// SetCorpTaxPaymentStatus marks a return as paid or unpaid in FreeAgent and
// returns the updated record. Pass the period-end date (YYYY-MM-DD), not the
// payment date. This does not initiate a payment.
func SetCorpTaxPaymentStatus(ctx context.Context, c *freeagent.Client, periodEndsOn string, status PaymentStatus) (CorpTaxReturn, error) {
	if status != MarkAsPaid && status != MarkAsUnpaid {
		return CorpTaxReturn{}, fmt.Errorf("invalid payment status %q", status)
	}
	return setCorpTaxStatus(ctx, c, periodEndsOn, string(status))
}

// SetCorpTaxFilingStatus marks a return as filed or unfiled in FreeAgent and
// returns the updated record. Pass the period-end date in YYYY-MM-DD format.
// This does not submit a return to HMRC.
func SetCorpTaxFilingStatus(ctx context.Context, c *freeagent.Client, periodEndsOn string, status FilingStatus) (CorpTaxReturn, error) {
	if status != MarkAsFiled && status != MarkAsUnfiled {
		return CorpTaxReturn{}, fmt.Errorf("invalid filing status %q", status)
	}
	return setCorpTaxStatus(ctx, c, periodEndsOn, string(status))
}

func setCorpTaxStatus(ctx context.Context, c *freeagent.Client, periodEndsOn, action string) (CorpTaxReturn, error) {
	if err := validate.Date("period_ends_on", periodEndsOn); err != nil {
		return CorpTaxReturn{}, err
	}
	path := endpoint.CorporationTaxReturns + "/" + periodEndsOn + "/" + action
	_, body, err := c.DoRequest(ctx, http.MethodPut, path, nil)
	if err != nil {
		return CorpTaxReturn{}, fmt.Errorf("update corporation tax return (%s): %w", action, err)
	}
	result, err := response.Decode[CorpTaxReturn](body, "corporation_tax_return")
	if err != nil {
		return CorpTaxReturn{}, fmt.Errorf("decode updated corporation tax return: %w", err)
	}
	return result, nil
}

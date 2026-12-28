package tax

import (
	"context"
	"fmt"

	"github.com/ohheyrj/go-freeagent"
	"github.com/ohheyrj/go-freeagent/internal/endpoint"
	"github.com/ohheyrj/go-freeagent/internal/response"
	"github.com/ohheyrj/go-freeagent/internal/validate"
)

// ListVATReturns returns VAT return summaries for the authenticated
// company with automatic pagination.
func ListVATReturns(ctx context.Context, c *freeagent.Client) ([]VATReturn, error) {
	return freeagent.Paginate[VATReturn](ctx, c, endpoint.VATReturns, "vat_returns")
}

// GetVATReturn fetches one VAT return, including its breakdown when available.
// Pass the period-end date in YYYY-MM-DD format.
func GetVATReturn(ctx context.Context, c *freeagent.Client, periodEndsOn string) (VATReturn, error) {
	if err := validate.Date("period_ends_on", periodEndsOn); err != nil {
		return VATReturn{}, err
	}
	path := endpoint.VATReturns + "/" + periodEndsOn
	result, err := response.Get[VATReturn](ctx, c, path, "vat_return")
	if err != nil {
		return VATReturn{}, fmt.Errorf("fetch VAT return: %w", err)
	}
	return result, nil
}

// SetVATPaymentStatus marks one VAT payment as paid or unpaid in FreeAgent
// and returns the updated return. Pass the period-end date and the payment's
// DueOn date in YYYY-MM-DD format. This does not initiate a payment.
func SetVATPaymentStatus(ctx context.Context, c *freeagent.Client, periodEndsOn, paymentDate string, status PaymentStatus) (VATReturn, error) {
	if status != MarkAsPaid && status != MarkAsUnpaid {
		return VATReturn{}, fmt.Errorf("invalid payment status %q", status)
	}
	if err := validate.Date("payment_date", paymentDate); err != nil {
		return VATReturn{}, err
	}
	return setVATStatus(ctx, c, periodEndsOn, paymentDate, string(status))
}

// SetVATFilingStatus marks a VAT return as filed or unfiled in FreeAgent and
// returns the updated record. Pass the period-end date in YYYY-MM-DD format.
// This does not submit a return to HMRC.
func SetVATFilingStatus(ctx context.Context, c *freeagent.Client, periodEndsOn string, status FilingStatus) (VATReturn, error) {
	if status != MarkAsFiled && status != MarkAsUnfiled {
		return VATReturn{}, fmt.Errorf("invalid filing status %q", status)
	}
	return setVATStatus(ctx, c, periodEndsOn, "", string(status))
}

func setVATStatus(ctx context.Context, c *freeagent.Client, periodEndsOn, paymentDate, action string) (VATReturn, error) {
	if err := validate.Date("period_ends_on", periodEndsOn); err != nil {
		return VATReturn{}, err
	}

	path := endpoint.VATReturns + "/" + periodEndsOn

	if paymentDate != "" {
		path += "/payments/" + paymentDate
	}

	path += "/" + action
	result, err := response.Put[VATReturn](ctx, c, path, "vat_return", nil)
	if err != nil {
		return VATReturn{}, fmt.Errorf("update VAT return (%s): %w", action, err)
	}

	return result, nil
}

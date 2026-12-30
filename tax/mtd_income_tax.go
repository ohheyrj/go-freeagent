package tax

import (
	"context"
	"fmt"

	"github.com/ohheyrj/go-freeagent"
	"github.com/ohheyrj/go-freeagent/internal/endpoint"
	"github.com/ohheyrj/go-freeagent/internal/response"
	"github.com/ohheyrj/go-freeagent/internal/validate"
)

// ListIncomeTaxReturns lists a UK user's Self Assessment and MTD summaries,
// oldest first, with automatic pagination. Pass a positive numeric user ID.
// FreeAgent creates missing returns on demand, so the first call may be slower.
func ListIncomeTaxReturns(ctx context.Context, c *freeagent.Client, userID string) ([]IncomeTaxReturnSummary, error) {
	if err := validate.ID("user", userID); err != nil {
		return nil, err
	}
	return freeagent.Paginate[IncomeTaxReturnSummary](ctx, c, endpoint.Users+"/"+userID+"/income_tax", "income_tax_returns")
}

// ListMTDIncomeTaxReturns lists only the UK user's Making Tax Digital returns
// with automatic pagination. Pass a positive numeric user ID.
func ListMTDIncomeTaxReturns(ctx context.Context, c *freeagent.Client, userID string) ([]MTDIncomeTaxReturn, error) {
	if err := validate.ID("user", userID); err != nil {
		return nil, err
	}
	return freeagent.Paginate[MTDIncomeTaxReturn](ctx, c, endpoint.Users+"/"+userID+"/income_tax/mtd", "income_tax_returns")
}

func mtdReturnPath(userID, periodEndsOn string) (string, error) {
	if err := validate.ID("user", userID); err != nil {
		return "", err
	}
	if err := validate.Date("period_ends_on", periodEndsOn); err != nil {
		return "", err
	}
	return endpoint.Users + "/" + userID + "/income_tax/mtd/" + periodEndsOn, nil
}

// GetMTDIncomeTaxReturn fetches a detailed MTD return for a positive numeric
// user ID and UK tax year end (YYYY-MM-DD), including any current calculation.
func GetMTDIncomeTaxReturn(ctx context.Context, c *freeagent.Client, userID, periodEndsOn string) (MTDIncomeTaxReturn, error) {
	path, err := mtdReturnPath(userID, periodEndsOn)
	if err != nil {
		return MTDIncomeTaxReturn{}, err
	}
	result, err := response.Get[MTDIncomeTaxReturn](ctx, c, path, "income_tax_return")
	if err != nil {
		return MTDIncomeTaxReturn{}, fmt.Errorf("fetch MTD income tax return: %w", err)
	}
	return result, nil
}

// SetMTDIncomeTaxPaymentStatus records MarkAsPaid or MarkAsUnpaid in FreeAgent
// and returns the updated return. Pass a positive numeric user ID, UK tax year
// end and payment DueOn date (both YYYY-MM-DD). It neither pays nor contacts HMRC.
func SetMTDIncomeTaxPaymentStatus(ctx context.Context, c *freeagent.Client, userID, periodEndsOn, paymentDate string, status PaymentStatus) (MTDIncomeTaxReturn, error) {
	if status != MarkAsPaid && status != MarkAsUnpaid {
		return MTDIncomeTaxReturn{}, fmt.Errorf("invalid payment status %q", status)
	}
	if err := validate.Date("payment_date", paymentDate); err != nil {
		return MTDIncomeTaxReturn{}, err
	}
	return setMTDStatus(ctx, c, userID, periodEndsOn, "/payments/"+paymentDate, string(status))
}

// SetMTDIncomeTaxQuarterlyUpdateStatus records external filings in FreeAgent
// and returns the updated return. It requires Full Access and does not submit to HMRC.
// Pass a positive numeric user ID, UK tax year end and quarterly AccountingPeriodEndsOn
// (both YYYY-MM-DD). MarkAsFiled covers unfiled quarters ending on or before
// updateDate; MarkAsUnfiled reverses only manual marks on or after updateDate.
func SetMTDIncomeTaxQuarterlyUpdateStatus(ctx context.Context, c *freeagent.Client, userID, periodEndsOn, updateDate string, status FilingStatus) (MTDIncomeTaxReturn, error) {
	var field string
	switch status {
	case MarkAsFiled:
		field = "update_to_date"
	case MarkAsUnfiled:
		field = "update_from_date"
	default:
		return MTDIncomeTaxReturn{}, fmt.Errorf("invalid filing status %q", status)
	}
	if err := validate.Date(field, updateDate); err != nil {
		return MTDIncomeTaxReturn{}, err
	}
	return setMTDStatus(ctx, c, userID, periodEndsOn, "/submissions/update/"+updateDate, string(status))
}

func setMTDStatus(ctx context.Context, c *freeagent.Client, userID, periodEndsOn, target, action string) (MTDIncomeTaxReturn, error) {
	path, err := mtdReturnPath(userID, periodEndsOn)
	if err != nil {
		return MTDIncomeTaxReturn{}, err
	}
	result, err := response.Put[MTDIncomeTaxReturn](ctx, c, path+target+"/"+action, "income_tax_return", nil)
	if err != nil {
		return MTDIncomeTaxReturn{}, fmt.Errorf("update MTD income tax return (%s): %w", action, err)
	}
	return result, nil
}

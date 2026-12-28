package tax

import (
	"context"
	"fmt"

	"github.com/ohheyrj/go-freeagent"
	"github.com/ohheyrj/go-freeagent/internal/endpoint"
	"github.com/ohheyrj/go-freeagent/internal/response"
	"github.com/ohheyrj/go-freeagent/internal/validate"
)

// ListSelfAssessmentReturns lists Self Assessment returns for the specified
// user with automatic pagination. Pass a positive numeric user ID.
func ListSelfAssessmentReturns(ctx context.Context, c *freeagent.Client, userID string) ([]SelfAssessmentReturn, error) {
	if err := validate.ID("user", userID); err != nil {
		return nil, err
	}

	path := endpoint.Users + "/" + userID + "/self_assessment_returns"
	return freeagent.Paginate[SelfAssessmentReturn](ctx, c, path, "self_assessment_returns")
}

// GetSelfAssessmentReturn fetches one Self Assessment return for the specified
// user. Pass a positive numeric user ID and period-end date in YYYY-MM-DD format.
func GetSelfAssessmentReturn(ctx context.Context, c *freeagent.Client, userID, periodEndsOn string) (SelfAssessmentReturn, error) {
	if err := validate.Date("period_ends_on", periodEndsOn); err != nil {
		return SelfAssessmentReturn{}, err
	}
	if err := validate.ID("user", userID); err != nil {
		return SelfAssessmentReturn{}, err
	}

	path := endpoint.Users + "/" + userID + "/self_assessment_returns/" + periodEndsOn
	result, err := response.Get[SelfAssessmentReturn](ctx, c, path, "self_assessment_return")
	if err != nil {
		return SelfAssessmentReturn{}, fmt.Errorf("fetch self assessment tax return: %w", err)
	}
	return result, nil
}

// SetSelfAssessmentPaymentStatus marks one payment as paid or unpaid in FreeAgent
// and returns the updated Self Assessment return. Pass the user's numeric ID,
// the return's period-end date and the payment's DueOn date (both YYYY-MM-DD).
// This does not initiate a payment.
func SetSelfAssessmentPaymentStatus(ctx context.Context, c *freeagent.Client, userID, periodEndsOn, paymentDate string, status PaymentStatus) (SelfAssessmentReturn, error) {
	if status != MarkAsPaid && status != MarkAsUnpaid {
		return SelfAssessmentReturn{}, fmt.Errorf("invalid payment status %q", status)
	}
	if err := validate.Date("payment_date", paymentDate); err != nil {
		return SelfAssessmentReturn{}, err
	}
	return setSelfAssessmentStatus(ctx, c, userID, periodEndsOn, paymentDate, string(status))
}

// SetSelfAssessmentFilingStatus marks a return as filed or unfiled in FreeAgent
// and returns the updated record. Pass the user's numeric ID and the period-end
// date in YYYY-MM-DD format. This does not submit a return to HMRC.
func SetSelfAssessmentFilingStatus(ctx context.Context, c *freeagent.Client, userID, periodEndsOn string, status FilingStatus) (SelfAssessmentReturn, error) {
	if status != MarkAsFiled && status != MarkAsUnfiled {
		return SelfAssessmentReturn{}, fmt.Errorf("invalid filing status %q", status)
	}
	return setSelfAssessmentStatus(ctx, c, userID, periodEndsOn, "", string(status))
}

func setSelfAssessmentStatus(ctx context.Context, c *freeagent.Client, userID, periodEndsOn, paymentDate, action string) (SelfAssessmentReturn, error) {
	if err := validate.ID("user", userID); err != nil {
		return SelfAssessmentReturn{}, err
	}

	if err := validate.Date("period_ends_on", periodEndsOn); err != nil {
		return SelfAssessmentReturn{}, err
	}
	path := endpoint.Users + "/" + userID + "/self_assessment_returns/" + periodEndsOn

	if paymentDate != "" {
		path += "/payments/" + paymentDate
	}

	path += "/" + action
	result, err := response.Put[SelfAssessmentReturn](ctx, c, path, "self_assessment_return", nil)
	if err != nil {
		return SelfAssessmentReturn{}, fmt.Errorf("update self assessment return (%s): %w", action, err)
	}

	return result, nil
}

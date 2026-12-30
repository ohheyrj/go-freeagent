package tasks

import (
	"fmt"
	"strings"

	"github.com/ohheyrj/go-freeagent/internal/validate"
)

func validateCreate(opts CreateOptions) error {
	fields := UpdateOptions{Name: &opts.Name}
	if opts.Status != "" {
		fields.Status = &opts.Status
	}
	if opts.BillingPeriod != "" {
		fields.BillingPeriod = &opts.BillingPeriod
	}
	return validateFields(fields)
}

func validateUpdate(opts UpdateOptions) error {
	if opts == (UpdateOptions{}) {
		return fmt.Errorf("at least one task field must be provided")
	}
	if err := validateFields(opts); err != nil {
		return err
	}
	return validate.OptionalDecimal("billing_rate", opts.BillingRate)
}

func validateFields(opts UpdateOptions) error {
	if opts.Name != nil && strings.TrimSpace(*opts.Name) == "" {
		return fmt.Errorf("task name cannot be blank")
	}
	if opts.Status != nil {
		switch *opts.Status {
		case StatusActive, StatusCompleted, StatusHidden:
		default:
			return fmt.Errorf("invalid task status %q", *opts.Status)
		}
	}
	if period := opts.BillingPeriod; period != nil && *period != BillingHour && *period != BillingDay {
		return fmt.Errorf("invalid task billing_period %q", *period)
	}
	return nil
}

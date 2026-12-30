package projects

import (
	"fmt"
	"strings"

	"github.com/ohheyrj/go-freeagent/internal/validate"
)

func validateCreate(opts CreateOptions) error {
	fields := UpdateOptions{
		Name:        &opts.Name,
		ContactURL:  &opts.ContactURL,
		Currency:    &opts.Currency,
		Status:      &opts.Status,
		BudgetUnits: &opts.BudgetUnits,
		StartsOn:    &opts.StartsOn,
		EndsOn:      &opts.EndsOn,
	}
	if opts.BillingPeriod != "" {
		fields.BillingPeriod = &opts.BillingPeriod
	}
	return validateFields(fields)
}

func validateUpdate(opts UpdateOptions) error {
	if opts == (UpdateOptions{}) {
		return fmt.Errorf("at least one project field must be provided")
	}
	if err := validateFields(opts); err != nil {
		return err
	}
	if err := validate.OptionalDecimal("budget", opts.Budget); err != nil {
		return err
	}
	if err := validate.OptionalDecimal("hours_per_day", opts.HoursPerDay); err != nil {
		return err
	}
	return validate.OptionalDecimal("normal_billing_rate", opts.NormalBillingRate)
}

func validateFields(opts UpdateOptions) error {
	if opts.Name != nil && strings.TrimSpace(*opts.Name) == "" {
		return fmt.Errorf("project name cannot be blank")
	}
	if opts.ContactURL != nil && strings.TrimSpace(*opts.ContactURL) == "" {
		return fmt.Errorf("project contact cannot be blank")
	}
	if opts.Currency != nil && strings.TrimSpace(*opts.Currency) == "" {
		return fmt.Errorf("project currency cannot be blank")
	}
	if opts.Status != nil {
		switch *opts.Status {
		case StatusActive, StatusCompleted, StatusCancelled, StatusHidden:
		default:
			return fmt.Errorf("invalid project status %q", *opts.Status)
		}
	}
	if opts.BudgetUnits != nil {
		switch *opts.BudgetUnits {
		case BudgetHours, BudgetDays, BudgetMonetary:
		default:
			return fmt.Errorf("invalid project budget_units %q", *opts.BudgetUnits)
		}
	}
	if period := opts.BillingPeriod; period != nil && *period != BillingHour && *period != BillingDay {
		return fmt.Errorf("invalid project billing_period %q", *period)
	}

	// Empty dates clear existing values; omitted dates leave them unchanged.
	start, end := opts.StartsOn, opts.EndsOn
	if start != nil && *start != "" {
		if err := validate.Date("starts_on", *start); err != nil {
			return err
		}
	}
	if end != nil && *end != "" {
		if err := validate.Date("ends_on", *end); err != nil {
			return err
		}
		if start != nil && *start != "" && *start > *end {
			return fmt.Errorf("starts_on must be on or before ends_on")
		}
	}
	return nil
}

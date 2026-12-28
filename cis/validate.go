package cis

import (
	"fmt"
	"regexp"

	"github.com/ohheyrj/go-freeagent/internal/validate"
)

const earliestReportingDate = "2016-04-06"

var validInitialBalance = regexp.MustCompile(`^[0-9]+(\.[0-9]{1,2})?$`)

func validateUpdate(opts UpdateSettingsOptions) error {
	if opts == (UpdateSettingsOptions{}) {
		return fmt.Errorf("at least one CIS setting must be provided")
	}
	if details := opts.ContractorDetails; details != nil {
		if opts.DeregisterContractor {
			return fmt.Errorf("contractor_details cannot be updated and deregistered together")
		}
		if err := validateContractor(*details); err != nil {
			return err
		}
	}
	if details := opts.SubcontractorDetails; details != nil {
		if opts.DeregisterSubcontractor {
			return fmt.Errorf("subcontractor_details cannot be updated and deregistered together")
		}
		return validateSubcontractor(*details)
	}
	return nil
}

func validateContractor(details UpdateContractorDetails) error {
	if details == (UpdateContractorDetails{}) {
		return fmt.Errorf("at least one contractor_details field must be provided")
	}
	// FreeAgent checks whether a new registration is missing its start date.
	if date := details.ReportingStartsOn; date != nil {
		if err := validate.Date("reporting_starts_on", *date); err != nil {
			return err
		}
		// Valid YYYY-MM-DD dates sort chronologically.
		if *date < earliestReportingDate {
			return fmt.Errorf("reporting_starts_on must be on or after %s", earliestReportingDate)
		}
	}
	if period := details.PAYENIPeriod; period != nil && *period != PAYENIMonthly && *period != PAYENIQuarterly {
		return fmt.Errorf("invalid paye_ni_period %q", *period)
	}
	return nil
}

func validateSubcontractor(details UpdateSubcontractorDetails) error {
	if details == (UpdateSubcontractorDetails{}) {
		return fmt.Errorf("at least one subcontractor_details field must be provided")
	}
	if rates := details.CISDeductionRates; rates != nil {
		if len(*rates) == 0 {
			return fmt.Errorf("cis_deduction_rates cannot be empty")
		}
		for _, rate := range *rates {
			switch rate {
			case BandGross, BandStandard, BandHigher:
			default:
				return fmt.Errorf("invalid cis_deduction_rates value %q", rate)
			}
		}
	}
	if prior := details.PriorDeductions; prior != nil {
		if details.ClearPriorDeductions {
			return fmt.Errorf("prior_deductions cannot be updated and cleared together")
		}
		if err := validate.Date("start_date", prior.StartDate); err != nil {
			return err
		}
		if !validInitialBalance.MatchString(prior.InitialBalance) {
			return fmt.Errorf("invalid initial_balance %q: must be a non-negative decimal with at most 2 decimal places", prior.InitialBalance)
		}
	}
	return nil
}

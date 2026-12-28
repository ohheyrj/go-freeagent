package cis

import (
	"strings"
	"testing"

	"github.com/ohheyrj/go-freeagent/internal/testutil"
)

func TestUpdateSettingsValidation(t *testing.T) {
	contractor := func(details UpdateContractorDetails) UpdateSettingsOptions {
		return UpdateSettingsOptions{ContractorDetails: &details}
	}
	subcontractor := func(details UpdateSubcontractorDetails) UpdateSettingsOptions {
		return UpdateSettingsOptions{SubcontractorDetails: &details}
	}
	prior := func(startDate, balance string) UpdateSettingsOptions {
		return subcontractor(UpdateSubcontractorDetails{PriorDeductions: &PriorDeductions{StartDate: startDate, InitialBalance: balance}})
	}
	for _, tc := range []struct {
		name string
		opts UpdateSettingsOptions
		want string
	}{
		{"empty contractor", contractor(UpdateContractorDetails{}), "at least one contractor_details field"},
		{"empty subcontractor", subcontractor(UpdateSubcontractorDetails{}), "at least one subcontractor_details field"},
		{"contractor conflict", UpdateSettingsOptions{ContractorDetails: &UpdateContractorDetails{PAYENIPeriod: new(PAYENIMonthly)}, DeregisterContractor: true},
			"contractor_details cannot be updated and deregistered"},
		{"subcontractor conflict", UpdateSettingsOptions{SubcontractorDetails: &UpdateSubcontractorDetails{ClearPriorDeductions: true}, DeregisterSubcontractor: true},
			"subcontractor_details cannot be updated and deregistered"},
		{"prior deductions conflict", subcontractor(UpdateSubcontractorDetails{PriorDeductions: &PriorDeductions{StartDate: "2019-04-06", InitialBalance: "1"}, ClearPriorDeductions: true}),
			"prior_deductions cannot be updated and cleared"},
		{"blank reporting date", contractor(UpdateContractorDetails{ReportingStartsOn: new("")}), "invalid reporting_starts_on"},
		{"impossible reporting date", contractor(UpdateContractorDetails{ReportingStartsOn: new("2025-02-29")}), "invalid reporting_starts_on"},
		{"early reporting date", contractor(UpdateContractorDetails{ReportingStartsOn: new("2016-04-05")}), "on or after 2016-04-06"},
		{"blank period", contractor(UpdateContractorDetails{PAYENIPeriod: new(PAYENIPeriod(""))}), "invalid paye_ni_period"},
		{"unknown period", contractor(UpdateContractorDetails{PAYENIPeriod: new(PAYENIPeriod("monthly"))}), "invalid paye_ni_period"},
		{"empty rates", subcontractor(UpdateSubcontractorDetails{CISDeductionRates: &[]BandName{}}), "cis_deduction_rates cannot be empty"},
		{"nil rates", subcontractor(UpdateSubcontractorDetails{CISDeductionRates: new([]BandName(nil))}), "cis_deduction_rates cannot be empty"},
		{"unknown rate", subcontractor(UpdateSubcontractorDetails{CISDeductionRates: &[]BandName{BandGross, "gross"}}), "invalid cis_deduction_rates"},
		{"empty prior deductions", prior("", ""), "invalid start_date"},
		{"missing start date", prior("", "300.00"), "invalid start_date"},
		{"missing balance", prior("2019-04-06", ""), "invalid initial_balance"},
		{"negative balance", prior("2019-04-06", "-0.01"), "invalid initial_balance"},
		{"too many places", prior("2019-04-06", "1.001"), "invalid initial_balance"},
		{"exponent", prior("2019-04-06", "1e3"), "invalid initial_balance"},
		{"trailing newline", prior("2019-04-06", "1.00\n"), "invalid initial_balance"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := UpdateSettings(t.Context(), testutil.NoRequests(t), tc.opts)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("error = %v, want %q", err, tc.want)
			}
		})
	}
	for _, balance := range []string{"0", "0.5", "300.00"} {
		if err := validateUpdate(prior("2019-04-06", balance)); err != nil {
			t.Errorf("rejected initial_balance %q: %v", balance, err)
		}
	}
}

package payrollprofiles

import "encoding/json"

// Profile describes a user's payroll details for a tax year. UserURL is the
// full user resource URL. Employment dates are empty when not returned.
type Profile struct {
	UserURL                      string              `json:"user"`
	PayrollReference             string              `json:"payroll_reference"`
	AddressLine1                 string              `json:"address_line_1"`
	AddressLine2                 string              `json:"address_line_2"`
	AddressLine3                 string              `json:"address_line_3"`
	AddressLine4                 string              `json:"address_line_4"`
	Postcode                     string              `json:"postcode"`
	Country                      string              `json:"country"`
	Title                        string              `json:"title"`
	Gender                       string              `json:"gender"`
	DateOfBirth                  string              `json:"date_of_birth"`
	TotalPayInPreviousEmployment json.Number         `json:"total_pay_in_previous_employment"`
	TotalTaxInPreviousEmployment json.Number         `json:"total_tax_in_previous_employment"`
	EmploymentStartsOn           string              `json:"employment_starts_on"`
	EmploymentEndsOn             string              `json:"employment_ends_on"`
	PensionContributionSelection PensionContribution `json:"pension_contribution_selection"`
	CreatedAt                    string              `json:"created_at"`
	UpdatedAt                    string              `json:"updated_at"`
}

// PensionContribution describes the pension selection for the next payslip.
type PensionContribution string

const (
	MakingContributions PensionContribution = "making_contributions"
	OptedOut            PensionContribution = "opted_out"
	NotEligible         PensionContribution = "not_eligible"
)

// ListOptions selects a tax year and optionally a single user.
type ListOptions struct {
	// Year is the required ending year, for example 2026 for 2025/26.
	Year int
	// UserID is the internal numeric ID, not a URL. Leave empty for all users.
	UserID string
}

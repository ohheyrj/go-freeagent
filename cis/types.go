package cis

import "encoding/json"

// BandName identifies a CIS deduction band.
type BandName string

// CIS deduction bands.
const (
	BandGross    BandName = "cis_gross"
	BandStandard BandName = "cis_standard"
	BandHigher   BandName = "cis_higher"
)

// Band describes a CIS band selected for the company. DeductionRate is a
// decimal string such as "0.2" for 20%.
type Band struct {
	Name                 BandName `json:"name"`
	DeductionRate        string   `json:"deduction_rate"`
	IncomeDescription    string   `json:"income_description"`
	DeductionDescription string   `json:"deduction_description"`
	NominalCode          string   `json:"nominal_code"`
}

// PAYENIPeriod is how often the company pays HMRC.
type PAYENIPeriod string

// PAYE and National Insurance payment periods.
const (
	PAYENIMonthly   PAYENIPeriod = "Monthly"
	PAYENIQuarterly PAYENIPeriod = "Quarterly"
)

// Settings contains the company's CIS registrations. A nil section means the
// company is not registered in that capacity.
type Settings struct {
	ContractorDetails    *ContractorDetails    `json:"contractor_details"`
	SubcontractorDetails *SubcontractorDetails `json:"subcontractor_details"`
}

// ContractorDetails describes a contractor registration. ReportingStartsOn uses
// YYYY-MM-DD. PAYENIPeriod is shared with payroll.
type ContractorDetails struct {
	ReportingStartsOn string       `json:"reporting_starts_on"`
	PAYENIPeriod      PAYENIPeriod `json:"paye_ni_period"`
}

// SubcontractorDetails describes a subcontractor registration. PriorDeductions
// is nil when none are recorded and when they do not apply to the company.
type SubcontractorDetails struct {
	CISDeductionRates []BandName       `json:"cis_deduction_rates"`
	PriorDeductions   *PriorDeductions `json:"prior_deductions"`
}

// PriorDeductions records CIS deductions suffered before the company started
// using FreeAgent. StartDate is the start of the relevant tax year in YYYY-MM-DD
// format, and InitialBalance is a decimal string such as "300.00". Both are
// required in an update.
type PriorDeductions struct {
	StartDate      string `json:"start_date"`
	InitialBalance string `json:"initial_balance"`
}

// UpdateSettingsOptions selects the registrations to change. Each one has three states:
//
//   - Leave both of its fields unset to keep the registration unchanged.
//   - Set its details to register, or to change an existing registration.
//   - Set its Deregister field to remove the registration.
//
// Supplying details and Deregister for the same registration is an error.
type UpdateSettingsOptions struct {
	ContractorDetails    *UpdateContractorDetails
	DeregisterContractor bool

	SubcontractorDetails    *UpdateSubcontractorDetails
	DeregisterSubcontractor bool
}

// MarshalJSON omits unchanged registrations and sends null for removed ones.
func (o UpdateSettingsOptions) MarshalJSON() ([]byte, error) {
	fields := make(map[string]any)
	if o.ContractorDetails != nil {
		fields["contractor_details"] = o.ContractorDetails
	} else if o.DeregisterContractor {
		fields["contractor_details"] = nil
	}
	if o.SubcontractorDetails != nil {
		fields["subcontractor_details"] = o.SubcontractorDetails
	} else if o.DeregisterSubcontractor {
		fields["subcontractor_details"] = nil
	}
	return json.Marshal(fields)
}

// UpdateContractorDetails contains the contractor fields to change. Nil fields
// are omitted, and at least one field is required.
type UpdateContractorDetails struct {
	// ReportingStartsOn is a YYYY-MM-DD date on or after 2016-04-06. FreeAgent
	// requires it when registering and locks it once CIS returns have been filed.
	ReportingStartsOn *string `json:"reporting_starts_on,omitempty"`
	// PAYENIPeriod is shared with payroll, so changing it also changes payroll.
	PAYENIPeriod *PAYENIPeriod `json:"paye_ni_period,omitempty"`
}

// UpdateSubcontractorDetails contains the subcontractor fields to change. Unset
// fields are omitted, and at least one field is required.
type UpdateSubcontractorDetails struct {
	// CISDeductionRates lists the bands that apply to the company. It cannot be
	// empty. FreeAgent locks any rate already used on an invoice.
	CISDeductionRates *[]BandName
	// PriorDeductions records prior deductions. FreeAgent locks them once the
	// company runs RTI payroll, and rejects them for some company types.
	PriorDeductions *PriorDeductions
	// ClearPriorDeductions removes the recorded prior deductions. It cannot be
	// combined with PriorDeductions.
	ClearPriorDeductions bool
}

// MarshalJSON omits unchanged fields and sends null for cleared prior deductions.
func (o UpdateSubcontractorDetails) MarshalJSON() ([]byte, error) {
	fields := make(map[string]any)
	if o.CISDeductionRates != nil {
		fields["cis_deduction_rates"] = *o.CISDeductionRates
	}
	if o.PriorDeductions != nil {
		fields["prior_deductions"] = o.PriorDeductions
	} else if o.ClearPriorDeductions {
		fields["prior_deductions"] = nil
	}
	return json.Marshal(fields)
}

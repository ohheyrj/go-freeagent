package projects

import (
	"encoding/json"

	"github.com/ohheyrj/go-freeagent/internal/validate"
)

// Project describes a FreeAgent project. ContactURL identifies its associated contact.
type Project struct {
	URL                 string `json:"url"`
	Name                string `json:"name"`
	Status              string `json:"status"`
	ContactURL          string `json:"contact"`
	ContactName         string `json:"contact_name"`
	Currency            string `json:"currency"`
	ContractPOReference string `json:"contract_po_reference"`

	Budget            json.Number   `json:"budget"`
	BudgetUnits       BudgetUnits   `json:"budget_units"`
	HoursPerDay       json.Number   `json:"hours_per_day"`
	NormalBillingRate json.Number   `json:"normal_billing_rate"`
	BillingPeriod     BillingPeriod `json:"billing_period"`

	UsesProjectInvoiceSequence         bool `json:"uses_project_invoice_sequence"`
	IsIR35                             bool `json:"is_ir35"`
	IncludeUnbilledTimeInProfitability bool `json:"include_unbilled_time_in_profitability"`
	// IsDeletable is only returned by Get, not List.
	IsDeletable bool `json:"is_deletable"`

	StartsOn  string `json:"starts_on"`
	EndsOn    string `json:"ends_on"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

// ID extracts the internal numeric ID from the project's URL without an HTTP request.
func (p Project) ID() (string, error) {
	return validate.IDFromURL("project", p.URL)
}

// Status is a project status for Create and Update. List uses lowercase view names.
type Status string

const (
	StatusActive    Status = "Active"
	StatusCompleted Status = "Completed"
	StatusCancelled Status = "Cancelled"
	StatusHidden    Status = "Hidden"
)

// BudgetUnits specifies how the project budget is measured.
type BudgetUnits string

const (
	BudgetHours    BudgetUnits = "Hours"
	BudgetDays     BudgetUnits = "Days"
	BudgetMonetary BudgetUnits = "Monetary" // Excludes VAT.
)

// BillingPeriod specifies the unit of the project's normal billing rate.
type BillingPeriod string

const (
	BillingHour BillingPeriod = "hour"
	BillingDay  BillingPeriod = "day"
)

// CreateOptions requires Name, Status, ContactURL, Currency and BudgetUnits.
// ContactURL is the full contact resource URL. Dates use YYYY-MM-DD.
type CreateOptions struct {
	Name                string `json:"name"`
	Status              Status `json:"status"`
	ContactURL          string `json:"contact"`
	Currency            string `json:"currency"`
	ContractPOReference string `json:"contract_po_reference,omitempty"`

	Budget            json.Number   `json:"budget,omitempty"`
	BudgetUnits       BudgetUnits   `json:"budget_units"`
	HoursPerDay       json.Number   `json:"hours_per_day,omitempty"`
	NormalBillingRate json.Number   `json:"normal_billing_rate,omitempty"`
	BillingPeriod     BillingPeriod `json:"billing_period,omitempty"`

	UsesProjectInvoiceSequence         *bool `json:"uses_project_invoice_sequence,omitempty"`
	IsIR35                             *bool `json:"is_ir35,omitempty"`
	IncludeUnbilledTimeInProfitability *bool `json:"include_unbilled_time_in_profitability,omitempty"`

	StartsOn string `json:"starts_on,omitempty"`
	EndsOn   string `json:"ends_on,omitempty"`
}

// UpdateOptions changes only non-nil fields. A pointer to an empty string
// clears StartsOn or EndsOn. Supply at least one field.
type UpdateOptions struct {
	Name                *string `json:"name,omitempty"`
	Status              *Status `json:"status,omitempty"`
	ContactURL          *string `json:"contact,omitempty"`
	Currency            *string `json:"currency,omitempty"`
	ContractPOReference *string `json:"contract_po_reference,omitempty"`

	Budget            *json.Number   `json:"budget,omitempty"`
	BudgetUnits       *BudgetUnits   `json:"budget_units,omitempty"`
	HoursPerDay       *json.Number   `json:"hours_per_day,omitempty"`
	NormalBillingRate *json.Number   `json:"normal_billing_rate,omitempty"`
	BillingPeriod     *BillingPeriod `json:"billing_period,omitempty"`

	UsesProjectInvoiceSequence         *bool `json:"uses_project_invoice_sequence,omitempty"`
	IsIR35                             *bool `json:"is_ir35,omitempty"`
	IncludeUnbilledTimeInProfitability *bool `json:"include_unbilled_time_in_profitability,omitempty"`

	StartsOn *string `json:"starts_on,omitempty"`
	EndsOn   *string `json:"ends_on,omitempty"`
}

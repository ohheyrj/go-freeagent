package salestaxperiods

import "github.com/ohheyrj/go-freeagent/internal/validate"

// RegistrationStatus indicates whether the company is registered for sales tax.
type RegistrationStatus string

const (
	RegistrationStatusRegistered    RegistrationStatus = "Registered"
	RegistrationStatusNotRegistered RegistrationStatus = "Not Registered"
)

// SalesTaxPeriod describes the tax settings effective from EffectiveDate (YYYY-MM-DD).
// Rates are decimal strings. SecondSalesTax fields apply only to Universal companies.
type SalesTaxPeriod struct {
	URL                        string             `json:"url"`
	SalesTaxName               string             `json:"sales_tax_name"`
	SalesTaxRegistrationStatus RegistrationStatus `json:"sales_tax_registration_status"`
	SalesTaxRate1              string             `json:"sales_tax_rate_1"`
	SalesTaxRate2              string             `json:"sales_tax_rate_2,omitempty"`
	SalesTaxRate3              string             `json:"sales_tax_rate_3,omitempty"`
	SalesTaxIsValueAdded       bool               `json:"sales_tax_is_value_added"`
	SalesTaxRegistrationNumber string             `json:"sales_tax_registration_number,omitempty"`
	EffectiveDate              string             `json:"effective_date"`
	SecondSalesTaxName         string             `json:"second_sales_tax_name,omitempty"`
	SecondSalesTaxRate1        string             `json:"second_sales_tax_rate_1,omitempty"`
	SecondSalesTaxRate2        string             `json:"second_sales_tax_rate_2,omitempty"`
	SecondSalesTaxRate3        string             `json:"second_sales_tax_rate_3,omitempty"`
	SecondSalesTaxIsCompound   bool               `json:"second_sales_tax_is_compound,omitempty"`
	IsLocked                   bool               `json:"is_locked"`
	// LockedReason is documented as a boolean despite its name.
	LockedReason bool `json:"locked_reason,omitempty"`
}

// ID extracts the numeric period ID from its URL without an HTTP request.
func (p SalesTaxPeriod) ID() (string, error) { return validate.IDFromURL("sales tax period", p.URL) }

// CreateOptions specifies a new period. Supply SalesTaxName, SalesTaxRegistrationStatus,
// SalesTaxRate1 (decimal string), SalesTaxIsValueAdded and EffectiveDate (YYYY-MM-DD).
// Omit the registration number and second tax when not applicable.
type CreateOptions struct {
	SalesTaxName               string             `json:"sales_tax_name"`
	SalesTaxRegistrationStatus RegistrationStatus `json:"sales_tax_registration_status"`
	SalesTaxRate1              string             `json:"sales_tax_rate_1"`
	SalesTaxRate2              string             `json:"sales_tax_rate_2,omitempty"`
	SalesTaxRate3              string             `json:"sales_tax_rate_3,omitempty"`
	SalesTaxIsValueAdded       bool               `json:"sales_tax_is_value_added"`
	SalesTaxRegistrationNumber string             `json:"sales_tax_registration_number,omitempty"`
	EffectiveDate              string             `json:"effective_date"`
	SecondSalesTaxName         string             `json:"second_sales_tax_name,omitempty"`
	SecondSalesTaxRate1        string             `json:"second_sales_tax_rate_1,omitempty"`
	SecondSalesTaxRate2        string             `json:"second_sales_tax_rate_2,omitempty"`
	SecondSalesTaxRate3        string             `json:"second_sales_tax_rate_3,omitempty"`
	SecondSalesTaxIsCompound   *bool              `json:"second_sales_tax_is_compound,omitempty"`
}

// UpdateOptions changes at least one field. Nil leaves a field unchanged;
// non-nil pointers send even false or an empty string.
type UpdateOptions struct {
	SalesTaxName               *string             `json:"sales_tax_name,omitempty"`
	SalesTaxRegistrationStatus *RegistrationStatus `json:"sales_tax_registration_status,omitempty"`
	SalesTaxRate1              *string             `json:"sales_tax_rate_1,omitempty"`
	SalesTaxRate2              *string             `json:"sales_tax_rate_2,omitempty"`
	SalesTaxRate3              *string             `json:"sales_tax_rate_3,omitempty"`
	SalesTaxIsValueAdded       *bool               `json:"sales_tax_is_value_added,omitempty"`
	SalesTaxRegistrationNumber *string             `json:"sales_tax_registration_number,omitempty"`
	EffectiveDate              *string             `json:"effective_date,omitempty"`
	SecondSalesTaxName         *string             `json:"second_sales_tax_name,omitempty"`
	SecondSalesTaxRate1        *string             `json:"second_sales_tax_rate_1,omitempty"`
	SecondSalesTaxRate2        *string             `json:"second_sales_tax_rate_2,omitempty"`
	SecondSalesTaxRate3        *string             `json:"second_sales_tax_rate_3,omitempty"`
	SecondSalesTaxIsCompound   *bool               `json:"second_sales_tax_is_compound,omitempty"`
}

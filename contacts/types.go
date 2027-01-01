package contacts

import (
	"encoding/json"

	"github.com/ohheyrj/go-freeagent/internal/validate"
)

// Contact describes a person or organisation. FreeAgent may omit fields based
// on permissions and company settings. AccountBalance is a decimal string.
// ActiveProjectsCount accepts both numeric and quoted counts.
type Contact struct {
	URL                             string           `json:"url"`
	OrganisationName                string           `json:"organisation_name"`
	FirstName                       string           `json:"first_name"`
	LastName                        string           `json:"last_name"`
	ActiveProjectsCount             json.Number      `json:"active_projects_count"`
	DirectDebitMandateState         string           `json:"direct_debit_mandate_state"`
	CreatedAt                       string           `json:"created_at"`
	UpdatedAt                       string           `json:"updated_at"`
	Email                           string           `json:"email"`
	BillingEmail                    string           `json:"billing_email"`
	PhoneNumber                     string           `json:"phone_number"`
	Mobile                          string           `json:"mobile"`
	Address1                        string           `json:"address1"`
	Address2                        string           `json:"address2"`
	Address3                        string           `json:"address3"`
	Town                            string           `json:"town"`
	Region                          string           `json:"region"`
	Postcode                        string           `json:"postcode"`
	Country                         string           `json:"country"`
	UsesContactInvoiceSequence      bool             `json:"uses_contact_invoice_sequence"`
	ContactNameOnInvoices           bool             `json:"contact_name_on_invoices"`
	UsesContactLevelEmailSettings   bool             `json:"uses_contact_level_email_settings"`
	EmailsInvoicesAutomatically     bool             `json:"emails_invoices_automatically"`
	EmailsPaymentReminders          bool             `json:"emails_payment_reminders"`
	EmailsThankYouNotes             bool             `json:"emails_thank_you_notes"`
	ChargeSalesTax                  SalesTaxMode     `json:"charge_sales_tax"`
	SalesTaxRegistrationNumber      string           `json:"sales_tax_registration_number"`
	Status                          Status           `json:"status"`
	DefaultPaymentTermsInDays       int              `json:"default_payment_terms_in_days"`
	Locale                          string           `json:"locale"`
	IsCISSubcontractor              bool             `json:"is_cis_subcontractor"`
	CISDeductionRate                CISDeductionRate `json:"cis_deduction_rate"`
	UniqueTaxReference              string           `json:"unique_tax_reference"`
	SubcontractorVerificationNumber string           `json:"subcontractor_verification_number"`
	AccountBalance                  string           `json:"account_balance"`
}

// ID extracts the internal numeric ID from the contact's URL without an HTTP request.
func (c Contact) ID() (string, error) {
	return validate.IDFromURL("contact", c.URL)
}

// ListOptions filters which contacts are returned.
type ListOptions struct {
	// View selects which contacts to return. Empty uses FreeAgent's default,
	// "active". Other views are "all", "clients", "suppliers", "active_projects",
	// "completed_projects", "open_clients", "open_suppliers" and "hidden".
	// Use "all" to include hidden contacts.
	View string
}

// SalesTaxMode determines when to charge sales tax on invoices.
type SalesTaxMode string

const (
	SalesTaxAuto   SalesTaxMode = "Auto"
	SalesTaxAlways SalesTaxMode = "Always"
	SalesTaxNever  SalesTaxMode = "Never"
)

// Status indicates whether a contact is active or hidden.
type Status string

const (
	StatusActive Status = "Active"
	StatusHidden Status = "Hidden"
)

// CISDeductionRate identifies a Construction Industry Scheme deduction band.
type CISDeductionRate string

const (
	CISGross    CISDeductionRate = "cis_gross"
	CISStandard CISDeductionRate = "cis_standard"
	CISHigher   CISDeductionRate = "cis_higher"
)

// CreateOptions specifies a new contact. Provide OrganisationName or both
// FirstName and LastName. If IsCISSubcontractor is true, supply CISDeductionRate.
// Nil pointers omit settings so FreeAgent can apply its defaults.
type CreateOptions struct {
	FirstName                       string           `json:"first_name,omitempty"`
	LastName                        string           `json:"last_name,omitempty"`
	OrganisationName                string           `json:"organisation_name,omitempty"`
	Email                           string           `json:"email,omitempty"`
	BillingEmail                    string           `json:"billing_email,omitempty"`
	PhoneNumber                     string           `json:"phone_number,omitempty"`
	Mobile                          string           `json:"mobile,omitempty"`
	Address1                        string           `json:"address1,omitempty"`
	Address2                        string           `json:"address2,omitempty"`
	Address3                        string           `json:"address3,omitempty"`
	Town                            string           `json:"town,omitempty"`
	Region                          string           `json:"region,omitempty"`
	Postcode                        string           `json:"postcode,omitempty"`
	Country                         string           `json:"country,omitempty"`
	UsesContactInvoiceSequence      *bool            `json:"uses_contact_invoice_sequence,omitempty"`
	ContactNameOnInvoices           *bool            `json:"contact_name_on_invoices,omitempty"`
	ChargeSalesTax                  SalesTaxMode     `json:"charge_sales_tax,omitempty"`
	SalesTaxRegistrationNumber      string           `json:"sales_tax_registration_number,omitempty"`
	Status                          Status           `json:"status,omitempty"`
	DefaultPaymentTermsInDays       *int             `json:"default_payment_terms_in_days,omitempty"`
	Locale                          string           `json:"locale,omitempty"`
	IsCISSubcontractor              *bool            `json:"is_cis_subcontractor,omitempty"`
	CISDeductionRate                CISDeductionRate `json:"cis_deduction_rate,omitempty"`
	UniqueTaxReference              string           `json:"unique_tax_reference,omitempty"`
	SubcontractorVerificationNumber string           `json:"subcontractor_verification_number,omitempty"`
}

// UpdateOptions specifies changes to a contact. Set at least one field.
// Nil pointers leave fields unchanged. Non-nil pointers send the supplied
// value, including false, zero or an empty string.
type UpdateOptions struct {
	FirstName                       *string           `json:"first_name,omitempty"`
	LastName                        *string           `json:"last_name,omitempty"`
	OrganisationName                *string           `json:"organisation_name,omitempty"`
	Email                           *string           `json:"email,omitempty"`
	BillingEmail                    *string           `json:"billing_email,omitempty"`
	PhoneNumber                     *string           `json:"phone_number,omitempty"`
	Mobile                          *string           `json:"mobile,omitempty"`
	Address1                        *string           `json:"address1,omitempty"`
	Address2                        *string           `json:"address2,omitempty"`
	Address3                        *string           `json:"address3,omitempty"`
	Town                            *string           `json:"town,omitempty"`
	Region                          *string           `json:"region,omitempty"`
	Postcode                        *string           `json:"postcode,omitempty"`
	Country                         *string           `json:"country,omitempty"`
	UsesContactInvoiceSequence      *bool             `json:"uses_contact_invoice_sequence,omitempty"`
	ContactNameOnInvoices           *bool             `json:"contact_name_on_invoices,omitempty"`
	ChargeSalesTax                  *SalesTaxMode     `json:"charge_sales_tax,omitempty"`
	SalesTaxRegistrationNumber      *string           `json:"sales_tax_registration_number,omitempty"`
	Status                          *Status           `json:"status,omitempty"`
	DefaultPaymentTermsInDays       *int              `json:"default_payment_terms_in_days,omitempty"`
	Locale                          *string           `json:"locale,omitempty"`
	IsCISSubcontractor              *bool             `json:"is_cis_subcontractor,omitempty"`
	CISDeductionRate                *CISDeductionRate `json:"cis_deduction_rate,omitempty"`
	UniqueTaxReference              *string           `json:"unique_tax_reference,omitempty"`
	SubcontractorVerificationNumber *string           `json:"subcontractor_verification_number,omitempty"`
}

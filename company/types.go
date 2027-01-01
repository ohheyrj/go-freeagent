package company

import "encoding/json"

// AccountingPeriod is the start and end date of a set of annual accounts.
type AccountingPeriod struct {
	StartsOn string `json:"starts_on"`
	EndsOn   string `json:"ends_on"`
}

// Info describes the authenticated company. Dates use YYYY-MM-DD. Tax fields
// depend on the company type and registration status. Rates retain their decimal text.
type Info struct {
	URL              string   `json:"url"`
	ID               string   `json:"id"`
	Name             string   `json:"name"`
	Subdomain        string   `json:"subdomain"`
	Type             string   `json:"type"`
	Currency         string   `json:"currency"`
	MileageUnits     string   `json:"mileage_units"`
	ShortDateFormat  string   `json:"short_date_format"`
	Locale           string   `json:"locale"`
	BusinessType     string   `json:"business_type"`
	BusinessCategory string   `json:"business_category"`
	LockedAttributes []string `json:"locked_attributes"`
	CreatedAt        string   `json:"created_at"`
	UpdatedAt        string   `json:"updated_at"`

	Address1     string `json:"address1"`
	Address2     string `json:"address2"`
	Address3     string `json:"address3"`
	Town         string `json:"town"`
	Region       string `json:"region"`
	Postcode     string `json:"postcode"`
	Country      string `json:"country"`
	ContactEmail string `json:"contact_email"`
	ContactPhone string `json:"contact_phone"`
	Website      string `json:"website"`

	CompanyStartDate          string             `json:"company_start_date"`
	TradingStartDate          string             `json:"trading_start_date"`
	FreeagentStartDate        string             `json:"freeagent_start_date"`
	FirstAccountingYearEnd    string             `json:"first_accounting_year_end"`
	AnnualAccountingPeriods   []AccountingPeriod `json:"annual_accounting_periods"`
	CompanyRegistrationNumber string             `json:"company_registration_number"`

	SalesTaxName                        string   `json:"sales_tax_name"`
	SalesTaxEffectiveDate               string   `json:"sales_tax_effective_date"`
	SalesTaxRates                       []string `json:"sales_tax_rates"`
	SalesTaxIsValueAdded                bool     `json:"sales_tax_is_value_added"`
	SupportsAutoSalesTaxOnPurchases     bool     `json:"supports_auto_sales_tax_on_purchases"`
	SalesTaxRegistrationStatus          string   `json:"sales_tax_registration_status"`
	SalesTaxRegistrationNumber          string   `json:"sales_tax_registration_number"`
	SalesTaxDeregistrationEffectiveDate string   `json:"sales_tax_deregistration_effective_date"`

	ECVATReportingEnabled      bool     `json:"ec_vat_reporting_enabled"`
	VATFirstReturnPeriodEndsOn string   `json:"vat_first_return_period_ends_on"`
	InitialVATBasis            string   `json:"initial_vat_basis"`
	InitiallyOnFRS             bool     `json:"initially_on_frs"`
	InitialVATFRSType          string   `json:"initial_vat_frs_type"`
	SecondSalesTaxName         string   `json:"second_sales_tax_name"`
	SecondSalesTaxRates        []string `json:"second_sales_tax_rates"`
	SecondSalesTaxIsCompound   bool     `json:"second_sales_tax_is_compound"`

	CisEnabled       bool `json:"cis_enabled"`
	CisSubcontractor bool `json:"cis_subcontractor"`
	CisContractor    bool `json:"cis_contractor"`
}

// UnmarshalJSON accepts both integer and quoted company IDs while keeping
// the public ID field a string. [json.Number] preserves every digit.
func (c *Info) UnmarshalJSON(data []byte) error {
	type company Info
	aux := struct {
		*company
		ID json.Number `json:"id"`
	}{company: (*company)(c)}
	if err := json.Unmarshal(data, &aux); err != nil {
		return err
	}
	if aux.ID != "" {
		c.ID = aux.ID.String()
	}
	return nil
}

// TaxTimelineItem describes an upcoming filing, payment, or other deadline.
// AmountDue preserves the signed decimal amount and is nil when no amount is provided.
type TaxTimelineItem struct {
	Description string       `json:"description"`
	Nature      string       `json:"nature"`
	DatedOn     string       `json:"dated_on"`
	AmountDue   *json.Number `json:"amount_due"`
	IsPersonal  bool         `json:"is_personal"`
}

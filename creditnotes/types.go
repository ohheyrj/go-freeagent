// Package creditnotes defines FreeAgent credit notes and their line items.
package creditnotes

import "encoding/json"

// CreditNote describes a FreeAgent credit note. Dates use YYYY-MM-DD;
// CreatedAt and UpdatedAt are UTC timestamps. Monetary totals are decimal strings.
type CreditNote struct {
	URL        string `json:"url"`
	Reference  string `json:"reference"`
	Status     string `json:"status"`
	LongStatus string `json:"long_status,omitempty"`

	ContactURL     string `json:"contact"`
	ProjectURL     string `json:"project,omitempty"`
	PropertyURL    string `json:"property,omitempty"`
	BankAccountURL string `json:"bank_account,omitempty"`

	DatedOn        string `json:"dated_on"`
	DueOn          string `json:"due_on"`
	RefundedOn     string `json:"refunded_on,omitempty"`
	WrittenOffDate string `json:"written_off_date,omitempty"`
	CreatedAt      string `json:"created_at,omitempty"`
	UpdatedAt      string `json:"updated_at,omitempty"`

	Currency        string      `json:"currency"`
	ExchangeRate    json.Number `json:"exchange_rate,omitempty"`
	NetValue        string      `json:"net_value,omitempty"`
	TotalValue      string      `json:"total_value"`
	RefundedValue   string      `json:"refunded_value"`
	DueValue        string      `json:"due_value"`
	DiscountPercent json.Number `json:"discount_percent,omitempty"`

	ECStatus            string `json:"ec_status,omitempty"`
	PlaceOfSupply       string `json:"place_of_supply,omitempty"`
	InvolvesSalesTax    bool   `json:"involves_sales_tax"`
	SalesTaxValue       string `json:"sales_tax_value,omitempty"`
	SecondSalesTaxValue string `json:"second_sales_tax_value,omitempty"`
	IsInterimUKVAT      bool   `json:"is_interim_uk_vat"`

	CISRate              string      `json:"cis_rate,omitempty"`
	CISDeductionRate     json.Number `json:"cis_deduction_rate,omitempty"`
	CISDeduction         string      `json:"cis_deduction,omitempty"`
	CISDeductionSuffered string      `json:"cis_deduction_suffered,omitempty"`

	PaymentTermsInDays int    `json:"payment_terms_in_days"`
	PaymentTerms       string `json:"payment_terms,omitempty"`
	ContactName        string `json:"contact_name,omitempty"`
	ClientContactName  string `json:"client_contact_name,omitempty"`
	POReference        string `json:"po_reference,omitempty"`
	Comments           string `json:"comments,omitempty"`
	OmitHeader         bool   `json:"omit_header"`
	ShowProjectName    bool   `json:"show_project_name"`

	CreditNoteItems []CreditNoteItem `json:"credit_note_items"`
}

// CreditNoteItem describes a single line on a credit note.
type CreditNoteItem struct {
	URL                  string      `json:"url"`
	Position             json.Number `json:"position"`
	ItemType             string      `json:"item_type,omitempty"`
	Description          string      `json:"description"`
	Quantity             json.Number `json:"quantity,omitempty"`
	Price                json.Number `json:"price,omitempty"`
	SalesTaxRate         json.Number `json:"sales_tax_rate,omitempty"`
	SecondSalesTaxRate   json.Number `json:"second_sales_tax_rate,omitempty"`
	SalesTaxStatus       string      `json:"sales_tax_status,omitempty"`
	SecondSalesTaxStatus string      `json:"second_sales_tax_status,omitempty"`
	SuffersCISDeduction  bool        `json:"suffers_cis_deduction"`
	StockItemURL         string      `json:"stock_item,omitempty"`
	CategoryURL          string      `json:"category,omitempty"`
	ProjectURL           string      `json:"project,omitempty"`
}

// Package creditnotes manages FreeAgent credit notes and their line items.
// Use SetStatus to record a transition and SendEmail to deliver a credit note.
package creditnotes

import (
	"encoding/json"

	"github.com/ohheyrj/go-freeagent/internal/validate"
)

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

// ID returns the numeric ID from the credit note URL.
func (c CreditNote) ID() (string, error) {
	return validate.IDFromURL("credit note", c.URL)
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

// ID returns the numeric ID from the credit note item URL.
func (c CreditNoteItem) ID() (string, error) {
	return validate.IDFromURL("credit note item", c.URL)
}

// ListOptions filters and orders credit notes. The zero value lists all notes.
type ListOptions struct {
	// View accepts all, recent_open_or_overdue, open, overdue, open_or_overdue,
	// draft, refunded or last_N_months (for example, last_3_months).
	View         string
	UpdatedSince string // ISO 8601 timestamp
	// Sort accepts created_at or updated_at. Prefix with - for descending order.
	Sort string
}

// CreditNoteStatus identifies a transition, not the returned CreditNote.Status.
type CreditNoteStatus string

const (
	// MarkAsSent also reopens a cancelled credit note.
	MarkAsSent CreditNoteStatus = "mark_as_sent"
	// MarkAsDraft returns a credit note to draft.
	MarkAsDraft CreditNoteStatus = "mark_as_draft"
)

// CreateOptions requires ContactURL and DatedOn (YYYY-MM-DD).
// PaymentTermsInDays is always sent; zero means due on receipt.
type CreateOptions struct {
	ContactURL      string              `json:"contact"`
	ProjectURL      string              `json:"project,omitempty"`
	PropertyURL     string              `json:"property,omitempty"`
	Reference       string              `json:"reference,omitempty"`
	DatedOn         string              `json:"dated_on"`
	DueOn           string              `json:"due_on,omitempty"`
	Currency        string              `json:"currency,omitempty"`
	CreditNoteItems []CreateItemOptions `json:"credit_note_items,omitempty"`

	PaymentTermsInDays int    `json:"payment_terms_in_days"`
	PaymentTerms       string `json:"payment_terms,omitempty"`
	BankAccountURL     string `json:"bank_account,omitempty"`
	ClientContactName  string `json:"client_contact_name,omitempty"`
	POReference        string `json:"po_reference,omitempty"`
	Comments           string `json:"comments,omitempty"`
	OmitHeader         *bool  `json:"omit_header,omitempty"`
	ShowProjectName    *bool  `json:"show_project_name,omitempty"`

	DiscountPercent json.Number `json:"discount_percent,omitempty"`
	ExchangeRate    json.Number `json:"exchange_rate,omitempty"`
	CISRate         string      `json:"cis_rate,omitempty"`
	ECStatus        string      `json:"ec_status,omitempty"`
	PlaceOfSupply   string      `json:"place_of_supply,omitempty"`
}

// UpdateOptions leaves nil fields unchanged. Use pointers to send zero, false
// or an empty string explicitly. Use SetStatus for status changes.
type UpdateOptions struct {
	ContactURL      *string                `json:"contact,omitempty"`
	ProjectURL      *string                `json:"project,omitempty"`
	PropertyURL     *string                `json:"property,omitempty"`
	Reference       *string                `json:"reference,omitempty"`
	DatedOn         *string                `json:"dated_on,omitempty"`
	DueOn           *string                `json:"due_on,omitempty"`
	Currency        *string                `json:"currency,omitempty"`
	CreditNoteItems []CreditNoteItemUpdate `json:"credit_note_items,omitempty"`

	PaymentTermsInDays *int    `json:"payment_terms_in_days,omitempty"`
	PaymentTerms       *string `json:"payment_terms,omitempty"`
	BankAccountURL     *string `json:"bank_account,omitempty"`
	ClientContactName  *string `json:"client_contact_name,omitempty"`
	POReference        *string `json:"po_reference,omitempty"`
	Comments           *string `json:"comments,omitempty"`
	OmitHeader         *bool   `json:"omit_header,omitempty"`
	ShowProjectName    *bool   `json:"show_project_name,omitempty"`

	DiscountPercent *json.Number `json:"discount_percent,omitempty"`
	ExchangeRate    *json.Number `json:"exchange_rate,omitempty"`
	CISRate         *string      `json:"cis_rate,omitempty"`
	ECStatus        *string      `json:"ec_status,omitempty"`
	PlaceOfSupply   *string      `json:"place_of_supply,omitempty"`
}

// CreateItemOptions describes a new line. Leave ItemType blank for no unit.
type CreateItemOptions struct {
	Position             json.Number `json:"position,omitempty"`
	Description          string      `json:"description"`
	ItemType             string      `json:"item_type,omitempty"`
	Quantity             json.Number `json:"quantity,omitempty"`
	Price                json.Number `json:"price,omitempty"`
	SalesTaxRate         json.Number `json:"sales_tax_rate,omitempty"`
	SecondSalesTaxRate   json.Number `json:"second_sales_tax_rate,omitempty"`
	SalesTaxStatus       string      `json:"sales_tax_status,omitempty"`
	SecondSalesTaxStatus string      `json:"second_sales_tax_status,omitempty"`
	StockItemURL         string      `json:"stock_item,omitempty"`
	CategoryURL          string      `json:"category,omitempty"`
	ProjectURL           string      `json:"project,omitempty"`
}

// CreditNoteItemUpdate adds a line when ID is zero. Supply an existing line ID
// to edit it, or supply ID and Destroy: 1 to remove it.
type CreditNoteItemUpdate struct {
	ID                   int          `json:"id,omitempty"`
	Destroy              int          `json:"_destroy,omitempty"`
	Position             *json.Number `json:"position,omitempty"`
	Description          *string      `json:"description,omitempty"`
	ItemType             *string      `json:"item_type,omitempty"`
	Quantity             *json.Number `json:"quantity,omitempty"`
	Price                *json.Number `json:"price,omitempty"`
	SalesTaxRate         *json.Number `json:"sales_tax_rate,omitempty"`
	SecondSalesTaxRate   *json.Number `json:"second_sales_tax_rate,omitempty"`
	SalesTaxStatus       *string      `json:"sales_tax_status,omitempty"`
	SecondSalesTaxStatus *string      `json:"second_sales_tax_status,omitempty"`
	StockItemURL         *string      `json:"stock_item,omitempty"`
	CategoryURL          *string      `json:"category,omitempty"`
	ProjectURL           *string      `json:"project,omitempty"`
}

// EmailOptions selects a template or a custom message. From must belong to a
// registered user. A nil EmailToSender uses FreeAgent's default (true).
type EmailOptions struct {
	UseTemplate   bool              `json:"use_template,omitempty"`
	To            string            `json:"to,omitempty"`
	From          string            `json:"from,omitempty"`
	Subject       string            `json:"subject,omitempty"`
	Body          string            `json:"body,omitempty"`
	EmailToSender *bool             `json:"email_to_sender,omitempty"`
	Attachments   []EmailAttachment `json:"attachments,omitempty"`
}

// EmailAttachment takes up to 5 MB of raw bytes. JSON encoding applies base64.
type EmailAttachment struct {
	FileName    string `json:"file_name"`
	ContentType string `json:"content_type"`
	Data        []byte `json:"data"`
}

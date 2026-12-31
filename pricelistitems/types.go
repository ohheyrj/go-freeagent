package pricelistitems

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"

	"github.com/ohheyrj/go-freeagent/internal/validate"
)

// PriceListItem describes a reusable invoice or estimate line. CategoryURL and
// StockItemURL are resource URLs. CreatedAt and UpdatedAt are UTC timestamps.
type PriceListItem struct {
	URL                string      `json:"url"`
	Code               string      `json:"code"`
	Quantity           json.Number `json:"quantity"`
	ItemType           string      `json:"item_type"`
	Description        string      `json:"description"`
	Price              json.Number `json:"price"`
	VATStatus          string      `json:"vat_status"`
	SalesTaxRate       json.Number `json:"sales_tax_rate"`
	SecondSalesTaxRate json.Number `json:"second_sales_tax_rate"`
	CategoryURL        string      `json:"category"`
	StockItemURL       string      `json:"stock_item"`
	CreatedAt          string      `json:"created_at"`
	UpdatedAt          string      `json:"updated_at"`
}

// ID extracts the numeric ID from the item's URL without an HTTP request.
func (p PriceListItem) ID() (string, error) { return validate.IDFromURL("price list item", p.URL) }

// ListOptions controls price list item ordering.
type ListOptions struct {
	// Sort accepts created_at (default), updated_at or code. Prefix with - for descending order.
	Sort string
}

// CreateOptions requires Code, Quantity, ItemType, Description and Price.
// Supply quantities, prices and tax rates as decimal strings.
type CreateOptions struct {
	Code     string `json:"code"`
	Quantity string `json:"quantity"`
	// ItemType is Hours, Days, Weeks, Months, Years, Products, Services, Training,
	// Expenses, Comment, Bills, Discount, Credit, VAT or Stock.
	ItemType    string `json:"item_type"`
	Description string `json:"description"`
	Price       string `json:"price"`
	// VATStatus is UK-only: out_of_scope (default), reduced, standard or zero.
	VATStatus string `json:"vat_status,omitempty"`
	// SalesTaxRate applies to Universal and US accounts.
	SalesTaxRate string `json:"sales_tax_rate,omitempty"`
	// SecondSalesTaxRate applies to Universal accounts only.
	SecondSalesTaxRate string `json:"second_sales_tax_rate,omitempty"`
	// CategoryURL is the income accounting category URL.
	CategoryURL string `json:"category,omitempty"`
	// StockItemURL is the stock item URL for an item of type Stock.
	StockItemURL string `json:"stock_item,omitempty"`
}

// UpdateOptions changes at least one field. Nil fields are unchanged.
// Values follow CreateOptions; use a pointer to "0" to send a decimal zero.
type UpdateOptions struct {
	Code               *string `json:"code,omitempty"`
	Quantity           *string `json:"quantity,omitempty"`
	ItemType           *string `json:"item_type,omitempty"`
	Description        *string `json:"description,omitempty"`
	Price              *string `json:"price,omitempty"`
	VATStatus          *string `json:"vat_status,omitempty"`
	SalesTaxRate       *string `json:"sales_tax_rate,omitempty"`
	SecondSalesTaxRate *string `json:"second_sales_tax_rate,omitempty"`
	CategoryURL        *string `json:"category,omitempty"`
	StockItemURL       *string `json:"stock_item,omitempty"`
}

var decimal = regexp.MustCompile(`^[+-]?([0-9]+(\.[0-9]*)?|\.[0-9]+)$`)

func validateFields(o UpdateOptions) error {
	if o == (UpdateOptions{}) {
		return fmt.Errorf("at least one price list item field must be provided")
	}
	if o.Code != nil && strings.TrimSpace(*o.Code) == "" {
		return fmt.Errorf("price list item code cannot be blank")
	}
	if o.Description != nil && strings.TrimSpace(*o.Description) == "" {
		return fmt.Errorf("price list item description cannot be blank")
	}
	if o.ItemType != nil {
		switch *o.ItemType {
		case "Hours", "Days", "Weeks", "Months", "Years", "Products", "Services", "Training", "Expenses", "Comment", "Bills", "Discount", "Credit", "VAT", "Stock":
		default:
			return fmt.Errorf("invalid price list item type %q", *o.ItemType)
		}
	}
	if o.VATStatus != nil {
		switch *o.VATStatus {
		case "out_of_scope", "reduced", "standard", "zero":
		default:
			return fmt.Errorf("invalid price list item VAT status %q", *o.VATStatus)
		}
	}
	for _, field := range []struct {
		name  string
		value *string
	}{{"quantity", o.Quantity}, {"price", o.Price}, {"sales_tax_rate", o.SalesTaxRate}, {"second_sales_tax_rate", o.SecondSalesTaxRate}} {
		if field.value != nil && !decimal.MatchString(*field.value) {
			return fmt.Errorf("price list item %s must be a decimal", field.name)
		}
	}
	return nil
}

package transactions

import (
	"encoding/json"

	"github.com/ohheyrj/go-freeagent/internal/validate"
)

// Transaction describes an accounting entry. DebitValue is negative for credits. SourceItemURL may be absent.
type Transaction struct {
	URL                 string           `json:"url"`
	DatedOn             string           `json:"dated_on"`
	CreatedAt           string           `json:"created_at"`
	UpdatedAt           string           `json:"updated_at"`
	Description         string           `json:"description"`
	CategoryURL         string           `json:"category"`
	CategoryName        string           `json:"category_name"`
	NominalCode         string           `json:"nominal_code"`
	DebitValue          json.Number      `json:"debit_value"`
	SourceItemURL       string           `json:"source_item_url"`
	ForeignCurrencyData *ForeignCurrency `json:"foreign_currency_data,omitempty"`
}

// ID extracts the internal numeric ID from the transaction's URL without an HTTP request.
func (t Transaction) ID() (string, error) {
	return validate.IDFromURL("transaction", t.URL)
}

// ForeignCurrency gives the signed amount in the original currency. FreeAgent
// may return an empty object for native currency, so check CurrencyCode too.
type ForeignCurrency struct {
	CurrencyCode string      `json:"currency_code"`
	DebitValue   json.Number `json:"debit_value"`
}

// ListOptions filters transactions by optional YYYY-MM-DD dates and nominal
// code, including subaccount suffixes such as 750-1. FreeAgent limits ranges
// to 12 months or a single accounting year.
type ListOptions struct {
	FromDate    string
	ToDate      string
	NominalCode string
}

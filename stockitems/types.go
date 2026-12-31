package stockitems

import (
	"encoding/json"

	"github.com/ohheyrj/go-freeagent/internal/validate"
)

// StockItem records opening quantities and balances at the FreeAgent start date
// and current stock on hand. CostOfSaleCategory is a category URL.
type StockItem struct {
	URL                string      `json:"url"`
	Description        string      `json:"description"`
	OpeningQuantity    json.Number `json:"opening_quantity"`
	OpeningBalance     json.Number `json:"opening_balance"`
	CostOfSaleCategory string      `json:"cost_of_sale_category"`
	StockOnHand        json.Number `json:"stock_on_hand"`
	CreatedAt          string      `json:"created_at"`
	UpdatedAt          string      `json:"updated_at"`
}

// ID extracts the numeric ID from the stock item's URL without an HTTP request.
func (s StockItem) ID() (string, error) {
	return validate.IDFromURL("stock item", s.URL)
}

// ListOptions controls stock item ordering.
type ListOptions struct {
	// Sort accepts created_at (default), updated_at or description.
	// Prefix the field with a minus sign for descending order.
	Sort string
}

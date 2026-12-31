package hirepurchases

import "github.com/ohheyrj/go-freeagent/internal/validate"

// HirePurchase links a bill to its liability categories. BillURL and both
// category fields contain resource URLs, not numeric IDs.
type HirePurchase struct {
	URL                             string `json:"url"`
	Description                     string `json:"description"`
	BillURL                         string `json:"bill"`
	LiabilitiesOverOneYearCategory  string `json:"liabilities_over_one_year_category"`
	LiabilitiesUnderOneYearCategory string `json:"liabilities_under_one_year_category"`
}

// ID extracts the internal numeric ID from the hire purchase's URL without an HTTP request.
func (h HirePurchase) ID() (string, error) {
	return validate.IDFromURL("hire purchase", h.URL)
}

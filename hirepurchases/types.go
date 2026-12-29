package hirepurchases

// HirePurchase links a bill to its liability categories. Bill and both
// category fields contain resource URLs, not numeric IDs.
type HirePurchase struct {
	URL                             string `json:"url"`
	Description                     string `json:"description"`
	Bill                            string `json:"bill"`
	LiabilitiesOverOneYearCategory  string `json:"liabilities_over_one_year_category"`
	LiabilitiesUnderOneYearCategory string `json:"liabilities_under_one_year_category"`
}

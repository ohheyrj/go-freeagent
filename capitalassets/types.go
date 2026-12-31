package capitalassets

import "github.com/ohheyrj/go-freeagent/internal/validate"

// Asset represents a capital asset. PurchasedOn and DisposedOn use YYYY-MM-DD.
// AssetType is the type's display name, not its resource URL.
type Asset struct {
	URL         string `json:"url"`
	Description string `json:"description"`
	// Deprecated: Use DepreciationProfile. This field is zero for methods other than straight line.
	AssetLifeYears      int                  `json:"asset_life_years"`
	DepreciationProfile *DepreciationProfile `json:"depreciation_profile,omitempty"`
	AssetType           string               `json:"asset_type"`
	PurchasedOn         string               `json:"purchased_on"`
	DisposedOn          string               `json:"disposed_on,omitempty"`
	CreatedAt           string               `json:"created_at"`
	UpdatedAt           string               `json:"updated_at"`
	History             []HistoryEvent       `json:"capital_asset_history,omitempty"`
}

// ID extracts the numeric ID from the capital asset's URL without an HTTP request.
func (a Asset) ID() (string, error) {
	return validate.IDFromURL("capital asset", a.URL)
}

// DepreciationProfile describes how and when depreciation is calculated.
// Straight-line depreciation uses AssetLifeYears; reducing balance uses
// AnnualDepreciationPercentage. Neither is required for no_depreciation.
type DepreciationProfile struct {
	Method                       string `json:"method"`              // straight_line, reducing_balance or no_depreciation
	Frequency                    string `json:"frequency,omitempty"` // monthly or annually
	AssetLifeYears               int    `json:"asset_life_years,omitempty"`
	AnnualDepreciationPercentage int    `json:"annual_depreciation_percentage,omitempty"`
}

// HistoryEvent records a capital asset event, such as a purchase or disposal.
// Date uses YYYY-MM-DD. Value and TaxValue are decimal strings when present.
type HistoryEvent struct {
	Type        string `json:"type"`
	Description string `json:"description"`
	Date        string `json:"date"`
	Value       string `json:"value,omitempty"`
	TaxValue    string `json:"tax_value,omitempty"`
	Link        string `json:"link,omitempty"`
}

// ListOptions selects capital assets and optionally includes their history.
type ListOptions struct {
	View           string // "all", "disposed", "disposable" or empty for the default view.
	IncludeHistory bool
}

// GetOptions controls whether a single asset includes its history.
type GetOptions struct {
	IncludeHistory bool
}

// AssetType describes a system-defined or user-created capital asset type.
type AssetType struct {
	URL           string `json:"url"`
	Name          string `json:"name"`
	SystemDefault bool   `json:"system_default"`
	CreatedAt     string `json:"created_at"`
	UpdatedAt     string `json:"updated_at"`
}

// ID extracts the numeric ID from the capital asset type's URL without an HTTP request.
func (a AssetType) ID() (string, error) {
	return validate.IDFromURL("capital asset type", a.URL)
}

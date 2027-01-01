package categories

// Category describes a company's accounting category. NominalCode is a string
// to preserve leading zeros and subaccount suffixes. AllowableForTax is nil
// when FreeAgent does not provide it.
type Category struct {
	URL                 string `json:"url"`
	Description         string `json:"description"`
	NominalCode         string `json:"nominal_code"`
	AllowableForTax     *bool  `json:"allowable_for_tax"`
	TaxReportingName    string `json:"tax_reporting_name"`
	AutoSalesTaxRate    string `json:"auto_sales_tax_rate"`
	GroupDescription    string `json:"group_description"`
	BankAccountURL      string `json:"bank_account,omitempty"`
	CapitalAssetTypeURL string `json:"capital_asset_type,omitempty"`
	UserURL             string `json:"user,omitempty"`
}

// ListResult holds the four groups of categories returned by FreeAgent.
type ListResult struct {
	AdminExpenses []Category `json:"admin_expenses_categories"`
	CostOfSales   []Category `json:"cost_of_sales_categories"`
	Income        []Category `json:"income_categories"`
	General       []Category `json:"general_categories"`
}

// ListOptions controls whether the category list includes subaccounts.
type ListOptions struct {
	// IncludeSubAccounts replaces parent accounts with their subaccounts where available.
	IncludeSubAccounts bool
}

// Group identifies a category's permitted nominal codes and tax fields.
type Group string

const (
	Income        Group = "income"
	CostOfSales   Group = "cost_of_sales"
	AdminExpenses Group = "admin_expenses"
	CurrentAssets Group = "current_assets"
	Liabilities   Group = "liabilities"
	Equities      Group = "equities"
)

// CreateOptions specifies a new category. Description, NominalCode and
// CategoryGroup are required. Only CostOfSales and AdminExpenses accept
// AllowableForTax and AutoSalesTaxRate. Those groups, CurrentAssets and
// Liabilities also accept TaxReportingName.
type CreateOptions struct {
	Description      string `json:"description"`
	NominalCode      string `json:"nominal_code"`
	CategoryGroup    Group  `json:"category_group"`
	TaxReportingName string `json:"tax_reporting_name,omitempty"`
	AllowableForTax  *bool  `json:"allowable_for_tax,omitempty"`
	AutoSalesTaxRate string `json:"auto_sales_tax_rate,omitempty"`
}

// UpdateOptions specifies changes to an existing category. Set at least one
// field. Nil fields are omitted; a non-nil AllowableForTax can explicitly set
// false. A replacement NominalCode must stay in the original group.
type UpdateOptions struct {
	Description      *string `json:"description,omitempty"`
	NominalCode      *string `json:"nominal_code,omitempty"`
	TaxReportingName *string `json:"tax_reporting_name,omitempty"`
	AllowableForTax  *bool   `json:"allowable_for_tax,omitempty"`
	AutoSalesTaxRate *string `json:"auto_sales_tax_rate,omitempty"`
}

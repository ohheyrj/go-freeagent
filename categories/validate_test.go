package categories

import "testing"

func TestValidateUpdate(t *testing.T) {
	name, blank := "Sales", " "
	income, cost := "049", "096"
	allowable := false
	for _, tc := range []struct {
		name, code string
		opts       UpdateOptions
		valid      bool
	}{
		{"description only", "001", UpdateOptions{Description: &name}, true},
		{"same group", "001", UpdateOptions{NominalCode: &income}, true},
		{"explicit false", "399", UpdateOptions{AllowableForTax: &allowable}, true},
		{"empty update", "001", UpdateOptions{}, false},
		{"malformed code", "01x", UpdateOptions{Description: &name}, false},
		{"unsupported range", "050", UpdateOptions{Description: &name}, false},
		{"different group", "049", UpdateOptions{NominalCode: &cost}, false},
		{"blank description", "001", UpdateOptions{Description: &blank}, false},
		{"unsupported false", "731", UpdateOptions{AllowableForTax: &allowable}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := validateUpdate(tc.code, tc.opts); (err == nil) != tc.valid {
				t.Errorf("validateUpdate(%q, %+v) = %v, want valid=%t", tc.code, tc.opts, err, tc.valid)
			}
		})
	}
}

func TestValidateCreateRanges(t *testing.T) {
	for _, tc := range []struct {
		group                  Group
		below, min, max, above string
	}{
		{Income, "000", "001", "049", "050"},
		{CostOfSales, "095", "096", "199", "200"},
		{AdminExpenses, "199", "200", "399", "400"},
		{CurrentAssets, "670", "671", "720", "721"},
		{Liabilities, "730", "731", "780", "781"},
		{Equities, "920", "921", "960", "961"},
	} {
		t.Run(string(tc.group), func(t *testing.T) {
			opts := CreateOptions{CategoryGroup: tc.group, Description: "Example"}
			for _, code := range []string{tc.below, tc.min, tc.max, tc.above} {
				opts.NominalCode = code
				wantValid := code == tc.min || code == tc.max
				if err := validateCreate(opts); (err == nil) != wantValid {
					t.Errorf("code %q: valid = %t, want %t; error: %v", code, err == nil, wantValid, err)
				}
			}
		})
	}
}

func TestValidateCreateRequiredFields(t *testing.T) {
	for _, opts := range []CreateOptions{
		{CategoryGroup: Income, Description: " \t", NominalCode: "001"},
		{CategoryGroup: Income, Description: "Sales"},
		{CategoryGroup: Income, Description: "Sales", NominalCode: "01x"},
		{CategoryGroup: Income, Description: "Sales", NominalCode: "001-1"},
		{CategoryGroup: "unknown", Description: "Sales", NominalCode: "001"},
	} {
		if err := validateCreate(opts); err == nil {
			t.Errorf("accepted invalid options: %+v", opts)
		}
	}
}

func TestValidateCreateTaxFields(t *testing.T) {
	allowable := false
	for _, tc := range []struct {
		group                 Group
		code                  string
		reporting, taxOptions bool
	}{
		{Income, "001", false, false},
		{CostOfSales, "096", true, true},
		{AdminExpenses, "200", true, true},
		{CurrentAssets, "671", true, false},
		{Liabilities, "731", true, false},
		{Equities, "921", false, false},
	} {
		base := CreateOptions{CategoryGroup: tc.group, Description: "Example", NominalCode: tc.code}
		opts := base
		opts.TaxReportingName = "example"
		if err := validateCreate(opts); (err == nil) != tc.reporting {
			t.Errorf("%s: tax_reporting_name: %v", tc.group, err)
		}
		opts = base
		opts.AllowableForTax = &allowable
		if err := validateCreate(opts); (err == nil) != tc.taxOptions {
			t.Errorf("%s: allowable_for_tax=false: %v", tc.group, err)
		}
		opts = base
		opts.AutoSalesTaxRate = "Standard rate"
		if err := validateCreate(opts); (err == nil) != tc.taxOptions {
			t.Errorf("%s: auto_sales_tax_rate: %v", tc.group, err)
		}
	}
}

package categories

import (
	"fmt"
	"regexp"
	"strings"
)

var threeDigitCode = regexp.MustCompile(`^[0-9]{3}$`)

type groupRules struct {
	minCode              string
	maxCode              string
	supportsTaxReporting bool
	supportsTaxOptions   bool
}

var categoryRules = map[Group]groupRules{
	Income:        {minCode: "001", maxCode: "049"},
	CostOfSales:   {minCode: "096", maxCode: "199", supportsTaxReporting: true, supportsTaxOptions: true},
	AdminExpenses: {minCode: "200", maxCode: "399", supportsTaxReporting: true, supportsTaxOptions: true},
	CurrentAssets: {minCode: "671", maxCode: "720", supportsTaxReporting: true},
	Liabilities:   {minCode: "731", maxCode: "780", supportsTaxReporting: true},
	Equities:      {minCode: "921", maxCode: "960"},
}

func validateCreate(opts CreateOptions) error {
	fields := UpdateOptions{
		Description:     &opts.Description,
		NominalCode:     &opts.NominalCode,
		AllowableForTax: opts.AllowableForTax,
	}
	// Empty strings are omitted on create, but an explicit empty string on
	// update still counts as a supplied field.
	if opts.TaxReportingName != "" {
		fields.TaxReportingName = &opts.TaxReportingName
	}
	if opts.AutoSalesTaxRate != "" {
		fields.AutoSalesTaxRate = &opts.AutoSalesTaxRate
	}
	return validateFields(opts.CategoryGroup, fields)
}

func validateFields(group Group, fields UpdateOptions) error {
	if fields.Description != nil && strings.TrimSpace(*fields.Description) == "" {
		return fmt.Errorf("description cannot be blank")
	}
	if fields.NominalCode != nil && !threeDigitCode.MatchString(*fields.NominalCode) {
		return fmt.Errorf("nominal code must be exactly three digits")
	}
	rules, ok := categoryRules[group]
	if !ok {
		return fmt.Errorf("invalid category group %q", group)
	}
	if code := fields.NominalCode; code != nil && (*code < rules.minCode || *code > rules.maxCode) {
		return fmt.Errorf("nominal code for %s must be between %s and %s", group, rules.minCode, rules.maxCode)
	}
	if !rules.supportsTaxReporting && fields.TaxReportingName != nil {
		return fmt.Errorf("tax_reporting_name is not supported for %s", group)
	}
	if !rules.supportsTaxOptions && fields.AllowableForTax != nil {
		return fmt.Errorf("allowable_for_tax is not supported for %s", group)
	}
	if !rules.supportsTaxOptions && fields.AutoSalesTaxRate != nil {
		return fmt.Errorf("auto_sales_tax_rate is not supported for %s", group)
	}
	return nil
}

func validateUpdate(nominalCode string, opts UpdateOptions) error {
	if !threeDigitCode.MatchString(nominalCode) {
		return fmt.Errorf("invalid nominal code %q: must be exactly three digits", nominalCode)
	}
	if opts == (UpdateOptions{}) {
		return fmt.Errorf("at least one category field must be provided")
	}

	// A replacement code must stay within the original category's group.
	for group, rules := range categoryRules {
		if nominalCode >= rules.minCode && nominalCode <= rules.maxCode {
			return validateFields(group, opts)
		}
	}
	return fmt.Errorf("nominal code %q is outside the supported category ranges", nominalCode)
}

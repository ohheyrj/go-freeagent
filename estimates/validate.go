package estimates

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"github.com/ohheyrj/go-freeagent/internal/validate"
)

const maxEmailAttachmentSize = 5_000_000 // 5 MB before base64 encoding

var (
	estimateTypes = []string{"Estimate", "Quote", "Proposal"}
	statuses      = []string{"Draft", "Sent", "Open", "Approved", "Rejected", "Invoiced"}
	itemTypes     = []string{
		"Hours", "Days", "Weeks", "Months", "Years", "-no unit-", "Products",
		"Services", "Training", "Expenses", "Comments", "Bills", "Discount", "Credit",
	}
	// Optional values can be blank, which clears them in an update.
	ecStatuses       = []string{"", "UK/Non-EC", "EC Goods", "EC Services", "Reverse Charge", "EC VAT MOSS"}
	salesTaxStatuses = []string{"", "TAXABLE", "EXEMPT"}
)

func checkOneOf(field string, value *string, allowed []string) error {
	if value != nil && !slices.Contains(allowed, *value) {
		return fmt.Errorf("invalid %s %q", field, *value)
	}
	return nil
}

func checkRequired(field string, value *string) error {
	if value != nil && strings.TrimSpace(*value) == "" {
		return fmt.Errorf("%s is required", field)
	}
	return nil
}

// checkNumber rejects a pointer to an empty number, which encoding/json would send as 0.
func checkNumber(field string, value *json.Number) error {
	if value != nil && *value == "" {
		return fmt.Errorf("%s cannot be blank", field)
	}
	return nil
}

func firstError(errs ...error) error {
	for _, err := range errs {
		if err != nil {
			return err
		}
	}
	return nil
}

func validateCreate(opts CreateOptions) error {
	if err := firstError(
		checkOneOf("estimate status", &opts.Status, statuses),
		validateFields(UpdateOptions{
			Contact:      &opts.Contact,
			EstimateType: &opts.EstimateType,
			Reference:    &opts.Reference,
			DatedOn:      &opts.DatedOn,
			Currency:     &opts.Currency,
			ECStatus:     &opts.ECStatus,
		}),
	); err != nil {
		return err
	}
	for i, item := range opts.EstimateItems {
		if err := validateNewItem(item); err != nil {
			return fmt.Errorf("estimate item %d: %w", i+1, err)
		}
	}
	return nil
}

func validateUpdate(opts UpdateOptions) error {
	if opts == (UpdateOptions{}) {
		return fmt.Errorf("at least one estimate field is required")
	}
	return validateFields(opts)
}

func validateFields(opts UpdateOptions) error {
	if err := firstError(
		checkRequired("estimate contact", opts.Contact),
		checkRequired("estimate reference", opts.Reference),
		checkRequired("estimate currency", opts.Currency),
		checkOneOf("estimate_type", opts.EstimateType, estimateTypes),
		checkOneOf("ec_status", opts.ECStatus, ecStatuses),
		checkNumber("discount_percent", opts.DiscountPercent),
	); err != nil {
		return err
	}
	if opts.DatedOn == nil {
		return nil
	}
	if err := validate.Date("dated_on", *opts.DatedOn); err != nil {
		return err
	}
	// ISO dates sort chronologically.
	if opts.ECStatus != nil && *opts.ECStatus == "Reverse Charge" && *opts.DatedOn < "2021-01-01" {
		return fmt.Errorf("ec_status Reverse Charge requires dated_on to be 2021-01-01 or later")
	}
	return nil
}

func validateNewItem(item CreateItemOptions) error {
	fields := UpdateItemOptions{
		ItemType:       &item.ItemType,
		Description:    &item.Description,
		Price:          &item.Price,
		SalesTaxStatus: &item.SalesTaxStatus,
	}
	if item.Position != 0 {
		fields.Position = &item.Position
	}
	return validateItemFields(fields)
}

func validateItemFields(opts UpdateItemOptions) error {
	if opts.Position != nil && *opts.Position < 1 {
		return fmt.Errorf("position must be 1 or greater")
	}
	return firstError(
		checkOneOf("item_type", opts.ItemType, itemTypes),
		checkRequired("description", opts.Description),
		checkRequired("price", opts.Price),
		checkOneOf("sales_tax_status", opts.SalesTaxStatus, salesTaxStatuses),
		checkNumber("sales_tax_rate", opts.SalesTaxRate),
		checkNumber("second_sales_tax_rate", opts.SecondSalesTaxRate),
	)
}

func validateEmail(opts EmailOptions) error {
	if !opts.UseTemplate && (strings.TrimSpace(opts.To) == "" || strings.TrimSpace(opts.From) == "" ||
		strings.TrimSpace(opts.Subject) == "" || strings.TrimSpace(opts.Body) == "") {
		return fmt.Errorf("estimate email requires to, from, subject and body unless using a template")
	}
	for i, a := range opts.Attachments {
		if strings.TrimSpace(a.ContentType) == "" {
			return fmt.Errorf("email attachment %d: content_type is required", i+1)
		}
		if len(a.Data) == 0 {
			return fmt.Errorf("email attachment %d: data is required", i+1)
		}
		if len(a.Data) > maxEmailAttachmentSize {
			return fmt.Errorf("email attachment %d: exceeds the 5 MB limit", i+1)
		}
		if strings.TrimSpace(a.FileName) == "" {
			return fmt.Errorf("email attachment %d: file_name is required", i+1)
		}
	}
	return nil
}

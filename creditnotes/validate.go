package creditnotes

import (
	"fmt"
	"reflect"
	"strings"

	"github.com/ohheyrj/go-freeagent/internal/validate"
)

func validateCreate(opts CreateOptions) error {
	fields := UpdateOptions{ContactURL: &opts.ContactURL, DatedOn: &opts.DatedOn, PaymentTermsInDays: &opts.PaymentTermsInDays}
	if opts.DueOn != "" {
		fields.DueOn = &opts.DueOn
	}
	if err := validateFields(fields); err != nil {
		return err
	}
	for i, item := range opts.CreditNoteItems {
		if err := validateItem(CreditNoteItemUpdate{Description: &item.Description, ItemType: &item.ItemType, Price: &item.Price, StockItemURL: &item.StockItemURL}); err != nil {
			return fmt.Errorf("credit note item %d: %w", i+1, err)
		}
	}
	return nil
}

func validateUpdate(opts UpdateOptions) error {
	if len(opts.CreditNoteItems) == 0 {
		opts.CreditNoteItems = nil
	}
	if reflect.ValueOf(opts).IsZero() {
		return fmt.Errorf("at least one credit note field is required")
	}
	if err := validate.OptionalDecimal("discount_percent", opts.DiscountPercent); err != nil {
		return err
	}
	if err := validate.OptionalDecimal("exchange_rate", opts.ExchangeRate); err != nil {
		return err
	}
	for i, item := range opts.CreditNoteItems {
		if item.Destroy == 1 && item != (CreditNoteItemUpdate{ID: item.ID, Destroy: 1}) {
			return fmt.Errorf("credit note item %d: cannot edit and delete the same line", i+1)
		}
		if err := validateItemDecimals(item); err != nil {
			return fmt.Errorf("credit note item %d: %w", i+1, err)
		}
		if err := validateItem(item); err != nil {
			return fmt.Errorf("credit note item %d: %w", i+1, err)
		}
	}
	return validateFields(opts)
}

func validateItemDecimals(item CreditNoteItemUpdate) error {
	if err := validate.OptionalDecimal("position", item.Position); err != nil {
		return err
	}
	if err := validate.OptionalDecimal("quantity", item.Quantity); err != nil {
		return err
	}
	if err := validate.OptionalDecimal("price", item.Price); err != nil {
		return err
	}
	if err := validate.OptionalDecimal("sales_tax_rate", item.SalesTaxRate); err != nil {
		return err
	}
	return validate.OptionalDecimal("second_sales_tax_rate", item.SecondSalesTaxRate)
}

func validateFields(opts UpdateOptions) error {
	if opts.ContactURL != nil && strings.TrimSpace(*opts.ContactURL) == "" {
		return fmt.Errorf("credit note contact is required")
	}
	if opts.PaymentTermsInDays != nil && *opts.PaymentTermsInDays < 0 {
		return fmt.Errorf("credit note payment terms must be zero or greater")
	}
	if opts.DatedOn != nil {
		if err := validate.Date("dated_on", *opts.DatedOn); err != nil {
			return err
		}
	}
	if opts.DueOn != nil {
		return validate.Date("due_on", *opts.DueOn)
	}
	return nil
}

func validateItem(item CreditNoteItemUpdate) error {
	if item.ID < 0 || (item.Destroy != 0 && (item.ID == 0 || item.Destroy != 1)) {
		return fmt.Errorf("invalid id or _destroy flag")
	}
	if (item.ID == 0 && item.Description == nil) || (item.Description != nil && strings.TrimSpace(*item.Description) == "") {
		return fmt.Errorf("description is required")
	}
	// Existing lines may retain their current price and stock item.
	if item.ID != 0 {
		return nil
	}
	kind := ""
	if item.ItemType != nil {
		kind = *item.ItemType
	}
	if kind == "Stock" && (item.StockItemURL == nil || strings.TrimSpace(*item.StockItemURL) == "") {
		return fmt.Errorf("stock_item is required for Stock")
	}
	switch kind {
	case "Hours", "Days", "Weeks", "Months", "Years", "Comment":
		return nil
	}
	if item.Price == nil || *item.Price == "" {
		return fmt.Errorf("price is required")
	}
	return nil
}

func validateEmail(opts EmailOptions) error {
	if !opts.UseTemplate && (strings.TrimSpace(opts.To) == "" || strings.TrimSpace(opts.From) == "" || strings.TrimSpace(opts.Subject) == "" || strings.TrimSpace(opts.Body) == "") {
		return fmt.Errorf("credit note email requires to, from, subject and body unless using a template")
	}
	for i, a := range opts.Attachments {
		if strings.TrimSpace(a.FileName) == "" || strings.TrimSpace(a.ContentType) == "" || len(a.Data) == 0 {
			return fmt.Errorf("credit note email attachment %d requires file_name, content_type and data", i+1)
		}
		if len(a.Data) > 5_000_000 {
			return fmt.Errorf("credit note email attachment %d exceeds the 5 MB limit", i+1)
		}
	}
	return nil
}

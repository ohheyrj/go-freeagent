package expenses

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"github.com/ohheyrj/go-freeagent/internal/validate"
)

const maxExpenseAttachmentSize = 5_000_000 // 5 MB before base64 encoding

func validateExpenseAttachment(attachment *ExpenseAttachment, fileURL string) error {
	if attachment == nil {
		return nil
	}
	if fileURL != "" {
		return fmt.Errorf("attachment and file cannot both be provided")
	}
	if len(attachment.Data) == 0 {
		return fmt.Errorf("expense attachment data is required")
	}
	if len(attachment.Data) > maxExpenseAttachmentSize {
		return fmt.Errorf("expense attachment exceeds the 5 MB limit")
	}
	if attachment.FileName == "" {
		return fmt.Errorf("expense attachment filename is required")
	}
	switch attachment.ContentType {
	case "image/png", "image/x-png", "image/jpeg", "image/jpg", "image/gif", "application/x-pdf":
		return nil
	default:
		return fmt.Errorf("unsupported expense attachment content type %q", attachment.ContentType)
	}
}

func validateUpdate(opts UpdateOptions) error {
	if opts == (UpdateOptions{}) {
		return fmt.Errorf("at least one expense field must be provided")
	}
	return validateFields(opts)
}

func validateFields(opts UpdateOptions) error {
	if opts.UserURL != nil && strings.TrimSpace(*opts.UserURL) == "" {
		return fmt.Errorf("user cannot be blank")
	}
	if opts.CategoryURL != nil && strings.TrimSpace(*opts.CategoryURL) == "" {
		return fmt.Errorf("category cannot be blank")
	}
	if opts.Description != nil && strings.TrimSpace(*opts.Description) == "" {
		return fmt.Errorf("description cannot be blank")
	}

	for _, field := range []struct {
		name  string
		value *json.Number
	}{
		{"gross_value", opts.GrossValue},
		{"native_gross_value", opts.NativeGrossValue},
		{"sales_tax_rate", opts.SalesTaxRate},
		{"sales_tax_value", opts.SalesTaxValue},
		{"native_sales_tax_value", opts.NativeSalesTaxValue},
		{"manual_sales_tax_amount", opts.ManualSalesTaxAmount},
		{"second_sales_tax_rate", opts.SecondSalesTaxRate},
		{"stock_altering_quantity", opts.StockAlteringQuantity},
		{"rebill_factor", opts.RebillFactor},
		{"mileage", opts.Mileage},
		{"reclaim_mileage", opts.ReclaimMileage},
		{"initial_rate_mileage", opts.InitialRateMileage},
		{"reclaim_mileage_rate", opts.ReclaimMileageRate},
		{"rebill_mileage_rate", opts.RebillMileageRate},
	} {
		if err := validate.OptionalDecimal(field.name, field.value); err != nil {
			return err
		}
	}

	for _, date := range []struct {
		name  string
		value *string
	}{
		{"dated_on", opts.DatedOn},
		{"next_recurs_on", opts.NextRecursOn},
		{"recurring_end_date", opts.RecurringEndDate},
	} {
		if date.value != nil {
			if err := validate.Date(date.name, *date.value); err != nil {
				return err
			}
		}
	}

	taxStatuses := []string{"TAXABLE", "EXEMPT", "OUT_OF_SCOPE"}
	for _, field := range []struct {
		name    string
		value   *string
		allowed []string
	}{
		{"sales_tax_status", opts.SalesTaxStatus, taxStatuses},
		{"second_sales_tax_status", opts.SecondSalesTaxStatus, taxStatuses},
		{"ec_status", opts.ECStatus, []string{"UK/Non-EC", "EC Goods", "EC Services", "Reverse Charge"}},
		{"rebill_type", opts.RebillType, []string{"cost", "markup", "price"}},
		{"vehicle_type", opts.VehicleType, []string{"Car", "Motorcycle", "Bicycle"}},
		{"recurring", opts.Recurring, []string{"Weekly", "Two Weekly", "Four Weekly", "Two Monthly", "Quarterly", "Biannually", "Annually", "2-Yearly"}},
	} {
		if field.value != nil && !slices.Contains(field.allowed, *field.value) {
			return fmt.Errorf("invalid %s %q", field.name, *field.value)
		}
	}
	if reclaim := opts.ReclaimMileage; reclaim != nil && *reclaim != "0" && *reclaim != "1" {
		return fmt.Errorf("reclaim_mileage must be 0 or 1")
	}

	if opts.Attachment == nil {
		return nil
	}
	if opts.FileURL != nil {
		return fmt.Errorf("attachment and file cannot both be provided")
	}
	return validateExpenseAttachment(opts.Attachment, "")
}

package expenses

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestValidateUpdate(t *testing.T) {
	attachment := &ExpenseAttachment{Data: []byte("receipt"), FileName: "receipt.png", ContentType: "image/png"}
	for _, tc := range []struct {
		name string
		opts UpdateOptions
	}{
		{"description only", UpdateOptions{Description: new("Train ticket")}},
		{"explicit false", UpdateOptions{HaveVATReceipt: new(false)}},
		{"clear labels", UpdateOptions{TrackingGroupLabels: new([]string{})}},
		{"dates", UpdateOptions{DatedOn: new("2024-02-29"), NextRecursOn: new("2024-04-29"), RecurringEndDate: new("2025-01-01"), Recurring: new("Two Monthly")}},
		{"tax", UpdateOptions{SalesTaxStatus: new("TAXABLE"), SecondSalesTaxStatus: new("EXEMPT"), ECStatus: new("Reverse Charge")}},
		{"rebill", UpdateOptions{RebillType: new("markup")}},
		{"mileage", UpdateOptions{CategoryURL: new("Mileage"), VehicleType: new("Bicycle"), ReclaimMileage: new(json.Number("1"))}},
		{"zero reclaim", UpdateOptions{ReclaimMileage: new(json.Number("0"))}},
		{"attachment only", UpdateOptions{Attachment: attachment}},
		{"existing file only", UpdateOptions{FileURL: new("/attachments/42")}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := validateUpdate(tc.opts); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestValidateUpdateRejectsInvalidFields(t *testing.T) {
	for _, tc := range []struct {
		field string
		opts  UpdateOptions
	}{
		{"at least one", UpdateOptions{}},
		{"user", UpdateOptions{UserURL: new(" ")}},
		{"category", UpdateOptions{CategoryURL: new("")}},
		{"description", UpdateOptions{Description: new("\t")}},
		{"dated_on", UpdateOptions{DatedOn: new("2025-02-29")}},
		{"next_recurs_on", UpdateOptions{NextRecursOn: new("31/12/2026")}},
		{"recurring_end_date", UpdateOptions{RecurringEndDate: new("2026-13-01")}},
		{"sales_tax_status", UpdateOptions{SalesTaxStatus: new("taxable")}},
		{"second_sales_tax_status", UpdateOptions{SecondSalesTaxStatus: new("unknown")}},
		{"ec_status", UpdateOptions{ECStatus: new("unknown")}},
		{"rebill_type", UpdateOptions{RebillType: new("unknown")}},
		{"vehicle_type", UpdateOptions{VehicleType: new("unknown")}},
		{"recurring", UpdateOptions{Recurring: new("unknown")}},
		{"reclaim_mileage", UpdateOptions{ReclaimMileage: new(json.Number("2"))}},
		{"attachment data", UpdateOptions{Attachment: &ExpenseAttachment{}}},
		{"cannot both", UpdateOptions{Attachment: &ExpenseAttachment{}, FileURL: new("/attachments/1")}},
		{"cannot both", UpdateOptions{Attachment: &ExpenseAttachment{}, FileURL: new("")}},
	} {
		t.Run(tc.field, func(t *testing.T) {
			if err := validateUpdate(tc.opts); err == nil || !strings.Contains(err.Error(), tc.field) {
				t.Errorf("got %v, want error mentioning %q", err, tc.field)
			}
		})
	}
}

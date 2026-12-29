package projects

import (
	"strings"
	"testing"
)

func TestValidateCreate(t *testing.T) {
	base := CreateOptions{
		Name: "Consulting", ContactURL: "https://api.freeagent.com/v2/contacts/7",
		Currency: "GBP", Status: StatusActive, BudgetUnits: BudgetHours,
	}
	if err := validateCreate(base); err != nil {
		t.Fatal(err)
	}
	for field, change := range map[string]func(*CreateOptions){
		"name":           func(o *CreateOptions) { o.Name = " " },
		"contact":        func(o *CreateOptions) { o.ContactURL = "" },
		"currency":       func(o *CreateOptions) { o.Currency = "\t" },
		"status":         func(o *CreateOptions) { o.Status = "" },
		"budget_units":   func(o *CreateOptions) { o.BudgetUnits = "" },
		"billing_period": func(o *CreateOptions) { o.BillingPeriod = "week" },
		"starts_on":      func(o *CreateOptions) { o.StartsOn = "2026-02-29" },
		"ends_on":        func(o *CreateOptions) { o.EndsOn = "invalid" },
	} {
		t.Run(field, func(t *testing.T) {
			opts := base
			change(&opts)
			if err := validateCreate(opts); err == nil || !strings.Contains(err.Error(), field) {
				t.Fatalf("expected error mentioning %s, got %v", field, err)
			}
		})
	}
}

func TestValidateUpdate(t *testing.T) {
	for _, opts := range []UpdateOptions{
		{Status: new(StatusCompleted), BudgetUnits: new(BudgetDays), BillingPeriod: new(BillingDay)},
		{Status: new(StatusCancelled), BudgetUnits: new(BudgetMonetary), BillingPeriod: new(BillingHour)},
		{Status: new(StatusHidden)},
		{IsIR35: new(false)},
		{StartsOn: new("2024-02-29")},
		{EndsOn: new("2026-02-28")},
		{StartsOn: new(""), EndsOn: new("2026-01-01")},
		{StartsOn: new("2026-01-01"), EndsOn: new("")},
		{StartsOn: new("2026-01-01"), EndsOn: new("2026-01-01")},
	} {
		if err := validateUpdate(opts); err != nil {
			t.Errorf("unexpected validation error: %v", err)
		}
	}
	for name, opts := range map[string]UpdateOptions{
		"empty":                         {},
		"blank name":                    {Name: new(" ")},
		"unknown status":                {Status: new(Status("active"))},
		"unknown budget units":          {BudgetUnits: new(BudgetUnits("hours"))},
		"explicit empty billing period": {BillingPeriod: new(BillingPeriod(""))},
		"reversed dates":                {StartsOn: new("2026-01-02"), EndsOn: new("2026-01-01")},
	} {
		if err := validateUpdate(opts); err == nil {
			t.Errorf("accepted %s", name)
		}
	}
}

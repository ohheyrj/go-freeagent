package tasks

import (
	"encoding/json"
	"testing"
)

func TestValidateCreate(t *testing.T) {
	for _, opts := range []CreateOptions{
		{Name: "Consulting"},
		{Name: "Design", Status: StatusActive, BillingPeriod: BillingHour},
		{Name: "Review", Status: StatusCompleted, BillingPeriod: BillingDay},
		{Name: "Admin", Status: StatusHidden},
	} {
		if err := validateCreate(opts); err != nil {
			t.Errorf("validateCreate(%+v): %v", opts, err)
		}
	}
	for _, opts := range []CreateOptions{
		{},
		{Name: " \t"},
		{Name: "Design", Status: "Cancelled"},
		{Name: "Design", BillingPeriod: "week"},
	} {
		if err := validateCreate(opts); err == nil {
			t.Errorf("accepted invalid create options %+v", opts)
		}
	}
}

func TestValidateUpdate(t *testing.T) {
	for _, opts := range []UpdateOptions{
		{Name: new("Design")},
		{Status: new(StatusHidden)},
		{BillingPeriod: new(BillingDay)},
		{IsBillable: new(false)},
		{BillingRate: new(json.Number("0"))},
	} {
		if err := validateUpdate(opts); err != nil {
			t.Errorf("unexpected update error: %v", err)
		}
	}
	for name, opts := range map[string]UpdateOptions{
		"empty update":           {},
		"blank name":             {Name: new(" ")},
		"empty status":           {Status: new(Status(""))},
		"invalid status":         {Status: new(Status("active"))},
		"empty billing period":   {BillingPeriod: new(BillingPeriod(""))},
		"invalid billing period": {BillingPeriod: new(BillingPeriod("Hour"))},
	} {
		if err := validateUpdate(opts); err == nil {
			t.Errorf("accepted %s", name)
		}
	}
}

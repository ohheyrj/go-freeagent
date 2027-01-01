//go:build integration

package integration_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"reflect"
	"testing"

	"github.com/ohheyrj/go-freeagent"
	"github.com/ohheyrj/go-freeagent/capitalassets"
	"github.com/ohheyrj/go-freeagent/company"
	"github.com/ohheyrj/go-freeagent/contacts"
	"github.com/ohheyrj/go-freeagent/creditnotereconciliations"
	"github.com/ohheyrj/go-freeagent/emailaddresses"
	"github.com/ohheyrj/go-freeagent/estimates"
	"github.com/ohheyrj/go-freeagent/expenses"
	"github.com/ohheyrj/go-freeagent/hirepurchases"
	"github.com/ohheyrj/go-freeagent/invoices"
	"github.com/ohheyrj/go-freeagent/notes"
	"github.com/ohheyrj/go-freeagent/properties"
	"github.com/ohheyrj/go-freeagent/trackinggroups"
)

func init() {
	models["timeline_items"] = reflect.TypeFor[[]company.TaxTimelineItem]()
	models["invoice_timeline_items"] = reflect.TypeFor[[]invoices.TimelineItem]()
	models["mileage_settings"] = reflect.TypeFor[expenses.MileageSettings]()
	models["recurring_invoices"] = reflect.TypeFor[[]invoices.RecurringInvoice]()
	models["recurring_invoice"] = reflect.TypeFor[invoices.RecurringInvoice]()
	models["credit_note_reconciliations"] = reflect.TypeFor[[]creditnotereconciliations.CreditNoteReconciliation]()
	models["credit_note_reconciliation"] = reflect.TypeFor[creditnotereconciliations.CreditNoteReconciliation]()
	models["tracking_groups"] = reflect.TypeFor[[]trackinggroups.TrackingGroup]()
	models["tracking_group"] = reflect.TypeFor[trackinggroups.TrackingGroup]()
	models["capital_assets"] = reflect.TypeFor[[]capitalassets.Asset]()
	models["capital_asset"] = reflect.TypeFor[capitalassets.Asset]()
	models["capital_asset_types"] = reflect.TypeFor[[]capitalassets.AssetType]()
	models["capital_asset_type"] = reflect.TypeFor[capitalassets.AssetType]()
	models["hire_purchases"] = reflect.TypeFor[[]hirepurchases.HirePurchase]()
	models["hire_purchase"] = reflect.TypeFor[hirepurchases.HirePurchase]()
	models["properties"] = reflect.TypeFor[[]properties.Property]()
	models["property"] = reflect.TypeFor[properties.Property]()
	models["notes"] = reflect.TypeFor[[]notes.Note]()
	models["note"] = reflect.TypeFor[notes.Note]()
}

func checkRead[T any](t *testing.T, c *freeagent.Client, name string, read func(context.Context, *freeagent.Client) (T, error)) {
	t.Helper()
	t.Run(name, func(t *testing.T) {
		if _, err := read(t.Context(), c); err != nil {
			t.Fatal(err)
		}
	})
}

// Only the tracking group list may opt out of this specific sandbox denial.
func trackingGroupsDenied(err error) bool {
	var apiErr *freeagent.APIError
	if !errors.As(err, &apiErr) || apiErr.StatusCode != http.StatusForbidden {
		return false
	}
	var body struct {
		Errors struct {
			Error struct {
				Message string `json:"message"`
			} `json:"error"`
		} `json:"errors"`
	}
	return json.Unmarshal([]byte(apiErr.Body), &body) == nil && body.Errors.Error.Message == "You are not allowed to access this action."
}

func TestTrackingGroupsDenied(t *testing.T) {
	const denied = `{"errors":{"error":{"message":"You are not allowed to access this action."}}}`
	if !trackingGroupsDenied(&freeagent.APIError{StatusCode: 403, Body: denied}) {
		t.Fatal("expected known access denial")
	}
	for _, err := range []error{
		errors.New("transport error"),
		&freeagent.APIError{StatusCode: 401, Body: denied},
		&freeagent.APIError{StatusCode: 403, Body: `{"errors":{"error":{"message":"different error"}}}`},
		&freeagent.APIError{StatusCode: 403, Body: `not JSON`},
	} {
		if trackingGroupsDenied(err) {
			t.Errorf("unexpected skip for %v", err)
		}
	}
}

func checkAdditionalReads(t *testing.T, c *freeagent.Client, info company.Info) {
	checkRead(t, c, "business_categories", company.ListBusinessCategories)
	checkRead(t, c, "tax_timeline", company.GetTaxTimeline)
	checkRead(t, c, "email_addresses", emailaddresses.List)
	checkRead(t, c, "mileage_settings", expenses.GetMileageSettings)
	checkRead(t, c, "invoice_timeline", invoices.GetTimeline)
	checkRead(t, c, "invoice_default_text", invoices.GetDefaultAdditionalText)
	checkRead(t, c, "estimate_default_text", estimates.GetDefaultAdditionalText)
	checkCollection(t, c, "recurring_invoices", invoices.ListRecurring, invoices.ListRecurringOptions{}, invoices.GetRecurring)
	checkCollection(t, c, "credit_note_reconciliations", creditnotereconciliations.List, creditnotereconciliations.ListOptions{}, creditnotereconciliations.Get)
	t.Run("tracking_groups", func(t *testing.T) {
		groups, err := trackinggroups.List(t.Context(), c, trackinggroups.ListOptions{})
		if err != nil {
			if os.Getenv("FREEAGENT_ALLOW_TRACKING_GROUPS_DENIED") == "1" && trackingGroupsDenied(err) {
				t.Skip("sandbox denied tracking group access (HTTP 403); list and detail unverified")
			}
			t.Fatal(err)
		}
		checkList(t, c, groups, trackinggroups.Get)
	})
	checkCollection(t, c, "capital_assets", capitalassets.List, capitalassets.ListOptions{}, func(ctx context.Context, c *freeagent.Client, id string) (capitalassets.Asset, error) {
		return capitalassets.Get(ctx, c, id, capitalassets.GetOptions{})
	})
	t.Run("capital_asset_types", func(t *testing.T) {
		items, err := capitalassets.ListTypes(t.Context(), c)
		if err != nil {
			t.Fatal(err)
		}
		checkList(t, c, items, capitalassets.GetType)
	})
	t.Run("hire_purchases", func(t *testing.T) {
		items, err := hirepurchases.List(t.Context(), c)
		if err != nil {
			t.Fatal(err)
		}
		checkList(t, c, items, hirepurchases.Get)
	})
	t.Run("properties", func(t *testing.T) {
		if info.Type != "UkUnincorporatedLandlord" {
			t.Skip("requires an unincorporated landlord")
		}
		items, err := properties.List(t.Context(), c)
		if err != nil {
			t.Fatal(err)
		}
		checkList(t, c, items, properties.Get)
	})
	t.Run("notes", func(t *testing.T) {
		parents, err := contacts.List(t.Context(), c, contacts.ListOptions{View: "all"})
		if err != nil {
			t.Fatal(err)
		}
		if len(parents) == 0 {
			t.Skip("no contact for notes")
		}
		id, err := parents[0].ID()
		if err != nil {
			t.Fatal("invalid contact ID")
		}
		items, err := notes.List(t.Context(), c, notes.Parent{ContactID: id})
		if err != nil {
			t.Fatal(err)
		}
		checkList(t, c, items, notes.Get)
	})
}

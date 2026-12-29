package projects

import (
	"maps"
	"testing"

	"github.com/ohheyrj/go-freeagent/internal/testutil"
)

func TestGet(t *testing.T) {
	client := testutil.MockSingleGET(t, "/projects/17", `{"project": {
		"url": "https://api.freeagent.com/v2/projects/17",
		"name": "Consulting",
		"status": "Active",
		"contact": "https://api.freeagent.com/v2/contacts/23",
		"currency": "GBP",
		"contact_name": "Acme Trading",
		"contract_po_reference": "PO-42",
		"budget": 0,
		"budget_units": "Hours",
		"hours_per_day": "7.5",
		"normal_billing_rate": "125.00",
		"billing_period": "hour",
		"uses_project_invoice_sequence": true,
		"is_ir35": true,
		"include_unbilled_time_in_profitability": true,
		"is_deletable": true,
		"starts_on": "2026-01-01",
		"ends_on": "2026-06-30",
		"created_at": "2025-12-01T12:00:00Z",
		"updated_at": "2026-01-02T12:00:00Z"
	}}`)
	got, err := Get(t.Context(), client, "17")
	if err != nil {
		t.Fatal(err)
	}
	want := Project{
		URL:                                "https://api.freeagent.com/v2/projects/17",
		Name:                               "Consulting",
		Status:                             "Active",
		ContactURL:                         "https://api.freeagent.com/v2/contacts/23",
		Currency:                           "GBP",
		ContactName:                        "Acme Trading",
		ContractPOReference:                "PO-42",
		Budget:                             "0",
		BudgetUnits:                        BudgetHours,
		HoursPerDay:                        "7.5",
		NormalBillingRate:                  "125.00",
		BillingPeriod:                      BillingHour,
		UsesProjectInvoiceSequence:         true,
		IsIR35:                             true,
		IncludeUnbilledTimeInProfitability: true,
		IsDeletable:                        true,
		StartsOn:                           "2026-01-01",
		EndsOn:                             "2026-06-30",
		CreatedAt:                          "2025-12-01T12:00:00Z",
		UpdatedAt:                          "2026-01-02T12:00:00Z",
	}
	if got != want {
		t.Errorf("project = %+v, want %+v", got, want)
	}
}

func TestList(t *testing.T) {
	for _, view := range []string{"active", "completed", "cancelled", "hidden"} {
		t.Run(view, func(t *testing.T) {
			client := testutil.MockSingleGET(t, "/projects?page=1&per_page=100&view="+view, `{"projects":[{"name":"Consulting"}]}`)
			got, err := List(t.Context(), client, view)
			if err != nil {
				t.Fatal(err)
			}
			if len(got) != 1 || got[0].Name != "Consulting" {
				t.Errorf("unexpected projects: %+v", got)
			}
		})
	}
}

func TestListRejectsInvalidView(t *testing.T) {
	if _, err := List(t.Context(), testutil.NoRequests(t), "unknown"); err == nil {
		t.Fatal("expected invalid view error")
	}
}

func TestFetchNames(t *testing.T) {
	client := testutil.MockSingleGET(t, "/projects?page=1&per_page=100", `{"projects":[{"url":"/projects/17","name":"Consulting"},{"url":"/projects/18","name":"Design"}]}`)
	got, err := FetchNames(t.Context(), client)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{"/projects/17": "Consulting", "/projects/18": "Design"}
	if !maps.Equal(got, want) {
		t.Errorf("names = %v, want %v", got, want)
	}
}

func TestMalformedResponses(t *testing.T) {
	if _, err := Get(t.Context(), testutil.MockSingleGET(t, "/projects/17", "{"), "17"); err == nil {
		t.Error("Get accepted malformed JSON")
	}
	if _, err := FetchNames(t.Context(), testutil.MockSingleGET(t, "/projects?page=1&per_page=100", "{")); err == nil {
		t.Error("FetchNames accepted malformed JSON")
	}
}

func TestProjectID(t *testing.T) {
	for _, raw := range []string{"/projects/17", "https://api.freeagent.com/v2/projects/17/?view=active#details"} {
		if id, err := (Project{URL: raw}).ID(); err != nil || id != "17" {
			t.Errorf("ID for %q = %q, %v; want 17 and no error", raw, id, err)
		}
	}
	for _, raw := range []string{"", "/projects/", "/projects/0", "/projects/-1", "/projects/abc", "/projects/%zz", "/projects/18446744073709551616"} {
		if id, err := (Project{URL: raw}).ID(); err == nil || id != "" {
			t.Errorf("ID for %q = %q, %v; want empty ID and error", raw, id, err)
		}
	}
}

func TestGetRejectsInvalidID(t *testing.T) {
	client := testutil.NoRequests(t)
	for _, id := range []string{"", "0", "-1", "abc", "/projects/17", "18446744073709551616"} {
		if _, err := Get(t.Context(), client, id); err == nil {
			t.Errorf("Get accepted project ID %q", id)
		}
	}
}

func TestDelete(t *testing.T) {
	testutil.CheckDelete(t, Delete, "project ID", "42", "/projects/42")
}

//go:build integration

package integration_test

import (
	"context"
	"errors"
	"os"
	"testing"

	"github.com/ohheyrj/go-freeagent"
	"github.com/ohheyrj/go-freeagent/bills"
	"github.com/ohheyrj/go-freeagent/company"
	"github.com/ohheyrj/go-freeagent/contacts"
	"github.com/ohheyrj/go-freeagent/creditnotes"
	"github.com/ohheyrj/go-freeagent/estimates"
	"github.com/ohheyrj/go-freeagent/expenses"
	"github.com/ohheyrj/go-freeagent/internal/validate"
	"github.com/ohheyrj/go-freeagent/invoices"
	"github.com/ohheyrj/go-freeagent/pricelistitems"
	"github.com/ohheyrj/go-freeagent/projects"
	"github.com/ohheyrj/go-freeagent/stockitems"
	"github.com/ohheyrj/go-freeagent/tasks"
	"github.com/ohheyrj/go-freeagent/timeslips"
	"github.com/ohheyrj/go-freeagent/users"
)

// checkCompanyID fails closed. Only read-only tests may opt out by leaving
// FREEAGENT_SANDBOX_COMPANY_ID unset.
func checkCompanyID(expected, actual string) error {
	if validate.ID("company", expected) != nil {
		return errors.New("FREEAGENT_SANDBOX_COMPANY_ID must be a positive numeric ID")
	}
	if actual != expected {
		return errors.New("sandbox company does not match FREEAGENT_SANDBOX_COMPANY_ID")
	}
	return nil
}

func TestCheckCompanyID(t *testing.T) {
	for _, tc := range []struct{ expected, actual string }{
		{"", ""}, {"", "42"}, {"0", "0"}, {"invalid", "invalid"}, {"42", ""}, {"42", "43"},
	} {
		if checkCompanyID(tc.expected, tc.actual) == nil {
			t.Errorf("accepted expected=%q, actual=%q", tc.expected, tc.actual)
		}
	}
	if err := checkCompanyID("42", "42"); err != nil {
		t.Fatal(err)
	}
}

func TestSandboxReads(t *testing.T) {
	c := sandboxClient(t)
	// Check in the parent so a subtest filter cannot bypass the company pin.
	info, err := company.GetInfo(t.Context(), c)
	if err != nil {
		t.Fatal(err)
	}
	if expected, pinned := os.LookupEnv("FREEAGENT_SANDBOX_COMPANY_ID"); pinned {
		if err := checkCompanyID(expected, info.ID); err != nil {
			t.Fatal(err)
		}
	}
	t.Run("company", func(t *testing.T) {
		if info.Name == "" || info.Currency == "" {
			t.Error("company response missing name or currency")
		}
	})
	t.Run("current_user", func(t *testing.T) {
		user, err := users.GetCurrent(t.Context(), c)
		if err != nil {
			t.Fatal(err)
		}
		checkGet(t, c, user, users.Get)
	})
	t.Run("users", func(t *testing.T) {
		items, err := users.List(t.Context(), c)
		if err != nil {
			t.Fatal(err)
		}
		checkList(t, c, items, users.Get)
	})
	checkCollection(t, c, "contacts", contacts.List, contacts.ListOptions{View: "all"}, contacts.Get)
	checkCollection(t, c, "projects", projects.List, "active", projects.Get)
	checkCollection(t, c, "invoices", invoices.List, invoices.ListOptions{}, invoices.Get)
	checkCollection(t, c, "tasks", tasks.List, "", tasks.Get)
	checkCollection(t, c, "timeslips", timeslips.List, timeslips.ListOptions{}, timeslips.Get)
	checkCollection(t, c, "estimates", estimates.List, estimates.ListOptions{}, estimates.Get)
	checkCollection(t, c, "bills", bills.List, bills.ListOptions{}, bills.Get)
	checkCollection(t, c, "expenses", expenses.List, expenses.ListOptions{}, expenses.Get)
	checkCollection(t, c, "credit_notes", creditnotes.List, creditnotes.ListOptions{}, creditnotes.Get)
	checkCollection(t, c, "price_list_items", pricelistitems.List, pricelistitems.ListOptions{}, pricelistitems.Get)
	checkCollection(t, c, "stock_items", stockitems.List, stockitems.ListOptions{}, stockitems.Get)
	t.Run("bank", func(t *testing.T) { checkBank(t, c) })
	t.Run("accounting", func(t *testing.T) { checkAccounting(t, c, info) })
	t.Run("tax", func(t *testing.T) { checkTax(t, c, info) })
	checkAdditionalReads(t, c, info)
}

type resource interface{ ID() (string, error) }

func checkCollection[T resource, O any](t *testing.T, c *freeagent.Client, name string,
	list func(context.Context, *freeagent.Client, O) ([]T, error), opts O,
	get func(context.Context, *freeagent.Client, string) (T, error),
) {
	t.Helper()
	t.Run(name, func(t *testing.T) {
		items, err := list(t.Context(), c, opts)
		if err != nil {
			t.Fatal(err)
		}
		checkList(t, c, items, get)
	})
}

func checkList[T resource](t *testing.T, c *freeagent.Client, items []T, get func(context.Context, *freeagent.Client, string) (T, error)) {
	t.Helper()
	if items == nil {
		t.Fatal("expected a collection, got nil")
	}
	t.Run("get", func(t *testing.T) {
		if len(items) == 0 {
			t.Skip("no matching sandbox records to retrieve")
		}
		checkGet(t, c, items[0], get)
	})
}

func checkGet[T resource](t *testing.T, c *freeagent.Client, item T, get func(context.Context, *freeagent.Client, string) (T, error)) {
	t.Helper()
	id, err := item.ID()
	if err != nil {
		t.Fatal("invalid source resource ID")
	}
	saved, err := get(t.Context(), c, id)
	if err != nil {
		t.Fatal(err)
	}
	if got, err := saved.ID(); err != nil || got != id {
		t.Error("GET did not return the requested resource ID")
	}
}

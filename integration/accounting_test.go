//go:build integration

package integration_test

import (
	"reflect"
	"testing"
	"time"

	"github.com/ohheyrj/go-freeagent"
	"github.com/ohheyrj/go-freeagent/accounting"
	"github.com/ohheyrj/go-freeagent/accountlocks"
	"github.com/ohheyrj/go-freeagent/cashflow"
	"github.com/ohheyrj/go-freeagent/categories"
	"github.com/ohheyrj/go-freeagent/company"
	"github.com/ohheyrj/go-freeagent/journalsets"
	"github.com/ohheyrj/go-freeagent/transactions"
)

func init() {
	models["balance_sheet"] = reflect.TypeFor[accounting.BalanceSheet]()
	models["profit_and_loss_summary"] = reflect.TypeFor[accounting.ProfitAndLossSummary]()
	models["trial_balance_summary"] = reflect.TypeFor[[]accounting.TrialBalanceSummaryItem]()
	models["transactions"] = reflect.TypeFor[[]transactions.Transaction]()
	models["transaction"] = reflect.TypeFor[transactions.Transaction]()
	models["cashflow"] = reflect.TypeFor[cashflow.Summary]()
	for _, key := range []string{"income_categories", "admin_expenses_categories", "cost_of_sales_categories", "general_categories"} {
		models[key] = reflect.TypeFor[[]categories.Category]()
	}
	models["journal_sets"] = reflect.TypeFor[[]journalsets.Set]()
	models["journal_set"] = reflect.TypeFor[journalsets.Set]()
	models["account_locks"] = reflect.TypeFor[[]accountlocks.Lock]()
}

func checkAccounting(t *testing.T, c *freeagent.Client, info company.Info) {
	now := time.Now().UTC()
	to := now.Format(time.DateOnly)
	from := now.AddDate(0, 0, -29).Format(time.DateOnly)
	if start := info.FreeagentStartDate; start > from && start <= to {
		from = start
	}

	t.Run("balance_sheet", func(t *testing.T) {
		sheet, err := accounting.GetBalanceSheet(t.Context(), c, accounting.BalanceSheetOptions{AsAtDate: to})
		if err != nil {
			t.Fatal(err)
		}
		if sheet.AsAtDate != to {
			t.Error("balance sheet did not return the requested date")
		}
	})
	t.Run("balance_sheet_opening_balances", func(t *testing.T) {
		if _, err := accounting.GetBalanceSheetOpeningBalances(t.Context(), c); err != nil {
			t.Fatal(err)
		}
	})
	t.Run("profit_and_loss_summary", func(t *testing.T) {
		if _, err := accounting.GetProfitAndLossSummary(t.Context(), c); err != nil {
			t.Fatal(err)
		}
	})
	t.Run("trial_balance_summary", func(t *testing.T) {
		opts := accounting.TrialBalanceSummaryOptions{FromDate: from, ToDate: to}
		if _, err := accounting.GetTrialBalanceSummary(t.Context(), c, opts); err != nil {
			t.Fatal(err)
		}
	})
	t.Run("trial_balance_opening_balances", func(t *testing.T) {
		if _, err := accounting.GetTrialBalanceOpeningBalances(t.Context(), c); err != nil {
			t.Fatal(err)
		}
	})
	checkCollection(t, c, "transactions", transactions.List, transactions.ListOptions{FromDate: from, ToDate: to}, transactions.Get)
	t.Run("cashflow", func(t *testing.T) {
		if _, err := cashflow.Get(t.Context(), c, from, to); err != nil {
			t.Fatal(err)
		}
	})
	t.Run("categories", func(t *testing.T) {
		groups, err := categories.List(t.Context(), c, categories.ListOptions{IncludeSubAccounts: true})
		if err != nil {
			t.Fatal(err)
		}
		t.Run("get", func(t *testing.T) {
			for _, group := range [][]categories.Category{groups.Income, groups.AdminExpenses, groups.CostOfSales, groups.General} {
				if len(group) == 0 {
					continue
				}
				code := group[0].NominalCode
				got, err := categories.Get(t.Context(), c, code)
				if err != nil {
					t.Fatal(err)
				}
				if got.NominalCode != code {
					t.Error("GET did not return the requested nominal code")
				}
				return
			}
			t.Skip("no sandbox categories to retrieve")
		})
	})
	checkCollection(t, c, "journal_sets", journalsets.List, journalsets.ListOptions{}, journalsets.Get)
	t.Run("journal_set_opening_balances", func(t *testing.T) {
		if _, err := journalsets.GetOpeningBalances(t.Context(), c); err != nil {
			t.Fatal(err)
		}
	})
	t.Run("account_locks", func(t *testing.T) {
		if _, err := accountlocks.List(t.Context(), c); err != nil {
			t.Fatal(err)
		}
	})
}

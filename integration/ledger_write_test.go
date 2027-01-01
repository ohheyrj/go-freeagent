//go:build integration && sandboxwrites

package integration_test

import (
	"context"
	"crypto/rand"
	"errors"
	"maps"
	"math/big"
	"os"
	"regexp"
	"testing"
	"time"

	"github.com/ohheyrj/go-freeagent"
	"github.com/ohheyrj/go-freeagent/accounting"
	"github.com/ohheyrj/go-freeagent/bills"
	"github.com/ohheyrj/go-freeagent/categories"
	"github.com/ohheyrj/go-freeagent/expenses"
	"github.com/ohheyrj/go-freeagent/users"
)

func TestSandboxBillWrite(t *testing.T)    { runLedgerWrite(t, "bill", billStep) }
func TestSandboxExpenseWrite(t *testing.T) { runLedgerWrite(t, "expense", expenseStep) }

type ledgerStep func(category string, day time.Time) writeStep

func runLedgerWrite(t *testing.T, kind string, makeStep ledgerStep) {
	t.Helper()
	if os.Getenv("FREEAGENT_SANDBOX_LEDGER") != kind {
		t.Skip("sandbox ledger write disabled")
	}
	runSandboxWrite(t, withBalanceCheck(os.Getenv("FREEAGENT_SANDBOX_EXPENSE_CODE"), makeStep))
}

var expenseCode = regexp.MustCompile(`^[0-9]+$`)

func withBalanceCheck(code string, makeStep ledgerStep) writeStep {
	return func(ctx context.Context, c *freeagent.Client, gate *writeTransport) (err error) {
		if gate.currency != "GBP" || !expenseCode.MatchString(code) {
			return errors.New("ledger writes require a GBP sandbox and numeric FREEAGENT_SANDBOX_EXPENSE_CODE")
		}
		groups, err := categories.List(ctx, c, categories.ListOptions{})
		if err != nil {
			return err
		}
		category := sandboxURL + "/categories/" + code
		found := false
		for _, item := range groups.AdminExpenses {
			if item.NominalCode == code && item.URL == category && item.CapitalAssetTypeURL == "" && item.BankAccountURL == "" && item.UserURL == "" {
				found = true
				break
			}
		}
		if !found {
			return errors.New("sandbox category is not an eligible admin expense")
		}
		day := time.Now().UTC()
		return checkTrialBalance(ctx, c, gate, day, makeStep(category, day))
	}
}

func checkTrialBalance(ctx context.Context, c *freeagent.Client, gate *writeTransport, day time.Time, step writeStep) (err error) {
	date := day.Format(time.DateOnly)
	before, err := balanceRows(ctx, c, date)
	if err != nil {
		return err
	}
	// The child and contact cleanup defers must finish before the second snapshot.
	defer func() {
		check, cancel := context.WithTimeout(context.Background(), time.Minute)
		defer cancel()
		after, checkErr := balanceRows(check, c, date)
		if checkErr != nil {
			err = errors.Join(err, errors.New("could not verify trial balance after cleanup"), checkErr)
		} else if !maps.Equal(before, after) {
			err = errors.Join(err, errors.New("sandbox trial balance changed; inspect before retrying"))
		}
	}()
	return step(ctx, c, gate)
}

// Compare a multiset, not a grand total: matching debits and credits cancel out.
func balanceRows(ctx context.Context, c *freeagent.Client, date string) (map[accounting.TrialBalanceSummaryItem]int, error) {
	rows, err := accounting.GetTrialBalanceSummary(ctx, c, accounting.TrialBalanceSummaryOptions{ToDate: date})
	if err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, errors.New("empty sandbox trial balance")
	}
	counts := make(map[accounting.TrialBalanceSummaryItem]int)
	for _, row := range rows {
		amount, ok := new(big.Rat).SetString(row.Total)
		if !ok || row.NominalCode == "" {
			return nil, errors.New("invalid sandbox trial balance row")
		}
		row.Total = amount.RatString()
		counts[row]++
	}
	return counts, nil
}

func billStep(category string, day time.Time) writeStep {
	return withContact(func(ctx context.Context, c *freeagent.Client, gate *writeTransport, contactID string) error {
		contact := sandboxURL + "/contacts/" + contactID
		ref := "SDK-" + rand.Text()[:16]
		date := day.Format(time.DateOnly)
		bill := disposableChild{
			collection: sandboxURL + "/bills", parent: contact,
			create: func(marker string) (string, error) {
				item, err := bills.Create(ctx, c, bills.CreateOptions{
					ContactURL: contact, Reference: ref, Comments: marker, Currency: "GBP", DatedOn: date, DueOn: day.AddDate(0, 0, 30).Format(time.DateOnly),
					BillItems: []bills.BillItemOptions{{CategoryURL: category, Description: "SDK test service", TotalValue: "0.01"}},
				})
				if err != nil {
					return "", err
				}
				return item.ID()
			},
			read: func(ctx context.Context, id string) (childRecord, error) {
				b, err := bills.Get(ctx, c, id)
				if err != nil {
					return childRecord{}, err
				}
				if b.Reference != ref || b.DatedOn != date || b.Currency != "GBP" || b.Status != "Open" || b.PaidOn != "" || b.IsPaidByHirePurchase || b.RebilledOnInvoiceItemURL != "" || !matchesPence(b.TotalValue, 1) || !matchesPence(b.DueValue, 1) {
					return childRecord{}, errors.New("unexpected sandbox bill identity, amount or payment state")
				}
				return childRecord{b.URL, b.ContactURL, b.Comments}, nil
			},
			rename: func(id, marker string) error { return bills.Update(ctx, c, id, bills.UpdateOptions{Comments: &marker}) },
			remove: bills.Delete,
		}
		return bill.run(ctx, c, gate, nil)
	})
}

func expenseStep(category string, day time.Time) writeStep {
	return func(ctx context.Context, c *freeagent.Client, gate *writeTransport) error {
		id, err := users.CurrentID(ctx, c)
		if err != nil {
			return err
		}
		user := sandboxURL + "/users/" + id
		date := day.Format(time.DateOnly)
		expense := disposableChild{
			collection: sandboxURL + "/expenses", parent: user,
			create: func(marker string) (string, error) {
				item, err := expenses.Create(ctx, c, expenses.CreateOptions{ExpenseFields: expenses.ExpenseFields{
					UserURL: user, CategoryURL: category, DatedOn: date, Description: marker, Currency: "GBP", GrossValue: "-0.01",
				}})
				if err != nil {
					return "", err
				}
				return item.ID()
			},
			read: func(ctx context.Context, id string) (childRecord, error) {
				e, err := expenses.Get(ctx, c, id)
				if err != nil {
					return childRecord{}, err
				}
				if e.CategoryURL != category || e.DatedOn != date || e.Currency != "GBP" || !matchesPence(e.GrossValue.String(), -1) || e.RebilledOnInvoiceURL != "" || e.CapitalAssetURL != "" || e.StockItemURL != "" {
					return childRecord{}, errors.New("unexpected sandbox expense category, amount or linked record")
				}
				return childRecord{e.ExpenseURL, e.UserURL, e.Description}, nil
			},
			rename: func(id, marker string) error {
				return expenses.Update(ctx, c, id, expenses.UpdateOptions{Description: &marker})
			},
			remove: expenses.Delete,
		}
		return expense.run(ctx, c, gate, nil)
	}
}

func matchesPence(value string, pence int64) bool {
	amount, ok := new(big.Rat).SetString(value)
	return ok && amount.Cmp(big.NewRat(pence, 100)) == 0
}

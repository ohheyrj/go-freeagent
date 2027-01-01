//go:build integration

package integration_test

import (
	"reflect"
	"testing"

	"github.com/ohheyrj/go-freeagent"
	"github.com/ohheyrj/go-freeagent/attachments"
	"github.com/ohheyrj/go-freeagent/bank"
	"github.com/ohheyrj/go-freeagent/bankfeeds"
)

func init() {
	models["bank_account"] = reflect.TypeFor[bank.Account]()
	models["bank_accounts"] = reflect.TypeFor[[]bank.Account]()
	models["bank_transaction"] = reflect.TypeFor[bank.Transaction]()
	models["bank_transactions"] = reflect.TypeFor[[]bank.Transaction]()
	models["bank_transaction_explanation"] = reflect.TypeFor[bank.TransactionExplanation]()
	models["bank_transaction_explanations"] = reflect.TypeFor[[]bank.TransactionExplanation]()
	models["attachments"] = reflect.TypeFor[[]bank.TransactionExplanationAttachment]()
	models["attachment"] = reflect.TypeFor[attachments.Attachment]()
	models["bank_feed"] = reflect.TypeFor[bankfeeds.Feed]()
	models["bank_feeds"] = reflect.TypeFor[[]bankfeeds.Feed]()
}

func checkBank(t *testing.T, c *freeagent.Client) {
	t.Helper()
	t.Run("bankfeeds", func(t *testing.T) {
		feeds, err := bankfeeds.List(t.Context(), c)
		if err != nil {
			t.Fatal(err)
		}
		checkList(t, c, feeds, bankfeeds.Get)
	})
	t.Run("accounts", func(t *testing.T) {
		accounts, err := bank.ListAccounts(t.Context(), c, "")
		if err != nil {
			t.Fatal(err)
		}
		checkList(t, c, accounts, bank.Get)
		if len(accounts) == 0 {
			t.Skip("no sandbox bank accounts for transactions or explanations")
		}
		accountID, err := accounts[0].ID()
		if err != nil {
			t.Fatal("invalid bank account ID")
		}
		checkCollection(t, c, "transactions", bank.ListTransactions, bank.ListTransactionsOptions{AccountID: accountID}, bank.GetTransaction)
		t.Run("explanations", func(t *testing.T) {
			items, err := bank.ListTransactionExplanations(t.Context(), c, accountID)
			if err != nil {
				t.Fatal(err)
			}
			checkList(t, c, items, bank.GetTransactionExplanation)
			t.Run("attachments", func(t *testing.T) {
				if len(items) == 0 {
					t.Skip("no sandbox explanations to check for attachments")
				}
				explanation := items[0]
				for _, item := range items {
					if item.HasAttachment() {
						explanation = item
						break
					}
				}
				id, err := explanation.ID()
				if err != nil {
					t.Fatal("invalid explanation ID")
				}
				files, err := bank.ListTransactionExplanationAttachments(t.Context(), c, id)
				if err != nil {
					t.Fatal(err)
				}
				if files == nil {
					t.Fatal("expected an attachment collection, got nil")
				}
				t.Run("get", func(t *testing.T) {
					if len(files) == 0 {
						t.Skip("no sandbox attachment metadata to retrieve")
					}
					checkGet(t, c, attachments.Attachment{URL: files[0].URL}, attachments.Get)
				})
			})
		})
	})
}

//go:build integration && sandboxwrites

package integration_test

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/ohheyrj/go-freeagent"
	"github.com/ohheyrj/go-freeagent/accountlocks"
	"github.com/ohheyrj/go-freeagent/contacts"
	reconciliations "github.com/ohheyrj/go-freeagent/creditnotereconciliations"
	"github.com/ohheyrj/go-freeagent/creditnotes"
	"github.com/ohheyrj/go-freeagent/invoices"
)

func TestSandboxCreditNoteWrite(t *testing.T)     { runCreditWrite(t, "credit_note") }
func TestSandboxReconciliationWrite(t *testing.T) { runCreditWrite(t, "reconciliation") }

func runCreditWrite(t *testing.T, kind string) {
	t.Helper()
	if os.Getenv("FREEAGENT_SANDBOX_LEDGER") != kind {
		t.Skip("sandbox credit write disabled")
	}
	if kind == "reconciliation" && os.Getenv("FREEAGENT_SANDBOX_MARK_AS_SENT") != "1" {
		t.Skip("sandbox sent transitions disabled")
	}
	runSandboxWrite(t, creditLifecycle(kind == "reconciliation"))
}

func creditLifecycle(reconcile bool) writeStep {
	return func(ctx context.Context, c *freeagent.Client, gate *writeTransport) error {
		if gate.currency != "GBP" {
			return errors.New("credit tests require a GBP sandbox")
		}
		day := time.Now().UTC()
		date := day.Format(time.DateOnly)
		locks, err := accountlocks.List(ctx, c)
		if err != nil {
			return err
		}
		for _, lock := range locks.Locks {
			if lock.LockedToDate == "" || lock.LockedToDate >= date {
				return errors.New("sandbox posting date may be locked")
			}
		}
		return checkTrialBalance(ctx, c, gate, day, withContact(func(ctx context.Context, c *freeagent.Client, gate *writeTransport, contactID string) error {
			note := draftCreditNote(ctx, c, contactID, date)
			if !reconcile {
				return note.run(ctx, c, gate, nil)
			}
			return note.run(ctx, c, gate, func(noteID string) error {
				invoice := draftInvoice(ctx, c, contactID, date)
				return invoice.run(ctx, c, gate, func(invoiceID string) error {
					return reconcileDocuments(ctx, c, gate, date, contactID, noteID, invoiceID, note, invoice)
				})
			})
		}))
	}
}

func draftCreditNote(ctx context.Context, c *freeagent.Client, contactID, date string) disposableChild {
	contact := sandboxURL + "/contacts/" + contactID
	reference := "SDK-" + rand.Text()[:16]
	return disposableChild{
		collection: sandboxURL + "/credit_notes", parent: contact,
		create: func(marker string) (string, error) {
			item, err := creditnotes.Create(ctx, c, creditnotes.CreateOptions{
				ContactURL: contact, Reference: reference, PaymentTermsInDays: 30, DatedOn: date, Currency: "GBP", Comments: marker,
				CreditNoteItems: []creditnotes.CreateItemOptions{{ItemType: "Services", Description: "SDK test service", Quantity: "1", Price: "-1.00"}},
			})
			if err != nil {
				return "", err
			}
			return item.ID()
		},
		read: func(ctx context.Context, id string) (childRecord, error) {
			item, err := creditnotes.Get(ctx, c, id)
			if err != nil {
				return childRecord{}, err
			}
			if item.Status != "Draft" || item.Reference != reference || item.Currency != "GBP" || item.DatedOn != date || item.RefundedOn != "" || item.WrittenOffDate != "" {
				return childRecord{}, errors.New("unexpected sandbox credit note identity or status")
			}
			return childRecord{item.URL, item.ContactURL, item.Comments}, nil
		},
		rename: func(id, marker string) error {
			return creditnotes.Update(ctx, c, id, creditnotes.UpdateOptions{Comments: &marker})
		},
		remove: creditnotes.Delete,
	}
}

func reconcileDocuments(ctx context.Context, c *freeagent.Client, gate *writeTransport, date, contactID, noteID, invoiceID string, note, invoice disposableChild) (err error) {
	// The draft readers validate the unique references before the status changes.
	n, err := note.read(ctx, noteID)
	if err != nil {
		return err
	}
	i, err := invoice.read(ctx, invoiceID)
	if err != nil {
		return err
	}
	parent := sandboxURL + "/contacts/" + contactID
	if n.resource != note.collection+"/"+noteID || i.resource != invoice.collection+"/"+invoiceID || n.parent != parent || i.parent != parent {
		return errors.New("unexpected reconciliation parents")
	}
	check := func(ctx context.Context, invoiceStatus, noteStatus string, due int64) error {
		inv, e := invoices.Get(ctx, c, invoiceID)
		if e != nil {
			return e
		}
		if inv.URL != i.resource || inv.Comments != i.name || inv.ContactURL != parent ||
			inv.Currency != "GBP" || inv.DatedOn != date || inv.Status != invoiceStatus ||
			inv.SendNewInvoiceEmails || inv.SendReminderEmails || inv.SendThankYouEmails ||
			!matchesPence(inv.TotalValue, 100) || !matchesPence(inv.DueValue, due) {
			return errors.New("unexpected invoice identity, status, email settings or balance")
		}
		cn, e := creditnotes.Get(ctx, c, noteID)
		if e != nil {
			return e
		}
		if cn.URL != n.resource || cn.Comments != n.name || cn.ContactURL != parent ||
			cn.Currency != "GBP" || cn.DatedOn != date || cn.Status != noteStatus ||
			cn.RefundedOn != "" || cn.WrittenOffDate != "" ||
			!matchesPence(cn.TotalValue, -100) || !matchesPence(cn.DueValue, -due) {
			return errors.New("unexpected credit note identity, status or balance")
		}
		return nil
	}
	checkContact := func() error {
		contact, e := contacts.Get(ctx, c, contactID)
		if e != nil {
			return e
		}
		if contact.URL != parent || contact.Email != "" || contact.BillingEmail != "" {
			return errors.New("unexpected reconciliation contact or email address")
		}
		return nil
	}
	if err = checkContact(); err != nil {
		return err
	}
	if err = check(ctx, "Draft", "Draft", 100); err != nil {
		return err
	}
	// Restore only transitions confirmed by this run. An uncertain link must not
	// be detached indirectly by reverting or deleting either parent.
	invoiceStatus, noteStatus := "Draft", "Draft"
	restore := func() error {
		cleanup, cancel := context.WithTimeout(context.Background(), time.Minute)
		defer cancel()
		if e := check(cleanup, invoiceStatus, noteStatus, 100); e != nil {
			return e
		}
		if invoiceStatus == "Open" {
			gate.transitionURL = i.resource + "/transitions/mark_as_draft"
			if e := invoices.SetStatus(cleanup, c, invoiceID, invoices.MarkAsDraft); e != nil {
				return e
			}
			if e := check(cleanup, "Draft", noteStatus, 100); e != nil {
				return e
			}
		}
		if noteStatus == "Open" {
			gate.transitionURL = n.resource + "/transitions/mark_as_draft"
			if e := creditnotes.SetStatus(cleanup, c, noteID, creditnotes.MarkAsDraft); e != nil {
				return e
			}
			return check(cleanup, "Draft", "Draft", 100)
		}
		return nil
	}
	defer func() {
		if !errors.Is(err, errKeepParents) {
			if e := restore(); e != nil {
				err = errors.Join(err, e, errKeepParents)
			}
		}
		gate.transitionURL = ""
	}()
	gate.transitionURL = i.resource + "/transitions/mark_as_sent"
	if err = invoices.SetStatus(ctx, c, invoiceID, invoices.MarkAsSent); err != nil {
		return err
	}
	invoiceStatus = "Open"
	if err = check(ctx, "Open", "Draft", 100); err != nil {
		return err
	}
	if err = checkContact(); err != nil {
		return err
	}
	gate.transitionURL = n.resource + "/transitions/mark_as_sent"
	if err = creditnotes.SetStatus(ctx, c, noteID, creditnotes.MarkAsSent); err != nil {
		return err
	}
	noteStatus = "Open"
	checkBalances := func(ctx context.Context, due int64) error { return check(ctx, "Open", "Open", due) }
	if err = checkBalances(ctx, 100); err != nil {
		return err
	}
	return reconcileOpen(ctx, c, gate, date, n.resource, i.resource, checkBalances)
}

// A reconciliation has no text marker. Its two test-created links, date, currency
// and exact amount must match before either mutation.
func reconcileOpen(ctx context.Context, c *freeagent.Client, gate *writeTransport, date, note, invoice string, checkBalances func(context.Context, int64) error) (err error) {
	const collection = sandboxURL + "/credit_note_reconciliations"
	gate.postURL = collection
	item, err := reconciliations.Create(ctx, c, reconciliations.CreateOptions{CreditNoteURL: note, InvoiceURL: invoice, GrossValue: "0.01", Currency: "GBP", DatedOn: date})
	gate.postURL = ""
	if err != nil {
		// A timeout or unreadable success response may leave a live link without an ID.
		var api *freeagent.APIError
		if !errors.As(err, &api) || (api.StatusCode != 422 && api.StatusCode != 400) {
			err = errors.Join(err, errKeepParents)
		}
		return fmt.Errorf("create reconciliation between open documents: %w", err)
	}
	id, err := item.ID()
	if err != nil {
		return errors.Join(err, errKeepParents)
	}
	target := collection + "/" + id
	verify := func(ctx context.Context, allowed ...int64) error {
		got, err := reconciliations.Get(ctx, c, id)
		if err != nil {
			return err
		}
		if got.URL != target || got.InvoiceURL != invoice || got.CreditNoteURL != note || got.Currency != "GBP" || got.DatedOn != date {
			return errors.New("unexpected sandbox reconciliation links or details")
		}
		for _, pence := range allowed {
			if matchesPence(got.GrossValue.String(), pence) {
				return checkBalances(ctx, 100-pence)
			}
		}
		return errors.New("unexpected sandbox reconciliation amount")
	}
	defer func() {
		cleanup, cancel := context.WithTimeout(context.Background(), time.Minute)
		defer cancel()
		if checkErr := verify(cleanup, 1, 2); checkErr != nil {
			err = errors.Join(err, checkErr, errKeepParents)
			return
		}
		gate.ownedURL = target
		deleteErr := reconciliations.Delete(cleanup, c, id)
		gate.ownedURL = ""
		if deleteErr != nil {
			err = errors.Join(err, deleteErr, errKeepParents)
			return
		}
		_, getErr := reconciliations.Get(cleanup, c, id)
		var api *freeagent.APIError
		if !errors.As(getErr, &api) || api.StatusCode != 404 {
			err = errors.Join(err, errors.New("reconciliation deletion not confirmed"), errKeepParents)
		}
	}()
	if err = verify(ctx, 1); err != nil {
		return err
	}
	amount := json.Number("0.02")
	gate.ownedURL = target
	err = reconciliations.Update(ctx, c, id, reconciliations.UpdateOptions{GrossValue: &amount})
	gate.ownedURL = ""
	if err != nil {
		return err
	}
	return verify(ctx, 2)
}

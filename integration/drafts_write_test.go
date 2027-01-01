//go:build integration && sandboxwrites

package integration_test

import (
	"context"
	"crypto/rand"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/ohheyrj/go-freeagent"
	"github.com/ohheyrj/go-freeagent/estimates"
	"github.com/ohheyrj/go-freeagent/invoices"
)

func TestSandboxDraftEstimateWrite(t *testing.T) {
	runDraftWrite(t, estimateLifecycle)
}

func TestSandboxDraftInvoiceWrite(t *testing.T) {
	runDraftWrite(t, invoiceLifecycle)
}

func runDraftWrite(t *testing.T, step contactStep) {
	t.Helper()
	if os.Getenv("FREEAGENT_SANDBOX_DRAFTS") != "1" {
		t.Skip("sandbox draft writes disabled")
	}
	runSandboxWrite(t, withContact(step))
}

func estimateLifecycle(ctx context.Context, c *freeagent.Client, gate *writeTransport, contactID string) error {
	contact := sandboxURL + "/contacts/" + contactID
	reference := "SDK-" + rand.Text()[:16]
	draft := disposableChild{
		collection: sandboxURL + "/estimates", parent: contact,
		create: func(marker string) (string, error) {
			item, err := estimates.Create(ctx, c, estimates.CreateOptions{
				ContactURL: contact, Reference: reference, EstimateType: "Estimate", Status: "Draft",
				DatedOn: time.Now().UTC().Format(time.DateOnly), Currency: "GBP", Notes: marker,
				EstimateItems: []estimates.CreateItemOptions{{ItemType: "Services", Description: "SDK test service", Quantity: "1", Price: "1.00"}},
			})
			if err != nil {
				return "", err
			}
			return item.ID()
		},
		read: func(ctx context.Context, id string) (childRecord, error) {
			item, err := estimates.Get(ctx, c, id)
			if err != nil {
				return childRecord{}, err
			}
			if item.Status != "Draft" || item.Reference != reference {
				return childRecord{}, errors.New("unexpected sandbox estimate status or reference")
			}
			return childRecord{item.URL, item.ContactURL, item.Notes}, nil
		},
		rename: func(id, marker string) error {
			return estimates.Update(ctx, c, id, estimates.UpdateOptions{Notes: &marker})
		},
		remove: estimates.Delete,
	}
	return draft.run(ctx, c, gate, nil)
}

func invoiceLifecycle(ctx context.Context, c *freeagent.Client, gate *writeTransport, contactID string) error {
	return draftInvoice(ctx, c, contactID, time.Now().UTC().Format(time.DateOnly)).run(ctx, c, gate, nil)
}

func draftInvoice(ctx context.Context, c *freeagent.Client, contactID, date string) disposableChild {
	contact := sandboxURL + "/contacts/" + contactID
	reference := "SDK-" + rand.Text()[:16]
	return disposableChild{
		collection: sandboxURL + "/invoices", parent: contact,
		create: func(marker string) (string, error) {
			disabled := false
			item, err := invoices.Create(ctx, c, invoices.CreateOptions{
				ContactURL: contact, Reference: reference, PaymentTermsInDays: 30,
				DatedOn: date, Currency: "GBP", Comments: marker,
				SendNewInvoiceEmails: false, SendReminderEmails: &disabled, SendThankYouEmails: &disabled,
				InvoiceItems: []invoices.InvoiceItem{{ItemType: "Services", Description: "SDK test service", Quantity: "1", Price: "1.00"}},
			})
			if err != nil {
				return "", err
			}
			return item.ID()
		},
		read: func(ctx context.Context, id string) (childRecord, error) {
			item, err := invoices.Get(ctx, c, id)
			if err != nil {
				return childRecord{}, err
			}
			if item.Status != "Draft" || item.Reference != reference {
				return childRecord{}, errors.New("unexpected sandbox invoice status or reference")
			}
			return childRecord{item.URL, item.ContactURL, item.Comments}, nil
		},
		rename: func(id, marker string) error {
			return invoices.Update(ctx, c, id, invoices.UpdateOptions{Comments: &marker})
		},
		remove: invoices.Delete,
	}
}

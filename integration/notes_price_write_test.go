//go:build integration && sandboxwrites

package integration_test

import (
	"context"
	"crypto/rand"
	"errors"
	"net/url"
	"testing"

	"github.com/ohheyrj/go-freeagent"
	"github.com/ohheyrj/go-freeagent/notes"
	"github.com/ohheyrj/go-freeagent/pricelistitems"
)

func TestSandboxNoteWrite(t *testing.T) {
	runSandboxWrite(t, withContact(noteLifecycle))
}

func noteLifecycle(ctx context.Context, c *freeagent.Client, gate *writeTransport, contactID string) error {
	parent := sandboxURL + "/contacts/" + contactID
	note := disposableChild{
		collection: sandboxURL + "/notes", parent: parent, query: "?contact=" + url.QueryEscape(parent),
		create: func(marker string) (string, error) {
			n, err := notes.Create(ctx, c, notes.Parent{ContactID: contactID}, marker)
			if err != nil {
				return "", err
			}
			return n.ID()
		},
		read: func(ctx context.Context, id string) (childRecord, error) {
			n, err := notes.Get(ctx, c, id)
			return childRecord{n.URL, n.ParentURL, n.Note}, err
		},
		rename: func(id, marker string) error {
			_, err := notes.Update(ctx, c, id, marker)
			return err
		},
		remove: notes.Delete,
	}
	return note.run(ctx, c, gate, nil)
}

func TestSandboxPriceListItemWrite(t *testing.T) {
	runSandboxWrite(t, priceItemLifecycle)
}

func priceItemLifecycle(ctx context.Context, c *freeagent.Client, gate *writeTransport) error {
	code := "SDK" + rand.Text()[:12]
	item := disposableChild{
		collection: sandboxURL + "/price_list_items",
		create: func(marker string) (string, error) {
			p, err := pricelistitems.Create(ctx, c, pricelistitems.CreateOptions{
				Code: code, Quantity: "1", ItemType: "Services", Description: marker, Price: "1.00",
			})
			if err != nil {
				return "", err
			}
			return p.ID()
		},
		read: func(ctx context.Context, id string) (childRecord, error) {
			p, err := pricelistitems.Get(ctx, c, id)
			if err != nil {
				return childRecord{}, err
			}
			if p.Code != code {
				return childRecord{}, errors.New("unexpected sandbox price list item code")
			}
			return childRecord{resource: p.URL, name: p.Description}, nil
		},
		rename: func(id, marker string) error {
			return pricelistitems.Update(ctx, c, id, pricelistitems.UpdateOptions{Description: &marker})
		},
		remove: pricelistitems.Delete,
	}
	return item.run(ctx, c, gate, nil)
}

package contacts

import (
	"context"
	"fmt"
	"net/http"

	"github.com/ohheyrj/go-freeagent"
	"github.com/ohheyrj/go-freeagent/internal/create"
	"github.com/ohheyrj/go-freeagent/internal/endpoint"
	"github.com/ohheyrj/go-freeagent/internal/resource"
	"github.com/ohheyrj/go-freeagent/internal/response"
	"github.com/ohheyrj/go-freeagent/internal/validate"
)

// Get fetches a contact by its positive numeric ID, not its resource URL.
func Get(ctx context.Context, c *freeagent.Client, contactID string) (Contact, error) {
	if err := validate.ID("contact", contactID); err != nil {
		return Contact{}, err
	}

	path := endpoint.Contacts + "/" + contactID
	result, err := response.Get[Contact](ctx, c, path, "contact")
	if err != nil {
		return Contact{}, fmt.Errorf("fetch contact: %w", err)
	}
	return result, nil
}

// List returns contacts matching opts, fetching all pages automatically.
func List(ctx context.Context, c *freeagent.Client, opts ListOptions) ([]Contact, error) {
	path := endpoint.Contacts
	switch opts.View {
	case "":
		// Let FreeAgent use its default view.
	case "all", "active", "clients", "suppliers", "active_projects",
		"completed_projects", "open_clients", "open_suppliers", "hidden":
		path += "?view=" + opts.View
	default:
		return nil, fmt.Errorf("invalid contact view %q", opts.View)
	}

	return freeagent.Paginate[Contact](ctx, c, path, "contacts")
}

// Delete removes a contact by its internal numeric ID.
func Delete(ctx context.Context, c *freeagent.Client, contactID string) error {
	return resource.Delete(ctx, c, "contact", endpoint.Contacts, contactID)
}

// Create adds a contact. Supply an organisation name or both first and last names.
// If FreeAgent returns only a Location header, the result contains just the URL.
func Create(ctx context.Context, c *freeagent.Client, opts CreateOptions) (Contact, error) {
	if err := validateCreate(opts); err != nil {
		return Contact{}, err
	}
	payload := struct {
		Contact CreateOptions `json:"contact"`
	}{Contact: opts}
	return create.Post[Contact](ctx, c, endpoint.Contacts, "contact", payload)
}

// Update changes only the supplied fields of a contact identified by its internal
// numeric ID. It does not fetch the contact before or after the update.
func Update(ctx context.Context, c *freeagent.Client, contactID string, opts UpdateOptions) error {
	if err := validate.ID("contact", contactID); err != nil {
		return err
	}
	if err := validateUpdate(opts); err != nil {
		return err
	}
	payload := struct {
		Contact UpdateOptions `json:"contact"`
	}{Contact: opts}
	if err := c.APIRequest(ctx, http.MethodPut, endpoint.Contacts+"/"+contactID, payload, nil); err != nil {
		return fmt.Errorf("update contact: %w", err)
	}
	return nil
}

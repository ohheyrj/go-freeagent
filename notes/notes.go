// Package notes manages FreeAgent notes on contacts and projects.
// These operations require Contacts and Projects access.
// See https://dev.freeagent.com/docs/notes.
package notes

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/ohheyrj/go-freeagent"
	"github.com/ohheyrj/go-freeagent/internal/create"
	"github.com/ohheyrj/go-freeagent/internal/endpoint"
	"github.com/ohheyrj/go-freeagent/internal/resource"
	"github.com/ohheyrj/go-freeagent/internal/response"
	"github.com/ohheyrj/go-freeagent/internal/validate"
)

// Note is a contact or project note. Author is a display name and the timestamps are UTC strings.
type Note struct {
	URL       string `json:"url"`
	Note      string `json:"note"`
	ParentURL string `json:"parent_url"`
	Author    string `json:"author"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

// ID extracts the numeric note ID from its URL without an HTTP request.
func (n Note) ID() (string, error) { return validate.IDFromURL("note", n.URL) }

// Parent selects the owner of a note. Set exactly one positive numeric ID, not a URL.
type Parent struct {
	ContactID string
	ProjectID string
}

func (p Parent) path(c *freeagent.Client) (string, error) {
	if (p.ContactID == "") == (p.ProjectID == "") {
		return "", fmt.Errorf("specify exactly one contact or project ID for notes")
	}
	key, base, id := "contact", endpoint.Contacts, p.ContactID
	if p.ProjectID != "" {
		key, base, id = "project", endpoint.Projects, p.ProjectID
	}
	if err := validate.ID(key, id); err != nil {
		return "", err
	}
	q := url.Values{}
	q.Set(key, c.ResourceURL(base+"/"+id))
	return endpoint.Notes + "?" + q.Encode(), nil
}

// List returns all pages of notes for one contact or project.
func List(ctx context.Context, c *freeagent.Client, parent Parent) ([]Note, error) {
	path, err := parent.path(c)
	if err != nil {
		return nil, err
	}
	return freeagent.Paginate[Note](ctx, c, path, "notes")
}

// Get fetches a note by its positive numeric ID.
func Get(ctx context.Context, c *freeagent.Client, noteID string) (Note, error) {
	if err := validate.ID("note", noteID); err != nil {
		return Note{}, err
	}
	n, err := response.Get[Note](ctx, c, endpoint.Notes+"/"+noteID, "note")
	if err != nil {
		return Note{}, fmt.Errorf("get note: %w", err)
	}
	return n, nil
}

func payload(text string) (map[string]map[string]string, error) {
	if strings.TrimSpace(text) == "" {
		return nil, fmt.Errorf("note text cannot be blank")
	}
	return map[string]map[string]string{"note": {"note": text}}, nil
}

// Create adds nonblank text to a contact or project. If FreeAgent returns only
// a Location header, the returned note contains just its URL.
func Create(ctx context.Context, c *freeagent.Client, parent Parent, text string) (Note, error) {
	path, err := parent.path(c)
	if err != nil {
		return Note{}, err
	}
	body, err := payload(text)
	if err != nil {
		return Note{}, err
	}
	return create.Post[Note](ctx, c, path, "note", body)
}

// Update replaces the text of a note by positive numeric ID. Text must not be blank.
// It returns the updated note from FreeAgent's response.
func Update(ctx context.Context, c *freeagent.Client, noteID, text string) (Note, error) {
	if err := validate.ID("note", noteID); err != nil {
		return Note{}, err
	}
	body, err := payload(text)
	if err != nil {
		return Note{}, err
	}
	n, err := response.Put[Note](ctx, c, endpoint.Notes+"/"+noteID, "note", body)
	if err != nil {
		return Note{}, fmt.Errorf("update note: %w", err)
	}
	return n, nil
}

// Delete removes a note by its positive numeric ID.
func Delete(ctx context.Context, c *freeagent.Client, noteID string) error {
	return resource.Delete(ctx, c, "note", endpoint.Notes, noteID)
}

//go:build integration && sandboxwrites

package integration_test

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/ohheyrj/go-freeagent"
	"github.com/ohheyrj/go-freeagent/internal/testutil"
	"github.com/ohheyrj/go-freeagent/projects"
	"github.com/ohheyrj/go-freeagent/tasks"
	"github.com/ohheyrj/go-freeagent/timeslips"
	"github.com/ohheyrj/go-freeagent/users"
)

func TestSandboxProjectTaskWrite(t *testing.T) {
	runSandboxWrite(t, withContact(projectTaskLifecycle(false)))
}

func TestSandboxTimeslipWrite(t *testing.T) {
	runSandboxWrite(t, withContact(projectTaskLifecycle(true)))
}

func projectTaskLifecycle(withTimeslip bool) contactStep {
	return func(ctx context.Context, c *freeagent.Client, gate *writeTransport, contactID string) error {
		contactURL := sandboxURL + "/contacts/" + contactID
		project := disposableChild{
			collection: sandboxURL + "/projects", parent: contactURL,
			create: func(name string) (string, error) {
				p, err := projects.Create(ctx, c, projects.CreateOptions{Name: name, ContactURL: contactURL, Status: projects.StatusActive, Currency: "GBP", BudgetUnits: projects.BudgetHours})
				if err != nil {
					return "", err
				}
				return p.ID()
			},
			read: func(ctx context.Context, id string) (childRecord, error) {
				p, err := projects.Get(ctx, c, id)
				return childRecord{p.URL, p.ContactURL, p.Name}, err
			},
			rename: func(id, name string) error { return projects.Update(ctx, c, id, projects.UpdateOptions{Name: &name}) },
			remove: projects.Delete,
		}
		return project.run(ctx, c, gate, func(projectID string) error {
			projectURL := project.collection + "/" + projectID
			task := disposableChild{
				collection: sandboxURL + "/tasks", parent: projectURL, query: "?project=" + url.QueryEscape(projectURL),
				create: func(name string) (string, error) {
					item, err := tasks.Create(ctx, c, projectID, tasks.CreateOptions{Name: name})
					if err != nil {
						return "", err
					}
					return item.ID()
				},
				read: func(ctx context.Context, id string) (childRecord, error) {
					item, err := tasks.Get(ctx, c, id)
					return childRecord{item.URL, item.ProjectURL, item.Name}, err
				},
				rename: func(id, name string) error { return tasks.Update(ctx, c, id, tasks.UpdateOptions{Name: &name}) },
				remove: tasks.Delete,
			}
			if !withTimeslip {
				return task.run(ctx, c, gate, nil)
			}
			return task.run(ctx, c, gate, func(taskID string) error {
				return timeslipLifecycle(ctx, c, gate, projectID, taskID)
			})
		})
	}
}

func timeslipLifecycle(ctx context.Context, c *freeagent.Client, gate *writeTransport, projectID, taskID string) error {
	userID, err := users.CurrentID(ctx, c)
	if err != nil {
		return err
	}
	entry := disposableChild{
		collection: sandboxURL + "/timeslips", parent: sandboxURL + "/tasks/" + taskID,
		create: func(marker string) (string, error) {
			item, err := timeslips.Create(ctx, c, timeslips.CreateOptions{
				UserID: userID, ProjectID: projectID, TaskID: taskID,
				DatedOn: time.Now().UTC().Format(time.DateOnly), Hours: "0.25", Comment: marker,
			})
			if err != nil {
				return "", err
			}
			return item.ID()
		},
		read: func(ctx context.Context, id string) (childRecord, error) {
			item, err := timeslips.Get(ctx, c, id)
			if err != nil {
				return childRecord{}, err
			}
			if item.UserURL != sandboxURL+"/users/"+userID || item.ProjectURL != sandboxURL+"/projects/"+projectID || item.InvoiceURL != "" {
				return childRecord{}, errors.New("unexpected timeslip user, project or invoice")
			}
			return childRecord{item.URL, item.TaskURL, item.Comment}, nil
		},
		rename: func(id, marker string) error {
			_, err := timeslips.Update(ctx, c, id, timeslips.UpdateOptions{Comment: &marker})
			return err
		},
		remove: timeslips.Delete,
	}
	return entry.run(ctx, c, gate, nil)
}

type childRecord struct{ resource, parent, name string }
type disposableChild struct {
	collection, parent, query string
	create                    func(string) (string, error)
	read                      func(context.Context, string) (childRecord, error)
	rename                    func(string, string) error
	remove                    func(context.Context, *freeagent.Client, string) error
}

func (d disposableChild) run(ctx context.Context, c *freeagent.Client, gate *writeTransport, children func(string) error) (err error) {
	name := "SDK test " + rand.Text()
	updated := name + " updated"
	gate.postURL = d.collection + d.query
	id, err := d.create(name)
	gate.postURL = ""
	if err != nil {
		return errors.Join(err, errors.New("check sandbox for "+name+" before retrying"))
	}
	target := d.collection + "/" + id
	verify := func(ctx context.Context, names ...string) error {
		record, err := d.read(ctx, id)
		if err != nil {
			return err
		}
		if record.resource != target || record.parent != d.parent || !slices.Contains(names, record.name) {
			return errors.New("cannot verify sandbox ownership of " + name)
		}
		return nil
	}
	defer func() {
		if errors.Is(err, errKeepParents) {
			err = errors.Join(err, errors.New("retained "+name))
			return
		}
		cleanup, cancel := context.WithTimeout(context.Background(), time.Minute)
		defer cancel()
		if checkErr := verify(cleanup, name, updated); checkErr != nil {
			err = errors.Join(err, checkErr, errors.New("cleanup refused for "+name))
			return
		}
		gate.ownedURL = target
		deleteErr := d.remove(cleanup, c, id)
		gate.ownedURL = ""
		if deleteErr != nil {
			err = errors.Join(err, deleteErr, errors.New("check sandbox for "+name))
		}
	}()
	if err = verify(ctx, name); err != nil {
		return err
	}
	gate.ownedURL = target
	err = d.rename(id, updated)
	gate.ownedURL = ""
	if err != nil {
		return err
	}
	if err = verify(ctx, updated); err != nil {
		return err
	}
	if children != nil {
		return children(id)
	}
	return nil
}

func TestResourceLifecycleOffline(t *testing.T) {
	for _, tc := range []struct {
		name string
		want []string
	}{
		{"estimate success", []string{"estimate", "contact"}},
		{"estimate failed update", []string{"estimate", "contact"}},
		{"estimate wrong reference", []string{"contact"}},
		{"estimate not draft", []string{"contact"}},
		{"invoice success", []string{"invoice", "contact"}},
		{"invoice failed update", []string{"invoice", "contact"}},
		{"invoice wrong contact", []string{"contact"}},
		{"invoice not draft", []string{"contact"}},
		{"invoice changed before cleanup", []string{"contact"}},
		{"note success", []string{"note", "contact"}},
		{"note wrong parent", []string{"contact"}},
		{"note failed update", []string{"note", "contact"}},
		{"price_list_item success", []string{"price_list_item"}},
		{"price_list_item wrong code", nil},
		{"price_list_item failed update", []string{"price_list_item"}},
		{"success", []string{"task", "project", "contact"}},
		{"timeslip success", []string{"timeslip", "task", "project", "contact"}},
		{"timeslip failed update", []string{"timeslip", "task", "project", "contact"}},
		{"timeslip wrong user", []string{"task", "project", "contact"}},
		{"timeslip billed", []string{"task", "project", "contact"}},
		{"task failed update", []string{"task", "project", "contact"}},
		{"wrong task parent", []string{"project", "contact"}},
		{"wrong project marker", []string{"contact"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var deleted []string
			draftReads := 0
			records := map[string]map[string]any{}
			mock := testutil.Transport(func(r *http.Request) (*http.Response, error) {
				status, body := 200, `{"company":{"id":42}}`
				if r.Method == "GET" && r.URL.String() == sandboxURL+"/users/me" {
					body = `{"user":{"url":"` + sandboxURL + `/users/19"}}`
				} else if r.URL.String() != sandboxURL+"/company" {
					kind := strings.TrimSuffix(strings.Split(strings.TrimPrefix(r.URL.Path, "/v2/"), "/")[0], "s")
					collection := sandboxURL + "/" + kind + "s"
					target := collection + "/7"
					if r.Method == "POST" {
						target = collection
						if kind == "note" {
							target += "?contact=" + url.QueryEscape(sandboxURL+"/contacts/7")
						}
						if kind == "task" {
							target += "?project=" + url.QueryEscape(sandboxURL+"/projects/7")
						}
					}
					if r.URL.String() != target {
						t.Fatal("unexpected write lifecycle target")
					}
					if r.Method == "POST" || r.Method == "PUT" {
						defer r.Body.Close()
						var payload map[string]map[string]any
						if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
							t.Fatal(err)
						}
						if r.Method == "POST" {
							records[kind] = payload[kind]
							if kind == "estimate" && records[kind]["status"] != "Draft" {
								t.Fatal("estimate must be created as draft")
							}
							if kind == "invoice" {
								for _, key := range []string{"send_new_invoice_emails", "send_reminder_emails", "send_thank_you_emails"} {
									if records[kind][key] != false {
										t.Fatalf("expected %s disabled", key)
									}
								}
								records[kind]["status"] = "Draft"
							}
							if kind == "note" {
								records[kind]["parent_url"] = r.URL.Query().Get("contact")
							}
							records[kind]["url"] = collection + "/7"
							if kind == "task" {
								records[kind]["project"] = r.URL.Query().Get("project")
							}
						} else if tc.name == kind+" failed update" {
							status = 422
						} else {
							for k, v := range payload[kind] {
								records[kind][k] = v
							}
						}
					}
					if kind == "invoice" || kind == "estimate" {
						if r.Method == "GET" {
							draftReads++
							switch tc.name {
							case kind + " not draft":
								records[kind]["status"] = "Sent"
							case kind + " wrong reference":
								records[kind]["reference"] = "other"
							case kind + " wrong contact":
								records[kind]["contact"] = sandboxURL + "/contacts/8"
							case kind + " changed before cleanup":
								if draftReads == 3 {
									records[kind]["status"] = "Sent"
								}
							}
						}
						if r.Method == "PUT" && (tc.name == kind+" not draft" || tc.name == kind+" wrong reference" || tc.name == kind+" wrong contact") {
							t.Fatal("updated an unverified draft")
						}
					}
					if kind == "note" && tc.name == "note wrong parent" {
						records[kind]["parent_url"] = sandboxURL + "/contacts/8"
					}
					if kind == "price_list_item" && tc.name == "price_list_item wrong code" {
						records[kind]["code"] = "other"
					}
					if kind == "timeslip" {
						switch tc.name {
						case "timeslip wrong user":
							records[kind]["user"] = sandboxURL + "/users/20"
						case "timeslip billed":
							records[kind]["billed_on_invoice"] = sandboxURL + "/invoices/3"
						}
					}
					if kind == "task" && tc.name == "wrong task parent" {
						records[kind]["project"] = sandboxURL + "/projects/8"
					}
					if kind == "project" && tc.name == "wrong project marker" {
						records[kind]["name"] = "other"
					}
					if r.Method == "DELETE" {
						deleted = append(deleted, kind)
					}
					data, err := json.Marshal(map[string]any{kind: records[kind]})
					if err != nil {
						t.Fatal(err)
					}
					body = string(data)
				}
				return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader(body))}, nil
			})
			step := withContact(projectTaskLifecycle(strings.HasPrefix(tc.name, "timeslip ")))
			switch {
			case strings.HasPrefix(tc.name, "estimate "):
				step = withContact(estimateLifecycle)
			case strings.HasPrefix(tc.name, "invoice "):
				step = withContact(invoiceLifecycle)
			case strings.HasPrefix(tc.name, "note "):
				step = withContact(noteLifecycle)
			case strings.HasPrefix(tc.name, "price_list_item "):
				step = priceItemLifecycle
			}
			err := sandboxLifecycle(t.Context(), mock, "fake-token", "42", step)
			if (err == nil) != strings.HasSuffix(tc.name, "success") || !slices.Equal(deleted, tc.want) {
				t.Fatalf("deleted %v, error %v", deleted, err)
			}
		})
	}
}

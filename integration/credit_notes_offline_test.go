//go:build integration && sandboxwrites

package integration_test

import (
	"encoding/json"
	"errors"
	"io"
	"maps"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/ohheyrj/go-freeagent/internal/testutil"
)

func TestCreditLifecycleOffline(t *testing.T) {
	const link = "credit_note_reconciliation"
	drafts := []string{"invoice", "credit_note", "contact"}
	all := []string{link, "invoice", "credit_note", "contact"}
	for _, tc := range []struct {
		name                     string
		reconcile, success, keep bool
		deletes                  []string
	}{
		{"credit note", false, true, false, []string{"credit_note", "contact"}},
		{"locked", true, false, false, nil},
		{"non draft", true, false, false, []string{"contact"}},
		{"success", true, true, false, all},
		{"rejected reconciliation", true, false, false, drafts},
		{"email enabled", true, false, false, drafts},
		{"contact email", true, false, false, drafts},
		{"credit transition rejected", true, false, false, drafts},
		{"restore failed", true, false, true, []string{link}},
		{"balance not restored", true, false, true, []string{link}},
		{"link still present", true, false, true, []string{link}},
		{"wrong due", true, false, true, nil},
		{"uncertain creation", true, false, true, nil},
		{"wrong invoice", true, false, true, nil},
		{"wrong amount", true, false, true, nil},
		{"failed update", true, false, false, all},
		{"failed removal", true, false, true, []string{link}},
		{"balance changed", true, false, false, all},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var deleted, transitions []string
			var snapshots int
			var date string
			var updated bool
			records := map[string]map[string]any{}
			mock := testutil.Transport(func(r *http.Request) (*http.Response, error) {
				status := 200
				var body any
				switch r.URL.Path {
				case "/v2/company":
					body = map[string]any{"company": map[string]any{"id": 42, "currency": "GBP"}}
				case "/v2/account_locks":
					locks := []map[string]string{}
					if tc.name == "locked" {
						locks = append(locks, map[string]string{"locked_to_date": "9999-12-31"})
					}
					body = map[string]any{"account_locks": locks}
				case "/v2/accounting/trial_balance/summary":
					snapshots++
					if snapshots == 1 {
						date = r.URL.Query().Get("to_date")
					}
					if date == "" || date != r.URL.Query().Get("to_date") {
						t.Fatal("inconsistent balance date")
					}
					total := "1.00"
					if snapshots == 2 && tc.name == "balance changed" {
						total = "0.99"
					}
					body = map[string]any{"trial_balance_summary": []any{map[string]string{"nominal_code": "001", "total": total}}}
				default:
					kind := strings.TrimSuffix(strings.Split(strings.TrimPrefix(r.URL.Path, "/v2/"), "/")[0], "s")
					id := map[string]string{"contact": "7", "credit_note": "8", "invoice": "9", link: "10"}[kind]
					collection := sandboxURL + "/" + kind + "s"
					target := collection + "/" + id
					if r.Method == "POST" {
						target = collection
					}
					if r.Method == "PUT" && (kind == "invoice" || kind == "credit_note") && strings.Contains(r.URL.Path, "/transitions/") {
						action := strings.TrimPrefix(r.URL.String(), target+"/transitions/")
						transitions = append(transitions, kind+" "+action)
						switch action {
						case "mark_as_sent":
							if records[kind]["status"] != "Draft" || tc.name == "email enabled" || tc.name == "contact email" {
								t.Fatal("unsafe sent transition")
							}
							if kind == "credit_note" && tc.name == "credit transition rejected" {
								status = 422
							} else {
								records[kind]["status"] = "Open"
							}
						case "mark_as_draft":
							if records[kind]["status"] != "Open" || records[link] != nil {
								t.Fatal("unsafe draft transition")
							}
							if tc.name == "restore failed" {
								status = 409
							} else {
								records[kind]["status"] = "Draft"
							}
						default:
							t.Fatal("unexpected transition")
						}
						break
					}
					if id == "" || r.URL.String() != target || snapshots != 1 {
						t.Fatal("unexpected credit lifecycle request")
					}
					if r.Method == "POST" || r.Method == "PUT" {
						defer r.Body.Close()
						var payload map[string]map[string]any
						if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
							t.Fatal(err)
						}
						fields := payload[kind]
						if r.Method == "POST" {
							if kind != "contact" && fields["dated_on"] != date {
								t.Fatal("unexpected date")
							}
							fields["url"] = collection + "/" + id
							switch kind {
							case "credit_note", "invoice":
								if fields["contact"] != sandboxURL+"/contacts/7" {
									t.Fatal("wrong parent")
								}
								fields["status"] = "Draft"
								fields["total_value"] = "1.00"
								fields["due_value"] = "1.00"
								if kind == "invoice" && tc.name == "email enabled" {
									fields["send_reminder_emails"] = true
								}
								if kind == "credit_note" {
									fields["total_value"] = "-1.00"
									fields["due_value"] = "-1.00"
									line := fields["credit_note_items"].([]any)[0].(map[string]any)
									if line["price"] != float64(-1) {
										t.Fatal("expected negative credit")
									}
									if tc.name == "non draft" {
										fields["status"] = "Open"
									}
								}
							case "contact":
								if tc.name == "contact email" {
									fields["email"] = "test@example.invalid"
								}
							case link:
								if records["invoice"]["status"] != "Open" || records["credit_note"]["status"] != "Open" {
									t.Fatal("reconciliation requires two open documents")
								}
								if fields["invoice"] != sandboxURL+"/invoices/9" || fields["credit_note"] != sandboxURL+"/credit_notes/8" || fields["gross_value"] != 0.01 {
									t.Fatal("unexpected reconciliation")
								}
								switch tc.name {
								case "uncertain creation":
									status = 503
								case "rejected reconciliation":
									status = 422
								case "wrong invoice":
									fields["invoice"] = sandboxURL + "/invoices/99"
								case "wrong amount":
									fields["gross_value"] = 0.05
								}
							}
							if status == 200 {
								records[kind] = fields
							}
							if kind == link && status == 200 {
								records["invoice"]["due_value"] = "0.99"
								records["credit_note"]["due_value"] = "-0.99"
								if tc.name == "wrong due" {
									records["invoice"]["due_value"] = "0.95"
								}
							}
						} else {
							if kind == link {
								if tc.name == "wrong invoice" || tc.name == "wrong amount" || tc.name == "wrong due" {
									t.Fatal("updated unverified reconciliation")
								}
								if len(fields) != 1 || fields["gross_value"] != 0.02 {
									t.Fatal("unexpected reconciliation update")
								}
								updated = true
								if tc.name == "failed update" {
									status = 422
								}
							}
							if status == 200 {
								maps.Copy(records[kind], fields)
								if kind == link {
									records["invoice"]["due_value"] = "0.98"
									records["credit_note"]["due_value"] = "-0.98"
								}
							}
						}
					}
					if r.Method == "DELETE" {
						deleted = append(deleted, kind)
						if kind == "invoice" || kind == "credit_note" {
							if records[kind]["status"] != "Draft" {
								t.Fatal("deleted non-draft document")
							}
						}
						if kind == link {
							switch tc.name {
							case "failed removal":
								status = 409
							case "link still present":
							default:
								delete(records, link)
								if tc.name != "balance not restored" {
									records["invoice"]["due_value"] = "1.00"
									records["credit_note"]["due_value"] = "-1.00"
								}
							}
						}
					}
					if kind == link && r.Method == "GET" && records[kind] == nil {
						status = 404
					}
					body = map[string]any{kind: records[kind]}
				}
				data, err := json.Marshal(body)
				if err != nil {
					t.Fatal(err)
				}
				return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader(string(data)))}, nil
			})
			err := sandboxLifecycle(t.Context(), mock, "fake-token", "42", creditLifecycle(tc.reconcile))
			if (err == nil) != tc.success || errors.Is(err, errKeepParents) != tc.keep || !slices.Equal(deleted, tc.deletes) {
				t.Fatalf("deleted %v, error %v", deleted, err)
			}
			if tc.name != "locked" && snapshots != 2 {
				t.Fatal("missing balance check")
			}
			if tc.name == "success" && !slices.Equal(transitions, []string{"invoice mark_as_sent", "credit_note mark_as_sent", "invoice mark_as_draft", "credit_note mark_as_draft"}) {
				t.Fatalf("unexpected transitions %v", transitions)
			}
			if tc.name == "success" && !updated {
				t.Fatal("missing reconciliation update")
			}
		})
	}
}

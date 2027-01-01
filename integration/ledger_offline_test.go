//go:build integration && sandboxwrites

package integration_test

import (
	"encoding/json"
	"io"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/ohheyrj/go-freeagent/internal/testutil"
)

func TestLedgerLifecycleOffline(t *testing.T) {
	for _, tc := range []struct {
		name string
		step ledgerStep
		want []string
	}{
		{"invalid category", billStep, nil},
		{"empty baseline", expenseStep, []string{"balance"}},
		{"bill success", billStep, []string{"balance", "POST contact", "PUT contact", "POST bill", "PUT bill", "DELETE bill", "DELETE contact", "balance"}},
		{"paid bill", billStep, []string{"balance", "POST contact", "PUT contact", "POST bill", "DELETE contact", "balance"}},
		{"expense success", expenseStep, []string{"balance", "POST expense", "PUT expense", "DELETE expense", "balance"}},
		{"rebilled expense", expenseStep, []string{"balance", "POST expense", "balance"}},
		{"failed update", expenseStep, []string{"balance", "POST expense", "PUT expense", "DELETE expense", "balance"}},
		{"balance mismatch", expenseStep, []string{"balance", "POST expense", "PUT expense", "DELETE expense", "balance"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var calls []string
			records := map[string]map[string]any{}
			var date string
			mock := testutil.Transport(func(r *http.Request) (*http.Response, error) {
				status := 200
				var body any
				switch r.URL.Path {
				case "/v2/company":
					body = map[string]any{"company": map[string]any{"id": 42, "currency": "GBP"}}
				case "/v2/categories":
					code := "285"
					if tc.name == "invalid category" {
						code = "286"
					}
					body = map[string]any{"admin_expenses_categories": []any{map[string]string{"nominal_code": code, "url": sandboxURL + "/categories/" + code}}}
				case "/v2/users/me":
					body = map[string]any{"user": map[string]string{"url": sandboxURL + "/users/9"}}
				case "/v2/accounting/trial_balance/summary":
					calls = append(calls, "balance")
					current := r.URL.Query().Get("to_date")
					if current == "" || (date != "" && date != current) {
						t.Fatal("unexpected balance date")
					}
					amount := "1.00"
					if date != "" {
						amount = "1.0"
						if tc.name == "balance mismatch" {
							amount = "1.01"
						}
					}
					date = current
					rows := []map[string]string{{"nominal_code": "285", "total": amount}, {"nominal_code": "999", "total": "-" + amount}}
					if tc.name == "empty baseline" {
						rows = nil
					}
					body = map[string]any{"trial_balance_summary": rows}
				default:
					kind := strings.TrimSuffix(strings.Split(strings.TrimPrefix(r.URL.Path, "/v2/"), "/")[0], "s")
					if kind != "contact" && kind != "bill" && kind != "expense" {
						t.Fatal("unexpected resource")
					}
					collection := sandboxURL + "/" + kind + "s"
					target := collection + "/7"
					if r.Method == "POST" {
						target = collection
					}
					if r.URL.String() != target {
						t.Fatal("unexpected ledger target")
					}
					if r.Method != "GET" {
						calls = append(calls, r.Method+" "+kind)
					}
					if r.Method == "POST" || r.Method == "PUT" {
						defer r.Body.Close()
						var payload map[string]map[string]any
						if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
							t.Fatal(err)
						}
						fields := payload[kind]
						if r.Method == "POST" {
							records[kind] = fields
							fields["url"] = collection + "/7"
							if kind != "contact" && fields["dated_on"] != date {
								t.Fatal("posting date differs from balance date")
							}
							if kind == "bill" {
								line := fields["bill_items"].([]any)[0].(map[string]any)
								if line["category"] != sandboxURL+"/categories/285" || line["total_value"] != "0.01" {
									t.Fatal("unexpected bill line")
								}
								fields["status"] = "Open"
								fields["total_value"] = "0.01"
								fields["due_value"] = "0.01"
								if tc.name == "paid bill" {
									fields["status"] = "Paid"
								}
							}
							if kind == "expense" && tc.name == "rebilled expense" {
								fields["rebilled_on_invoice"] = sandboxURL + "/invoices/2"
							}
						} else {
							key := map[string]string{"bill": "comments", "expense": "description", "contact": "organisation_name"}[kind]
							if len(fields) != 1 || fields[key] == nil {
								t.Fatal("expected marker-only update")
							}
							if tc.name == "failed update" {
								status = 422
							} else {
								records[kind][key] = fields[key]
							}
						}
					}
					body = map[string]any{kind: records[kind]}
				}
				data, err := json.Marshal(body)
				if err != nil {
					t.Fatal(err)
				}
				return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader(string(data)))}, nil
			})
			err := sandboxLifecycle(t.Context(), mock, "fake-token", "42", withBalanceCheck("285", tc.step))
			if (err == nil) != strings.HasSuffix(tc.name, "success") || !slices.Equal(calls, tc.want) {
				t.Fatalf("calls %v, error %v", calls, err)
			}
			if tc.name == "balance mismatch" && !strings.Contains(err.Error(), "trial balance changed") {
				t.Fatal(err)
			}
		})
	}
}

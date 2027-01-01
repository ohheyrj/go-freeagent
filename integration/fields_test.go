//go:build integration

package integration_test

import (
	"bytes"
	"encoding/json"
	"io"
	"maps"
	"net/http"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/ohheyrj/go-freeagent/bills"
	"github.com/ohheyrj/go-freeagent/company"
	"github.com/ohheyrj/go-freeagent/contacts"
	"github.com/ohheyrj/go-freeagent/creditnotes"
	"github.com/ohheyrj/go-freeagent/estimates"
	"github.com/ohheyrj/go-freeagent/expenses"
	"github.com/ohheyrj/go-freeagent/internal/testutil"
	"github.com/ohheyrj/go-freeagent/invoices"
	"github.com/ohheyrj/go-freeagent/pricelistitems"
	"github.com/ohheyrj/go-freeagent/projects"
	"github.com/ohheyrj/go-freeagent/stockitems"
	"github.com/ohheyrj/go-freeagent/tasks"
	"github.com/ohheyrj/go-freeagent/timeslips"
	"github.com/ohheyrj/go-freeagent/users"
)

// Match response envelopes, not URL paths, so list pages and detail responses
// are checked against the same resource type without a second API request.
var models = map[string]reflect.Type{
	"company":          reflect.TypeFor[company.Info](),
	"user":             reflect.TypeFor[users.User](),
	"users":            reflect.TypeFor[[]users.User](),
	"contact":          reflect.TypeFor[contacts.Contact](),
	"contacts":         reflect.TypeFor[[]contacts.Contact](),
	"project":          reflect.TypeFor[projects.Project](),
	"projects":         reflect.TypeFor[[]projects.Project](),
	"invoice":          reflect.TypeFor[invoices.Invoice](),
	"invoices":         reflect.TypeFor[[]invoices.Invoice](),
	"task":             reflect.TypeFor[tasks.Task](),
	"tasks":            reflect.TypeFor[[]tasks.Task](),
	"timeslip":         reflect.TypeFor[timeslips.Timeslip](),
	"timeslips":        reflect.TypeFor[[]timeslips.Timeslip](),
	"estimate":         reflect.TypeFor[estimates.Estimate](),
	"estimates":        reflect.TypeFor[[]estimates.Estimate](),
	"bill":             reflect.TypeFor[bills.Bill](),
	"bills":            reflect.TypeFor[[]bills.Bill](),
	"expense":          reflect.TypeFor[expenses.Expense](),
	"expenses":         reflect.TypeFor[[]expenses.Expense](),
	"credit_note":      reflect.TypeFor[creditnotes.CreditNote](),
	"credit_notes":     reflect.TypeFor[[]creditnotes.CreditNote](),
	"price_list_item":  reflect.TypeFor[pricelistitems.PriceListItem](),
	"price_list_items": reflect.TypeFor[[]pricelistitems.PriceListItem](),
	"stock_item":       reflect.TypeFor[stockitems.StockItem](),
	"stock_items":      reflect.TypeFor[[]stockitems.StockItem](),
}

type fieldChecker struct {
	t    *testing.T
	next http.RoundTripper
}

func (c fieldChecker) RoundTrip(req *http.Request) (*http.Response, error) {
	res, err := c.next.RoundTrip(req)
	if err != nil || req.Method == http.MethodPost || res.StatusCode != http.StatusOK {
		return res, err
	}
	data, err := io.ReadAll(res.Body)
	res.Body.Close()
	if err != nil {
		return nil, err
	}
	res.Body = io.NopCloser(bytes.NewReader(data))
	var envelope map[string]any
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()
	if decoder.Decode(&envelope) != nil {
		return res, nil // Let the SDK report decoding errors.
	}
	unknown := make(map[string]struct{})
	for key, value := range envelope {
		if typ := models[key]; typ != nil {
			checkFields(typ, value, key, unknown)
		}
	}
	if len(unknown) != 0 {
		c.t.Logf("unmodelled response fields: %s", strings.Join(slices.Sorted(maps.Keys(unknown)), ", "))
		if os.Getenv("FREEAGENT_STRICT_FIELDS") == "1" {
			c.t.Fail()
		}
	}
	return res, nil
}

// Inspect JSON tags rather than decoding with DisallowUnknownFields: custom
// unmarshallers such as company.Info's can otherwise hide unknown fields.
func checkFields(typ reflect.Type, value any, path string, unknown map[string]struct{}) {
	for typ.Kind() == reflect.Pointer {
		typ = typ.Elem()
	}
	switch typ.Kind() {
	case reflect.Slice, reflect.Array:
		// Category and reconciliation detail responses can use a plural key.
		if _, ok := value.(map[string]any); ok {
			checkFields(typ.Elem(), value, path, unknown)
			return
		}
		items, _ := value.([]any)
		for _, item := range items {
			checkFields(typ.Elem(), item, path+"[]", unknown)
		}
	case reflect.Struct:
		obj, ok := value.(map[string]any)
		if !ok {
			return
		}
		for _, f := range reflect.VisibleFields(typ) {
			name, _, _ := strings.Cut(f.Tag.Get("json"), ",")
			if !f.IsExported() || name == "-" || (f.Anonymous && name == "") {
				continue
			}
			if name == "" {
				name = f.Name
			}
			if v, exists := obj[name]; exists {
				checkFields(f.Type, v, path+"."+name, unknown)
				delete(obj, name)
			}
		}
		for name := range obj {
			unknown[path+"."+name] = struct{}{}
		}
	}
}

func TestCheckFields(t *testing.T) {
	const body = `{"id":1,"locked_attributes":["name"],"future":null,"annual_accounting_periods":[{"starts_on":"2025-01-01","extra":1},{"extra":2,"another":"private"}]}`
	var value any
	if err := json.Unmarshal([]byte(body), &value); err != nil {
		t.Fatal(err)
	}
	unknown := make(map[string]struct{})
	checkFields(reflect.TypeFor[*company.Info](), value, "company", unknown)
	want := []string{"company.annual_accounting_periods[].another", "company.annual_accounting_periods[].extra", "company.future"}
	if got := slices.Sorted(maps.Keys(unknown)); !slices.Equal(got, want) {
		t.Fatalf("unexpected paths: %v", got)
	}
}

func TestPluralDetailFields(t *testing.T) {
	unknown := make(map[string]struct{})
	checkFields(models["income_categories"], map[string]any{"nominal_code": "001", "new_field": true}, "income_categories", unknown)
	if got := slices.Sorted(maps.Keys(unknown)); !slices.Equal(got, []string{"income_categories.new_field"}) {
		t.Fatalf("unexpected paths: %v", got)
	}
}

func TestFieldCheckerPreservesBody(t *testing.T) {
	const body = `{"contacts":[{"url":"/contacts/1"}],"metadata":{}}`
	checker := fieldChecker{t, testutil.Transport(func(*http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body))}, nil
	})}
	res, err := checker.RoundTrip(&http.Request{})
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	got, err := io.ReadAll(res.Body)
	if err != nil || string(got) != body {
		t.Fatal("checker changed the SDK response")
	}
}

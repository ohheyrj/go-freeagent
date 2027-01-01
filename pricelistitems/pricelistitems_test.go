package pricelistitems

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"reflect"
	"strings"
	"testing"

	"github.com/ohheyrj/go-freeagent"
	"github.com/ohheyrj/go-freeagent/internal/testutil"
)

const listPath = "/price_list_items?page=1&per_page=100"
const itemURL = "https://api.freeagent.com/v2/price_list_items/42"

func TestList(t *testing.T) {
	for _, s := range []string{"", "code", "-code", "created_at", "-created_at", "updated_at", "-updated_at"} {
		path := listPath
		if s != "" {
			path += "&sort=" + s
		}
		c := testutil.MockSingleGET(t, path, `{"price_list_items":[{"code":"A","quantity":1.5,"price":0}]}`)
		got, err := List(t.Context(), c, ListOptions{Sort: s})
		if err != nil || len(got) != 1 || got[0] != (PriceListItem{Code: "A", Quantity: "1.5", Price: "0"}) {
			t.Fatalf("sort %q: %+v, %v", s, got, err)
		}
	}
}

func TestGet(t *testing.T) {
	c := testutil.MockSingleGET(t, "/price_list_items/42", `{"price_list_item":{
 "url":"https://api.freeagent.com/v2/price_list_items/42","code":"A","quantity":"1.0","price":"10.90","description":"Apple","item_type":"Stock",
 "category":"/categories/2","stock_item":"/stock_items/3","vat_status":"standard","sales_tax_rate":"0.0","second_sales_tax_rate":2.5,
 "created_at":"2023-05-22T09:22:45Z","updated_at":"2023-05-25T12:43:36Z"}}`)
	got, err := Get(t.Context(), c, "42")
	want := PriceListItem{URL: itemURL, Code: "A", Quantity: "1.0", Price: "10.90", Description: "Apple", ItemType: "Stock", CategoryURL: "/categories/2", StockItemURL: "/stock_items/3", VATStatus: "standard", SalesTaxRate: "0.0", SecondSalesTaxRate: "2.5", CreatedAt: "2023-05-22T09:22:45Z", UpdatedAt: "2023-05-25T12:43:36Z"}
	if err != nil || got != want {
		t.Fatalf("Get = %+v, %v; want %+v", got, err, want)
	}
	if id, err := got.ID(); err != nil || id != "42" {
		t.Fatalf("ID = %q, %v", id, err)
	}
}

func TestReadErrors(t *testing.T) {
	if _, err := List(t.Context(), testutil.NoRequests(t), ListOptions{Sort: "-description"}); err == nil {
		t.Error("accepted invalid sort")
	}
	testutil.CheckGETErrors(t, func(ctx context.Context, c *freeagent.Client) ([]PriceListItem, error) {
		return List(ctx, c, ListOptions{})
	}, listPath, "price_list_items")
	testutil.CheckGETByIDErrors(t, Get, "/price_list_items", "price_list_item")
}

func TestDelete(t *testing.T) {
	testutil.CheckDelete(t, Delete, "price list item ID", "42", "/price_list_items/42")
}

type exchange struct {
	method, path, payload string
	status                int
	body                  string
	headers               http.Header
}

func mock(t *testing.T, steps ...exchange) *freeagent.Client {
	t.Helper()
	calls := 0
	t.Cleanup(func() {
		if calls != len(steps) {
			t.Errorf("got %d requests, want %d", calls, len(steps))
		}
	})
	h := &http.Client{Transport: testutil.Transport(func(r *http.Request) (*http.Response, error) {
		if calls >= len(steps) {
			t.Fatalf("unexpected %s %s", r.Method, r.URL)
		}
		step := steps[calls]
		calls++
		if r.Method != step.method || r.URL.String() != freeagent.DefaultBaseURL+step.path {
			t.Fatalf("got %s %s, want %s %s", r.Method, r.URL, step.method, step.path)
		}
		if step.payload != "" {
			if r.Body == nil {
				t.Fatal("missing request body")
			}
			defer r.Body.Close()
			var got, want any
			if err := json.NewDecoder(r.Body).Decode(&got); err != nil {
				t.Fatal(err)
			}
			if err := json.Unmarshal([]byte(step.payload), &want); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("payload = %#v, want %s", got, step.payload)
			}
		}
		return &http.Response{StatusCode: step.status, Header: step.headers, Body: io.NopCloser(strings.NewReader(step.body))}, nil
	})}
	c, err := freeagent.NewClient(freeagent.Config{AccessToken: "access", HTTPClient: h})
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestPagination(t *testing.T) {
	c := mock(t, exchange{method: "GET", path: listPath + "&sort=code", status: 200, body: `{"price_list_items":[{"code":"A"}]}`, headers: http.Header{"X-Total-Count": {"101"}}}, exchange{method: "GET", path: "/price_list_items?page=2&per_page=100&sort=code", status: 200, body: `{"price_list_items":[{"code":"B"}]}`})
	got, err := List(t.Context(), c, ListOptions{Sort: "code"})
	if err != nil || len(got) != 2 || got[0].Code != "A" || got[1].Code != "B" {
		t.Fatalf("List = %+v, %v", got, err)
	}
}

func apple() CreateOptions {
	return CreateOptions{Code: "A", Description: "Apple", ItemType: "Products", Quantity: "1", Price: "1.99"}
}

const appleJSON = `{"price_list_item":{"code":"A","description":"Apple","item_type":"Products","quantity":"1","price":"1.99"}}`

func TestCreate(t *testing.T) {
	opts := apple()
	opts.VATStatus = "standard"
	c := mock(t, exchange{method: "POST", path: "/price_list_items", payload: `{"price_list_item":{"code":"A","description":"Apple","item_type":"Products","quantity":"1","price":"1.99","vat_status":"standard"}}`, status: 201, body: `{"price_list_item":{"code":"A","price":"1.99","url":"https://api.freeagent.com/v2/price_list_items/42"}}`})
	got, err := Create(t.Context(), c, opts)
	if err != nil || got != (PriceListItem{URL: itemURL, Code: "A", Price: "1.99"}) {
		t.Fatalf("Create = %+v, %v", got, err)
	}
	c = mock(t, exchange{method: "POST", path: "/price_list_items", payload: appleJSON, status: 201, headers: http.Header{"Location": {itemURL}}})
	got, err = Create(t.Context(), c, apple())
	if err != nil || got != (PriceListItem{URL: itemURL}) {
		t.Fatalf("Location = %+v, %v", got, err)
	}
}

func TestUpdate(t *testing.T) {
	desc, zero := "Pear", "0"
	c := mock(t, exchange{method: "PUT", path: "/price_list_items/42", payload: `{"price_list_item":{"description":"Pear","price":"0"}}`, status: 200})
	if err := Update(t.Context(), c, "42", UpdateOptions{Description: &desc, Price: &zero}); err != nil {
		t.Fatal(err)
	}
	code, kind, qty, rate, category, stock := "B", "Stock", "2.5", "7.50", "/categories/2", "/stock_items/3"
	c = mock(t, exchange{method: "PUT", path: "/price_list_items/42", payload: `{"price_list_item":{"code":"B","item_type":"Stock","quantity":"2.5","sales_tax_rate":"7.50","second_sales_tax_rate":"0","category":"/categories/2","stock_item":"/stock_items/3"}}`, status: 200})
	if err := Update(t.Context(), c, "42", UpdateOptions{Code: &code, ItemType: &kind, Quantity: &qty, SalesTaxRate: &rate, SecondSalesTaxRate: &zero, CategoryURL: &category, StockItemURL: &stock}); err != nil {
		t.Fatal(err)
	}
}

func TestWriteErrors(t *testing.T) {
	var apiErr *freeagent.APIError
	c := mock(t, exchange{method: "POST", path: "/price_list_items", payload: appleJSON, status: 422, body: `{}`})
	if _, err := Create(t.Context(), c, apple()); !errors.As(err, &apiErr) {
		t.Fatalf("Create error = %v", err)
	}
	for _, body := range []string{"{", `{"wrong":{}}`} {
		c = mock(t, exchange{method: "POST", path: "/price_list_items", payload: appleJSON, status: 201, body: body})
		if _, err := Create(t.Context(), c, apple()); err == nil {
			t.Errorf("accepted %q", body)
		}
	}
	vat := "zero"
	c = mock(t, exchange{method: "PUT", path: "/price_list_items/42", payload: `{"price_list_item":{"vat_status":"zero"}}`, status: 422, body: `{}`})
	if err := Update(t.Context(), c, "42", UpdateOptions{VATStatus: &vat}); !errors.As(err, &apiErr) {
		t.Fatalf("Update error = %v", err)
	}
}

func TestValidation(t *testing.T) {
	c := testutil.NoRequests(t)
	for name, change := range map[string]func(*CreateOptions){
		"code": func(o *CreateOptions) { o.Code = " " }, "description": func(o *CreateOptions) { o.Description = "" }, "quantity": func(o *CreateOptions) { o.Quantity = "" }, "price": func(o *CreateOptions) { o.Price = "" }, "type": func(o *CreateOptions) { o.ItemType = "Product" }, "vat": func(o *CreateOptions) { o.VATStatus = "unknown" }, "tax": func(o *CreateOptions) { o.SalesTaxRate = "bad" }, "second tax": func(o *CreateOptions) { o.SecondSalesTaxRate = "bad" },
	} {
		o := apple()
		change(&o)
		if _, err := Create(t.Context(), c, o); err == nil {
			t.Errorf("accepted invalid %s", name)
		}
	}
	blank, bad := " ", "bad"
	for _, o := range []UpdateOptions{{}, {Code: &blank}, {Description: &blank}, {Price: &bad}, {Quantity: &bad}, {ItemType: &bad}, {VATStatus: &bad}, {SalesTaxRate: &bad}, {SecondSalesTaxRate: &bad}} {
		if err := Update(t.Context(), c, "42", o); err == nil {
			t.Errorf("accepted %+v", o)
		}
	}
	for _, id := range []string{"", "0", "-1", "../42", itemURL} {
		if err := Update(t.Context(), c, id, UpdateOptions{Code: &bad}); err == nil {
			t.Errorf("accepted ID %q", id)
		}
	}
}

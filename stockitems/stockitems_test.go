package stockitems

import (
	"context"
	"testing"

	"github.com/ohheyrj/go-freeagent"
	"github.com/ohheyrj/go-freeagent/internal/testutil"
)

const listPath = "/stock_items?page=1&per_page=100"

func TestList(t *testing.T) {
	for _, sort := range []string{"", "created_at", "-created_at", "updated_at", "-updated_at", "description", "-description"} {
		path := listPath
		if sort != "" {
			path += "&sort=" + sort
		}
		c := testutil.MockSingleGET(t, path, `{"stock_items":[{"description":"Apple","opening_quantity":10,"opening_balance":123.45,"stock_on_hand":0}]}`)
		got, err := List(t.Context(), c, ListOptions{Sort: sort})
		want := StockItem{Description: "Apple", OpeningQuantity: "10", OpeningBalance: "123.45", StockOnHand: "0"}
		if err != nil || len(got) != 1 || got[0] != want {
			t.Fatalf("sort %q: got %+v, %v", sort, got, err)
		}
	}
}

func TestGet(t *testing.T) {
	c := testutil.MockSingleGET(t, "/stock_items/42", `{"stock_item":{
		"url":"https://api.freeagent.com/v2/stock_items/42", "description":"Apple",
		"opening_quantity":"10.0", "opening_balance":"12.50", "stock_on_hand":"7.0",
		"cost_of_sale_category":"https://api.freeagent.com/v2/categories/2",
		"created_at":"2023-05-22T09:22:45Z", "updated_at":"2023-05-25T12:43:36Z"}}`)
	got, err := Get(t.Context(), c, "42")
	want := StockItem{
		URL: freeagent.DefaultBaseURL + "/stock_items/42", Description: "Apple",
		OpeningQuantity: "10.0", OpeningBalance: "12.50", StockOnHand: "7.0",
		CostOfSaleCategory: freeagent.DefaultBaseURL + "/categories/2",
		CreatedAt:          "2023-05-22T09:22:45Z", UpdatedAt: "2023-05-25T12:43:36Z",
	}
	if err != nil || got != want {
		t.Fatalf("Get = %+v, %v; want %+v", got, err, want)
	}
}

func TestErrors(t *testing.T) {
	if _, err := List(t.Context(), testutil.NoRequests(t), ListOptions{Sort: "name"}); err == nil {
		t.Error("accepted invalid stock item sort")
	}
	testutil.CheckGETErrors(t, func(ctx context.Context, c *freeagent.Client) ([]StockItem, error) {
		return List(ctx, c, ListOptions{})
	}, listPath, "stock_items")
	testutil.CheckGETByIDErrors(t, Get, "/stock_items", "stock_item")
}

func TestStockItemID(t *testing.T) {
	got, err := (StockItem{URL: "https://example.test/v2/stockitems/42"}).ID()
	if err != nil || got != "42" {
		t.Fatalf("ID = %q, %v", got, err)
	}
	if _, err := (StockItem{}).ID(); err == nil {
		t.Error("accepted missing URL")
	}
}

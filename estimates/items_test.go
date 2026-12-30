package estimates

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/ohheyrj/go-freeagent"
	"github.com/ohheyrj/go-freeagent/internal/testutil"
)

func validItem() CreateItemOptions {
	return CreateItemOptions{ItemType: "Hours", Description: "Development", Price: "12.2"}
}

func TestCreateItem(t *testing.T) {
	const payload = `{"estimate":"https://api.freeagent.com/v2/estimates/42",
		"estimate_item":{"item_type":"Hours","description":"Development","price":"12.2"}}`
	const url = freeagent.DefaultBaseURL + "/estimate_items/2"
	// The documented Location path differs from the item's URL, which must win.
	c := mock(t, http.MethodPost, "/estimate_items", payload, http.StatusOK, freeagent.DefaultBaseURL+"/estimates_items/2",
		`{"estimate_item":{"url":"`+url+`","position":1,"item_type":"Hours","price":"12.2","description":"Development"}}`)
	got, err := CreateItem(t.Context(), c, "42", validItem())
	want := EstimateItem{URL: url, Position: "1", ItemType: "Hours", Price: "12.2", Description: "Development"}
	if err != nil || got != want {
		t.Errorf("got %+v, %v; want %+v", got, err, want)
	}

	c = mock(t, http.MethodPost, "/estimate_items", payload, http.StatusOK, url, "")
	if got, err := CreateItem(t.Context(), c, "42", validItem()); err != nil || got != (EstimateItem{URL: url}) {
		t.Errorf("Location only: got %+v, %v", got, err)
	}
	for _, body := range []string{"{", "{}"} {
		_, err := CreateItem(t.Context(), mock(t, http.MethodPost, "/estimate_items", payload, http.StatusOK, "", body), "42", validItem())
		checkError(t, err, "check FreeAgent before retrying")
	}
}

func TestCreateItemErrors(t *testing.T) {
	for _, tc := range []struct {
		want   string
		change func(*CreateItemOptions)
	}{
		{"position", func(o *CreateItemOptions) { o.Position = -1 }},
		{"item_type", func(o *CreateItemOptions) { o.ItemType = "" }},
		{"item_type", func(o *CreateItemOptions) { o.ItemType = "Stock" }},
		{"description", func(o *CreateItemOptions) { o.Description = " " }},
		{"price", func(o *CreateItemOptions) { o.Price = "" }},
		{"sales_tax_status", func(o *CreateItemOptions) { o.SalesTaxStatus = "taxable" }},
	} {
		opts := validItem()
		tc.change(&opts)
		_, err := CreateItem(t.Context(), testutil.NoRequests(t), "42", opts)
		checkError(t, err, tc.want)
	}
	for _, id := range invalidIDs {
		_, err := CreateItem(t.Context(), testutil.NoRequests(t), id, validItem())
		checkError(t, err, "invalid estimate ID")
	}
	checkForbidden(t, http.MethodPost, func(c *freeagent.Client) error {
		_, err := CreateItem(t.Context(), c, "42", validItem())
		return err
	})
}

func TestUpdateItem(t *testing.T) {
	for _, tc := range []struct {
		payload string
		opts    UpdateItemOptions
	}{
		{`{"price":"0"}`, UpdateItemOptions{Price: new("0")}},
		{`{"position":2,"item_type":"Days","description":"Design","quantity":"0","category":"","sales_tax_status":"EXEMPT","sales_tax_rate":0,"second_sales_tax_rate":0}`,
			UpdateItemOptions{Position: new(2), ItemType: new("Days"), Description: new("Design"), Quantity: new("0"), CategoryURL: new(""),
				SalesTaxStatus: new("EXEMPT"), SalesTaxRate: new(json.Number("0")), SecondSalesTaxRate: new(json.Number("0"))}},
	} {
		c := mock(t, http.MethodPut, "/estimate_items/7", `{"estimate_item":`+tc.payload+`}`, http.StatusOK, "", "")
		if err := UpdateItem(t.Context(), c, "7", tc.opts); err != nil {
			t.Error(err)
		}
	}
}

func TestUpdateItemErrors(t *testing.T) {
	for _, tc := range []struct {
		want string
		opts UpdateItemOptions
	}{
		{"at least one", UpdateItemOptions{}},
		{"position", UpdateItemOptions{Position: new(0)}},
		{"item_type", UpdateItemOptions{ItemType: new("")}},
		{"description", UpdateItemOptions{Description: new("")}},
		{"price", UpdateItemOptions{Price: new("")}},
		{"sales_tax_status", UpdateItemOptions{SalesTaxStatus: new("OTHER")}},
		{"sales_tax_rate", UpdateItemOptions{SalesTaxRate: new(json.Number(""))}},
		{"second_sales_tax_rate", UpdateItemOptions{SecondSalesTaxRate: new(json.Number(""))}},
		{"sales_tax_rate", UpdateItemOptions{SalesTaxRate: new(json.Number("01"))}},
		{"second_sales_tax_rate", UpdateItemOptions{SecondSalesTaxRate: new(json.Number("01"))}},
	} {
		checkError(t, UpdateItem(t.Context(), testutil.NoRequests(t), "7", tc.opts), tc.want)
	}
	opts := UpdateItemOptions{Price: new("1")}
	for _, id := range invalidIDs {
		checkError(t, UpdateItem(t.Context(), testutil.NoRequests(t), id, opts), "invalid estimate item ID")
	}
	checkForbidden(t, http.MethodPut, func(c *freeagent.Client) error { return UpdateItem(t.Context(), c, "7", opts) })
}

func TestDeleteItem(t *testing.T) {
	testutil.CheckDelete(t, DeleteItem, "estimate item ID", "7", "/estimate_items/7")
}

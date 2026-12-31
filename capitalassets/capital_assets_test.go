package capitalassets

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/ohheyrj/go-freeagent"
	"github.com/ohheyrj/go-freeagent/internal/testutil"
)

func TestList(t *testing.T) {
	for _, tc := range []struct{ view, query string }{
		{"", ""}, {"all", ""}, {"disposed", "&view=disposed"}, {"disposable", "&view=disposable"},
	} {
		t.Run(tc.view, func(t *testing.T) {
			c := testutil.MockSingleGET(t, "/capital_assets?page=1&per_page=100"+tc.query, `{"capital_assets":[]}`)
			got, err := List(t.Context(), c, ListOptions{View: tc.view})
			if err != nil || len(got) != 0 {
				t.Fatalf("empty list: %+v, %v", got, err)
			}
		})
	}
	if _, err := List(t.Context(), testutil.NoRequests(t), ListOptions{View: "sold"}); err == nil {
		t.Error("accepted invalid view")
	}
	testutil.CheckGETErrors(t, func(ctx context.Context, c *freeagent.Client) ([]Asset, error) { return List(ctx, c, ListOptions{}) }, "/capital_assets?page=1&per_page=100", "capital_assets")
}

func TestListPaginatesWithHistory(t *testing.T) {
	rows := make([]string, 100)
	for i := range rows {
		rows[i] = fmt.Sprintf(`{"url":"/capital_assets/%d"}`, i+1)
	}
	pages := []string{`{"capital_assets":[` + strings.Join(rows, ",") + `]}`, `{"capital_assets":[{"url":"/capital_assets/101","disposed_on":"2024-05-01","capital_asset_history":[{"type":"disposal","value":"-25.50"}]}]}`}
	calls := 0
	c := &freeagent.Client{HTTPClient: &http.Client{Transport: testutil.Transport(func(r *http.Request) (*http.Response, error) {
		calls++
		want := fmt.Sprintf("%s/capital_assets?include_history=true&page=%d&per_page=100&view=disposed", freeagent.DefaultBaseURL, calls)
		if calls > len(pages) || r.Method != http.MethodGet || r.URL.String() != want || r.Body != nil {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL)
		}
		return &http.Response{StatusCode: http.StatusOK, Header: http.Header{"X-Total-Count": {"101"}}, Body: io.NopCloser(strings.NewReader(pages[calls-1]))}, nil
	})}}
	got, err := List(t.Context(), c, ListOptions{View: "disposed", IncludeHistory: true})
	if err != nil || len(got) != 101 {
		t.Fatalf("got %d assets, %v", len(got), err)
	}
	last := got[100]
	if got[0].URL != "/capital_assets/1" || last.URL != "/capital_assets/101" || last.DisposedOn != "2024-05-01" || len(last.History) != 1 || last.History[0].Value != "-25.50" {
		t.Errorf("unexpected first and last assets: %+v, %+v", got[0], last)
	}
}

func TestGet(t *testing.T) {
	c := testutil.MockSingleGET(t, "/capital_assets/42", `{"capital_asset":{"description":"Laptop","asset_type":"Computer Equipment","purchased_on":"2024-01-01","depreciation_profile":{"method":"straight_line","asset_life_years":3,"frequency":"monthly"}}}`)
	got, err := Get(t.Context(), c, "42", GetOptions{})
	if err != nil {
		t.Fatal(err)
	}
	want := DepreciationProfile{Method: "straight_line", AssetLifeYears: 3, Frequency: "monthly"}
	if got.Description != "Laptop" || got.AssetType != "Computer Equipment" || got.PurchasedOn != "2024-01-01" || got.History != nil || got.DepreciationProfile == nil || *got.DepreciationProfile != want {
		t.Errorf("unexpected asset: %+v", got)
	}
	testutil.CheckGETByIDErrors(t, func(ctx context.Context, c *freeagent.Client, id string) (Asset, error) {
		return Get(ctx, c, id, GetOptions{})
	}, "/capital_assets", "capital_asset")
}

func TestGetWithHistory(t *testing.T) {
	c := testutil.MockSingleGET(t, "/capital_assets/7?include_history=true", `{"capital_asset":{
 "depreciation_profile":{"method":"reducing_balance","annual_depreciation_percentage":20,"frequency":"annually"},
 "capital_asset_history":[{"type":"purchase","description":"Monitor","date":"2024-01-01","value":"1403.00","link":"/expenses/30"},{"type":"annual_investment_allowance","tax_value":"-1403.00"}]}}`)
	got, err := Get(t.Context(), c, "7", GetOptions{IncludeHistory: true})
	if err != nil {
		t.Fatal(err)
	}
	if got.DepreciationProfile == nil || got.DepreciationProfile.AnnualDepreciationPercentage != 20 {
		t.Errorf("profile: %+v", got.DepreciationProfile)
	}
	purchase := HistoryEvent{Type: "purchase", Description: "Monitor", Date: "2024-01-01", Value: "1403.00", Link: "/expenses/30"}
	if len(got.History) != 2 || got.History[0] != purchase || got.History[1].TaxValue != "-1403.00" {
		t.Errorf("history: %+v", got.History)
	}
}

func TestAssetID(t *testing.T) {
	got, err := (Asset{URL: "https://example.test/v2/capitalassets/42"}).ID()
	if err != nil || got != "42" {
		t.Fatalf("ID = %q, %v", got, err)
	}
	if _, err := (Asset{}).ID(); err == nil {
		t.Error("accepted missing URL")
	}
}

func TestAssetTypeID(t *testing.T) {
	got, err := (AssetType{URL: "https://example.test/v2/capitalassets/42"}).ID()
	if err != nil || got != "42" {
		t.Fatalf("ID = %q, %v", got, err)
	}
	if _, err := (AssetType{}).ID(); err == nil {
		t.Error("accepted missing URL")
	}
}

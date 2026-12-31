package transactions

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"reflect"
	"strings"
	"testing"

	"github.com/ohheyrj/go-freeagent"
	"github.com/ohheyrj/go-freeagent/internal/testutil"
)

const listPath = "/accounting/transactions?page=1&per_page=100"

func TestListFilters(t *testing.T) {
	for _, tc := range []struct {
		opts ListOptions
		path string
	}{
		{ListOptions{}, listPath},
		{ListOptions{FromDate: "2024-02-29"}, "/accounting/transactions?from_date=2024-02-29&page=1&per_page=100"},
		{ListOptions{ToDate: "2024-02-29"}, listPath + "&to_date=2024-02-29"},
		{ListOptions{NominalCode: "001"}, "/accounting/transactions?nominal_code=001&page=1&per_page=100"},
	} {
		c := testutil.MockSingleGET(t, tc.path, `{"transactions":[]}`)
		if got, err := List(t.Context(), c, tc.opts); err != nil || len(got) != 0 {
			t.Errorf("List(%+v) = %+v, %v", tc.opts, got, err)
		}
	}
}

func TestListPagination(t *testing.T) {
	calls := 0
	c := &freeagent.Client{HTTPClient: &http.Client{Transport: testutil.Transport(func(r *http.Request) (*http.Response, error) {
		calls++
		want := fmt.Sprintf("%s/accounting/transactions?from_date=2024-02-29&nominal_code=750-1&page=%d&per_page=100&to_date=2024-02-29", freeagent.DefaultBaseURL, calls)
		if calls > 2 || r.Method != http.MethodGet || r.URL.String() != want || r.Body != nil {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL)
		}
		body := `{"transactions":[{"debit_value":"30.0","foreign_currency_data":{}}]}`
		if calls == 2 {
			body = `{"transactions":[{"debit_value":-30.0,"foreign_currency_data":{"currency_code":"USD","debit_value":"-37.61"}}]}`
		}
		return &http.Response{StatusCode: http.StatusOK, Header: http.Header{"X-Total-Count": {"101"}}, Body: io.NopCloser(strings.NewReader(body))}, nil
	})}}
	got, err := List(t.Context(), c, ListOptions{FromDate: "2024-02-29", ToDate: "2024-02-29", NominalCode: "750-1"})
	want := []Transaction{
		{DebitValue: "30.0", ForeignCurrencyData: &ForeignCurrency{}},
		{DebitValue: "-30.0", ForeignCurrencyData: &ForeignCurrency{CurrencyCode: "USD", DebitValue: "-37.61"}},
	}
	if err != nil || calls != 2 || !reflect.DeepEqual(got, want) {
		t.Fatalf("List = %+v, %v; requests = %d", got, err, calls)
	}
}

func TestGet(t *testing.T) {
	c := testutil.MockSingleGET(t, "/accounting/transactions/42", `{"transaction":{
		"url":"/accounting/transactions/42","dated_on":"2023-01-02","description":"Sale",
		"created_at":"2023-04-20T10:12:44Z","updated_at":"2023-04-21T10:12:44Z",
		"category":"/categories/750","category_name":"Bank Account","nominal_code":"750-1",
		"debit_value":"30.00","source_item_url":"/bank_transaction_explanations/1"}}`)
	got, err := Get(t.Context(), c, "42")
	want := Transaction{
		URL: "/accounting/transactions/42", DatedOn: "2023-01-02", Description: "Sale",
		CreatedAt: "2023-04-20T10:12:44Z", UpdatedAt: "2023-04-21T10:12:44Z",
		CategoryURL: "/categories/750", CategoryName: "Bank Account", NominalCode: "750-1",
		DebitValue: "30.00", SourceItemURL: "/bank_transaction_explanations/1",
	}
	if err != nil || got != want {
		t.Fatalf("Get = %+v, %v; want %+v", got, err, want)
	}
}

func TestErrors(t *testing.T) {
	for _, opts := range []ListOptions{
		{FromDate: "2023-02-29"}, {ToDate: "invalid"},
		{FromDate: "2024-03-01", ToDate: "2024-02-29"},
	} {
		if _, err := List(t.Context(), testutil.NoRequests(t), opts); err == nil {
			t.Errorf("accepted invalid filters %+v", opts)
		}
	}
	testutil.CheckGETErrors(t, func(ctx context.Context, c *freeagent.Client) ([]Transaction, error) {
		return List(ctx, c, ListOptions{})
	}, listPath, "transactions")
	testutil.CheckGETByIDErrors(t, Get, "/accounting/transactions", "transaction")
}

func TestTransactionID(t *testing.T) {
	resource := Transaction{URL: "https://api.freeagent.com/v2/accounting/transactions/42"}
	if id, err := resource.ID(); err != nil || id != "42" {
		t.Fatalf("ID() = %q, %v; want 42, nil", id, err)
	}
	for _, rawURL := range []string{"", "/accounting/transactions/0", "/accounting/transactions/invalid"} {
		if _, err := (Transaction{URL: rawURL}).ID(); err == nil {
			t.Errorf("ID() accepted %q", rawURL)
		}
	}
}

package hirepurchases

import (
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/ohheyrj/go-freeagent"
	"github.com/ohheyrj/go-freeagent/internal/testutil"
)

func TestGet(t *testing.T) {
	c := testutil.MockSingleGET(t, "/hire_purchases/42", `{"hire_purchase":{
		"url":"https://api.freeagent.com/v2/hire_purchases/42",
		"description":"Van purchase",
		"bill":"https://api.freeagent.com/v2/bills/17",
		"liabilities_over_one_year_category":"https://api.freeagent.com/v2/categories/793-1",
		"liabilities_under_one_year_category":"https://api.freeagent.com/v2/categories/792-1"
	}}`)
	got, err := Get(t.Context(), c, "42")
	want := HirePurchase{
		URL:                             freeagent.DefaultBaseURL + "/hire_purchases/42",
		Description:                     "Van purchase",
		BillURL:                         freeagent.DefaultBaseURL + "/bills/17",
		LiabilitiesOverOneYearCategory:  freeagent.DefaultBaseURL + "/categories/793-1",
		LiabilitiesUnderOneYearCategory: freeagent.DefaultBaseURL + "/categories/792-1",
	}
	if err != nil || got != want {
		t.Fatalf("Get = %+v, %v; want %+v", got, err, want)
	}
}

func TestList(t *testing.T) {
	calls := 0
	c := &freeagent.Client{HTTPClient: &http.Client{Transport: testutil.Transport(func(r *http.Request) (*http.Response, error) {
		calls++
		want := fmt.Sprintf("%s/hire_purchases?page=%d&per_page=100", freeagent.DefaultBaseURL, calls)
		if calls > 2 || r.Method != http.MethodGet || r.URL.String() != want || r.Body != nil {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL)
		}
		body := fmt.Sprintf(`{"hire_purchases":[{"description":"Purchase %d"}]}`, calls)
		return &http.Response{StatusCode: http.StatusOK, Header: http.Header{"X-Total-Count": {"101"}}, Body: io.NopCloser(strings.NewReader(body))}, nil
	})}}
	got, err := List(t.Context(), c)
	if err != nil || calls != 2 || len(got) != 2 || got[0].Description != "Purchase 1" || got[1].Description != "Purchase 2" {
		t.Fatalf("List = %+v, %v; requests = %d", got, err, calls)
	}
}

func TestListEmpty(t *testing.T) {
	c := testutil.MockSingleGET(t, "/hire_purchases?page=1&per_page=100", `{"hire_purchases":[]}`)
	if got, err := List(t.Context(), c); err != nil || len(got) != 0 {
		t.Fatalf("expected empty list, got %+v, %v", got, err)
	}
}

func TestErrors(t *testing.T) {
	testutil.CheckGETErrors(t, List, "/hire_purchases?page=1&per_page=100", "hire_purchases")
	testutil.CheckGETByIDErrors(t, Get, "/hire_purchases", "hire_purchase")
}

func TestHirePurchaseID(t *testing.T) {
	resource := HirePurchase{URL: "https://api.freeagent.com/v2/hire_purchases/42"}
	if id, err := resource.ID(); err != nil || id != "42" {
		t.Fatalf("ID() = %q, %v; want 42, nil", id, err)
	}
	for _, rawURL := range []string{"", "/hire_purchases/0", "/hire_purchases/invalid"} {
		if _, err := (HirePurchase{URL: rawURL}).ID(); err == nil {
			t.Errorf("ID() accepted %q", rawURL)
		}
	}
}

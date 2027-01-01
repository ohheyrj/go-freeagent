package categories

import (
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

func TestCreate(t *testing.T) {
	for _, tc := range []struct {
		group     Group
		code, key string
	}{
		{Income, "047", "income_categories"},
		{CostOfSales, "101", "cost_of_sales_categories"},
		{AdminExpenses, "201", "admin_expenses_categories"},
		{CurrentAssets, "672", "general_categories"},
		{Liabilities, "732", "general_categories"},
		{Equities, "922", "general_categories"},
	} {
		t.Run(string(tc.group), func(t *testing.T) {
			opts := CreateOptions{Description: "Example", NominalCode: tc.code, CategoryGroup: tc.group}
			fields := map[string]any{"description": "Example", "nominal_code": tc.code, "category_group": string(tc.group)}
			if tc.group == CostOfSales {
				allowable := false
				opts.AllowableForTax = &allowable
				opts.TaxReportingName = "purchases"
				opts.AutoSalesTaxRate = "Standard rate"
				fields["allowable_for_tax"] = false
				fields["tax_reporting_name"] = "purchases"
				fields["auto_sales_tax_rate"] = "Standard rate"
			}
			calls := 0
			c := &freeagent.Client{HTTPClient: &http.Client{Transport: testutil.Transport(func(r *http.Request) (*http.Response, error) {
				calls++
				if r.Method != http.MethodPost || r.URL.String() != freeagent.DefaultBaseURL+"/categories" || r.Body == nil {
					t.Fatalf("unexpected request: %s %s", r.Method, r.URL)
				}
				var body map[string]map[string]any
				if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
					t.Fatal(err)
				}
				if want := map[string]map[string]any{"category": fields}; !reflect.DeepEqual(body, want) {
					t.Errorf("payload = %v, want %v", body, want)
				}
				response := `{"` + tc.key + `":{"nominal_code":"` + tc.code + `","group_description":"Example group"}}`
				return &http.Response{StatusCode: http.StatusCreated, Body: io.NopCloser(strings.NewReader(response))}, nil
			})}}
			got, err := Create(t.Context(), c, opts)
			if err != nil || calls != 1 || got.NominalCode != tc.code || got.GroupDescription != "Example group" {
				t.Fatalf("create: %+v, %v (%d requests)", got, err, calls)
			}
		})
	}
}

func TestCreateResponses(t *testing.T) {
	if _, err := Create(t.Context(), testutil.NoRequests(t), CreateOptions{}); err == nil {
		t.Error("accepted empty options")
	}
	opts := CreateOptions{Description: "Sales", NominalCode: "047", CategoryGroup: Income}
	for _, tc := range []struct {
		name           string
		status         int
		body, location string
	}{
		{"location only", http.StatusCreated, "", "/categories/047"},
		{"missing envelope", http.StatusCreated, `{}`, ""},
		{"null envelope", http.StatusCreated, `{"income_categories":null}`, ""},
		{"malformed response", http.StatusCreated, `{`, ""},
		{"forbidden", http.StatusForbidden, "", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := &freeagent.Client{HTTPClient: &http.Client{Transport: testutil.Transport(func(*http.Request) (*http.Response, error) {
				return &http.Response{StatusCode: tc.status, Header: http.Header{"Location": {tc.location}}, Body: io.NopCloser(strings.NewReader(tc.body))}, nil
			})}}
			got, err := Create(t.Context(), c, opts)
			if tc.location != "" {
				if err != nil || got != (Category{URL: "https://api.freeagent.com" + tc.location}) {
					t.Errorf("Location fallback: %+v, %v", got, err)
				}
				return
			}
			if err == nil {
				t.Fatal("expected creation error")
			}
			var apiErr *freeagent.APIError
			if tc.status == http.StatusForbidden && (!errors.As(err, &apiErr) || apiErr.StatusCode != tc.status) {
				t.Errorf("expected HTTP 403 APIError, got %v", err)
			}
		})
	}
}

func TestUpdate(t *testing.T) {
	code, allowable := "098", false
	opts := UpdateOptions{NominalCode: &code, AllowableForTax: &allowable}
	calls := 0
	c := &freeagent.Client{HTTPClient: &http.Client{Transport: testutil.Transport(func(r *http.Request) (*http.Response, error) {
		calls++
		if r.Method != http.MethodPut || r.URL.String() != freeagent.DefaultBaseURL+"/categories/096" || r.Body == nil {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL)
		}
		var body map[string]map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatal(err)
		}
		want := map[string]map[string]any{"category": {"nominal_code": "098", "allowable_for_tax": false}}
		if !reflect.DeepEqual(body, want) {
			t.Errorf("payload = %v, want %v", body, want)
		}
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(`{"cost_of_sales_categories":{"nominal_code":"098","description":"Materials"}}`))}, nil
	})}}
	got, err := Update(t.Context(), c, "096", opts)
	if err != nil || calls != 1 || got.NominalCode != code || got.Description != "Materials" {
		t.Fatalf("update: %+v, %v (%d requests)", got, err, calls)
	}
}

func TestUpdateErrors(t *testing.T) {
	if _, err := Update(t.Context(), testutil.NoRequests(t), "001", UpdateOptions{}); err == nil {
		t.Error("accepted empty update")
	}
	name := "Sales"
	for _, status := range []int{http.StatusOK, http.StatusForbidden} {
		c := &freeagent.Client{HTTPClient: &http.Client{Transport: testutil.Transport(func(*http.Request) (*http.Response, error) {
			return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader(`{"income_categories":null}`))}, nil
		})}}
		_, err := Update(t.Context(), c, "001", UpdateOptions{Description: &name})
		if err == nil {
			t.Fatalf("expected error for status %d", status)
		}
		var apiErr *freeagent.APIError
		if status == http.StatusForbidden && (!errors.As(err, &apiErr) || apiErr.StatusCode != status) {
			t.Errorf("expected 403 APIError, got %v", err)
		}
	}
}

func TestList(t *testing.T) {
	client := testutil.MockSingleGET(t, "/categories", `{
		"income_categories": [{"description":"Sales","nominal_code":"001"}],
		"admin_expenses_categories": [{"description":"Business Entertaining","nominal_code":"220","allowable_for_tax":false}],
		"cost_of_sales_categories": [{"description":"Materials","allowable_for_tax":true}],
		"general_categories": [{"description":"Bank Account"}]
	}`)
	got, err := List(t.Context(), client, ListOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Income) != 1 || got.Income[0].NominalCode != "001" || got.Income[0].AllowableForTax != nil {
		t.Errorf("income = %+v, want one category with code 001 and no tax flag", got.Income)
	}
	if len(got.AdminExpenses) != 1 || got.AdminExpenses[0].AllowableForTax == nil || *got.AdminExpenses[0].AllowableForTax {
		t.Errorf("admin expenses = %+v, want one category with an explicit false tax flag", got.AdminExpenses)
	}
	if len(got.CostOfSales) != 1 || got.CostOfSales[0].AllowableForTax == nil || !*got.CostOfSales[0].AllowableForTax {
		t.Errorf("cost of sales = %+v, want one category with a true tax flag", got.CostOfSales)
	}
	if len(got.General) != 1 || got.General[0].Description != "Bank Account" {
		t.Errorf("general = %+v, want one bank account", got.General)
	}
}

func TestListWithSubAccounts(t *testing.T) {
	client := testutil.MockSingleGET(t, "/categories?sub_accounts=true", `{"general_categories":[
			{"nominal_code":"750-1","bank_account":"/bank_accounts/1"},
			{"nominal_code":"601-2","capital_asset_type":"/capital_asset_types/2"},
			{"nominal_code":"900-3","user":"/users/3"}
		]}`)
	got, err := List(t.Context(), client, ListOptions{IncludeSubAccounts: true})
	if err != nil {
		t.Fatal(err)
	}
	if len(got.General) != 3 || got.General[0].NominalCode != "750-1" || got.General[0].BankAccountURL != "/bank_accounts/1" ||
		got.General[1].CapitalAssetTypeURL != "/capital_asset_types/2" || got.General[2].UserURL != "/users/3" {
		t.Errorf("unexpected subaccounts: %+v", got.General)
	}
}

func TestListRejectsMalformedJSON(t *testing.T) {
	client := testutil.MockSingleGET(t, "/categories", "{")
	if _, err := List(t.Context(), client, ListOptions{}); err == nil {
		t.Fatal("expected an error for malformed JSON")
	}
}

func TestListRequiresCategoryGroup(t *testing.T) {
	for _, body := range []string{"", `{}`, `{"income_categories":null}`} {
		if _, err := List(t.Context(), testutil.MockSingleGET(t, "/categories", body), ListOptions{}); err == nil {
			t.Errorf("accepted %q", body)
		}
	}
	got, err := List(t.Context(), testutil.MockSingleGET(t, "/categories", `{"income_categories":[]}`), ListOptions{})
	if err != nil || got.Income == nil {
		t.Errorf("empty group: got %v, %v", got, err)
	}
}

func TestDelete(t *testing.T) {
	for _, code := range []string{"001", "750-1"} {
		testutil.CheckDelete(t, Delete, "nominal code", code, "/categories/"+code)
	}
	for _, code := range []string{"1-", "1-2-3", "abc"} {
		if err := Delete(t.Context(), testutil.NoRequests(t), code); err == nil {
			t.Errorf("accepted nominal code %q", code)
		}
	}
}

func TestGet(t *testing.T) {
	for _, group := range []string{"income_categories", "admin_expenses_categories", "general_categories", "cost_of_sales_categories"} {
		c := testutil.MockSingleGET(t, "/categories/001-2", `{"`+group+`":{"nominal_code":"001-2","description":"Sales"}}`)
		got, err := Get(t.Context(), c, "001-2")
		if err != nil || got.NominalCode != "001-2" || got.Description != "Sales" {
			t.Errorf("%s: got %+v, %v", group, got, err)
		}
	}
	c := testutil.MockSingleGET(t, "/categories/001", `{"unknown":{"nominal_code":"001"}}`)
	if _, err := Get(t.Context(), c, "001"); err == nil {
		t.Error("accepted unknown category group")
	}
	testutil.CheckGETByIDErrors(t, Get, "/categories", "income_categories")
}

package salestaxperiods

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"reflect"
	"strings"
	"testing"

	"github.com/ohheyrj/go-freeagent"
	"github.com/ohheyrj/go-freeagent/internal/testutil"
)

const path = "/sales_tax_periods"

func TestList(t *testing.T) {
	page := 0
	c := &freeagent.Client{HTTPClient: &http.Client{Transport: testutil.Transport(func(r *http.Request) (*http.Response, error) {
		page++
		if r.Method != "GET" || r.URL.String() != fmt.Sprintf("%s%s?page=%d&per_page=100", freeagent.DefaultBaseURL, path, page) {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL)
		}
		body := fmt.Sprintf(`{"sales_tax_periods":[{"sales_tax_name":"Tax %d"}]}`, page)
		return &http.Response{StatusCode: 200, Header: http.Header{"X-Total-Count": {"101"}}, Body: io.NopCloser(strings.NewReader(body))}, nil
	})}}
	got, err := List(t.Context(), c)
	if err != nil || !reflect.DeepEqual(got, []SalesTaxPeriod{{SalesTaxName: "Tax 1"}, {SalesTaxName: "Tax 2"}}) {
		t.Fatalf("List = %+v, %v", got, err)
	}
}

func TestGet(t *testing.T) {
	c := testutil.MockSingleGET(t, path+"/42", `{"sales_tax_period":{
 "url":"https://api.freeagent.com/v2/sales_tax_periods/42","sales_tax_name":"GST","sales_tax_registration_status":"Registered","sales_tax_registration_number":"123",
 "sales_tax_rate_1":"5.00","sales_tax_rate_2":"2","sales_tax_rate_3":"0","sales_tax_is_value_added":true,"effective_date":"2024-02-29",
 "second_sales_tax_name":"PST","second_sales_tax_rate_1":"7","second_sales_tax_rate_2":"4","second_sales_tax_rate_3":"1","second_sales_tax_is_compound":true,"is_locked":true,"locked_reason":true}}`)
	got, err := Get(t.Context(), c, "42")
	want := SalesTaxPeriod{URL: "https://api.freeagent.com/v2/sales_tax_periods/42", SalesTaxName: "GST", SalesTaxRegistrationStatus: RegistrationStatusRegistered, SalesTaxRegistrationNumber: "123",
		SalesTaxRate1: "5.00", SalesTaxRate2: "2", SalesTaxRate3: "0", SalesTaxIsValueAdded: true, EffectiveDate: "2024-02-29",
		SecondSalesTaxName: "PST", SecondSalesTaxRate1: "7", SecondSalesTaxRate2: "4", SecondSalesTaxRate3: "1", SecondSalesTaxIsCompound: true, IsLocked: true, LockedReason: true}
	if err != nil || got != want {
		t.Fatalf("Get = %+v, %v", got, err)
	}
	if id, err := got.ID(); err != nil || id != "42" {
		t.Fatalf("ID = %q, %v", id, err)
	}
	if _, err := (SalesTaxPeriod{}).ID(); err == nil {
		t.Error("accepted missing URL")
	}
}

func TestReadErrors(t *testing.T) {
	testutil.CheckGETErrors(t, List, path+"?page=1&per_page=100", "sales_tax_periods")
	testutil.CheckGETByIDErrors(t, Get, path, "sales_tax_period")
}

func TestDelete(t *testing.T) {
	testutil.CheckDelete(t, Delete, "sales tax period ID", "42", path+"/42")
}

func mockWrite(t *testing.T, method, path string, fields map[string]any, status int, body, location string) *freeagent.Client {
	t.Helper()
	calls := 0
	t.Cleanup(func() {
		if calls != 1 {
			t.Errorf("made %d requests, want 1", calls)
		}
	})
	return &freeagent.Client{HTTPClient: &http.Client{Transport: testutil.Transport(func(r *http.Request) (*http.Response, error) {
		calls++
		if r.Method != method || r.URL.String() != freeagent.DefaultBaseURL+path || r.Body == nil {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL)
		}
		var got map[string]map[string]any
		if err := json.NewDecoder(r.Body).Decode(&got); err != nil {
			t.Fatal(err)
		}
		if want := map[string]map[string]any{"sales_tax_period": fields}; !reflect.DeepEqual(got, want) {
			t.Errorf("payload = %v, want %v", got, want)
		}
		header := make(http.Header)
		if location != "" {
			header.Set("Location", location)
		}
		return &http.Response{StatusCode: status, Header: header, Body: io.NopCloser(strings.NewReader(body))}, nil
	})}}
}

func minimal() CreateOptions {
	return CreateOptions{SalesTaxName: "GST", SalesTaxRegistrationStatus: RegistrationStatusNotRegistered, SalesTaxRate1: "0", EffectiveDate: "2024-02-29"}
}

func TestCreate(t *testing.T) {
	fields := map[string]any{"sales_tax_name": "GST", "sales_tax_registration_status": "Not Registered", "sales_tax_rate_1": "0", "sales_tax_is_value_added": false, "effective_date": "2024-02-29"}
	for _, tc := range []struct {
		name, body, location string
		status               int
		want                 SalesTaxPeriod
		fail                 bool
	}{
		{"body", `{"sales_tax_period":{"url":"/sales_tax_periods/42","sales_tax_name":"GST"}}`, path + "/99", 201, SalesTaxPeriod{URL: path + "/42", SalesTaxName: "GST"}, false},
		{"location", "", path + "/42", 201, SalesTaxPeriod{URL: "https://api.freeagent.com" + path + "/42"}, false},
		{"missing", "{}", "", 201, SalesTaxPeriod{}, true},
		{"malformed", "{", "", 201, SalesTaxPeriod{}, true},
		{"forbidden", "", "", 403, SalesTaxPeriod{}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := mockWrite(t, "POST", path, fields, tc.status, tc.body, tc.location)
			got, err := Create(t.Context(), c, minimal())
			if (err != nil) != tc.fail || got != tc.want {
				t.Fatalf("Create = %+v, %v", got, err)
			}
		})
	}
}

func TestCreateUniversal(t *testing.T) {
	opts := CreateOptions{SalesTaxName: "GST", SalesTaxRegistrationStatus: RegistrationStatusRegistered, SalesTaxRegistrationNumber: "123", SalesTaxRate1: "5.00", SalesTaxRate2: "2", SalesTaxRate3: "0", SalesTaxIsValueAdded: true, EffectiveDate: "2024-02-29",
		SecondSalesTaxName: "PST", SecondSalesTaxRate1: "7", SecondSalesTaxRate2: "4", SecondSalesTaxRate3: "1", SecondSalesTaxIsCompound: new(false)}
	fields := map[string]any{"sales_tax_name": "GST", "sales_tax_registration_status": "Registered", "sales_tax_registration_number": "123", "sales_tax_rate_1": "5.00", "sales_tax_rate_2": "2", "sales_tax_rate_3": "0", "sales_tax_is_value_added": true, "effective_date": "2024-02-29",
		"second_sales_tax_name": "PST", "second_sales_tax_rate_1": "7", "second_sales_tax_rate_2": "4", "second_sales_tax_rate_3": "1", "second_sales_tax_is_compound": false}
	c := mockWrite(t, "POST", path, fields, 201, "", path+"/42")
	if _, err := Create(t.Context(), c, opts); err != nil {
		t.Fatal(err)
	}
}

func TestUpdate(t *testing.T) {
	for _, status := range []int{200, 403} {
		c := mockWrite(t, "PUT", path+"/42", map[string]any{"sales_tax_is_value_added": false, "second_sales_tax_is_compound": false, "sales_tax_registration_number": "", "sales_tax_rate_1": "0"}, status, "", "")
		err := Update(t.Context(), c, "42", UpdateOptions{SalesTaxIsValueAdded: new(false), SecondSalesTaxIsCompound: new(false), SalesTaxRegistrationNumber: new(""), SalesTaxRate1: new("0")})
		if (err != nil) != (status == 403) {
			t.Errorf("Update status %d: %v", status, err)
		}
	}
}

func TestValidation(t *testing.T) {
	c := testutil.NoRequests(t)
	for _, change := range []func(*CreateOptions){
		func(o *CreateOptions) { o.SalesTaxName = " " }, func(o *CreateOptions) { o.SalesTaxRegistrationStatus = "registered" }, func(o *CreateOptions) { o.SalesTaxRate1 = "" }, func(o *CreateOptions) { o.EffectiveDate = "2023-02-29" },
	} {
		opts := minimal()
		change(&opts)
		if _, err := Create(t.Context(), c, opts); err == nil {
			t.Errorf("accepted %+v", opts)
		}
	}
	for _, opts := range []UpdateOptions{{}, {SalesTaxName: new("")}, {SalesTaxRate1: new(" ")}, {SalesTaxRegistrationStatus: new(RegistrationStatus("invalid"))}, {EffectiveDate: new("2024-2-1")}} {
		if err := Update(t.Context(), c, "42", opts); err == nil {
			t.Errorf("accepted %+v", opts)
		}
	}
	for _, id := range []string{"", "0", "../42", path + "/42"} {
		if err := Update(t.Context(), c, id, UpdateOptions{SalesTaxIsValueAdded: new(false)}); err == nil {
			t.Errorf("accepted ID %q", id)
		}
	}
}

package estimates

import (
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"reflect"
	"strings"
	"testing"

	"github.com/ohheyrj/go-freeagent"
	"github.com/ohheyrj/go-freeagent/internal/testutil"
)

const estimateJSON = `{
	"url":"https://api.freeagent.com/v2/estimates/1",
	"contact":"https://api.freeagent.com/v2/contacts/1",
	"reference":"001","estimate_type":"Estimate","dated_on":"2011-09-15","status":"Draft",
	"notes":"An example of some additional text.","currency":"GBP","discount_percent":"5.0",
	"net_value":"25.22","sales_tax_value":"5.04266","sales_tax_status":"TAXABLE",
	"include_sales_tax_on_total_value":false,
	"updated_at":"2011-09-15T10:30:32Z","created_at":"2011-09-15T10:29:51Z",
	"estimate_items":[{
		"url":"https://api.freeagent.com/v2/estimate_items/1","position":"1","item_type":"Hours",
		"quantity":"1.03333333","price":"12.2","description":"Development",
		"sales_tax_rate":20.0,"sales_tax_value":"20.0","sales_tax_status":"TAXABLE",
		"category":"https://api.freeagent.com/v2/categories/001",
		"updated_at":"2011-09-15T10:30:22Z","created_at":"2011-09-15T10:30:22Z"
	}]
}`

func wantEstimate() Estimate {
	return Estimate{
		URL: "https://api.freeagent.com/v2/estimates/1", ContactURL: "https://api.freeagent.com/v2/contacts/1",
		Reference: "001", EstimateType: "Estimate", DatedOn: "2011-09-15", Status: "Draft",
		Notes: "An example of some additional text.", Currency: "GBP", DiscountPercent: "5.0",
		NetValue: "25.22", SalesTaxValue: "5.04266", SalesTaxStatus: "TAXABLE",
		IncludeSalesTaxOnTotalValue: new(false),
		UpdatedAt:                   "2011-09-15T10:30:32Z", CreatedAt: "2011-09-15T10:29:51Z",
		EstimateItems: []EstimateItem{{
			URL: "https://api.freeagent.com/v2/estimate_items/1", Position: "1", ItemType: "Hours",
			Quantity: "1.03333333", Price: "12.2", Description: "Development",
			SalesTaxRate: "20.0", SalesTaxValue: "20.0", SalesTaxStatus: "TAXABLE",
			CategoryURL: "https://api.freeagent.com/v2/categories/001",
			UpdatedAt:   "2011-09-15T10:30:22Z", CreatedAt: "2011-09-15T10:30:22Z",
		}},
	}
}

func validEstimate() CreateOptions {
	return CreateOptions{
		ContactURL: freeagent.DefaultBaseURL + "/contacts/1", Reference: "001", EstimateType: "Quote",
		Status: "Draft", DatedOn: "2026-01-01", Currency: "GBP",
	}
}

func TestListFilters(t *testing.T) {
	const base = freeagent.DefaultBaseURL
	query := url.Values{
		"page": {"1"}, "per_page": {"100"}, "view": {"non_draft"},
		"from_date": {"2012-01-01"}, "to_date": {"2012-03-21"}, "updated_since": {"2017-05-22T09:00:00.000Z"},
		"contact": {base + "/contacts/2"}, "project": {base + "/projects/3"}, "invoice": {base + "/invoices/4"},
		"nested_estimate_items": {"true"},
	}
	c := testutil.MockSingleGET(t, "/estimates?"+query.Encode(), `{"estimates":[`+estimateJSON+`]}`)
	got, err := List(t.Context(), c, ListOptions{
		View: "non_draft", FromDate: "2012-01-01", ToDate: "2012-03-21", UpdatedSince: "2017-05-22T09:00:00.000Z",
		ContactID: "2", ProjectID: "3", InvoiceID: "4", NestedEstimateItems: true,
	})
	if err != nil || !reflect.DeepEqual(got, []Estimate{wantEstimate()}) {
		t.Errorf("got %+v, %v", got, err)
	}
}

func TestListViews(t *testing.T) {
	for _, view := range []string{"", "all", "recent", "draft", "sent", "approved", "rejected", "invoiced"} {
		path := "/estimates?page=1&per_page=100"
		if view != "" {
			path += "&view=" + view
		}
		c := testutil.MockSingleGET(t, path, `{"estimates":[]}`)
		if got, err := List(t.Context(), c, ListOptions{View: view}); err != nil || len(got) != 0 {
			t.Errorf("view %q: got %+v, %v", view, got, err)
		}
	}
}

func TestListPaginates(t *testing.T) {
	calls := 0
	c := &freeagent.Client{HTTPClient: &http.Client{Transport: testutil.Transport(func(r *http.Request) (*http.Response, error) {
		calls++
		q := r.URL.Query()
		if q.Get("view") != "sent" || calls > 2 || q.Get("page") != []string{"1", "2"}[calls-1] {
			t.Fatalf("unexpected request %d: %s", calls, r.URL)
		}
		return &http.Response{StatusCode: http.StatusOK, Header: http.Header{"X-Total-Count": {"101"}},
			Body: io.NopCloser(strings.NewReader(`{"estimates":[{"reference":"00` + q.Get("page") + `"}]}`))}, nil
	})}}
	got, err := List(t.Context(), c, ListOptions{View: "sent"})
	if err != nil || calls != 2 || len(got) != 2 || got[0].Reference != "001" || got[1].Reference != "002" {
		t.Fatalf("got %+v, %v after %d requests", got, err, calls)
	}
}

func TestListErrors(t *testing.T) {
	for want, opts := range map[string]ListOptions{
		"view":       {View: "open"},
		"from_date":  {FromDate: "2026-02-30"},
		"to_date":    {ToDate: "tomorrow"},
		"contact ID": {ContactID: freeagent.DefaultBaseURL + "/contacts/2"},
		"project ID": {ProjectID: "0"},
		"invoice ID": {InvoiceID: "-1"},
	} {
		_, err := List(t.Context(), testutil.NoRequests(t), opts)
		checkError(t, err, want)
	}
	for _, body := range []string{"{", "{}", `{"estimates":null}`} {
		c := testutil.MockSingleGET(t, "/estimates?page=1&per_page=100", body)
		if _, err := List(t.Context(), c, ListOptions{}); err == nil {
			t.Errorf("accepted response %s", body)
		}
	}
	checkForbidden(t, http.MethodGet, func(c *freeagent.Client) error {
		_, err := List(t.Context(), c, ListOptions{})
		return err
	})
}

func TestGet(t *testing.T) {
	c := testutil.MockSingleGET(t, "/estimates/1", `{"estimate":`+estimateJSON+`}`)
	got, err := Get(t.Context(), c, "1")
	if err != nil || !reflect.DeepEqual(got, wantEstimate()) {
		t.Errorf("got %+v, %v", got, err)
	}
	c = testutil.MockSingleGET(t, "/estimates/1", `{"estimate":{"reference":"001"}}`)
	if got, err := Get(t.Context(), c, "1"); err != nil || got.IncludeSalesTaxOnTotalValue != nil {
		t.Errorf("omitted include_sales_tax_on_total_value: got %+v, %v; want nil", got, err)
	}
	testutil.CheckGETByIDErrors(t, Get, "/estimates", "estimate")
}

func TestGetPDF(t *testing.T) {
	const path = "/estimates/42/pdf"
	c := testutil.MockSingleGET(t, path, `{"pdf":{"content":"JVBERi0x\r\nLjQKAP8="}}`)
	if got, err := GetPDF(t.Context(), c, "42"); err != nil || string(got) != "%PDF-1.4\n\x00\xff" {
		t.Errorf("got %q, %v; want decoded PDF bytes", got, err)
	}
	for body, want := range map[string]string{
		"{":                               "get estimate PDF",
		`{"pdf":{}}`:                      "no PDF content",
		`{"pdf":{"content":""}}`:          "no PDF content",
		`{"pdf":{"content":"!invalid!"}}`: "base64",
	} {
		got, err := GetPDF(t.Context(), testutil.MockSingleGET(t, path, body), "42")
		checkError(t, err, want)
		if got != nil {
			t.Errorf("%s: got %q, want nil", body, got)
		}
	}
	for _, id := range invalidIDs {
		_, err := GetPDF(t.Context(), testutil.NoRequests(t), id)
		checkError(t, err, "invalid estimate ID")
	}
	checkForbidden(t, http.MethodGet, func(c *freeagent.Client) error {
		_, err := GetPDF(t.Context(), c, "42")
		return err
	})
}

func TestCreate(t *testing.T) {
	const required = `"contact":"https://api.freeagent.com/v2/contacts/1","reference":"001","estimate_type":"Quote",
		"status":"Draft","dated_on":"2026-01-01","currency":"GBP"`

	t.Run("required fields and Location only", func(t *testing.T) {
		const location = freeagent.DefaultBaseURL + "/estimates/9"
		c := mock(t, http.MethodPost, "/estimates", `{"estimate":{`+required+`}}`, http.StatusCreated, location, "")
		got, err := Create(t.Context(), c, validEstimate())
		if err != nil || !reflect.DeepEqual(got, Estimate{URL: location}) {
			t.Errorf("got %+v, %v", got, err)
		}
	})

	t.Run("all fields", func(t *testing.T) {
		opts := validEstimate()
		opts.ProjectURL = freeagent.DefaultBaseURL + "/projects/2"
		opts.Notes = "Notes"
		opts.ClientContactName = "Jo"
		opts.DiscountPercent = "0"
		opts.ECStatus = "EC VAT MOSS"
		opts.PlaceOfSupply = "France"
		opts.IncludeSalesTaxOnTotalValue = new(false)
		opts.EstimateItems = []CreateItemOptions{
			{ItemType: "-no unit-", Description: "Setup", Price: "0"},
			{Position: 2, ItemType: "Hours", Description: "Work", Quantity: "1.5", Price: "20.00",
				CategoryURL:    freeagent.DefaultBaseURL + "/categories/001",
				SalesTaxStatus: "TAXABLE", SalesTaxRate: "0", SecondSalesTaxRate: "2.5"},
		}
		payload := `{"estimate":{` + required + `,"project":"https://api.freeagent.com/v2/projects/2","notes":"Notes",
			"client_contact_name":"Jo","discount_percent":0,"ec_status":"EC VAT MOSS","place_of_supply":"France",
			"include_sales_tax_on_total_value":false,"estimate_items":[
				{"item_type":"-no unit-","description":"Setup","price":"0"},
				{"position":2,"item_type":"Hours","description":"Work","quantity":"1.5","price":"20.00",
				"category":"https://api.freeagent.com/v2/categories/001","sales_tax_status":"TAXABLE",
				"sales_tax_rate":0,"second_sales_tax_rate":2.5}]}}`
		c := mock(t, http.MethodPost, "/estimates", payload, http.StatusCreated, "", `{"estimate":`+estimateJSON+`}`)
		got, err := Create(t.Context(), c, opts)
		if err != nil || !reflect.DeepEqual(got, wantEstimate()) {
			t.Errorf("got %+v, %v", got, err)
		}
	})
}

func TestCreateErrors(t *testing.T) {
	item := CreateItemOptions{ItemType: "Services", Description: "Setup", Price: "10"}
	for _, tc := range []struct {
		want   string
		change func(*CreateOptions)
	}{
		{"contact", func(o *CreateOptions) { o.ContactURL = " " }},
		{"reference", func(o *CreateOptions) { o.Reference = "" }},
		{"currency", func(o *CreateOptions) { o.Currency = "" }},
		{"estimate_type", func(o *CreateOptions) { o.EstimateType = "" }},
		{"estimate_type", func(o *CreateOptions) { o.EstimateType = "Invoice" }},
		{"status", func(o *CreateOptions) { o.Status = "" }},
		{"status", func(o *CreateOptions) { o.Status = "Paid" }},
		{"dated_on", func(o *CreateOptions) { o.DatedOn = "2026-02-29" }},
		{"ec_status", func(o *CreateOptions) { o.ECStatus = "EU" }},
		{"Reverse Charge", func(o *CreateOptions) { o.ECStatus, o.DatedOn = "Reverse Charge", "2020-12-31" }},
		{"item 2: invalid item_type", func(o *CreateOptions) { o.EstimateItems = []CreateItemOptions{item, {}} }},
	} {
		opts := validEstimate()
		tc.change(&opts)
		_, err := Create(t.Context(), testutil.NoRequests(t), opts)
		checkError(t, err, tc.want)
	}
	for _, body := range []string{"{", "{}", `{"estimate":null}`} {
		c := &freeagent.Client{HTTPClient: &http.Client{Transport: testutil.Transport(func(*http.Request) (*http.Response, error) {
			return &http.Response{StatusCode: http.StatusCreated, Body: io.NopCloser(strings.NewReader(body))}, nil
		})}}
		_, err := Create(t.Context(), c, validEstimate())
		checkError(t, err, "check FreeAgent before retrying")
	}
	checkForbidden(t, http.MethodPost, func(c *freeagent.Client) error {
		_, err := Create(t.Context(), c, validEstimate())
		return err
	})
}

func TestReverseChargeFrom2021(t *testing.T) {
	opts := validEstimate()
	opts.ECStatus, opts.DatedOn = "Reverse Charge", "2021-01-01"
	if err := validateCreate(opts); err != nil {
		t.Error(err)
	}
}

func TestUpdate(t *testing.T) {
	for _, tc := range []struct {
		name, payload string
		opts          UpdateOptions
	}{
		{"one field", `{"reference":"002"}`, UpdateOptions{Reference: new("002")}},
		{"explicit zero values",
			`{"project":"","notes":"","client_contact_name":"","discount_percent":0,"ec_status":"","place_of_supply":"","include_sales_tax_on_total_value":false}`,
			UpdateOptions{ProjectURL: new(""), Notes: new(""), ClientContactName: new(""), DiscountPercent: new(json.Number("0")),
				ECStatus: new(""), PlaceOfSupply: new(""), IncludeSalesTaxOnTotalValue: new(false)}},
		{"other fields", `{"contact":"https://api.freeagent.com/v2/contacts/1","estimate_type":"Proposal","dated_on":"2026-01-02","currency":"EUR"}`,
			UpdateOptions{ContactURL: new(freeagent.DefaultBaseURL + "/contacts/1"), EstimateType: new("Proposal"), DatedOn: new("2026-01-02"), Currency: new("EUR")}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := mock(t, http.MethodPut, "/estimates/42", `{"estimate":`+tc.payload+`}`, http.StatusOK, "", "")
			if err := Update(t.Context(), c, "42", tc.opts); err != nil {
				t.Error(err)
			}
		})
	}
}

func TestUpdateErrors(t *testing.T) {
	for _, tc := range []struct {
		want string
		opts UpdateOptions
	}{
		{"at least one", UpdateOptions{}},
		{"contact", UpdateOptions{ContactURL: new("")}},
		{"reference", UpdateOptions{Reference: new(" ")}},
		{"currency", UpdateOptions{Currency: new("")}},
		{"estimate_type", UpdateOptions{EstimateType: new("")}},
		{"dated_on", UpdateOptions{DatedOn: new("")}},
		{"ec_status", UpdateOptions{ECStatus: new("EU")}},
		{"Reverse Charge", UpdateOptions{ECStatus: new("Reverse Charge"), DatedOn: new("2020-12-31")}},
		{"discount_percent", UpdateOptions{DiscountPercent: new(json.Number(""))}},
		{"discount_percent", UpdateOptions{DiscountPercent: new(json.Number("01"))}},
	} {
		checkError(t, Update(t.Context(), testutil.NoRequests(t), "42", tc.opts), tc.want)
	}
	opts := UpdateOptions{Notes: new("Hello")}
	for _, id := range invalidIDs {
		checkError(t, Update(t.Context(), testutil.NoRequests(t), id, opts), "invalid estimate ID")
	}
	checkForbidden(t, http.MethodPut, func(c *freeagent.Client) error { return Update(t.Context(), c, "42", opts) })
}

func TestDelete(t *testing.T) {
	testutil.CheckDelete(t, Delete, "estimate ID", "42", "/estimates/42")
}

func TestDuplicate(t *testing.T) {
	const path = "/estimates/42/duplicate"
	c := mock(t, http.MethodPost, path, "", http.StatusOK, "", `{"estimate":`+estimateJSON+`}`)
	got, err := Duplicate(t.Context(), c, "42")
	if err != nil || !reflect.DeepEqual(got, wantEstimate()) {
		t.Errorf("got %+v, %v", got, err)
	}
	for _, body := range []string{"", "{", "{}", `{"estimate":null}`} {
		_, err := Duplicate(t.Context(), mock(t, http.MethodPost, path, "", http.StatusOK, "", body), "42")
		checkError(t, err, "check FreeAgent before retrying")
	}
	for _, id := range invalidIDs {
		_, err := Duplicate(t.Context(), testutil.NoRequests(t), id)
		checkError(t, err, "invalid estimate ID")
	}
	checkForbidden(t, http.MethodPost, func(c *freeagent.Client) error {
		_, err := Duplicate(t.Context(), c, "42")
		return err
	})
}

func TestEstimateID(t *testing.T) {
	const base = "https://api.freeagent.com/v2/estimates/"
	id, err := (Estimate{URL: base + "42"}).ID()
	if err != nil || id != "42" {
		t.Fatalf("ID() = %q, %v; want 42, nil", id, err)
	}
	if _, err := (Estimate{URL: base + "invalid"}).ID(); err == nil {
		t.Fatal("ID() accepted a non-numeric ID")
	}
}

func TestEstimateItemID(t *testing.T) {
	const base = "https://api.freeagent.com/v2/estimate_items/"
	id, err := (EstimateItem{URL: base + "42"}).ID()
	if err != nil || id != "42" {
		t.Fatalf("ID() = %q, %v; want 42, nil", id, err)
	}
	if _, err := (EstimateItem{URL: base + "invalid"}).ID(); err == nil {
		t.Fatal("ID() accepted a non-numeric ID")
	}
}

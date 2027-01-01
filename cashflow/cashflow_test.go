package cashflow

import (
	"context"
	"reflect"
	"testing"

	"github.com/ohheyrj/go-freeagent"
	"github.com/ohheyrj/go-freeagent/internal/testutil"
)

func TestGet(t *testing.T) {
	c := testutil.MockSingleGET(t, "/cashflow?from_date=2023-12-01&to_date=2024-01-31", `{
		"cashflow": {
			"from":"2023-12-01", "to":"2024-01-31", "balance":"-10.05",
			"incoming":{"total":"30.00","months":[
				{"year":2023,"month":12,"total":"10.00"},
				{"year":2024,"month":1,"total":"20.00"}]},
			"outgoing":{"total":"40.05","months":[
				{"year":2023,"month":12,"total":"15.05"},
				{"year":2024,"month":1,"total":"25.00"}]}
		}
	}`)
	got, err := Get(t.Context(), c, "2023-12-01", "2024-01-31")
	if err != nil {
		t.Fatal(err)
	}
	want := Summary{
		From: "2023-12-01", To: "2024-01-31", Balance: "-10.05",
		Incoming: Breakdown{Total: "30.00", Months: []Month{
			{Year: 2023, Month: 12, Total: "10.00"},
			{Year: 2024, Month: 1, Total: "20.00"},
		}},
		Outgoing: Breakdown{Total: "40.05", Months: []Month{
			{Year: 2023, Month: 12, Total: "15.05"},
			{Year: 2024, Month: 1, Total: "25.00"},
		}},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestGetAmountPrecision(t *testing.T) {
	const want = "9007199254740993.10"
	for _, amount := range []string{want, `"` + want + `"`} {
		body := `{"cashflow":{"balance":` + amount + `,"incoming":{
			"total":` + amount + `,"months":[{"month":1,"year":2024,"total":` + amount + `}]}}}`
		c := testutil.MockSingleGET(t, "/cashflow?from_date=2024-01-01&to_date=2024-01-31", body)
		got, err := Get(t.Context(), c, "2024-01-01", "2024-01-31")
		if err != nil {
			t.Fatalf("amount %s: %v", amount, err)
		}
		if got.Balance.String() != want || got.Incoming.Total.String() != want ||
			len(got.Incoming.Months) != 1 || got.Incoming.Months[0].Total.String() != want {
			t.Errorf("amount %s: got %+v", amount, got)
		}
	}
}

func TestGetSameDay(t *testing.T) {
	c := testutil.MockSingleGET(t, "/cashflow?from_date=2024-02-29&to_date=2024-02-29", `{"cashflow":{"balance":"0.00"}}`)
	got, err := Get(t.Context(), c, "2024-02-29", "2024-02-29")
	if err != nil || got.Balance != "0.00" {
		t.Fatalf("same-day summary: %+v, %v", got, err)
	}
}

func TestGetInvalidDates(t *testing.T) {
	for _, tc := range []struct{ name, from, to string }{
		{"missing start", "", "2024-03-01"},
		{"missing end", "2024-03-01", ""},
		{"invalid start", "01/02/2024", "2024-03-01"},
		{"invalid end", "2024-02-01", "2024-02-30"},
		{"reversed", "2024-03-01", "2024-02-29"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := Get(t.Context(), testutil.NoRequests(t), tc.from, tc.to); err == nil {
				t.Errorf("accepted invalid range %q to %q", tc.from, tc.to)
			}
		})
	}
}

func TestGetErrors(t *testing.T) {
	testutil.CheckGETErrors(t, func(ctx context.Context, c *freeagent.Client) (Summary, error) {
		return Get(ctx, c, "2024-01-01", "2024-01-31")
	}, "/cashflow?from_date=2024-01-01&to_date=2024-01-31", "cashflow")
}

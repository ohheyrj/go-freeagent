package salestax

import (
	"context"
	"slices"
	"testing"

	"github.com/ohheyrj/go-freeagent"
	"github.com/ohheyrj/go-freeagent/internal/testutil"
)

func TestList(t *testing.T) {
	c := testutil.MockSingleGET(t, "/ec_moss/sales_tax_rates?country=Austria&date=2017-01-01", `{"sales_tax_rates":[{"percentage":"20.0","band":"Standard"},{"percentage":13.0,"band":"Reduced"},{"percentage":"12.0","band":"Parking"}]}`)
	got, err := List(t.Context(), c, "Austria", "2017-01-01")
	want := []Rate{{"20.0", "Standard"}, {"13.0", "Reduced"}, {"12.0", "Parking"}}
	if err != nil || !slices.Equal(got, want) {
		t.Fatalf("List = %v, %v; want %v", got, err, want)
	}
}

func TestListEmpty(t *testing.T) {
	c := testutil.MockSingleGET(t, "/ec_moss/sales_tax_rates?country=Czech+Republic&date=2024-02-29", `{"sales_tax_rates":[]}`)
	got, err := List(t.Context(), c, " Czech Republic ", "2024-02-29")
	if err != nil || got == nil || len(got) != 0 {
		t.Fatalf("expected empty rates, got %#v, %v", got, err)
	}
}

func TestListErrors(t *testing.T) {
	c := testutil.NoRequests(t)
	for _, tc := range []struct{ country, date string }{{"  ", "2017-01-01"}, {"Austria", ""}, {"Austria", "2025-02-29"}} {
		if _, err := List(t.Context(), c, tc.country, tc.date); err == nil {
			t.Errorf("accepted invalid input %+v", tc)
		}
	}
	testutil.CheckGETErrors(t, func(ctx context.Context, c *freeagent.Client) ([]Rate, error) {
		return List(ctx, c, "Austria", "2017-01-01")
	}, "/ec_moss/sales_tax_rates?country=Austria&date=2017-01-01", "sales_tax_rates")
}

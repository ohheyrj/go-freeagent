//go:build integration

package integration_test

import (
	"context"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/ohheyrj/go-freeagent"
	"github.com/ohheyrj/go-freeagent/cis"
	"github.com/ohheyrj/go-freeagent/company"
	"github.com/ohheyrj/go-freeagent/finalaccountsreports"
	"github.com/ohheyrj/go-freeagent/payroll"
	"github.com/ohheyrj/go-freeagent/payrollprofiles"
	"github.com/ohheyrj/go-freeagent/salestax"
	"github.com/ohheyrj/go-freeagent/salestaxperiods"
	"github.com/ohheyrj/go-freeagent/tax"
)

func init() {
	models["corporation_tax_returns"] = reflect.TypeFor[[]tax.CorpTaxReturn]()
	models["corporation_tax_return"] = reflect.TypeFor[tax.CorpTaxReturn]()
	models["vat_returns"] = reflect.TypeFor[[]tax.VATReturn]()
	models["vat_return"] = reflect.TypeFor[tax.VATReturn]()
	models["final_accounts_reports"] = reflect.TypeFor[[]finalaccountsreports.Report]()
	models["final_accounts_report"] = reflect.TypeFor[finalaccountsreports.Report]()
	models["periods"] = reflect.TypeFor[[]payroll.Period]()
	models["payments"] = reflect.TypeFor[[]payroll.Payment]()
	models["period"] = reflect.TypeFor[payroll.Period]()
	models["profiles"] = reflect.TypeFor[[]payrollprofiles.Profile]()
	models["cis_settings"] = reflect.TypeFor[cis.Settings]()
	models["available_bands"] = reflect.TypeFor[[]cis.Band]()
	models["sales_tax_rates"] = reflect.TypeFor[[]salestax.Rate]()
	models["sales_tax_periods"] = reflect.TypeFor[[]salestaxperiods.SalesTaxPeriod]()
	models["sales_tax_period"] = reflect.TypeFor[salestaxperiods.SalesTaxPeriod]()
}

func checkTax(t *testing.T, c *freeagent.Client, info company.Info) {
	t.Helper()
	limited := info.Type == "UkLimitedCompany"
	uk := strings.HasPrefix(info.Type, "Uk") && info.Type != "UkUnincorporatedLandlord"
	run := func(name string, available bool, check func(*testing.T)) {
		t.Run(name, func(t *testing.T) {
			if !available {
				t.Skip("not applicable to this sandbox company")
			}
			check(t)
		})
	}

	run("corporation_tax_returns", limited, func(t *testing.T) {
		checkTaxPeriods(t, c, tax.ListCorpTaxReturns, tax.GetCorpTaxReturn, func(r tax.CorpTaxReturn) string { return r.PeriodEndsOn })
	})
	run("final_accounts_reports", limited, func(t *testing.T) {
		checkTaxPeriods(t, c, finalaccountsreports.List, finalaccountsreports.Get, func(r finalaccountsreports.Report) string { return r.PeriodEndsOn })
	})
	vat := info.VATFirstReturnPeriodEndsOn != "" || strings.EqualFold(info.SalesTaxRegistrationStatus, "registered")
	run("vat_returns", uk && vat, func(t *testing.T) {
		checkTaxPeriods(t, c, tax.ListVATReturns, tax.GetVATReturn, func(r tax.VATReturn) string { return r.PeriodEndsOn })
	})

	// Payroll uses the end year of the UK tax year starting on 6 April.
	now := time.Now().UTC()
	year := now.Year()
	if !now.Before(time.Date(year, time.April, 6, 0, 0, 0, 0, time.UTC)) {
		year++
	}
	run("payroll", uk, func(t *testing.T) {
		data, err := payroll.List(t.Context(), c, year)
		if err != nil {
			t.Fatal(err)
		}
		t.Run("get", func(t *testing.T) {
			if len(data.Periods) == 0 {
				t.Skip("no payroll periods to retrieve")
			}
			number := data.Periods[0].Number
			period, err := payroll.Get(t.Context(), c, year, number)
			if err != nil {
				t.Fatal(err)
			}
			if period.Number != number {
				t.Error("GET did not return the requested payroll period")
			}
		})
	})
	run("payroll_profiles", uk, func(t *testing.T) {
		profiles, err := payrollprofiles.List(t.Context(), c, payrollprofiles.ListOptions{Year: year})
		if err != nil {
			t.Fatal(err)
		}
		if profiles == nil {
			t.Fatal("expected payroll profiles, got nil")
		}
	})

	cisCompany := limited || info.Type == "UkSoleTrader"
	run("cis_settings", cisCompany, func(t *testing.T) {
		if _, err := cis.GetSettings(t.Context(), c); err != nil {
			t.Fatal(err)
		}
	})
	run("cis_bands", cisCompany && info.CisSubcontractor, func(t *testing.T) {
		bands, err := cis.ListBands(t.Context(), c)
		if err != nil {
			t.Fatal(err)
		}
		if bands == nil {
			t.Fatal("expected CIS bands, got nil")
		}
	})
	run("sales_tax_rates", uk, func(t *testing.T) {
		rates, err := salestax.List(t.Context(), c, "Austria", "2017-01-01")
		if err != nil {
			t.Fatal(err)
		}
		if len(rates) == 0 {
			t.Error("expected Austrian VAT rates")
		}
	})
	run("sales_tax_periods", strings.HasPrefix(info.Type, "Us") || strings.HasPrefix(info.Type, "Universal"), func(t *testing.T) {
		periods, err := salestaxperiods.List(t.Context(), c)
		if err != nil {
			t.Fatal(err)
		}
		checkList(t, c, periods, salestaxperiods.Get)
	})
}

// Returns and final accounts use a period-end date rather than a numeric ID.
func checkTaxPeriods[T any](t *testing.T, c *freeagent.Client,
	list func(context.Context, *freeagent.Client) ([]T, error),
	get func(context.Context, *freeagent.Client, string) (T, error), end func(T) string,
) {
	t.Helper()
	items, err := list(t.Context(), c)
	if err != nil {
		t.Fatal(err)
	}
	if items == nil {
		t.Fatal("expected a collection, got nil")
	}
	t.Run("get", func(t *testing.T) {
		if len(items) == 0 {
			t.Skip("no matching sandbox records to retrieve")
		}
		date := end(items[0])
		item, err := get(t.Context(), c, date)
		if err != nil {
			t.Fatal(err)
		}
		if end(item) != date {
			t.Error("GET did not return the requested period end")
		}
	})
}

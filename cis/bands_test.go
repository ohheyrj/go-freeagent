package cis

import (
	"slices"
	"testing"

	"github.com/ohheyrj/go-freeagent/internal/testutil"
)

func TestListBands(t *testing.T) {
	client := testutil.MockSingleGET(t, "/cis_bands", `{"available_bands":[
		{"name":"cis_gross","deduction_rate":"0.0","income_description":"CIS Income (Gross)","deduction_description":"CIS Deduction (Gross)","nominal_code":"061"},
		{"name":"cis_standard","deduction_rate":"0.2","income_description":"CIS Income (20%)","deduction_description":"CIS Deduction (20%)","nominal_code":"062"},
		{"name":"cis_higher","deduction_rate":"0.3","income_description":"CIS Income (30%)","deduction_description":"CIS Deduction (30%)","nominal_code":"063"}
	]}`)
	want := []Band{
		{BandGross, "0.0", "CIS Income (Gross)", "CIS Deduction (Gross)", "061"},
		{BandStandard, "0.2", "CIS Income (20%)", "CIS Deduction (20%)", "062"},
		{BandHigher, "0.3", "CIS Income (30%)", "CIS Deduction (30%)", "063"},
	}
	got, err := ListBands(t.Context(), client)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(got, want) {
		t.Errorf("bands = %+v, want %+v", got, want)
	}
}

func TestListBandsEmpty(t *testing.T) {
	got, err := ListBands(t.Context(), testutil.MockSingleGET(t, "/cis_bands", `{"available_bands":[]}`))
	if err != nil || len(got) != 0 {
		t.Errorf("got %+v, %v; want no bands and no error", got, err)
	}
}

func TestListBandsErrors(t *testing.T) {
	testutil.CheckGETErrors(t, ListBands, "/cis_bands", "available_bands")
}

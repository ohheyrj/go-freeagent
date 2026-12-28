package contacts

import (
	"strings"
	"testing"
)

func TestValidateCreate(t *testing.T) {
	yes, no := true, false
	negative := -1
	for _, tc := range []struct {
		name      string
		opts      CreateOptions
		wantError string
	}{
		{"organisation", CreateOptions{OrganisationName: "Acme"}, ""},
		{"individual", CreateOptions{FirstName: "Sam", LastName: "Smith"}, ""},
		{"named contact", CreateOptions{OrganisationName: "Acme", FirstName: "Sam", LastName: "Smith"}, ""},
		{"no name", CreateOptions{}, "organisation_name"},
		{"missing first name", CreateOptions{FirstName: "\t", LastName: "Smith"}, "first_name"},
		{"missing last name", CreateOptions{FirstName: "Sam", OrganisationName: " "}, "last_name"},
		{"non subcontractor", CreateOptions{OrganisationName: "Acme", IsCISSubcontractor: &no}, ""},
		{"missing rate", CreateOptions{OrganisationName: "Acme", IsCISSubcontractor: &yes}, "cis_deduction_rate"},
		{"subcontractor", CreateOptions{OrganisationName: "Acme", IsCISSubcontractor: &yes, CISDeductionRate: CISStandard, UniqueTaxReference: "0123456789", SubcontractorVerificationNumber: "V0123456789AB"}, ""},
		{"invalid rate", CreateOptions{OrganisationName: "Acme", CISDeductionRate: "standard"}, "cis_deduction_rate"},
		{"invalid tax mode", CreateOptions{OrganisationName: "Acme", ChargeSalesTax: "auto"}, "charge_sales_tax"},
		{"invalid status", CreateOptions{OrganisationName: "Acme", Status: "active"}, "status"},
		{"negative terms", CreateOptions{OrganisationName: "Acme", DefaultPaymentTermsInDays: &negative}, "default_payment_terms_in_days"},
		{"invalid reference", CreateOptions{OrganisationName: "Acme", UniqueTaxReference: "12345 6789"}, "unique_tax_reference"},
		{"invalid verification", CreateOptions{OrganisationName: "Acme", SubcontractorVerificationNumber: "0123456789"}, "subcontractor_verification_number"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := validateCreate(tc.opts)
			if tc.wantError == "" {
				if err != nil {
					t.Fatal(err)
				}
			} else if err == nil || !strings.Contains(err.Error(), tc.wantError) {
				t.Fatalf("got %v, want error mentioning %s", err, tc.wantError)
			}
		})
	}
}

func TestValidateUpdate(t *testing.T) {
	yes, no := true, false
	zero, negative := 0, -1
	blank, name := "", "Sam"
	mode, status, rate := SalesTaxMode(""), Status(""), CISDeductionRate("")
	for _, tc := range []struct {
		name  string
		opts  UpdateOptions
		valid bool
	}{
		{"empty", UpdateOptions{}, false},
		{"partial name", UpdateOptions{FirstName: &name}, true},
		{"explicit false", UpdateOptions{ContactNameOnInvoices: &no}, true},
		{"existing rate", UpdateOptions{IsCISSubcontractor: &yes}, true},
		{"zero days", UpdateOptions{DefaultPaymentTermsInDays: &zero}, true},
		{"negative days", UpdateOptions{DefaultPaymentTermsInDays: &negative}, false},
		{"clear identifiers", UpdateOptions{UniqueTaxReference: &blank, SubcontractorVerificationNumber: &blank}, true},
		{"empty mode", UpdateOptions{ChargeSalesTax: &mode}, false},
		{"empty status", UpdateOptions{Status: &status}, false},
		{"empty rate", UpdateOptions{CISDeductionRate: &rate}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := validateUpdate(tc.opts); (err == nil) != tc.valid {
				t.Errorf("got %v, want valid=%t", err, tc.valid)
			}
		})
	}
}

func TestValidContactSettings(t *testing.T) {
	for _, mode := range []SalesTaxMode{SalesTaxAuto, SalesTaxAlways, SalesTaxNever} {
		if err := validateUpdate(UpdateOptions{ChargeSalesTax: &mode}); err != nil {
			t.Error(err)
		}
	}
	for _, status := range []Status{StatusActive, StatusHidden} {
		if err := validateUpdate(UpdateOptions{Status: &status}); err != nil {
			t.Error(err)
		}
	}
	for _, rate := range []CISDeductionRate{CISGross, CISStandard, CISHigher} {
		if err := validateUpdate(UpdateOptions{CISDeductionRate: &rate}); err != nil {
			t.Error(err)
		}
	}
}

func TestContactIdentifiers(t *testing.T) {
	for _, ref := range []string{"123456789", "12345678901", "123456789X"} {
		if validateUpdate(UpdateOptions{UniqueTaxReference: &ref}) == nil {
			t.Errorf("accepted invalid reference %q", ref)
		}
	}
	for number, valid := range map[string]bool{"V0123456789": true, "V0123456789A": true, "V0123456789AB": true, "V0123456789ABC": false, "V012345678": false, "V01234567890": false, "V0123456789!": false} {
		if err := validateUpdate(UpdateOptions{SubcontractorVerificationNumber: &number}); (err == nil) != valid {
			t.Errorf("number %q: %v, want valid=%t", number, err, valid)
		}
	}
}

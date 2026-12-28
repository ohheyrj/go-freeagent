package contacts

import (
	"fmt"
	"regexp"
	"strings"
)

var (
	validTaxReference       = regexp.MustCompile(`^[0-9]{10}$`)
	validVerificationNumber = regexp.MustCompile(`^V[0-9]{10}[A-Za-z]{0,2}$`)
)

func validateCreate(opts CreateOptions) error {
	if err := validateName(opts.FirstName, opts.LastName, opts.OrganisationName); err != nil {
		return err
	}
	if opts.IsCISSubcontractor != nil && *opts.IsCISSubcontractor && opts.CISDeductionRate == "" {
		return fmt.Errorf("cis_deduction_rate is required for CIS subcontractors")
	}

	// Empty enum values are omitted on create, unlike explicit values on update.
	fields := UpdateOptions{
		DefaultPaymentTermsInDays:       opts.DefaultPaymentTermsInDays,
		UniqueTaxReference:              &opts.UniqueTaxReference,
		SubcontractorVerificationNumber: &opts.SubcontractorVerificationNumber,
	}
	if opts.ChargeSalesTax != "" {
		fields.ChargeSalesTax = &opts.ChargeSalesTax
	}
	if opts.Status != "" {
		fields.Status = &opts.Status
	}
	if opts.CISDeductionRate != "" {
		fields.CISDeductionRate = &opts.CISDeductionRate
	}
	return validateFields(fields)
}

func validateUpdate(opts UpdateOptions) error {
	if opts == (UpdateOptions{}) {
		return fmt.Errorf("at least one contact field must be provided")
	}
	// FreeAgent checks requirements that depend on the contact's existing name or CIS rate.
	return validateFields(opts)
}

func validateFields(fields UpdateOptions) error {
	if mode := fields.ChargeSalesTax; mode != nil {
		switch *mode {
		case SalesTaxAuto, SalesTaxAlways, SalesTaxNever:
		default:
			return fmt.Errorf("invalid charge_sales_tax %q", *mode)
		}
	}
	if status := fields.Status; status != nil && *status != StatusActive && *status != StatusHidden {
		return fmt.Errorf("invalid status %q", *status)
	}
	if rate := fields.CISDeductionRate; rate != nil {
		switch *rate {
		case CISGross, CISStandard, CISHigher:
		default:
			return fmt.Errorf("invalid cis_deduction_rate %q", *rate)
		}
	}
	if days := fields.DefaultPaymentTermsInDays; days != nil && *days < 0 {
		return fmt.Errorf("default_payment_terms_in_days must not be negative")
	}
	if ref := fields.UniqueTaxReference; ref != nil && *ref != "" && !validTaxReference.MatchString(*ref) {
		return fmt.Errorf("unique_tax_reference must be exactly 10 digits")
	}
	if number := fields.SubcontractorVerificationNumber; number != nil && *number != "" && !validVerificationNumber.MatchString(*number) {
		return fmt.Errorf("subcontractor_verification_number must start with V followed by 10 digits and up to two letters")
	}
	return nil
}

func validateName(firstName, lastName, organisationName string) error {
	firstName = strings.TrimSpace(firstName)
	lastName = strings.TrimSpace(lastName)
	organisationName = strings.TrimSpace(organisationName)

	if organisationName == "" && (firstName == "" || lastName == "") {
		return fmt.Errorf("either organisation_name or both first_name and last_name must be provided")
	}
	return nil
}

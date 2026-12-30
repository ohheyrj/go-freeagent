package users

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/ohheyrj/go-freeagent/internal/validate"
)

var taxReference = regexp.MustCompile(`^[0-9]{10}$`)

func validateCreate(opts CreateOptions) error {
	return validateFields(UpdateOptions{
		Email: &opts.Email, FirstName: &opts.FirstName, LastName: &opts.LastName,
		Role: &opts.Role, OpeningMileage: &opts.OpeningMileage,
		PermissionLevel: opts.PermissionLevel, UniqueTaxReference: &opts.UniqueTaxReference,
	})
}

func validateFields(opts UpdateOptions) error {
	if opts.Email != nil && strings.TrimSpace(*opts.Email) == "" {
		return fmt.Errorf("user email cannot be blank")
	}
	if opts.FirstName != nil && strings.TrimSpace(*opts.FirstName) == "" {
		return fmt.Errorf("user first_name cannot be blank")
	}
	if opts.LastName != nil && strings.TrimSpace(*opts.LastName) == "" {
		return fmt.Errorf("user last_name cannot be blank")
	}
	if opts.Role != nil {
		switch *opts.Role {
		case RoleOwner, RoleDirector, RolePartner, RoleCompanySecretary, RoleEmployee, RoleShareholder, RoleAccountant:
		default:
			return fmt.Errorf("invalid user role %q", *opts.Role)
		}
	}
	if err := validate.OptionalDecimal("opening_mileage", opts.OpeningMileage); err != nil {
		return err
	}
	if level := opts.PermissionLevel; level != nil && (*level < 0 || *level > 8) {
		return fmt.Errorf("user permission_level must be between 0 and 8")
	}
	if ref := opts.UniqueTaxReference; ref != nil && *ref != "" && !taxReference.MatchString(*ref) {
		return fmt.Errorf("user unique_tax_reference must be 10 digits")
	}
	return nil
}

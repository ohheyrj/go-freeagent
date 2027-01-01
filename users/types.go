package users

import (
	"encoding/json"

	"github.com/ohheyrj/go-freeagent/internal/validate"
)

// User represents a FreeAgent user, their permissions and optional payroll profile.
type User struct {
	URL                   string          `json:"url"`
	FirstName             string          `json:"first_name"`
	LastName              string          `json:"last_name"`
	Email                 string          `json:"email"`
	NINumber              string          `json:"ni_number"`
	UniqueTaxReference    string          `json:"unique_tax_reference"`
	Role                  string          `json:"role"`
	Hidden                bool            `json:"hidden"`
	OpeningMileage        json.Number     `json:"opening_mileage"`
	SendInvitation        bool            `json:"send_invitation"`
	PermissionLevel       int             `json:"permission_level"`
	CreatedAt             string          `json:"created_at"`
	UpdatedAt             string          `json:"updated_at"`
	CurrentPayrollProfile *PayrollProfile `json:"current_payroll_profile,omitempty"`
}

// Role identifies a user's company role. FreeAgent restricts roles by company type.
type Role string

const (
	RoleOwner            Role = "Owner"
	RoleDirector         Role = "Director"
	RolePartner          Role = "Partner"
	RoleCompanySecretary Role = "Company Secretary"
	RoleEmployee         Role = "Employee"
	RoleShareholder      Role = "Shareholder"
	RoleAccountant       Role = "Accountant"
)

// CreateOptions requires an email, first and last names, role and opening mileage.
// Use "0" for no opening mileage. PermissionLevel ranges from 0 (no access)
// to 8 (full access). SendInvitation requests a password setup email when true.
type CreateOptions struct {
	Email              string      `json:"email"`
	FirstName          string      `json:"first_name"`
	LastName           string      `json:"last_name"`
	Role               Role        `json:"role"`
	OpeningMileage     json.Number `json:"opening_mileage"`
	NINumber           string      `json:"ni_number,omitempty"`
	UniqueTaxReference string      `json:"unique_tax_reference,omitempty"`
	SendInvitation     *bool       `json:"send_invitation,omitempty"`
	PermissionLevel    *int        `json:"permission_level,omitempty"`
}

// UpdateOptions changes only non-nil fields. PermissionLevel set to a pointer
// to zero requests no access; nil leaves permissions unchanged.
type UpdateOptions struct {
	Email              *string      `json:"email,omitempty"`
	FirstName          *string      `json:"first_name,omitempty"`
	LastName           *string      `json:"last_name,omitempty"`
	Role               *Role        `json:"role,omitempty"`
	OpeningMileage     *json.Number `json:"opening_mileage,omitempty"`
	NINumber           *string      `json:"ni_number,omitempty"`
	UniqueTaxReference *string      `json:"unique_tax_reference,omitempty"`
	SendInvitation     *bool        `json:"send_invitation,omitempty"`
	PermissionLevel    *int         `json:"permission_level,omitempty"`
}

// PayrollProfile contains the user's previous employment totals
// for the current tax year.
type PayrollProfile struct {
	TotalPayInPreviousEmployment json.Number `json:"total_pay_in_previous_employment"`
	TotalTaxInPreviousEmployment json.Number `json:"total_tax_in_previous_employment"`
}

// ID extracts the internal numeric ID from the user's URL without an HTTP request.
func (u User) ID() (string, error) {
	return validate.IDFromURL("user", u.URL)
}

package properties

import "github.com/ohheyrj/go-freeagent/internal/validate"

// Property is a landlord's property. Null or absent address fields are empty.
type Property struct {
	URL string `json:"url"`
	// Name is undocumented as an attribute, but some FreeAgent response
	// examples show it in place of address1. It is empty when not returned.
	Name     string `json:"name,omitempty"`
	Address1 string `json:"address1"`
	Address2 string `json:"address2,omitempty"`
	Address3 string `json:"address3,omitempty"`
	Town     string `json:"town,omitempty"`
	Region   string `json:"region,omitempty"`
	Postcode string `json:"postcode,omitempty"`
	Country  string `json:"country"` // Read-only; currently always United Kingdom
}

// ID extracts the internal numeric ID from the property's URL without an HTTP request.
func (p Property) ID() (string, error) {
	return validate.IDFromURL("property", p.URL)
}

// CreateOptions describes a new property. Address1 is required and empty
// optional fields are omitted. FreeAgent sets the country to United Kingdom.
type CreateOptions struct {
	Address1 string `json:"address1"`
	Address2 string `json:"address2,omitempty"`
	Address3 string `json:"address3,omitempty"`
	Town     string `json:"town,omitempty"`
	Region   string `json:"region,omitempty"`
	Postcode string `json:"postcode,omitempty"`
}

// UpdateOptions specifies changes to a property. Set at least one field.
// Nil pointers leave fields unchanged. A pointer to an empty string clears
// any field except Address1, which cannot be blank.
type UpdateOptions struct {
	Address1 *string `json:"address1,omitempty"`
	Address2 *string `json:"address2,omitempty"`
	Address3 *string `json:"address3,omitempty"`
	Town     *string `json:"town,omitempty"`
	Region   *string `json:"region,omitempty"`
	Postcode *string `json:"postcode,omitempty"`
}

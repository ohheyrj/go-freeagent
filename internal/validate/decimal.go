package validate

import (
	"encoding/json"
	"fmt"
	"regexp"
)

var decimal = regexp.MustCompile(`^-?(0|[1-9][0-9]*)(\.[0-9]+)?([eE][+-]?[0-9]+)?$`)

// OptionalDecimal accepts omitted values and JSON numbers without rounding them.
// An explicit empty json.Number would otherwise marshal as zero.
func OptionalDecimal(field string, value *json.Number) error {
	if value != nil && !decimal.MatchString(value.String()) {
		return fmt.Errorf("%s must be a valid JSON number", field)
	}
	return nil
}

package properties

import (
	"fmt"
	"strings"
)

func validateCreate(opts CreateOptions) error {
	if strings.TrimSpace(opts.Address1) == "" {
		return fmt.Errorf("property address1 is required")
	}
	return nil
}

func validateUpdate(opts UpdateOptions) error {
	if opts == (UpdateOptions{}) {
		return fmt.Errorf("at least one property field must be provided")
	}
	if opts.Address1 != nil && strings.TrimSpace(*opts.Address1) == "" {
		return fmt.Errorf("property address1 cannot be blank")
	}
	return nil
}

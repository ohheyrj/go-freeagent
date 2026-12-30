package validate

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestOptionalDecimal(t *testing.T) {
	if err := OptionalDecimal("price", nil); err != nil {
		t.Fatal(err)
	}
	for _, n := range []json.Number{"0", "-0.00", "-12.50", "123456789012345678901.12345", "1e-6", "2.5E+3000"} {
		if err := OptionalDecimal("price", &n); err != nil {
			t.Errorf("%q: %v", n, err)
		}
	}
	for _, n := range []json.Number{"", " ", " 1", "01", "+1", ".1", "1.", "1e", "NaN", "Inf", "null", "true"} {
		if err := OptionalDecimal("price", &n); err == nil || !strings.Contains(err.Error(), "price") {
			t.Errorf("%q: expected field error, got %v", n, err)
		}
	}
}

package validate

import (
	"strings"
	"testing"
)

func TestIsLastMonthsView(t *testing.T) {
	for view, want := range map[string]bool{
		"last_1_months": true, "last_12_months": true,
		"last_0_months": false, "last_01_months": false,
		"last_-1_months": false, "last_3_months_extra": false,
	} {
		if got := IsLastMonthsView(view); got != want {
			t.Errorf("IsLastMonthsView(%q) = %t, want %t", view, got, want)
		}
	}
}

func TestDate(t *testing.T) {
	if err := Date("payment date", "2024-02-29"); err != nil {
		t.Fatal(err)
	}
	for _, date := range []string{"", "2025-02-29", "2025-04-31", "2025-1-01", "01/01/2025", "2025-01-01T00:00:00Z"} {
		if err := Date("payment date", date); err == nil || !strings.Contains(err.Error(), "payment date") {
			t.Errorf("Date(%q): expected field-specific error, got %v", date, err)
		}
	}
}

func TestYear(t *testing.T) {
	for _, year := range []int{1000, 2026, 9999} {
		if err := Year(year); err != nil {
			t.Errorf("Year(%d): %v", year, err)
		}
	}
	for _, year := range []int{-1, 0, 999, 10000} {
		if err := Year(year); err == nil {
			t.Errorf("accepted year %d", year)
		}
	}
}

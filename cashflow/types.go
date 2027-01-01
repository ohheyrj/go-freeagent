package cashflow

import "encoding/json"

// Summary reports historical cashflow for a date range. From and To use
// YYYY-MM-DD. Balance is incoming minus outgoing. Balance and all totals use
// [json.Number] to preserve the decimal text of quoted or unquoted numbers.
type Summary struct {
	From     string      `json:"from"`
	To       string      `json:"to"`
	Incoming Breakdown   `json:"incoming"`
	Outgoing Breakdown   `json:"outgoing"`
	Balance  json.Number `json:"balance"`
}

// Breakdown groups incoming or outgoing cashflow by month.
// Total is the amount for the entire date range, stored as a [json.Number].
type Breakdown struct {
	Total  json.Number `json:"total"`
	Months []Month     `json:"months"`
}

// Month reports a calendar month's cashflow total as a [json.Number].
type Month struct {
	Month int         `json:"month"`
	Year  int         `json:"year"`
	Total json.Number `json:"total"`
}

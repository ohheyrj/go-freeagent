package cashflow

// Summary reports historical cashflow for a date range. From and To use
// YYYY-MM-DD. Balance is incoming minus outgoing, expressed as a decimal string.
type Summary struct {
	From     string    `json:"from"`
	To       string    `json:"to"`
	Incoming Breakdown `json:"incoming"`
	Outgoing Breakdown `json:"outgoing"`
	Balance  string    `json:"balance"`
}

// Breakdown groups incoming or outgoing cashflow by month.
// Total is the decimal amount for the entire date range.
type Breakdown struct {
	Total  string  `json:"total"`
	Months []Month `json:"months"`
}

// Month reports a calendar month's cashflow total as a decimal string.
type Month struct {
	Month int    `json:"month"`
	Year  int    `json:"year"`
	Total string `json:"total"`
}

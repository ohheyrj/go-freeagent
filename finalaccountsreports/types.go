package finalaccountsreports

// Report describes a company's final accounts for one accounting period.
// Period dates and FilingDueOn use YYYY-MM-DD. FiledAt and FiledReference
// describe an online filing and are empty when not returned.
type Report struct {
	URL            string `json:"url"`
	PeriodEndsOn   string `json:"period_ends_on"`
	PeriodStartsOn string `json:"period_starts_on"`
	FilingDueOn    string `json:"filing_due_on"`
	FilingStatus   string `json:"filing_status"`
	FiledAt        string `json:"filed_at"`
	FiledReference string `json:"filed_reference"`
}

// FilingStatus is an action for [SetFilingStatus], not the status returned in Report.FilingStatus.
type FilingStatus string

const (
	// MarkAsFiled records the report as marked_as_filed.
	MarkAsFiled FilingStatus = "mark_as_filed"
	// MarkAsUnfiled records the report as unfiled.
	MarkAsUnfiled FilingStatus = "mark_as_unfiled"
)

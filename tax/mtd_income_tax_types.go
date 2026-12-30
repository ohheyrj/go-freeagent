package tax

// IncomeTaxReturnSummary identifies a Self Assessment or MTD return by URL.
// Final and estimated totals are signed decimal strings; both may be absent.
type IncomeTaxReturnSummary struct {
	URL                  string `json:"url"`
	PeriodEndsOn         string `json:"period_ends_on"`
	PeriodStartsOn       string `json:"period_starts_on"`
	TotalTaxDue          string `json:"total_tax_due,omitempty"`
	EstimatedTotalTaxDue string `json:"estimated_total_tax_due,omitempty"`
}

// MTDIncomeTaxReturn describes a UK Making Tax Digital tax year. The current
// submission, approval and calculation are optional and omitted from lists.
type MTDIncomeTaxReturn struct {
	IncomeTaxReturnSummary
	Payments            []MTDIncomeTaxPayment   `json:"payments"`
	QuarterlyPeriodType string                  `json:"quarterly_period_type,omitempty"`
	SubmissionDeadlines []MTDSubmissionDeadline `json:"submission_deadlines"`
	CurrentSubmission   *MTDSubmission          `json:"current_submission,omitempty"`
	CurrentApproval     *MTDApproval            `json:"current_approval,omitempty"`
	CurrentCalculation  *MTDCalculation         `json:"current_calculation,omitempty"`
}

// MTDIncomeTaxPayment describes a payment or refund. AmountDue is a signed
// decimal string and Status is empty when FreeAgent cannot determine it.
type MTDIncomeTaxPayment struct {
	Label     string `json:"label"`
	AmountDue string `json:"amount_due"`
	DueOn     string `json:"due_on"`
	Status    string `json:"status,omitempty"`
}

// MTDSubmissionDeadline describes an HMRC obligation and its filing progress.
type MTDSubmissionDeadline struct {
	Type                     string `json:"type"`
	Label                    string `json:"label"`
	AccountingPeriodStartsOn string `json:"accounting_period_starts_on"`
	AccountingPeriodEndsOn   string `json:"accounting_period_ends_on"`
	FilingStartsOn           string `json:"filing_starts_on"`
	FilingDueOn              string `json:"filing_due_on"`
	PreparedAt               string `json:"prepared_at,omitempty"`
	ApprovedAt               string `json:"approved_at,omitempty"`
	Status                   string `json:"status"`
	StatusLabel              string `json:"status_label"`
}

// MTDSubmission describes a submission to HMRC and any reported failure.
type MTDSubmission struct {
	Status           string `json:"status,omitempty"`
	StatusLabel      string `json:"status_label"`
	SubmittedByURL   string `json:"submitted_by_url,omitempty"`
	Type             string `json:"type"`
	Label            string `json:"label"`
	AccountsDatedTo  string `json:"accounts_dated_to,omitempty"`
	ErrorType        string `json:"error_type,omitempty"`
	ErrorNoticeType  string `json:"error_notice_type,omitempty"`
	ErrorTitleHTML   string `json:"error_title_html,omitempty"`
	ErrorMessageHTML string `json:"error_message_html,omitempty"`
}

// MTDApproval describes a practice-managed submission's approval request.
type MTDApproval struct {
	PreparedAt     string `json:"prepared_at"`
	PreparedByName string `json:"prepared_by_name"`
	PreparedByURL  string `json:"prepared_by_url,omitempty"`
	ApprovedAt     string `json:"approved_at,omitempty"`
	ApprovedByName string `json:"approved_by_name,omitempty"`
	ApprovedByURL  string `json:"approved_by_url,omitempty"`
}

// MTDCalculation describes HMRC's calculation. The decimal total includes
// National Insurance contributions and may be withheld for estimates.
type MTDCalculation struct {
	Type                     string                  `json:"type"`
	Status                   string                  `json:"status"`
	Timestamp                string                  `json:"timestamp,omitempty"`
	TotalIncomeTaxAndNICsDue string                  `json:"total_income_tax_and_nics_due,omitempty"`
	ErrorCount               int                     `json:"error_count,omitempty"`
	Messages                 []MTDCalculationMessage `json:"messages,omitempty"`
}

// MTDCalculationMessage is an informational, warning or error message from HMRC.
type MTDCalculationMessage struct {
	HMRCReference string `json:"hmrc_reference"`
	Type          string `json:"type"`
	Text          string `json:"text"`
}

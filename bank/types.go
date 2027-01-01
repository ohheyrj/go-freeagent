package bank

import (
	"encoding/json"

	"github.com/ohheyrj/go-freeagent/internal/validate"
)

// Account describes a FreeAgent bank account. Balances are decimal strings
// in the account's currency.
type Account struct {
	URL                         string `json:"url"`
	Type                        string `json:"type"`
	Name                        string `json:"name"`
	Currency                    string `json:"currency"`
	IsPersonal                  bool   `json:"is_personal"`
	IsPrimary                   bool   `json:"is_primary"`
	Status                      string `json:"status"`
	OpeningBalance              string `json:"opening_balance"`
	CurrentBalance              string `json:"current_balance"`
	BankName                    string `json:"bank_name"`
	BankCode                    string `json:"bank_code"`
	AccountNumber               string `json:"account_number"`
	SortCode                    string `json:"sort_code"`
	IBAN                        string `json:"iban"`
	BIC                         string `json:"bic"`
	CreatedAt                   string `json:"created_at"`
	UpdatedAt                   string `json:"updated_at"`
	LatestActivityDate          string `json:"latest_activity_date,omitempty"`
	BankGuessEnabled            bool   `json:"bank_guess_enabled"`
	BankFeedEnabled             bool   `json:"bank_feed_enabled"`
	MarkedForReviewCount        int    `json:"marked_for_review_count"`
	UnexplainedTransactionCount int    `json:"unexplained_transaction_count"`
	SecondarySortCode           string `json:"secondary_sort_code,omitempty"`
	Email                       string `json:"email,omitempty"`
}

// ID extracts the internal numeric ID from the bank account's URL without an HTTP request.
func (a Account) ID() (string, error) {
	return validate.IDFromURL("bank account", a.URL)
}

// TransactionAttachment describes an attachment returned on a bank
// transaction. FileSize is measured in bytes.
type TransactionAttachment struct {
	URL         string `json:"url"`
	FileName    string `json:"file_name"`
	ContentType string `json:"content_type"`
	FileSize    int    `json:"file_size"`
}

// Transaction represents an entry on a FreeAgent bank account. Amount
// and UnexplainedAmount are decimal strings, and DatedOn uses YYYY-MM-DD.
// BankAccountURL identifies the account containing the transaction.
// Explanations contains the explanations included in the API response, each
// with its own review status.
type Transaction struct {
	URL                       string                   `json:"url"`
	Amount                    string                   `json:"amount"`
	BankAccountURL            string                   `json:"bank_account"`
	DatedOn                   string                   `json:"dated_on"`
	Description               string                   `json:"description"`
	FullDescription           string                   `json:"full_description"`
	MatchingTransactionsCount int                      `json:"matching_transactions_count"`
	UploadedAt                string                   `json:"uploaded_at"`
	UnexplainedAmount         string                   `json:"unexplained_amount"`
	IsManual                  bool                     `json:"is_manual"`
	TransactionID             string                   `json:"transaction_id"`
	Attachments               []TransactionAttachment  `json:"attachments"`
	Explanations              []TransactionExplanation `json:"bank_transaction_explanations,omitempty"`
	CreatedAt                 string                   `json:"created_at"`
	UpdatedAt                 string                   `json:"updated_at"`
}

// ID extracts the internal numeric ID from the bank transaction's URL without an HTTP request.
func (t Transaction) ID() (string, error) {
	return validate.IDFromURL("bank transaction", t.URL)
}

// StatementTransaction is one row of a statement import. DatedOn (YYYY-MM-DD)
// is required. Amount defaults to zero in the company's native currency.
// FITID is the bank's unique transaction identifier, not a FreeAgent ID.
type StatementTransaction struct {
	DatedOn         string          `json:"dated_on"`
	Description     string          `json:"description,omitempty"`
	Amount          json.Number     `json:"amount,omitempty"`
	FITID           string          `json:"fitid,omitempty"`
	TransactionType TransactionType `json:"transaction_type,omitempty"`
}

// TransactionType classifies an imported transaction. FreeAgent may override
// the sign of Amount based on this type. Omit it for OTHER (signed amount).
type TransactionType string

const (
	TransactionCredit           TransactionType = "CREDIT"
	TransactionDebit            TransactionType = "DEBIT"
	TransactionInterest         TransactionType = "INT"
	TransactionDividend         TransactionType = "DIV"
	TransactionFee              TransactionType = "FEE"
	TransactionServiceCharge    TransactionType = "SRVCHG"
	TransactionDeposit          TransactionType = "DEP"
	TransactionATM              TransactionType = "ATM"
	TransactionPointOfSale      TransactionType = "POS"
	TransactionTransfer         TransactionType = "XFER"
	TransactionCheque           TransactionType = "CHECK"
	TransactionPayment          TransactionType = "PAYMENT"
	TransactionCash             TransactionType = "CASH"
	TransactionDirectDeposit    TransactionType = "DIRECTDEP"
	TransactionDirectDebit      TransactionType = "DIRECTDEBIT"
	TransactionRecurringPayment TransactionType = "REPEATPMT"
	TransactionOther            TransactionType = "OTHER"
)

// ListTransactionsOptions selects a bank account and optional transaction filters.
type ListTransactionsOptions struct {
	// AccountID is the required internal bank account ID, not its URL or account number.
	AccountID string
	// View is "all", "unexplained", "explained", "manual", "imported", or
	// "marked_for_review". Empty uses FreeAgent's default.
	View     string
	FromDate string // YYYY-MM-DD
	ToDate   string // YYYY-MM-DD
}

// TransactionExplanation describes how a bank transaction was accounted for.
type TransactionExplanation struct {
	URL                    string      `json:"url"`
	BankAccountURL         string      `json:"bank_account"`
	BankTransactionURL     string      `json:"bank_transaction"`
	Type                   string      `json:"type"`
	DatedOn                string      `json:"dated_on"`
	GrossValue             string      `json:"gross_value"`
	Description            string      `json:"description"`
	CategoryURL            string      `json:"category"`
	Detail                 string      `json:"detail"`
	HasPendingOperation    bool        `json:"has_pending_operation"`
	TransactionDescription string      `json:"transaction_description"`
	TransferValue          json.Number `json:"transfer_value,omitempty"`
	ChequeNumber           string      `json:"cheque_number,omitempty"`
	UpdatedAt              string      `json:"updated_at"`

	// Sales tax
	ECStatus             string      `json:"ec_status,omitempty"`
	PlaceOfSupply        string      `json:"place_of_supply,omitempty"`
	SalesTaxRate         json.Number `json:"sales_tax_rate,omitempty"`
	SecondSalesTaxRate   json.Number `json:"second_sales_tax_rate,omitempty"`
	SalesTaxValue        json.Number `json:"sales_tax_value,omitempty"`
	SecondSalesTaxValue  json.Number `json:"second_sales_tax_value,omitempty"`
	SalesTaxStatus       string      `json:"sales_tax_status,omitempty"`
	SecondSalesTaxStatus string      `json:"second_sales_tax_status,omitempty"`

	// Attachments
	Attachment *struct {
		URL string `json:"url"`
	} `json:"attachment"`
	Attachments []struct {
		URL string `json:"url"`
	} `json:"attachments,omitempty"`

	// Review, direction and locks
	MarkedForReview   bool     `json:"marked_for_review"`
	IsMoneyIn         bool     `json:"is_money_in"`
	IsMoneyOut        bool     `json:"is_money_out"`
	IsMoneyPaidToUser bool     `json:"is_money_paid_to_user"`
	IsLocked          bool     `json:"is_locked"`
	LockedAttributes  []string `json:"locked_attributes,omitempty"`
	LockedReason      string   `json:"locked_reason,omitempty"`
	IsDeletable       bool     `json:"is_deletable"`

	// Payments and refunds
	ProjectURL       string      `json:"project,omitempty"`
	RebillType       string      `json:"rebill_type,omitempty"`
	RebillFactor     json.Number `json:"rebill_factor,omitempty"`
	ReceiptReference string      `json:"receipt_reference,omitempty"`

	// Invoice receipts, credit note refunds, bill payments and bill refunds
	PaidInvoiceURL       string      `json:"paid_invoice,omitempty"`
	PaidBillURL          string      `json:"paid_bill,omitempty"`
	ForeignCurrencyValue json.Number `json:"foreign_currency_value,omitempty"`

	// Money paid to or received from a user
	PaidUserURL string `json:"paid_user,omitempty"`

	// Bank transfers
	TransferBankAccountURL       string `json:"transfer_bank_account,omitempty"`
	LinkedTransferExplanationURL string `json:"linked_transfer_explanation,omitempty"`
	LinkedTransferAccountURL     string `json:"linked_transfer_account,omitempty"`

	// Stock purchases and sales
	StockItemURL          string      `json:"stock_item,omitempty"`
	StockAlteringQuantity json.Number `json:"stock_altering_quantity,omitempty"`

	// Capital asset purchases and disposals
	CapitalAssetURL string `json:"capital_asset,omitempty"`
	// Deprecated: Fetch the capital asset using CapitalAssetURL
	// to retrieve its depreciation profile.
	AssetLifeYears   string `json:"asset_life_years,omitempty"`
	DisposedAssetURL string `json:"disposed_asset,omitempty"`

	// UK unincorporated landlords
	PropertyURL string `json:"property,omitempty"`

	// Initial debtors and creditors
	DirectContactURL string `json:"direct_contact,omitempty"`

	// TrackingGroups contains tracking groups and their associated labels.
	// The nested response structure is not yet modelled.
	TrackingGroups []json.RawMessage `json:"tracking_groups,omitempty"`
}

// ID extracts the internal numeric ID from the bank transaction explanation's URL without an HTTP request.
func (e TransactionExplanation) ID() (string, error) {
	return validate.IDFromURL("bank transaction explanation", e.URL)
}

// HasAttachment reports whether the explanation includes a nonempty attachment URL
// in either the attachment list or the legacy singular field.
func (e TransactionExplanation) HasAttachment() bool {
	if e.Attachment != nil && e.Attachment.URL != "" {
		return true
	}
	for _, attachment := range e.Attachments {
		if attachment.URL != "" {
			return true
		}
	}
	return false
}

// TransactionExplanationAttachment describes a file attached to an
// explanation. FileSize is measured in bytes; URL identifies the attachment
// resource, not the file contents.
type TransactionExplanationAttachment struct {
	URL         string `json:"url"`
	FileName    string `json:"file_name"`
	ContentType string `json:"content_type"`
	Description string `json:"description"`
	FileSize    int    `json:"file_size"`
}

// CreateTransactionExplanationOptions supplies the fields for categorizing
// an existing bank transaction. Use full resource URLs for the transaction and
// category, a YYYY-MM-DD date, and a signed decimal string for GrossValue in
// the bank account's currency. Outgoing payments have a negative GrossValue.
type CreateTransactionExplanationOptions struct {
	BankTransactionURL string `json:"bank_transaction"`
	CategoryURL        string `json:"category"`
	DatedOn            string `json:"dated_on"`
	GrossValue         string `json:"gross_value"`
	Description        string `json:"description"`
}

// CreateTransactionExplanationAttachmentOptions describes one file to
// upload. Data holds raw file bytes, which are encoded as base64 in JSON.
type CreateTransactionExplanationAttachmentOptions struct {
	Data        []byte `json:"data"`
	FileName    string `json:"file_name"`
	ContentType string `json:"content_type"`
	Description string `json:"description,omitempty"`
}

// UpdateTransactionExplanationOptions describes which fields to update.
// A nil field leaves the existing value unchanged.
type UpdateTransactionExplanationOptions struct {
	// CategoryURL is the full FreeAgent category resource URL.
	CategoryURL *string `json:"category,omitempty"`
	Description *string `json:"description,omitempty"`
}

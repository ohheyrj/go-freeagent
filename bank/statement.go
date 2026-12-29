package bank

import (
	"context"
	"fmt"
	"net/http"
	"net/url"

	"github.com/ohheyrj/go-freeagent"
	"github.com/ohheyrj/go-freeagent/internal/endpoint"
	"github.com/ohheyrj/go-freeagent/internal/validate"
)

func statementPath(c *freeagent.Client, accountID string) (string, error) {
	if err := validate.ID("bank account", accountID); err != nil {
		return "", err
	}
	query := url.Values{}
	query.Set("bank_account", c.ResourceURL(endpoint.BankAccounts+"/"+accountID))
	return endpoint.BankTransactions + "/statement?" + query.Encode(), nil
}

// UploadStatement submits transactions for a numeric bank account ID. Send all
// rows for each day together because FreeAgent deduplicates by date, amount
// and description. Success confirms upload only; verify with ListTransactions.
func UploadStatement(ctx context.Context, c *freeagent.Client, accountID string, rows []StatementTransaction) error {
	path, err := statementPath(c, accountID)
	if err != nil {
		return err
	}
	if len(rows) == 0 {
		return fmt.Errorf("statement requires at least one transaction")
	}
	for i, row := range rows {
		if err := validate.Date("dated_on", row.DatedOn); err != nil {
			return fmt.Errorf("statement transaction %d: %w", i+1, err)
		}
		switch row.TransactionType {
		case "", TransactionCredit, TransactionDebit, TransactionInterest, TransactionDividend,
			TransactionFee, TransactionServiceCharge, TransactionDeposit, TransactionATM,
			TransactionPointOfSale, TransactionTransfer, TransactionCheque, TransactionPayment,
			TransactionCash, TransactionDirectDeposit, TransactionDirectDebit, TransactionRecurringPayment, TransactionOther:
		default:
			return fmt.Errorf("statement transaction %d: invalid transaction_type %q", i+1, row.TransactionType)
		}
	}
	payload := map[string][]StatementTransaction{"statement": rows}
	if err := c.APIRequest(ctx, http.MethodPost, path, payload, nil); err != nil {
		return fmt.Errorf("upload bank statement: %w", err)
	}
	return nil
}

// UploadStatementFile submits raw OFX, QIF or supported CSV data as a multipart
// statement. Supply a filename without a directory. As with UploadStatement,
// check the imported transactions separately after a successful upload.
func UploadStatementFile(ctx context.Context, c *freeagent.Client, accountID, filename string, data []byte) error {
	path, err := statementPath(c, accountID)
	if err != nil {
		return err
	}
	if len(data) == 0 {
		return fmt.Errorf("statement file cannot be empty")
	}
	if err := c.PostFile(ctx, path, "statement", filename, data); err != nil {
		return fmt.Errorf("upload bank statement file: %w", err)
	}
	return nil
}

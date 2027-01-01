package invoices

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"reflect"
	"strings"
	"time"

	"github.com/ohheyrj/go-freeagent"
	"github.com/ohheyrj/go-freeagent/creditnotes"
	"github.com/ohheyrj/go-freeagent/internal/create"
	"github.com/ohheyrj/go-freeagent/internal/endpoint"
	"github.com/ohheyrj/go-freeagent/internal/resource"
	"github.com/ohheyrj/go-freeagent/internal/response"
	"github.com/ohheyrj/go-freeagent/internal/validate"
)

// Get looks up an invoice by its internal numeric ID, not its reference.
func Get(ctx context.Context, c *freeagent.Client, id string) (Invoice, error) {
	if err := validate.ID("invoice", id); err != nil {
		return Invoice{}, err
	}

	return response.Get[Invoice](ctx, c, endpoint.Invoices+"/"+id, "invoice")
}

// GetPDF returns the raw PDF bytes for an invoice identified by its
// internal numeric ID, not its reference or resource URL.
func GetPDF(ctx context.Context, c *freeagent.Client, invoiceID string) ([]byte, error) {
	return response.GetPDF(ctx, c, "invoice", endpoint.Invoices, invoiceID)
}

// List gets the complete list of invoices based on the view given.
func List(ctx context.Context, c *freeagent.Client, opts ListOptions) ([]Invoice, error) {
	if !validInvoiceView(opts.View) {
		return nil, fmt.Errorf("invalid invoice view %q", opts.View)
	}

	path := endpoint.Invoices
	if opts.View != "" {
		query := url.Values{"view": {opts.View}}
		path += "?" + query.Encode()
	}

	return freeagent.Paginate[Invoice](ctx, c, path, "invoices")
}

func validateCreate(opts CreateOptions) error {
	if strings.TrimSpace(opts.ContactURL) == "" {
		return fmt.Errorf("invoice contact is required")
	}
	if _, err := time.Parse(time.DateOnly, opts.DatedOn); err != nil {
		return fmt.Errorf("invoice dated_on must be a valid YYYY-MM-DD date")
	}
	if opts.DueOn != "" {
		if _, err := time.Parse(time.DateOnly, opts.DueOn); err != nil {
			return fmt.Errorf("invoice due_on must be a valid YYYY-MM-DD date")
		}
	}
	if opts.PaymentTermsInDays < 0 {
		return fmt.Errorf("invoice payment terms must be zero or greater")
	}
	if g := opts.IncludeExpenses; g != nil && *g != ExpensesSingleLine && *g != ExpensesSeparateLines {
		return fmt.Errorf("invalid include_expenses %q", *g)
	}
	if g := opts.IncludeEstimates; g != nil && *g != EstimatesSingleLine && *g != EstimatesSeparateLines {
		return fmt.Errorf("invalid include_estimates %q", *g)
	}
	for i, item := range opts.InvoiceItems {
		if err := validateInvoiceItem(InvoiceItemUpdate{Description: &item.Description, ItemType: &item.ItemType, StockItemURL: &item.StockItemURL, Price: &item.Price}); err != nil {
			return fmt.Errorf("invoice item %d: %w", i+1, err)
		}
	}
	return nil
}

func validateInvoiceItem(item InvoiceItemUpdate) error {
	if item.ID < 0 || (item.Destroy != 0 && (item.Destroy != 1 || item.ID == 0)) {
		return fmt.Errorf("invalid id or _destroy flag")
	}
	if item.Destroy == 1 && item != (InvoiceItemUpdate{ID: item.ID, Destroy: 1}) {
		return fmt.Errorf("cannot edit and delete the same line")
	}
	if err := validate.OptionalDecimal("position", item.Position); err != nil {
		return err
	}
	if err := validate.OptionalDecimal("sales_tax_rate", item.SalesTaxRate); err != nil {
		return err
	}
	if err := validate.OptionalDecimal("second_sales_tax_rate", item.SecondSalesTaxRate); err != nil {
		return err
	}
	if (item.ID == 0 && item.Description == nil) || (item.Description != nil && strings.TrimSpace(*item.Description) == "") {
		return fmt.Errorf("description is required")
	}
	if item.ID != 0 {
		return nil
	}
	if item.ItemType != nil {
		switch *item.ItemType {
		case "Hours", "Days", "Weeks", "Months", "Years", "Comment":
			// Time-based lines can use project rates; comments have no price.
			return nil
		case "Stock":
			if item.StockItemURL == nil || strings.TrimSpace(*item.StockItemURL) == "" {
				return fmt.Errorf("stock_item is required for Stock")
			}
		}
	}
	if item.Price == nil || strings.TrimSpace(*item.Price) == "" {
		return fmt.Errorf("price is required")
	}
	return nil
}

// Create posts a draft invoice to FreeAgent and returns the saved invoice.
// If the invoice omits its URL, the Location header supplies it when present.
// An empty response with a Location header returns only the resource URL.
func Create(ctx context.Context, c *freeagent.Client, opts CreateOptions) (Invoice, error) {
	if err := validateCreate(opts); err != nil {
		return Invoice{}, err
	}
	payload := struct {
		Invoice CreateOptions `json:"invoice"`
	}{Invoice: opts}
	return create.Post[Invoice](ctx, c, endpoint.Invoices, "invoice", payload)
}

// Update changes selected fields on an invoice identified by its numeric ID.
func Update(ctx context.Context, c *freeagent.Client, invoiceID string, opts UpdateOptions) error {
	if err := validate.ID("invoice", invoiceID); err != nil {
		return err
	}
	if err := validateUpdate(opts); err != nil {
		return err
	}
	payload := struct {
		Invoice UpdateOptions `json:"invoice"`
	}{Invoice: opts}
	if err := c.APIRequest(ctx, http.MethodPut, endpoint.Invoices+"/"+invoiceID, payload, nil); err != nil {
		return fmt.Errorf("update invoice: %w", err)
	}
	return nil
}

func validateUpdate(opts UpdateOptions) error {
	if len(opts.InvoiceItems) == 0 {
		opts.InvoiceItems = nil
	}
	if reflect.ValueOf(opts).IsZero() {
		return fmt.Errorf("at least one invoice field must be provided")
	}
	if opts.ContactURL != nil && strings.TrimSpace(*opts.ContactURL) == "" {
		return fmt.Errorf("invoice contact is required")
	}
	if opts.DatedOn != nil {
		if err := validate.Date("dated_on", *opts.DatedOn); err != nil {
			return err
		}
	}
	if opts.DueOn != nil {
		if err := validate.Date("due_on", *opts.DueOn); err != nil {
			return err
		}
	}
	if opts.PaymentTermsInDays != nil && *opts.PaymentTermsInDays < 0 {
		return fmt.Errorf("invoice payment terms must be zero or greater")
	}
	if err := validate.OptionalDecimal("discount_percent", opts.DiscountPercent); err != nil {
		return err
	}
	if err := validate.OptionalDecimal("exchange_rate", opts.ExchangeRate); err != nil {
		return err
	}
	for i, item := range opts.InvoiceItems {
		if err := validateInvoiceItem(item); err != nil {
			return fmt.Errorf("invoice item %d: %w", i+1, err)
		}
	}
	return nil
}

// SendEmail sends an invoice using FreeAgent's template or a custom message.
func SendEmail(ctx context.Context, c *freeagent.Client, invoiceID string, opts EmailOptions) error {
	if err := validate.ID("invoice", invoiceID); err != nil {
		return err
	}
	if !opts.UseTemplate && (strings.TrimSpace(opts.To) == "" || strings.TrimSpace(opts.From) == "" || strings.TrimSpace(opts.Subject) == "" || strings.TrimSpace(opts.Body) == "") {
		return fmt.Errorf("invoice email requires to, from, subject and body unless using a template")
	}
	for i, a := range opts.Attachments {
		if strings.TrimSpace(a.FileName) == "" || strings.TrimSpace(a.ContentType) == "" || len(a.Data) == 0 {
			return fmt.Errorf("invoice email attachment %d requires file_name, content_type and data", i+1)
		}
		if len(a.Data) > 5_000_000 {
			return fmt.Errorf("invoice email attachment %d exceeds the 5 MB limit", i+1)
		}
	}
	payload := map[string]map[string]EmailOptions{"invoice": {"email": opts}}
	path := endpoint.Invoices + "/" + invoiceID + "/send_email"
	if err := c.APIRequest(ctx, http.MethodPost, path, payload, nil); err != nil {
		return fmt.Errorf("email invoice: %w", err)
	}
	return nil
}

func validInvoiceView(view string) bool {
	switch view {
	case "", "all", "recent_open_or_overdue", "open", "overdue",
		"open_or_overdue", "draft", "paid", "scheduled_to_email",
		"thank_you_emails", "reminder_emails":
		return true
	default:
		return validate.IsLastMonthsView(view)
	}
}

// Delete removes an invoice by its internal numeric ID.
func Delete(ctx context.Context, c *freeagent.Client, invoiceID string) error {
	return resource.Delete(ctx, c, "invoice", endpoint.Invoices, invoiceID)
}

// GetTimeline returns the company's invoice timeline.
func GetTimeline(ctx context.Context, c *freeagent.Client) ([]TimelineItem, error) {
	path := endpoint.Invoices + "/timeline"

	result, err := response.Get[[]TimelineItem](ctx, c, path, "invoice_timeline_items")
	if err != nil {
		return nil, fmt.Errorf("get invoice timeline: %w", err)
	}
	return result, nil
}

// GetDefaultAdditionalText returns the company's default additional invoice text.
// An unset or explicitly empty default returns "" and a nil error.
func GetDefaultAdditionalText(ctx context.Context, c *freeagent.Client) (string, error) {
	path := endpoint.Invoices + "/default_additional_text"

	result, err := response.GetDefaultAdditionalText(ctx, c, path)
	if err != nil {
		return "", fmt.Errorf("get default additional text: %w", err)
	}
	return result, nil
}

// Duplicate copies an invoice by numeric ID. FreeAgent assigns today's date
// and the next invoice reference. A Location-only response supplies just the URL.
func Duplicate(ctx context.Context, c *freeagent.Client, invoiceID string) (Invoice, error) {
	if err := validate.ID("invoice", invoiceID); err != nil {
		return Invoice{}, err
	}

	path := endpoint.Invoices + "/" + invoiceID + "/duplicate"

	return create.Post[Invoice](ctx, c, path, "invoice", nil)
}

// SetStatus requests a transition by numeric invoice ID. FreeAgent checks
// whether the transition is allowed from the invoice's current state.
func SetStatus(ctx context.Context, c *freeagent.Client, invoiceID string, status InvoiceStatus) error {
	if err := validate.ID("invoice", invoiceID); err != nil {
		return err
	}
	switch status {
	case MarkAsSent, MarkAsScheduled, MarkAsDraft, MarkAsCancelled:
		// Valid transition.
	default:
		return fmt.Errorf("invalid invoice status %q", status)
	}

	path := endpoint.Invoices + "/" + invoiceID + "/transitions/" + string(status)
	if err := c.APIRequest(ctx, http.MethodPut, path, nil, nil); err != nil {
		return fmt.Errorf("set invoice status (%s): %w", status, err)
	}
	return nil
}

// DeleteDefaultAdditionalText clears the company-wide text for new invoices.
func DeleteDefaultAdditionalText(ctx context.Context, c *freeagent.Client) error {
	path := endpoint.Invoices + "/default_additional_text"
	if err := c.APIRequest(ctx, http.MethodDelete, path, nil, nil); err != nil {
		return fmt.Errorf("delete invoice additional text: %w", err)
	}
	return nil
}

// SetDefaultAdditionalText sets the company-wide text for new invoices.
func SetDefaultAdditionalText(ctx context.Context, c *freeagent.Client, defaultText string) error {
	path := endpoint.Invoices + "/default_additional_text"
	payload := map[string]string{
		"default_additional_text": defaultText,
	}

	if err := c.APIRequest(ctx, http.MethodPut, path, payload, nil); err != nil {
		return fmt.Errorf("set invoice default additional text: %w", err)
	}
	return nil
}

// CollectByDirectDebit requests payment of a sent invoice using its GoCardless
// mandate. A successful request does not confirm that funds have settled.
func CollectByDirectDebit(ctx context.Context, c *freeagent.Client, invoiceID string) error {
	if err := validate.ID("invoice", invoiceID); err != nil {
		return err
	}

	path := endpoint.Invoices + "/" + invoiceID + "/direct_debit"
	if err := c.APIRequest(ctx, http.MethodPost, path, nil, nil); err != nil {
		return fmt.Errorf("collect invoice by direct debit: %w", err)
	}
	return nil
}

// ConvertToCreditNote converts a negative invoice by numeric ID and returns
// the resulting credit note.
func ConvertToCreditNote(ctx context.Context, c *freeagent.Client, invoiceID string) (creditnotes.CreditNote, error) {
	if err := validate.ID("invoice", invoiceID); err != nil {
		return creditnotes.CreditNote{}, err
	}
	path := endpoint.Invoices + "/" + invoiceID + "/transitions/convert_to_credit_note"

	result, err := response.Put[creditnotes.CreditNote](ctx, c, path, "credit_note", nil)
	if err != nil {
		return creditnotes.CreditNote{}, fmt.Errorf("convert invoice to credit note: %w", err)
	}
	return result, nil
}

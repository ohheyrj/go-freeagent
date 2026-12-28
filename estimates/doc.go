// Package estimates manages estimates, quotes and proposals, their line items,
// PDFs, status transitions, emails and default additional text.
//
// Use [SetStatus] to change the status of an existing estimate and
// [ConvertToInvoice] to invoice it. [SendEmail] sends a real email.
package estimates

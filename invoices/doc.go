// Package invoices manages invoices and retrieves recurring invoice templates,
// invoice PDFs, the company-wide timeline and default additional text.
//
// Use [Update] for partial edits and [SetStatus] for transitions. [SendEmail]
// sends an invoice and [CollectByDirectDebit] requests payment. [Duplicate]
// creates a new invoice; [ConvertToCreditNote] converts a negative invoice.
//
// Use [ListRecurring] and [GetRecurring] for schedules. Use [List] and [Get]
// for individual invoices generated from those schedules.
package invoices

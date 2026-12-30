// Package tax retrieves Corporation Tax, VAT, Self Assessment and Making Tax Digital
// income tax returns and records their filing and payment status in FreeAgent.
// Status changes do not
// submit returns to HMRC or initiate payments.
//
// Corporation Tax and VAT returns belong to the authenticated company.
// Self Assessment and MTD functions require an internal numeric user ID and do not
// look up the current user. List functions paginate automatically. To fetch
// a single return, pass its period-end date in YYYY-MM-DD format.
package tax

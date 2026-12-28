// Package tax retrieves Corporation Tax, VAT and Self Assessment returns and
// records filing and payment status for Corporation Tax and Self Assessment.
//
// Corporation Tax and VAT returns belong to the authenticated company.
// Self Assessment functions require an internal numeric user ID and do not
// look up the current user. List functions paginate automatically. To fetch
// a single return, pass its period-end date in YYYY-MM-DD format.
package tax

# FreeAgent Go SDK

[![CI](https://github.com/ohheyrj/go-freeagent/actions/workflows/ci.yml/badge.svg)](https://github.com/ohheyrj/go-freeagent/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/ohheyrj/go-freeagent.svg)](https://pkg.go.dev/github.com/ohheyrj/go-freeagent)

A Go client for the [FreeAgent API](https://dev.freeagent.com/docs). It uses only
Go’s standard library. This is an independent project, not affiliated with FreeAgent.

The root package handles authentication, HTTP requests and pagination. Import the
resource packages you need and pass them a client. See [API coverage](COVERAGE.md)
for the supported endpoints and their Go functions.

## Install

Requires Go 1.27.5 or later. From a Go module, run:

```sh
go get github.com/ohheyrj/go-freeagent@latest
```

Upgrading from `v0.13.0`? See the [v1.0.0 upgrade guide](#upgrading-from-v0130-to-v100)
for breaking changes. The module path is unchanged from `v0.13.0`; no `/v1`
suffix is needed.

For applications still using the old module, replace the `github.com/ohheyrj/freeagent`
prefix in all SDK imports with `github.com/ohheyrj/go-freeagent`, install the
new module and run `go mod tidy`. The root package name remains `freeagent`,
so calls such as `freeagent.NewClient` stay the same.

## Quick start

This program lists active projects. The application reads the access token from
its environment; the SDK does not read environment variables or a local token cache.
Use a production token for the default API or set `Config.BaseURL` to match your sandbox.

```go
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/ohheyrj/go-freeagent"
	"github.com/ohheyrj/go-freeagent/projects"
)

func main() {
	client, err := freeagent.NewClient(freeagent.Config{
		AccessToken: os.Getenv("FREEAGENT_ACCESS_TOKEN"),
	})
	if err != nil {
		log.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	active, err := projects.List(ctx, client, "active")
	if err != nil {
		log.Fatal(err)
	}
	for _, project := range active {
		fmt.Println(project.Name)
	}
}
```

## Authentication

Use an access token alone if your application handles refresh. A `401` then
returns an error without a second request. For automatic refresh, supply
`ClientID`, `ClientSecret` and `RefreshToken` as well as `AccessToken`.

### Start browser authorization

Register an application for [FreeAgent’s OAuth flow](https://dev.freeagent.com/docs/oauth).
Set `cfg.ClientID` and, for a sandbox, `cfg.BaseURL`. Pass the registered redirect
URI without pre-escaping it. No secret or access token is needed for this step.

```go
state := rand.Text() // crypto/rand
approvalURL, err := freeagent.AuthorizationURL(cfg, redirectURI, state)
if err != nil {
    return err
}
```

Store `state` in the user's session before directing their browser to `approvalURL`.
The helper makes no HTTP request. In the callback, reject missing or mismatched
state and consume the saved value once before exchanging the code.

### Exchange an authorization code

Use the same redirect URI and API environment for the exchange. The following helper assumes
`cfg` contains the client ID, secret and a non-nil token store.

```go
func connect(ctx context.Context, cfg freeagent.Config, code, redirectURI string) (*freeagent.Client, error) {
	tokens, err := freeagent.ExchangeAuthorizationCode(ctx, cfg, code, redirectURI)
	if err != nil {
		return nil, err
	}
	if err := cfg.TokenStore.Save(ctx, tokens); err != nil {
		return nil, err
	}
	cfg.AccessToken = tokens.AccessToken
	cfg.RefreshToken = tokens.RefreshToken
	return freeagent.NewClient(cfg)
}
```

### Keep refreshed tokens

`ExchangeAuthorizationCode` returns tokens without saving them. After initial
login, load them from your application’s storage when building a client.
To persist subsequent refreshes, implement `TokenStore` with a
`Save(context.Context, freeagent.Tokens) error` method. Store both credentials securely, scoped
to the account and API environment. Never log tokens or the client secret.

On a `401`, a refresh-enabled client attempts one refresh and retries the
request once. If FreeAgent omits a new refresh token, the client keeps the old
one. With no store, updated tokens live only in memory. If `Save` fails, the
client retains the updated credentials and returns the storage error without
retrying the original request.

## Cancellation and deadlines

Pass a non-nil `context.Context` first to resource operations, `Paginate`,
`DoRequest`, `APIRequest` and `ExchangeAuthorizationCode`. In an HTTP handler,
pass `r.Context()` to stop work when the caller disconnects. A deadline applies
across all pages, retries and attachment downloads, not just the first request.

Canceling a request stops its wait for a shared token refresh. Rotation and
`TokenStore.Save` can finish for other callers, using a separate deadline based
on the HTTP client timeout (30 seconds if unset). A store should honour its
context. Do not retry a canceled write without checking whether it succeeded.

When creating a bill, capital asset type, category, contact, estimate,
estimate item, expense, draft invoice, journal set, property, timeslip or bank transaction explanation,
the SDK uses the response URL first, then the `Location` header. Relative
locations resolve against the request URL. If only the header is available,
the result contains just the URL. The SDK does not fetch
the resource automatically. If the response is malformed or contains neither
a resource nor a URL, check FreeAgent before retrying to avoid duplicates.


## Client settings

- **API environment:** `Config.BaseURL` defaults to `https://api.freeagent.com/v2`.
  Use `https://api.sandbox.freeagent.com/v2` for the sandbox. Each client has its own prefix.
- **HTTP:** `Config.HTTPClient` accepts a custom `*http.Client`. The default timeout is 30 seconds per request.
- **Extra headers:** the client always sets `Authorization` from its current access token, including on retries. Custom headers cannot override it.
- **Concurrency:** share a client across goroutines. Requests using the same credentials share a single refresh attempt and its result. Use `client.Tokens()` to read a consistent snapshot. Don’t copy a client after first use or modify its fields while it’s in use.
- **IDs and URLs:** use `project.ID()` to extract an ID without a request. If a field expects a full URL, use `client.ResourceURL("/projects/17")`.

## Resource packages

| Package | Operations |
| --- | --- |
| [accounting](accounting/) | Balance sheets and trial balances, including opening balances; profit and loss summaries |
| [accountlocks](accountlocks/) | List account locks and permitted dates; set or remove the user lock (Full Access required) |
| [attachments](attachments/) | Retrieve metadata, download files up to 20 MiB and delete attachments |
| [bank](bank/) | List and retrieve accounts; upload statements; list, retrieve and delete transactions; manage explanations and their attachments |
| [bankfeeds](bankfeeds/) | List bank feeds or retrieve one by feed ID, including connection status and authentication expiry when available |
| [bills](bills/) | List, retrieve, create, update and delete supplier bills, including line items |
| [capitalassets](capitalassets/) | List and retrieve assets with optional history; list, retrieve, create, rename and delete asset types |
| [cashflow](cashflow/) | Retrieve historical cashflow for a date range, including monthly incoming and outgoing totals |
| [categories](categories/) | List grouped categories, create categories and retrieve, update or delete by nominal code |
| [cis](cis/) | List Construction Industry Scheme bands; retrieve and update contractor and subcontractor settings |
| [company](company/) | Company profile, contact details, accounting periods, tax settings, business categories and tax timeline |
| [contacts](contacts/) | List contacts by view, retrieve, create, update and delete contacts |
| [creditnotereconciliations](creditnotereconciliations/) | List, retrieve, create, update and delete reconciliations between credit notes and invoices |
| [creditnotes](creditnotes/) | List, retrieve, create, update and delete credit notes, manage line items, download PDFs, send email and change status |
| [emailaddresses](emailaddresses/) | List verified sender email addresses, including display names |
| [estimates](estimates/) | List, retrieve, create, update, duplicate, email and delete estimates; manage items, status, PDFs and default additional text; convert to invoices |
| [expenses](expenses/) | List, retrieve, create, update and delete expenses; retrieve mileage settings |
| [finalaccountsreports](finalaccountsreports/) | List final accounts reports, retrieve one by period end and mark it as filed or unfiled |
| [hirepurchases](hirepurchases/) | List and retrieve hire purchases, including bill and liability category URLs |
| [invoices](invoices/) | Manage invoices, line items, status and default text; send email, collect Direct Debits, convert to credit notes, download PDFs and retrieve timelines and recurring templates. |
| [journalsets](journalsets/) | List, retrieve, create, update and delete journal sets and read opening balances |
| [notes](notes/) | List and create notes for contacts or projects; retrieve, update and delete notes by ID |
| [payroll](payroll/) | List UK payroll periods and payments, retrieve payslips and update payment status |
| [payrollprofiles](payrollprofiles/) | List UK payroll profiles by tax year, optionally filtered by user |
| [pricelistitems](pricelistitems/) | List, retrieve, create, update and delete price list items |
| [projects](projects/) | List projects by status, retrieve details, create, update and delete projects |
| [properties](properties/) | List, retrieve, create, update and delete properties for unincorporated landlords |
| [salestax](salestax/) | Look up EC VAT MOSS rates by country and transaction date |
| [salestaxperiods](salestaxperiods/) | List, retrieve, create, update and delete sales tax periods for US and Universal companies |
| [stockitems](stockitems/) | List stock items by date or description and retrieve quantities and balances by ID |
| [tasks](tasks/) | List tasks across projects or by project, create tasks under a project, and retrieve, update or delete tasks by ID |
| [tax](tax/) | Retrieve Corporation Tax, VAT, Self Assessment and MTD income tax returns and record their filing and payment status |
| [timeslips](timeslips/) | List, retrieve, create, update and delete time entries; start and stop timers |
| [trackinggroups](trackinggroups/) | List tracking groups and labels, optionally including hidden entries, or retrieve a group by ID |
| [transactions](transactions/) | List accounting transactions by date and nominal code, or retrieve one by ID |
| [users](users/) | List, retrieve, create, update and delete users; retrieve and update the authenticated profile |

### Choosing IDs, URLs and update results

Pass a positive numeric ID as a string to parameters such as `contactID`, not
an invoice reference or a full URL. Category operations use nominal codes instead.
For fields that take resource URLs, use the URL returned by FreeAgent or build it
with `client.ResourceURL`. For example, `bills.ListOptions.ContactID` takes `"7"`,
whereas `bills.CreateOptions.ContactURL` takes `client.ResourceURL("/contacts/7")`.

Most `Update` functions return only an error. They do not follow a successful
write with a GET. Call `Get` explicitly if you need the saved resource.

| Exceptions | Successful result |
| --- | --- |
| `categories.Update`, `notes.Update`, `properties.Update` | The updated resource from the response. |
| `timeslips.Update` | The returned timeslip if present, or `timeslips.Timeslip{}` for an empty response. |

### Updating financial fields

For `*json.Number` update fields, use `nil` to leave a value unchanged or
`new(json.Number("0"))` to set it to zero. The SDK rejects empty or malformed
numbers before sending the request. In particular, `new(json.Number)` is an
empty number, not an explicit zero.

To delete an invoice or credit note line, supply only its `ID` and `Destroy: 1`.
New invoice lines added during an update follow the same rules as on creation.
Existing lines can still be edited without resending unchanged fields.

### Deleting resources

Delete functions send the request without prompting. Confirm the target in your
application first. Pass an internal numeric ID, not a resource URL or invoice
reference. For `categories.Delete`, pass the nominal code instead.

Use `bank.DeleteTransactionExplanationAttachment` for one file and
`bank.DeleteAllTransactionExplanationAttachments` for every file on that
explanation. Neither deletes the explanation itself.

### Bank statements

Use a numeric bank account ID and either structured transactions or a file.
For example, to submit a statement as JSON:

```go
err := bank.UploadStatement(ctx, client, "17", []bank.StatementTransaction{
    {DatedOn: "2026-04-06", Description: "Supplies", Amount: "-42.50"},
})
```

For a file, use `bank.UploadStatementFile(ctx, client, "17", "April.ofx", data)`
with raw bytes, not base64. FreeAgent recommends OFX and also supports QIF and
some CSV formats. The client buffers the multipart request for token refresh.

**Success confirms upload, not import.** Check `bank.ListTransactions` or the
FreeAgent app before retrying. Send each day's transactions together because
FreeAgent deduplicates against existing rows by date, amount and description.

### Categories

Keep nominal codes as strings to preserve leading zeros. `categories.Create`
requires a description, a three-digit code and a group such as `categories.Income`.
For `categories.Update`, pass the current code to identify the category and set
`UpdateOptions.NominalCode` only to change it within the same group. Nil fields
are left unchanged. FreeAgent only allows updates to categories without items.

### Contacts

`contacts.Create` requires an organisation name or both first and last names.
When creating a CIS subcontractor, also supply a deduction rate such as
`contacts.CISStandard`.

`contacts.Update` sends only the fields you specify. For example, to disable
contact-level invoice numbering without changing the contact's other settings:

```go
enabled := false
err := contacts.Update(ctx, client, contactID, contacts.UpdateOptions{
    UsesContactInvoiceSequence: &enabled,
})
```

### CIS settings

CIS settings require Full Access. `cis.UpdateSettings` leaves omitted settings
unchanged. For example, to record deductions suffered before using FreeAgent:

```go
settings, err := cis.UpdateSettings(ctx, client, cis.UpdateSettingsOptions{
    SubcontractorDetails: &cis.UpdateSubcontractorDetails{
        PriorDeductions: &cis.PriorDeductions{StartDate: "2019-04-06", InitialBalance: "300.00"},
    },
})
```

To remove a registration, set `DeregisterContractor` or `DeregisterSubcontractor`.
Registering as a contractor generates CIS returns from the reporting start date.

### Verified email senders

`emailaddresses.List(ctx, client)` returns verified senders as a `[]string`.
Check for an empty list before selecting a sender. You can pass the selected
string, including its display name, directly to the `From` field of
`invoices.EmailOptions`, `estimates.EmailOptions` or `creditnotes.EmailOptions`.
Listing senders does not send an email.

### Estimates

`estimates.Create` requires a contact URL, type, status, reference, date and currency:

```go
estimate, err := estimates.Create(ctx, client, estimates.CreateOptions{
    ContactURL:   client.ResourceURL("/contacts/42"),
    EstimateType: "Quote",
    Status:       "Draft",
    Reference:    "Q-001",
    DatedOn:      "2026-01-15",
    Currency:     "GBP",
    EstimateItems: []estimates.CreateItemOptions{
        {ItemType: "Days", Quantity: "2", Price: "400.00", Description: "Development"},
    },
})
```

Change existing lines with `estimates.CreateItem`, `estimates.UpdateItem` and
`estimates.DeleteItem`. `estimates.SetStatus` with `estimates.MarkAsSent` only
records the status; **`estimates.SendEmail` sends a real email**.
`estimates.ConvertToInvoice` creates an invoice and returns its URL in `InvoiceURL`.

### Updating expenses

`expenses.Update` sends only the fields you supply. For example, to change a
receipt reference without uploading a receipt or changing any other fields:

```go
reference := "TRAIN-42"
err := expenses.Update(ctx, client, expenseID, expenses.UpdateOptions{
    ReceiptReference: &reference,
})
```

Use `Attachment` to upload a receipt or `FileURL` to link an existing file,
not both. `TrackingGroupLabels` replaces the entire label list. Omit it to
keep existing labels or pass `&[]string{}` to remove them all.

### Final accounts reports

`finalaccountsreports.List(ctx, client)` returns all reports. Use a report's
`PeriodEndsOn` date (`YYYY-MM-DD`) rather than its filing deadline to fetch it:

```go
report, err := finalaccountsreports.Get(ctx, client, "2025-12-31")
```

To record a filing, call `finalaccountsreports.SetFilingStatus(ctx, client, report.PeriodEndsOn, finalaccountsreports.MarkAsFiled)`.
Use `MarkAsUnfiled` to reverse the marking. Both actions return the updated
report; neither submits accounts. Changing the status requires Full Access or,
for a practice-managed company, Account Manager access.

### Hire purchases

For UK companies with Bills access, `hirepurchases.List(ctx, client)` returns
all hire purchases. Pass the **hire purchase ID**, not the bill ID, to
`hirepurchases.Get(ctx, client, "42")`. The `Bill` and liability category
fields contain resource URLs.

These endpoints are read-only. To create or remove a hire purchase on an
existing bill, set `IsPaidByHirePurchase` to `new(true)` or `new(false)` in
`bills.UpdateOptions` and call `bills.Update` with the bill ID.

### Journal sets

Journal sets require Tax, Accounting and Users access. Use `journalsets.List`
with `journalsets.ListOptions{Tag: "MYAPP"}` to find tagged sets. **Tagged sets
can only be edited via the API**, not in the FreeAgent app.

For `journalsets.Create`, supply a date, description and entries with category
URLs and signed decimal strings such as `"125.00"` and `"-125.00"`. The SDK checks
that the total is exactly zero. For `journalsets.Update`, omit the entry URL to
add a line, include it to edit a line, or pass the URL and `Destroy: true` to
remove a line. FreeAgent checks the resulting balance.

`journalsets.GetOpeningBalances(ctx, client)` returns opening entries and the
read-only bank account and stock item balances.

### Contact and project notes

Pass exactly one numeric parent ID to `notes.List` or `notes.Create`. Use the
note's own ID for `notes.Get`, `notes.Update` and `notes.Delete`. `notes.Update`
returns the saved note directly, without a second request.

```go
entries, err := notes.List(ctx, client, notes.Parent{ProjectID: "42"})
```

### UK payroll

Payroll requires a UK company and Tax and Limited Accounting access. Use the
**ending year** of the tax year: `payroll.List(ctx, client, 2026)` returns both
periods and payments for 2025/26. Periods are numbered 0–11, so
`payroll.Get(ctx, client, 2026, 0)` returns the first period and its payslips.

To change a payment's recorded status, pass its `DueOn` date (YYYY-MM-DD) to
`payroll.SetPaymentStatus(ctx, client, 2026, payment.DueOn, payroll.MarkAsPaid)`.
Use `payroll.MarkAsUnpaid` to reverse the status. Both calls change records and
return the updated tax year.

### Payroll profiles

Use the tax year's **ending year** and an optional numeric user ID. For example,
to retrieve user 107's profile for 2025/26:

```go
profiles, err := payrollprofiles.List(ctx, client, payrollprofiles.ListOptions{
    Year:   2026,
    UserID: "107",
})
```

Omit `UserID` to list all profiles for the year. The SDK builds the user URL
from the configured API base. Each returned `Profile.UserURL` is a full URL.

### Price list items

Use `pricelistitems.List(ctx, client, pricelistitems.ListOptions{Sort: "code"})`
to sort by code. Supply quantities and prices as decimal strings when writing items.

### Projects

Use a contact resource URL when creating a project and the project's numeric ID
when updating it. `projects.List` takes a lowercase view such as `"active"`;
`Create` and `Update` use status constants such as `projects.StatusActive`.

```go
project, err := projects.Create(ctx, client, projects.CreateOptions{
    Name:        "Consulting",
    ContactURL:  client.ResourceURL("/contacts/23"),
    Status:      projects.StatusActive,
    Currency:    "GBP",
    BudgetUnits: projects.BudgetHours,
})
if err != nil {
    return err
}
id, err := project.ID()
if err != nil {
    return err
}
return projects.Update(ctx, client, id, projects.UpdateOptions{
    Budget: new(json.Number("40")),
})
```

Import `encoding/json` for `json.Number`. Nil update fields are unchanged.
Use `new("")` to clear `StartsOn` or `EndsOn`, or `new(false)` to turn off a flag.

### Sales tax

Use the country name from `place_of_supply` and the transaction date to look up
EC VAT MOSS rates. Each rate includes a `Band` and a `Percentage` (`json.Number`).

```go
rates, err := salestax.List(ctx, client, "Austria", "2017-01-01")
```

For US and Universal companies, `salestaxperiods.List(ctx, client)` retrieves
registration periods rather than EC VAT MOSS rates. FreeAgent enforces locks on
changes to existing periods.

### Stock items

Use `stockitems.List(ctx, client, stockitems.ListOptions{Sort: "-updated_at"})`
for recently updated items first. Sort by `created_at` (default), `updated_at`
or `description`, with a leading `-` for descending order. `stockitems.Get`
takes a numeric stock item ID. Quantities and opening balances use `json.Number`
because FreeAgent can return decimal strings such as `"10.0"`.

### Tasks

`tasks.Create` takes a numeric **project ID**. The SDK builds the project URL
using the client's configured API base. Only the task name is required.

```go
task, err := tasks.Create(ctx, client, "17", tasks.CreateOptions{Name: "Planning"})
if err != nil {
    return err
}
taskID, err := task.ID()
if err != nil {
    return err
}
return tasks.Update(ctx, client, taskID, tasks.UpdateOptions{IsBillable: new(false)})
```

`tasks.Update` takes a **task ID** and leaves nil fields unchanged. Billing rates
and periods are only available with Contacts & Projects permission.

### Timeslip timers

Call `timeslips.StartTimer(ctx, client, "42")` to start timing an existing
entry. When work finishes, call `timeslips.StopTimer(ctx, client, "42")`.
Both calls take the **timeslip ID**, not the task ID, and return the updated
`timeslips.Timeslip` and an error. Stopping the timer keeps the entry.

### Credit notes

Use `creditnotes.Create` with a contact URL and a date. Zero payment terms mean
payment is due on receipt. For example, to credit a service charge:

```go
note, err := creditnotes.Create(ctx, client, creditnotes.CreateOptions{
    ContactURL: client.ResourceURL("/contacts/7"),
    DatedOn: "2026-12-01",
    CreditNoteItems: []creditnotes.CreateItemOptions{
        {Description: "Service credit", Quantity: "1", Price: "-25.00"},
    },
})
```

Pass the internal numeric ID, not the reference, to `creditnotes.Update`.
Nil fields are unchanged. A `CreditNoteItemUpdate` without an ID adds a line;
supply a line ID to edit it, or set `Destroy: 1` with that ID to remove it.
`creditnotes.SetStatus` accepts `MarkAsSent` and `MarkAsDraft` and does not
send email. Use `creditnotes.SendEmail` for delivery, with raw attachment bytes.

### Credit note reconciliations

Use `creditnotereconciliations.List(ctx, client, creditnotereconciliations.ListOptions{})`
to list reconciliations. `FromDate` and `ToDate` accept `YYYY-MM-DD` dates.
Use the reconciliation ID, not the invoice or credit note ID, to update or delete it.

### Invoice updates and email

Pass the internal invoice ID, not the reference. `invoices.Update` leaves nil
fields unchanged. Use a pointer to send an explicit zero, `false` or empty string.
For line items, omit `InvoiceItemUpdate.ID` to add a line, supply it to edit a
line, or supply it with `Destroy: 1` to remove that line.

```go
days := 0 // Due on receipt.
err := invoices.Update(ctx, client, "42", invoices.UpdateOptions{PaymentTermsInDays: &days})
```

`invoices.SendEmail(ctx, client, "42", invoices.EmailOptions{UseTemplate: true})`
sends the invoice using FreeAgent's template. For a custom message, supply
`To`, `From`, `Subject` and `Body`. Pass raw attachment bytes, not base64.
Use `invoices.SetStatus` separately to request a status transition.

### Recurring invoices

Use `invoices.ListRecurring(ctx, client, invoices.ListRecurringOptions{ContactID: "42"})`
to list a contact's recurring invoice templates. Set `View` to `"draft"`, `"active"`
or `"inactive"` to filter by status. The SDK handles pagination automatically.

Use `invoices.GetRecurring(ctx, client, "7")` with the **template ID**, not the
ID of a generated invoice. The result includes invoice fields such as `Reference`
alongside `Frequency`, `RecurringStatus`, `NextRecursOn` and `RecurringEndDate`.

### Tracking groups

`trackinggroups.List(ctx, client, trackinggroups.ListOptions{})` excludes hidden
groups and labels. To include both and put groups with the most labels first:

```go
groups, err := trackinggroups.List(ctx, client, trackinggroups.ListOptions{
    IncludeHidden: true,
    OrderBy:       "labels_count",
    ReverseOrder:  true,
})
```

Labels stay in creation order. `trackinggroups.Get(ctx, client, "42")` returns
all labels, even when the group or individual labels are hidden.

### Accounting transactions

Use `transactions.List` for accounting entries across categories, or
`bank.ListTransactions` for transactions on a particular bank account.
Without dates, FreeAgent returns entries from the start of the current
accounting period through today.

```go
entries, err := transactions.List(ctx, client, transactions.ListOptions{
    FromDate:    "2025-01-01",
    ToDate:      "2025-03-31",
    NominalCode: "750-1",
})
```

`transactions.Get` takes the accounting transaction ID, not the source item ID.
Credits have negative `DebitValue` amounts. Check that `ForeignCurrencyData`
is non-nil and its `CurrencyCode` is non-empty before using the foreign amount.

### Users

`users.Create` requires `Email`, `FirstName`, `LastName`, `Role` and
`OpeningMileage` (use `"0"` if none). Set `SendInvitation: new(true)` to
request a password setup email. FreeAgent determines which roles are available
for the company.

Use `users.Update` with a numeric user ID, or `users.UpdateCurrent` to edit
the authenticated profile directly:

```go
return users.UpdateCurrent(ctx, client, users.UpdateOptions{FirstName: new("Jo")})
```

Nil fields are unchanged. In particular, `PermissionLevel: new(0)` requests
**no access**; leave it nil to preserve the existing permission level.

### VAT status

Use `tax.SetVATFilingStatus(ctx, client, periodEndsOn, tax.MarkAsFiled)` to
mark a VAT return as filed. To mark a payment as paid, pass its `DueOn` date
separately from the return's period-end date:

```go
updated, err := tax.SetVATPaymentStatus(ctx, client, "2023-07-31", "2023-09-07", tax.MarkAsPaid)
```

Use `tax.MarkAsUnfiled` or `tax.MarkAsUnpaid` to reverse the corresponding status.
These calls update FreeAgent records only. They do not file a return or move money.

### Self Assessment status

Use `tax.SetSelfAssessmentFilingStatus(ctx, client, userID, periodEndsOn, tax.MarkAsFiled)`
to mark a return as filed. To mark an individual payment as paid, pass its `DueOn`
date separately from the return's period-end date:

```go
updated, err := tax.SetSelfAssessmentPaymentStatus(ctx, client, userID,
    "2024-04-05", "2024-01-31", tax.MarkAsPaid)
```

Use `tax.MarkAsUnfiled` or `tax.MarkAsUnpaid` to reverse the corresponding status.
Both operations return the updated record. They do not submit a return to HMRC
or move money.

### Making Tax Digital (MTD) income tax

`tax.ListIncomeTaxReturns` includes both Self Assessment and MTD summaries.
For MTD only, use `tax.ListMTDIncomeTaxReturns`. Pass the numeric user ID and
UK tax year end to retrieve a detailed return:

```go
ret, err := tax.GetMTDIncomeTaxReturn(ctx, client, "107", "2027-04-05")
```

`tax.SetMTDIncomeTaxPaymentStatus` takes the payment due date.
`tax.SetMTDIncomeTaxQuarterlyUpdateStatus` requires Full Access: `tax.MarkAsFiled`
marks quarters through the supplied quarter end, while `tax.MarkAsUnfiled` reverses
manual marks from that quarter onwards. Neither function submits to HMRC or moves money.

### Combine resource packages

Self Assessment functions take an explicit user ID. If you already know it,
pass it directly to avoid the `/users/me` lookup. Otherwise, import `users` and
`tax` alongside the root package:

```go
func myReturns(ctx context.Context, client *freeagent.Client) ([]tax.SelfAssessmentReturn, error) {
	id, err := users.CurrentID(ctx, client)
	if err != nil {
		return nil, err
	}
	return tax.ListSelfAssessmentReturns(ctx, client, id)
}
```

### Work with other endpoints

Use `client.APIRequest` to decode JSON, or `client.DoRequest` for response
headers and buffered bytes. Prefer paths relative to the API prefix, such as
`/company`. Authenticated requests and redirects must use the configured API
origin (scheme, host and port). Temporary attachment downloads are separate and
do not carry the SDK’s bearer token.

### Handle HTTP errors

Use `errors.As` to inspect a failed API or OAuth response, even when a resource
function wraps the error. For example, with `errors` and `net/http` imported:

```go
func isNotFound(err error) bool {
	var apiErr *freeagent.APIError
	return errors.As(err, &apiErr) && apiErr.StatusCode == http.StatusNotFound
}
```

The error message omits the URL and response body. Treat `apiErr.URL` and
`apiErr.Body` as sensitive; inspect them only when needed.

### Pagination

`freeagent.Paginate` requests 100 items per page and uses `X-Total-Count` to
fetch subsequent pages. A missing or invalid count returns only the first page.
An empty array ends pagination. A missing, null or malformed collection on any
page returns an error and no partial results.

## Upgrading from v0.13.0 to v1.0.0

The first stable release covers [211 in-scope endpoints across 48 API areas](COVERAGE.md).
It adds resources including estimates, credit notes and capital assets, expands
write support and tightens validation of financial fields. Go 1.27.5 or later is
still required. The following changes affect applications using `v0.13.0`.

### Check account selection before making requests

`DoRequest` and `APIRequest` now use the client's current bearer token even if
an extra `Authorization` header is supplied. This also applies after token
refresh. **If you used headers to switch accounts, those calls now target the
client's account.** Remove the override and use a separate client with the
correct credentials and API base URL for each account.

### Remove bank account deletion calls

`bank.DeleteAccount` has been removed without an SDK replacement. Bank account
creation, modification and deletion are [outside the SDK's scope](COVERAGE.md).
Remove calls to this function before upgrading.

### Rename resource URL fields

Update struct literals and field access, including promoted fields on embedded
types. The JSON keys are unchanged. Supply a full resource URL, not a numeric ID.

| Package and types | Field renames |
| --- | --- |
| `bills.CreateOptions`, `bills.UpdateOptions`, `invoices.CreateOptions` | `Contact` → `ContactURL`, `Project` → `ProjectURL` |
| `bills.BillItemOptions`, `bills.UpdateBillItemOptions`, `expenses.ExpenseFields` | `Category` → `CategoryURL` |
| `accounting.TrialBalanceSummaryItem` | `BankAccount` → `BankAccountURL`, `Category` → `CategoryURL` |
| `bank.Transaction` | `BankAccount` → `BankAccountURL` |

### Handle payroll amounts as numbers

`payroll.Payment.AmountDue` changed from `string` to `json.Number`. Both quoted
and unquoted amounts decode without floating-point conversion. Use
`payment.AmountDue.String()` where a string is required. Re-encoding the field
with `encoding/json` writes a number rather than a quoted string.

### Use typed invoice grouping options

For `invoices.CreateOptions`, replace untyped grouping values with pointers to
`invoices.ExpenseGrouping` and `invoices.EstimateGrouping`. Leave either pointer
nil to send JSON `null`. Choose `ExpensesSingleLine` or `ExpensesSeparateLines`
for expenses and `EstimatesSingleLine` or `EstimatesSeparateLines` for estimates:

```go
opts.IncludeExpenses = new(invoices.ExpensesSeparateLines)
opts.IncludeEstimates = new(invoices.EstimatesSingleLine)
```

On resources with numeric URLs, methods such as `invoice.ID()` now return
`(string, error)` without a network request. Use the returned ID, not the
invoice reference, for operations such as `invoices.Get`.

### Verify the upgrade

Once the `v1.0.0` tag is published, run these commands in your application module:

```sh
go get github.com/ohheyrj/go-freeagent@v1.0.0
go mod tidy
go test ./...
```

### Additional changes for users of development snapshots

Skip this section if upgrading directly from the `v0.13.0` tag. These APIs were
introduced and revised between releases:

- `cashflow.Summary.Balance`, `cashflow.Breakdown.Total` and `cashflow.Month.Total`
  use `json.Number`, like `payroll.Payment.AmountDue`.
- `notes.Update` returns `(notes.Note, error)`. Use `saved, err := notes.Update(...)`
  or `_, err := notes.Update(...)`. A successful response without a `note` object
  produces a decoding error. Check the note before retrying the write.
- In `creditnotes` and `estimates` create/update options and `invoices.UpdateOptions`,
  use `ContactURL` and `ProjectURL`. In `expenses.UpdateOptions` and
  `transactions.Transaction`, use `CategoryURL`.
- Price list items and their create/update options use `CategoryURL` and
  `StockItemURL`. Credit note reconciliation options use `InvoiceURL` and
  `CreditNoteURL`. Use `bankfeeds.Feed.BankAccountURL` and `hirepurchases.HirePurchase.BillURL`.

## Migrating from the combined CLI and SDK

- Import `github.com/ohheyrj/go-freeagent` instead of the old `/freeagent` subpackage.
- Replace `NewClient()` with `NewClient(cfg)` and `ExchangeAndSaveAuthorizationCode` with `ExchangeAuthorizationCode` plus application-managed storage.
- Supply credentials through `freeagent.Config` rather than setting fields on `Client`. Read rotated tokens with `client.Tokens()`. To switch accounts, create a new client.
- Replace the global `BaseURL` with `Config.BaseURL` and `client.ResourceURL`.
- Replace resource methods such as `client.ListProjects(view)` with package functions such as `projects.List(ctx, client, view)`. Pass the caller's context first, including to `client.APIRequest`, `client.DoRequest` and `freeagent.Paginate`.
- Implement `TokenStore.Save(ctx, tokens)` to persist rotated tokens. Save the initial token pair yourself, as shown in [Exchange an authorization code](#exchange-an-authorization-code).
- Pass a positive numeric user ID to `tax.ListSelfAssessmentReturns` and `tax.GetSelfAssessmentReturn`. For the authenticated user, see [Combine resource packages](#combine-resource-packages).
- Use `errors.As` with `*freeagent.APIError` rather than matching HTTP error strings. See [Handle HTTP errors](#handle-http-errors).

### Changes for early adopters of the split packages

| Previous API | Replacement |
| --- | --- |
| `expenses.ExpenseItem` | `expenses.Expense` |
| `categories.CategoryList` | `categories.ListResult` |
| `accounting.GetBalanceSheetOptions` | `accounting.BalanceSheetOptions` |
| `invoice["url"]` after `invoices.Create` | `invoice.URL` on the returned `invoices.Invoice` |

Invoice creation now returns the same model as `invoices.Get`. Use `invoice.Reference`
and `invoice.Status` directly. Fields not represented by the model are not retained.
For bank, expense and timeslip ID parameters, pass positive decimal IDs rather
than URLs. Omit unused optional filters; a non-nil timeslip update ID must be valid.
Resource reads now report missing or null response envelopes as errors rather
than returning zero values.

## Development

### SDK conventions

- Put operations in resource packages. Use `List`, `Get`, `Create`, `Update` and
  `Delete` where applicable, with `context.Context` and `*freeagent.Client` first.
- For new fields, use `ID` for an internal identifier and `URL` for a resource
  URL. Keep existing field names compatible. Use `internal/validate` for input
  checks and `internal/endpoint` for paths relative to the configured API prefix.
- Keep response models separate from write options. Use `CreateOptions` for
  creation and pointer fields in `UpdateOptions` when omission differs from a
  zero value. Preserve decimal precision: use `json.Number` for numeric values
  and `string` for fields sent as decimal strings. See [financial fields](#updating-financial-fields).
- For new operations, decode a resource when the API guarantees one. Otherwise
  return `error` and avoid implicit follow-up requests. Test the documented
  status, response envelope and any supported empty responses.
- Wrap errors with `%w` when adding context so callers can use `errors.Is` and
  `errors.As`. Do not include private response bodies in error messages.
- Document exported declarations and any unusual defaults. Add mocked HTTP
  tests for request paths, payloads, invalid inputs and API errors. Keep the
  [endpoint inventory](COVERAGE.md) in sync with the exported operations.

### Local checks

```sh
go test -race ./...
go vet ./...
go mod tidy -diff
```

For statement coverage across packages:

```sh
go test -coverpkg=./... -coverprofile=coverage.out ./...
go tool cover -func=coverage.out
```

### Read-only sandbox integration tests

The default test suite stays offline. To exercise the real API, provide a current
**sandbox** access token in `FREEAGENT_SANDBOX_ACCESS_TOKEN` through your shell
or secret manager. Do not commit tokens or paste them into test commands.

```sh
go test -tags=integration -count=1 -v ./integration
```

By default the suite only allows HTTPS GET requests to `api.sandbox.freeagent.com`.
It never uses the production token variables. Every live run first
reads `/company` to determine which checks apply. The suite covers contacts,
projects, time tracking, sales and purchases, assets, notes, bank accounts and
transactions, accounting reports, payroll and company taxes. It skips dependent
checks when a list is empty or a company setting makes a resource inapplicable.
It does not download documents, change payroll status or query user income tax
returns, which FreeAgent can create on demand.

Lists paginate, so use a small sandbox with permission to read these resources.
To limit requests, select a subtest (for example `company`, `bank`, `accounting`
or `tax`):

```sh
go test -tags=integration -count=1 -v -run '^TestSandboxReads$/^company$' ./integration
```

To restrict reads to a particular sandbox company, set `FREEAGENT_SANDBOX_COMPANY_ID`
to its independently verified numeric ID. When set, even for a filtered run,
the suite checks `/company` before reading other resources. An empty, invalid or
mismatched ID stops the run. The ID is optional for reads; setting it does not
enable writes.

If your sandbox denies tracking group access, `FREEAGENT_ALLOW_TRACKING_GROUPS_DENIED=1`
lets the tracking group list test skip only the known HTTP 403 “You are not
allowed to access this action.” response. By default this is a failure. The SDK
still returns the API error, and all other access errors still fail the suite.

With `-v`, the suite reports JSON field paths missing from the SDK models, not
field values. Set `FREEAGENT_STRICT_FIELDS=1` to fail on those differences.
The check inspects each returned page, including nested objects, without extra
requests. Register new response envelopes in the `models` map when adding live
tests. Empty lists cannot verify item fields, and optional fields
absent from the sandbox are not checked. Normal SDK decoding remains permissive.

Without the sandbox token, the default live checks **skip** and only offline
checks run. A skipped test does not verify API compatibility.

#### Optional sandbox OAuth refresh

```sh
FREEAGENT_SANDBOX_REFRESH=1 go test -tags=integration -count=1 -v ./integration
```

This mode reads `FREEAGENT_CLIENT_ID`, `FREEAGENT_CLIENT_SECRET`,
`FREEAGENT_SANDBOX_ACCESS_TOKEN` and `FREEAGENT_SANDBOX_REFRESH_TOKEN` from the
repository's Git-ignored `.envrc` instead of using exported credentials. Use a
single literal assignment per key, optionally quoted and prefixed with `export`.
The suite does not execute the file. The optional company ID still comes from
the environment.

On a 401 the SDK may POST only to `https://api.sandbox.freeagent.com/v2/token_endpoint`.
Redirects are disabled. Before retrying, it atomically replaces `.envrc` with a
private file containing the updated sandbox tokens. Run only one refresh-enabled
suite at a time. Review the change before reauthorizing `direnv` if prompted.

### Disposable sandbox write tests

This test changes sandbox data. It requires **both** the `integration` and
`sandboxwrites` build tags, `FREEAGENT_SANDBOX_WRITES=1`, a current exported
`FREEAGENT_SANDBOX_ACCESS_TOKEN` and an independently verified numeric
`FREEAGENT_SANDBOX_COMPANY_ID`. The write client does not refresh tokens.

Check the safeguards offline first (uses a fake transport):

```sh
go test -tags=integration,sandboxwrites -count=1 -run '^Test(Contact|Resource)LifecycleOffline$' ./integration
```

Only when you intend to create, rename and delete a disposable sandbox contact:

```sh
FREEAGENT_SANDBOX_WRITES=1 go test -tags=integration,sandboxwrites -count=1 -v -run '^TestSandboxContactWrite$' ./integration
```

The test checks company identity before creating a uniquely named contact. It
verifies the contact ID and name before editing and again before cleanup. If
verification fails, it refuses to delete. Interruptions, expired credentials or
API errors may leave a contact behind; check the sandbox before retrying.

To also create and rename a project and task under a new disposable contact,
run this test instead. It checks parent links and unique names before updates
and cleanup, then attempts deletion in task, project, contact order. Check all
three resources after any failure before retrying.

```sh
FREEAGENT_SANDBOX_WRITES=1 go test -tags=integration,sandboxwrites -count=1 -v -run '^TestSandboxProjectTaskWrite$' ./integration
```

To include a 15-minute timeslip for the authenticated sandbox user on today's
UTC date, run this variant instead. It updates the comment, checks the user,
project, task and marker, and refuses to change or delete a billed entry.
Cleanup starts with the timeslip. No timers are started or stopped.

```sh
FREEAGENT_SANDBOX_WRITES=1 go test -tags=integration,sandboxwrites -count=1 -v -run '^TestSandboxTimeslipWrite$' ./integration
```

Run either of these separately to test a note on a new disposable contact or a
standalone service price list item. The note test checks its parent and text
before editing and cleanup, then removes the contact. The item test checks its
unique code and description. It does not create an invoice or estimate.

```sh
FREEAGENT_SANDBOX_WRITES=1 go test -tags=integration,sandboxwrites -count=1 -v -run '^TestSandboxNoteWrite$' ./integration
FREEAGENT_SANDBOX_WRITES=1 go test -tags=integration,sandboxwrites -count=1 -v -run '^TestSandboxPriceListItemWrite$' ./integration
```

### Disposable draft estimates and invoices

These tests also require `FREEAGENT_SANDBOX_DRAFTS=1`. Each creates a separate
contact without an email address and a draft with a unique reference and a
single GBP 1.00 service line. They update only the estimate notes or invoice
comments. Invoice emails are disabled. Neither test sends, issues, schedules
or collects payment on a document.

```sh
FREEAGENT_SANDBOX_WRITES=1 FREEAGENT_SANDBOX_DRAFTS=1 go test -tags=integration,sandboxwrites -count=1 -v -run '^TestSandboxDraftEstimateWrite$' ./integration
FREEAGENT_SANDBOX_WRITES=1 FREEAGENT_SANDBOX_DRAFTS=1 go test -tags=integration,sandboxwrites -count=1 -v -run '^TestSandboxDraftInvoiceWrite$' ./integration
```

Before editing and again before deletion, the tests check the draft status,
resource URL, reference, contact and unique text marker. If verification fails,
they refuse to delete the document. Inspect the sandbox for leftover documents
and contacts before retrying. Keep both write flags out of persistent settings.

### Disposable bills and expenses

Unlike drafts, these tests **temporarily change the sandbox ledger**. Use an
idle GBP sandbox and set `FREEAGENT_SANDBOX_EXPENSE_CODE` to an independently
selected numeric nominal code from its admin expenses. Do not use a bank,
capital asset or user category. Run only one test at a time:

```sh
FREEAGENT_SANDBOX_WRITES=1 FREEAGENT_SANDBOX_LEDGER=bill go test -tags=integration,sandboxwrites -count=1 -v -run '^TestSandboxBillWrite$' ./integration
FREEAGENT_SANDBOX_WRITES=1 FREEAGENT_SANDBOX_LEDGER=expense go test -tags=integration,sandboxwrites -count=1 -v -run '^TestSandboxExpenseWrite$' ./integration
```

The bill is an open £0.01 supplier bill for a disposable contact. The expense
records £0.01 owed to the authenticated user (`gross_value` of `-0.01`). Neither
test initiates payment. They change only comments or description, then attempt
ownership-checked deletion. Each compares trial balance rows through the same UTC
date before creation and after cleanup, including on error. This is a check, not
a rollback. If a test fails or is interrupted, inspect the records and trial
balance before retrying. Never persist the write flags in your environment.

### Disposable credit notes and reconciliations

Use an idle GBP sandbox. Each command has its own opt-in and checks the trial
balance before creation and after cleanup. The first edits a draft credit note's
comments and never issues it. The second **temporarily marks a £1 invoice and
credit note as sent**, which affects the ledger. It requires the additional
`FREEAGENT_SANDBOX_MARK_AS_SENT=1` opt-in. FreeAgent rejects reconciliation of
drafts with HTTP 422: both documents must be marked as sent (`Open`).

```sh
FREEAGENT_SANDBOX_WRITES=1 FREEAGENT_SANDBOX_LEDGER=credit_note go test -tags=integration,sandboxwrites -count=1 -v -run '^TestSandboxCreditNoteWrite$' ./integration
FREEAGENT_SANDBOX_WRITES=1 FREEAGENT_SANDBOX_LEDGER=reconciliation FREEAGENT_SANDBOX_MARK_AS_SENT=1 go test -tags=integration,sandboxwrites -count=1 -v -run '^TestSandboxReconciliationWrite$' ./integration
```

The reconciliation test uses a new contact without email addresses and disables
invoice emails. Marking as sent is a status transition, not a call to send email.
The test applies £0.01, changes it to £0.02 and checks both outstanding balances.
Cleanup removes the reconciliation, verifies the original balances, returns both
documents to draft and deletes them before the contact. If the link or status
cannot be safely restored, documents may remain open. Inspect the sandbox and
trial balance before retrying. Never persist these opt-ins.

## Releasing

The [Release workflow](.github/workflows/release.yml) runs on pushes to `main`.
Release Please opens or updates a release PR based on Conventional Commits
(`feat:` for features, `fix:` for fixes). If you squash-merge, use a conventional
PR title so the resulting commit keeps that prefix.

For the first stable release, `release-please-config.json` temporarily sets
`release-as` to `1.0.0`. Check that the generated PR targets `1.0.0` in both
`CHANGELOG.md` and `.release-please-manifest.json` and links to the
[upgrade guide](#upgrading-from-v0130-to-v100). Remove `release-as` immediately
after the release so subsequent releases resume automatic versioning.

To release, **merge the release PR**. Release Please creates the version tag and
GitHub release with changelog notes. The tag versions the Go module directly;
there is no separate publishing step or CLI binary build.

GitHub repository setup:

- Under **Settings → Actions → General**, allow GitHub Actions to create pull
  requests if using the default `GITHUB_TOKEN`. If release PRs need to trigger
  CI without approval, set `RELEASE_PLEASE_TOKEN` to a fine-grained token with
  write access to this repository's contents, pull requests, and issues.

## License

[MIT](LICENSE)

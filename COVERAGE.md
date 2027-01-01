# FreeAgent API coverage

| Measure | Go SDK |
| --- | --- |
| API areas with dedicated support | **48 of 48 (100%)** — 48 complete, 0 partial |
| In-scope endpoints supported | **211 of 211 (100%)** |

This page tracks the current source tree, not necessarily the latest release.
The [FreeAgent API index](https://dev.freeagent.com/docs) and OAuth documentation
cover 52 pages here. Of these, 49 describe distinct API areas.
[Currencies](https://dev.freeagent.com/docs/currencies) and
[Depreciation Profiles](https://dev.freeagent.com/docs/depreciation_profiles) are
reference material. [Self Assessment Returns](https://dev.freeagent.com/docs/self_assessment_returns)
links to Income Tax Returns, so those endpoints count only once.

API areas and endpoints are split into these lists:

- [Completed](#completed): 48 areas with every in-scope endpoint supported
- [Partially completed](#partially-completed): 0 areas
- [Out of scope](#out-of-scope): 8 endpoints
- [Not done](#not-done): 0 areas, with 0 endpoints outstanding

Expand an area to see its endpoints. Paths are relative to `/v2`. SDK resource
operations take a `context.Context` followed by a `*freeagent.Client`. Completed
does not imply support for every field, filter or workflow; the notes give
individual limitations.

## Completed

<details>
<summary><strong>Account Locks</strong> (3/3)</summary>

[FreeAgent documentation](https://dev.freeagent.com/docs/account_locks)

| Endpoint | Go SDK | Notes |
| --- | --- | --- |
| `GET /account_locks` | `accountlocks.List` | Lists all locks and the permitted date range for the user lock. |
| `PUT /account_locks` | `accountlocks.Set` | Creates or updates the user lock through a `YYYY-MM-DD` date. |
| `DELETE /account_locks` | `accountlocks.Delete` | Removes only the user lock. |

</details>

<details>
<summary><strong>Attachments</strong> (2/2)</summary>

[FreeAgent documentation](https://dev.freeagent.com/docs/attachments)

| Endpoint | Go SDK | Notes |
| --- | --- | --- |
| `GET /attachments/:id` | `attachments.Get`, `attachments.GetContent` | `attachments.Get` fetches metadata and temporary URLs by internal attachment ID. `attachments.GetContent` also downloads the original file from `content_src` and returns raw bytes (20 MiB SDK limit). |
| `DELETE /attachments/:id` | `attachments.Delete` | Deletes a single attachment. |

</details>

<details>
<summary><strong>Balance Sheet</strong> (2/2)</summary>

[FreeAgent documentation](https://dev.freeagent.com/docs/balance_sheet)

| Endpoint | Go SDK | Notes |
| --- | --- | --- |
| `GET /accounting/balance_sheet` | `accounting.GetBalanceSheet` | Fetches a balance sheet with an optional `as_at_date` filter. |
| `GET /accounting/balance_sheet/opening_balances` | `accounting.GetBalanceSheetOpeningBalances` | Fetches the opening balance sheet. |

</details>

<details>
<summary><strong>Bank Accounts</strong> (2/2)</summary>

[FreeAgent documentation](https://dev.freeagent.com/docs/bank_accounts)

| Endpoint | Go SDK | Notes |
| --- | --- | --- |
| `GET /bank_accounts` | `bank.ListAccounts` | Lists bank accounts by view. |
| `GET /bank_accounts/:id` | `bank.Get` | Fetches one bank account by internal numeric ID. |

</details>

<details>
<summary><strong>Bank Feeds</strong> (2/2)</summary>

[FreeAgent documentation](https://dev.freeagent.com/docs/bank_feeds)

| Endpoint | Go SDK | Notes |
| --- | --- | --- |
| `GET /bank_feeds` | `bankfeeds.List` | Lists bank feeds with automatic pagination. |
| `GET /bank_feeds/:id` | `bankfeeds.Get` | Fetches a feed by its internal ID, not the bank account ID. |

</details>

<details>
<summary><strong>Bank Transaction Explanation Attachments</strong> (4/4)</summary>

[FreeAgent documentation](https://dev.freeagent.com/docs/bank_transaction_explanation_attachments)

| Endpoint | Go SDK | Notes |
| --- | --- | --- |
| `GET /bank_transaction_explanations/:id/attachments` | `bank.ListTransactionExplanationAttachments` | Lists attachment metadata for one explanation by its internal ID. Does not download files. |
| `POST /bank_transaction_explanations/:id/attachments` | `bank.CreateTransactionExplanationAttachment` | Uploads one file and returns the full attachment list. |
| `PUT /bank_transaction_explanations/:id/attachments` | `bank.DeleteTransactionExplanationAttachment` | Removes one attachment without removing the others. |
| `DELETE /bank_transaction_explanations/:id/attachments` | `bank.DeleteAllTransactionExplanationAttachments` | Removes all files from one explanation. |

</details>

<details>
<summary><strong>Bank Transaction Explanations</strong> (5/5)</summary>

[FreeAgent documentation](https://dev.freeagent.com/docs/bank_transaction_explanations)

| Endpoint | Go SDK | Notes |
| --- | --- | --- |
| `GET /bank_transaction_explanations` | `bank.ListTransactionExplanations`, `bank.FetchAttachmentMap` | Lists explanations by bank account and exposes explanation, transaction, category, and attachment URLs in JSON. Does not download attachments. |
| `GET /bank_transaction_explanations/:id` | `bank.GetTransactionExplanation` | Fetches one explanation by its internal explanation ID, including attachment URLs. |
| `POST /bank_transaction_explanations` | `bank.CreateTransactionExplanation` | Categorizes an existing transaction. |
| `PUT /bank_transaction_explanations/:id` | `bank.ApproveTransactionExplanation`, `bank.UpdateTransactionExplanation` | Clears `marked_for_review` to approve a suggestion, or updates the category or description. |
| `DELETE /bank_transaction_explanations/:id` | `bank.DeleteTransactionExplanation` | Removes an explanation by internal ID without deleting the underlying transaction. |

</details>

<details>
<summary><strong>Bank Transactions</strong> (4/4)</summary>

[FreeAgent documentation](https://dev.freeagent.com/docs/bank_transactions)

| Endpoint | Go SDK | Notes |
| --- | --- | --- |
| `GET /bank_transactions` | `bank.ListTransactions` | Lists transactions for a bank account, with view and date filters. |
| `GET /bank_transactions/:id` | `bank.GetTransaction` | Fetches one transaction by internal ID, including its date, amount, unexplained amount, and any nested explanations with their review status. |
| `DELETE /bank_transaction/:id` | `bank.DeleteTransaction` | Deletes a fully unexplained transaction. |
| `POST /bank_transactions/statement` | `bank.UploadStatement`, `bank.UploadStatementFile` | Submits JSON transactions or a multipart file. Verify the import separately. |

</details>

<details>
<summary><strong>Bills</strong> (5/5)</summary>

[FreeAgent documentation](https://dev.freeagent.com/docs/bills)

| Endpoint | Go SDK | Notes |
| --- | --- | --- |
| `GET /bills` | `bills.List` | Paginates bills by view, dates, update timestamp, contact or project. Set `NestedBillItems` to include line items. |
| `GET /bills/:id` | `bills.Get` | Fetches a bill by internal numeric ID. |
| `POST /bills` | `bills.Create` | Creates a bill with 1–40 items and an optional attachment. |
| `PUT /bills/:id` | `bills.Update` | Updates selected fields and adds, edits or deletes individual line items. |
| `DELETE /bills/:id` | `bills.Delete` | Deletes a bill by internal numeric ID. |

</details>

<details>
<summary><strong>Capital Asset Types</strong> (5/5)</summary>

[FreeAgent documentation](https://dev.freeagent.com/docs/capital_asset_types)

| Endpoint | Go SDK | Notes |
| --- | --- | --- |
| `GET /capital_asset_types` | `capitalassets.ListTypes` | Paginates system and custom asset types. |
| `GET /capital_asset_types/:id` | `capitalassets.GetType` | Fetches an asset type by ID. |
| `POST /capital_asset_types` | `capitalassets.CreateType` | Creates a custom asset type by name. |
| `PUT /capital_asset_types/:id` | `capitalassets.UpdateType` | Renames an asset type and returns the updated type. |
| `DELETE /capital_asset_types/:id` | `capitalassets.DeleteType` | Deletes an asset type by ID. |

</details>

<details>
<summary><strong>Capital Assets</strong> (2/2)</summary>

[FreeAgent documentation](https://dev.freeagent.com/docs/capital_assets)

| Endpoint | Go SDK | Notes |
| --- | --- | --- |
| `GET /capital_assets` | `capitalassets.List` | Paginates assets by view with optional history. |
| `GET /capital_assets/:id` | `capitalassets.Get` | Fetches an asset by ID with optional history. |

</details>

<details>
<summary><strong>Cashflow</strong> (1/1)</summary>

[FreeAgent documentation](https://dev.freeagent.com/docs/cashflow)

| Endpoint | Go SDK | Notes |
| --- | --- | --- |
| `GET /cashflow` | `cashflow.Get` | Returns historical totals and monthly breakdowns. Pass both `from_date` and `to_date` in `YYYY-MM-DD` format. |

</details>

<details>
<summary><strong>Categories</strong> (5/5)</summary>

[FreeAgent documentation](https://dev.freeagent.com/docs/categories)

| Endpoint | Go SDK | Notes |
| --- | --- | --- |
| `GET /categories` | `categories.List` | Returns categories grouped by type; supports `sub_accounts=true`. |
| `GET /categories/:nominal_code` | `categories.Get` | Fetches a category by nominal code, including any subaccount suffix. |
| `POST /categories` | `categories.Create` | Creates a category with a group, description and three-digit nominal code. |
| `PUT /categories/:nominal_code` | `categories.Update` | Updates selected fields of an empty category, including its nominal code within the same group. |
| `DELETE /categories/:nominal_code` | `categories.Delete` | Deletes an empty, user-created category by nominal code. |

</details>

<details>
<summary><strong>CIS Bands</strong> (1/1)</summary>

[FreeAgent documentation](https://dev.freeagent.com/docs/cis_bands)

| Endpoint | Go SDK | Notes |
| --- | --- | --- |
| `GET /cis_bands` | `cis.ListBands` | Lists the CIS bands selected for the company. |

</details>

<details>
<summary><strong>CIS Settings</strong> (2/2)</summary>

[FreeAgent documentation](https://dev.freeagent.com/docs/cis_settings)

| Endpoint | Go SDK | Notes |
| --- | --- | --- |
| `GET /cis_settings` | `cis.GetSettings` | Fetches contractor and subcontractor registrations. A nil section means not registered. |
| `PUT /cis_settings` | `cis.UpdateSettings` | Updates supplied settings. Deregistering and clearing prior deductions need an explicit flag. |

</details>

<details>
<summary><strong>Company</strong> (3/3)</summary>

[FreeAgent documentation](https://dev.freeagent.com/docs/company)

| Endpoint | Go SDK | Notes |
| --- | --- | --- |
| `GET /company` | `company.GetInfo` | Fetches company and contact details, accounting periods, locked attributes, VAT, CIS and sales tax settings. |
| `GET /company/business_categories` | `company.ListBusinessCategories` | Lists the names available for a company's business category. |
| `GET /company/tax_timeline` | `company.GetTaxTimeline` | Fetches upcoming deadlines and payments, with amounts when present. |

</details>

<details>
<summary><strong>Contacts</strong> (5/5)</summary>

[FreeAgent documentation](https://dev.freeagent.com/docs/contacts)

| Endpoint | Go SDK | Notes |
| --- | --- | --- |
| `GET /contacts` | `contacts.List` | Paginates contacts by view. Defaults to active contacts; `all` includes hidden contacts. |
| `GET /contacts/:id` | `contacts.Get` | Fetches the contact details available to the authenticated user by internal numeric ID. |
| `POST /contacts` | `contacts.Create` | Creates a person or organisation. A Location-only response returns just the URL. |
| `PUT /contacts/:id` | `contacts.Update` | Updates supplied fields without fetching the contact. |
| `DELETE /contacts/:id` | `contacts.Delete` | Deletes a contact. |

</details>

<details>
<summary><strong>Corporation Tax Returns</strong> (6/6)</summary>

[FreeAgent documentation](https://dev.freeagent.com/docs/corporation_tax_returns)

| Endpoint | Go SDK | Notes |
| --- | --- | --- |
| `GET /corporation_tax_returns` | `tax.ListCorpTaxReturns` | Lists Corporation Tax returns with filing and payment details. |
| `GET /corporation_tax_returns/:period_ends_on` | `tax.GetCorpTaxReturn` | Fetches one return by its `YYYY-MM-DD` period-end date. |
| `PUT /corporation_tax_returns/:period_ends_on/mark_as_filed` | `tax.SetCorpTaxFilingStatus` | Pass `tax.MarkAsFiled` to mark the return as filed. |
| `PUT /corporation_tax_returns/:period_ends_on/mark_as_unfiled` | `tax.SetCorpTaxFilingStatus` | Pass `tax.MarkAsUnfiled` to mark the return as unfiled. |
| `PUT /corporation_tax_returns/:period_ends_on/mark_as_paid` | `tax.SetCorpTaxPaymentStatus` | Pass `tax.MarkAsPaid` to mark the return as paid. |
| `PUT /corporation_tax_returns/:period_ends_on/mark_as_unpaid` | `tax.SetCorpTaxPaymentStatus` | Pass `tax.MarkAsUnpaid` to mark the return as unpaid. |

</details>

<details>
<summary><strong>Credit Note Reconciliations</strong> (5/5)</summary>

[FreeAgent documentation](https://dev.freeagent.com/docs/credit_note_reconciliations)

| Endpoint | Go SDK | Notes |
| --- | --- | --- |
| `GET /credit_note_reconciliations` | `creditnotereconciliations.List` | List all credit note reconciliations |
| `GET /credit_note_reconciliations/:id` | `creditnotereconciliations.Get` | Get a single credit note reconciliation |
| `POST /credit_note_reconciliations` | `creditnotereconciliations.Create` | Create a credit note reconciliation |
| `PUT /credit_note_reconciliations/:id` | `creditnotereconciliations.Update` | Update a credit note reconciliation |
| `DELETE /credit_note_reconciliations/:id` | `creditnotereconciliations.Delete` | Delete a credit note reconciliation |

</details>

<details>
<summary><strong>Credit Notes</strong> (9/9)</summary>

[FreeAgent documentation](https://dev.freeagent.com/docs/credit_notes)

| Endpoint | Go SDK | Notes |
| --- | --- | --- |
| `GET /credit_notes` | `creditnotes.List` | Paginates with view, updated_since and sort filters. |
| `GET /credit_notes/:id` | `creditnotes.Get` | Fetches a credit note and its lines by numeric ID. |
| `GET /credit_notes/:id/pdf` | `creditnotes.GetPDF` | Returns decoded PDF bytes. |
| `POST /credit_notes` | `creditnotes.Create` | Creates a credit note with optional line items. |
| `PUT /credit_notes/:id` | `creditnotes.Update` | Changes selected fields and adds, edits or removes lines. |
| `DELETE /credit_notes/:id` | `creditnotes.Delete` | Deletes by internal ID. |
| `POST /credit_notes/:id/send_email` | `creditnotes.SendEmail` | Sends a credit note with optional attachments. |
| `PUT /credit_notes/:id/transitions/mark_as_sent` | `creditnotes.SetStatus` | Marks as sent without emailing. |
| `PUT /credit_notes/:id/transitions/mark_as_draft` | `creditnotes.SetStatus` | Returns the credit note to draft. |

</details>

<details>
<summary><strong>Email Addresses</strong> (1/1)</summary>

[FreeAgent documentation](https://dev.freeagent.com/docs/email_addresses)

| Endpoint | Go SDK | Notes |
| --- | --- | --- |
| `GET /email_addresses` | `emailaddresses.List` | Returns verified sender addresses with display names preserved. |

</details>

<details>
<summary><strong>Estimates</strong> (19/19)</summary>

[FreeAgent documentation](https://dev.freeagent.com/docs/estimates)

| Endpoint | Go SDK | Notes |
| --- | --- | --- |
| `GET /estimates` | `estimates.List` | Paginates estimates with view, date, contact, project and invoice filters. Nested items are optional. |
| `GET /estimates/:id` | `estimates.Get` | Fetches one estimate and its items by internal numeric ID. |
| `GET /estimates/:id/pdf` | `estimates.GetPDF` | Returns decoded PDF bytes. |
| `POST /estimates` | `estimates.Create` | Creates an estimate, quote or proposal with optional items. A Location-only response returns just the URL. |
| `PUT /estimates/:id` | `estimates.Update` | Updates supplied fields. Change status and items with their own functions. |
| `POST /estimate_items` | `estimates.CreateItem` | Adds an item to an estimate. |
| `PUT /estimate_items/:id` | `estimates.UpdateItem` | Updates supplied fields by item ID. |
| `POST /estimates/:id/duplicate` | `estimates.Duplicate` | Creates and returns a draft copy. |
| `DELETE /estimate_items/:id` | `estimates.DeleteItem` | Deletes an item by item ID. |
| `DELETE /estimates/:id` | `estimates.Delete` | Deletes an estimate. |
| `POST /estimates/:id/send_email` | `estimates.SendEmail` | Sends an email, using a complete custom message or the FreeAgent template. Supports attachments. |
| `PUT /estimates/:id/transitions/mark_as_sent` | `estimates.SetStatus` | Use `estimates.MarkAsSent`. Does not send an email. |
| `PUT /estimates/:id/transitions/mark_as_draft` | `estimates.SetStatus` | Use `estimates.MarkAsDraft`. |
| `PUT /estimates/:id/transitions/mark_as_approved` | `estimates.SetStatus` | Use `estimates.MarkAsApproved`. |
| `PUT /estimates/:id/transitions/mark_as_rejected` | `estimates.SetStatus` | Use `estimates.MarkAsRejected`. |
| `PUT /estimates/:id/transitions/convert_to_invoice` | `estimates.ConvertToInvoice` | Returns the estimate, including the new invoice URL. |
| `GET /estimates/default_additional_text` | `estimates.GetDefaultAdditionalText` | Returns the company default or an empty string when unset. |
| `PUT /estimates/default_additional_text` | `estimates.SetDefaultAdditionalText` | Sets the company default. |
| `DELETE /estimates/default_additional_text` | `estimates.DeleteDefaultAdditionalText` | Deletes the company default. |

</details>

<details>
<summary><strong>Expenses</strong> (6/6)</summary>

[FreeAgent documentation](https://dev.freeagent.com/docs/expenses)

| Endpoint | Go SDK | Notes |
| --- | --- | --- |
| `GET /expenses` | `expenses.List` | Paginates automatically and filters by view, date range, update timestamp, and project. |
| `GET /expenses/:id` | `expenses.Get` | Fetches one expense by internal numeric ID, including attachment metadata when available. |
| `GET /expenses/mileage_settings` | `expenses.GetMileageSettings` | Returns historical engine options and mileage rates. |
| `POST /expenses` | `expenses.Create` | Creates an expense with an optional new attachment (up to 5 MB) or existing file URL. |
| `PUT /expenses/:id` | `expenses.Update` | Updates supplied fields, including an optional receipt or replacement tracking labels. |
| `DELETE /expenses/:id` | `expenses.Delete` | Deletes an expense. |

</details>

<details>
<summary><strong>Final Accounts Reports</strong> (4/4)</summary>

[FreeAgent documentation](https://dev.freeagent.com/docs/final_accounts_reports)

| Endpoint | Go SDK | Notes |
| --- | --- | --- |
| `GET /final_accounts_reports` | `finalaccountsreports.List` | Lists all reports with automatic pagination. |
| `GET /final_accounts_reports/:period_ends_on` | `finalaccountsreports.Get` | Fetches a report by period end date. |
| `PUT /final_accounts_reports/:period_ends_on/mark_as_filed` | `finalaccountsreports.SetFilingStatus` | Pass `finalaccountsreports.MarkAsFiled` to record a filing. |
| `PUT /final_accounts_reports/:period_ends_on/mark_as_unfiled` | `finalaccountsreports.SetFilingStatus` | Pass `finalaccountsreports.MarkAsUnfiled` to mark the report as unfiled. |

</details>

<details>
<summary><strong>Hire Purchases</strong> (2/2)</summary>

[FreeAgent documentation](https://dev.freeagent.com/docs/hire_purchases)

| Endpoint | Go SDK | Notes |
| --- | --- | --- |
| `GET /hire_purchases` | `hirepurchases.List` | Lists all hire purchases with automatic pagination. |
| `GET /hire_purchases/:id` | `hirepurchases.Get` | Fetches a hire purchase by ID, including its bill and liability category URLs. |

</details>

<details>
<summary><strong>Income Tax Returns</strong> (6/6)</summary>

[FreeAgent documentation](https://dev.freeagent.com/docs/income_tax_returns)

| Endpoint | Go SDK | Notes |
| --- | --- | --- |
| `GET /users/:user_id/self_assessment_returns` | `tax.ListSelfAssessmentReturns` | Lists the specified user's Self Assessment returns, including payments. |
| `GET /users/:user_id/self_assessment_returns/:period_ends_on` | `tax.GetSelfAssessmentReturn` | Fetches one return for the specified user by period-end date. |
| `PUT /users/:user_id/self_assessment_returns/:period_ends_on/mark_as_filed` | `tax.SetSelfAssessmentFilingStatus` | Pass `tax.MarkAsFiled` to mark the return as filed. |
| `PUT /users/:user_id/self_assessment_returns/:period_ends_on/mark_as_unfiled` | `tax.SetSelfAssessmentFilingStatus` | Pass `tax.MarkAsUnfiled` to mark the return as unfiled. |
| `PUT /users/:user_id/self_assessment_returns/:period_ends_on/payments/:payment_date/mark_as_paid` | `tax.SetSelfAssessmentPaymentStatus` | Pass `tax.MarkAsPaid` to mark the payment identified by its due date as paid. |
| `PUT /users/:user_id/self_assessment_returns/:period_ends_on/payments/:payment_date/mark_as_unpaid` | `tax.SetSelfAssessmentPaymentStatus` | Pass `tax.MarkAsUnpaid` to mark the payment identified by its due date as unpaid. |

</details>

<details>
<summary><strong>Invoices</strong> (18/18)</summary>

[FreeAgent documentation](https://dev.freeagent.com/docs/invoices)

| Endpoint | Go SDK | Notes |
| --- | --- | --- |
| `GET /invoices` | `invoices.List` | Paginates automatically and supports view filters. Does not expose other list parameters. |
| `GET /invoices/:id` | `invoices.Get` | Fetches invoice details and line items by internal invoice ID, not reference. |
| `GET /invoices/:id/pdf` | `invoices.GetPDF` | Fetches an invoice by internal ID and decodes `pdf.content` into raw PDF bytes. |
| `GET /invoices/timeline` | `invoices.GetTimeline` | Returns the company-wide invoice timeline. |
| `GET /invoices/default_additional_text` | `invoices.GetDefaultAdditionalText` | Returns the default text for new invoices or an empty string when unset. |
| `POST /invoices` | `invoices.Create` | Creates a draft with custom line items, tax, discounts and payment preferences, or project billing. |
| `DELETE /invoices/:id` | `invoices.Delete` | Deletes an invoice by ID, not reference. |
| `POST /invoices/:id/duplicate` | `invoices.Duplicate` | Duplicate an invoice. |
| `PUT /invoices/:id` | `invoices.Update` | Update an invoice. |
| `POST /invoices/:id/send_email` | `invoices.SendEmail` | Email an invoice. |
| `PUT /invoices/:id/transitions/mark_as_sent` | `invoices.SetStatus` | Mark invoice as sent. |
| `PUT /invoices/:id/transitions/mark_as_scheduled` | `invoices.SetStatus` | Mark invoice as scheduled. |
| `PUT /invoices/:id/transitions/mark_as_draft` | `invoices.SetStatus` | Mark invoice as draft. |
| `PUT /invoices/:id/transitions/mark_as_cancelled` | `invoices.SetStatus` | Mark invoice as cancelled. |
| `POST /invoices/:id/direct_debit` | `invoices.CollectByDirectDebit` | Take Payment using GoCardless Direct Debit Mandate. |
| `PUT /invoices/:id/transitions/convert_to_credit_note` | `invoices.ConvertToCreditNote` | Convert to credit note. |
| `PUT /invoices/default_additional_text` | `invoices.SetDefaultAdditionalText` | Update default additional text. |
| `DELETE /invoices/default_additional_text` | `invoices.DeleteDefaultAdditionalText` | Delete default additional text. |

</details>

<details>
<summary><strong>Journal Sets</strong> (6/6)</summary>

[FreeAgent documentation](https://dev.freeagent.com/docs/journal_sets)

| Endpoint | Go SDK | Notes |
| --- | --- | --- |
| `GET /journal_sets` | `journalsets.List` | Paginates sets by date range, update timestamp and tag. |
| `GET /journal_sets/:id` | `journalsets.Get` | Fetches a set and its entries by internal ID. |
| `GET /journal_sets/opening_balances` | `journalsets.GetOpeningBalances` | Returns opening entries plus bank and stock balances. |
| `POST /journal_sets` | `journalsets.Create` | Posts a dated, balanced journal set. |
| `PUT /journal_sets/:id` | `journalsets.Update` | Changes set fields or adds, edits and removes entries. |
| `DELETE /journal_sets/:id` | `journalsets.Delete` | Removes a journal set. |

</details>

<details>
<summary><strong>MTD Income Tax Returns</strong> (7/7)</summary>

[FreeAgent documentation](https://dev.freeagent.com/docs/mtd_income_tax_returns)

| Endpoint | Go SDK | Notes |
| --- | --- | --- |
| `GET /users/:user_id/income_tax` | `tax.ListIncomeTaxReturns` | List all Income Tax Returns for a User |
| `GET /users/:user_id/income_tax/mtd` | `tax.ListMTDIncomeTaxReturns` | List MTD Income Tax Returns for a User |
| `GET /users/:user_id/income_tax/mtd/:period_ends_on` | `tax.GetMTDIncomeTaxReturn` | Fetch details for an MTD Income Tax Return |
| `PUT /users/:user_id/income_tax/mtd/:period_ends_on/payments/:payment_date/mark_as_paid` | `tax.SetMTDIncomeTaxPaymentStatus` | Mark an MTD Income Tax Payment as Paid |
| `PUT /users/:user_id/income_tax/mtd/:period_ends_on/payments/:payment_date/mark_as_unpaid` | `tax.SetMTDIncomeTaxPaymentStatus` | Mark an MTD Income Tax Payment as Unpaid |
| `PUT /users/:user_id/income_tax/mtd/:period_ends_on/submissions/update/:update_to_date/mark_as_filed` | `tax.SetMTDIncomeTaxQuarterlyUpdateStatus` | Mark MTD Income Tax Quarterly Updates as Filed |
| `PUT /users/:user_id/income_tax/mtd/:period_ends_on/submissions/update/:update_from_date/mark_as_unfiled` | `tax.SetMTDIncomeTaxQuarterlyUpdateStatus` | Mark MTD Income Tax Quarterly Updates as Unfiled |

</details>

<details>
<summary><strong>Notes</strong> (5/5)</summary>

[FreeAgent documentation](https://dev.freeagent.com/docs/notes)

| Endpoint | Go SDK | Notes |
| --- | --- | --- |
| `GET /notes` | `notes.List` | List all notes for a contact or project |
| `GET /notes/:id` | `notes.Get` | Get a single note |
| `POST /notes` | `notes.Create` | Create a note for a contact or project |
| `PUT /notes/:id` | `notes.Update` | Replaces the note text and returns the updated note. |
| `DELETE /notes/:id` | `notes.Delete` | Delete a note |

</details>

<details>
<summary><strong>OAuth</strong> (2/2)</summary>

[FreeAgent documentation](https://dev.freeagent.com/docs/oauth)

| Endpoint | Go SDK | Notes |
| --- | --- | --- |
| `GET /approve_app` | `freeagent.AuthorizationURL` | Builds the browser URL. The application redirects the user and verifies callback state. |
| `POST /token_endpoint` (authorization code) | `freeagent.ExchangeAuthorizationCode` | Returns tokens to the caller without saving them. |
| `POST /token_endpoint` (refresh token) | Automatic in `Client.DoRequest` | With refresh credentials, refreshes once on `401` and optionally saves tokens via `TokenStore`. |

</details>

<details>
<summary><strong>Payroll</strong> (4/4)</summary>

[FreeAgent documentation](https://dev.freeagent.com/docs/payroll)

| Endpoint | Go SDK | Notes |
| --- | --- | --- |
| `GET /payroll/:year` | `payroll.List` | Returns periods and payments for the UK tax year ending in `year`. |
| `GET /payroll/:year/:period` | `payroll.Get` | Fetches a zero-based period (0–11) including payslips. |
| `PUT /payroll/:year/payments/:payment_date/mark_as_paid` | `payroll.SetPaymentStatus` | Pass `payroll.MarkAsPaid` to mark a payment as paid. |
| `GET /payroll/:year/payments/:payment_date/mark_as_unpaid` | `payroll.SetPaymentStatus` | Pass `payroll.MarkAsUnpaid` to mark a payment as unpaid. This GET changes state. |

</details>

<details>
<summary><strong>Payroll Profiles</strong> (1/1)</summary>

[FreeAgent documentation](https://dev.freeagent.com/docs/payroll_profiles)

| Endpoint | Go SDK | Notes |
| --- | --- | --- |
| `GET /payroll_profiles/:year` | `payrollprofiles.List` | Lists profiles by UK tax year ending year, optionally filtered by numeric user ID. |

</details>

<details>
<summary><strong>Price List Items</strong> (5/5)</summary>

[FreeAgent documentation](https://dev.freeagent.com/docs/price_list_items)

| Endpoint | Go SDK | Notes |
| --- | --- | --- |
| `GET /price_list_items` | `pricelistitems.List` | List all price list items |
| `GET /price_list_items/:id` | `pricelistitems.Get` | Get a single price list item |
| `POST /price_list_items` | `pricelistitems.Create` | Create a price list item |
| `PUT /price_list_items/:id` | `pricelistitems.Update` | Update a price list item |
| `DELETE /price_list_items/:id` | `pricelistitems.Delete` | Delete a price list item (plural path verified in the sandbox; documented singular path returns 404) |

</details>

<details>
<summary><strong>Profit & Loss</strong> (1/1)</summary>

[FreeAgent documentation](https://dev.freeagent.com/docs/profit_and_loss)

| Endpoint | Go SDK | Notes |
| --- | --- | --- |
| `GET /accounting/profit_and_loss/summary` | `accounting.GetProfitAndLossSummary` | Fetches the summary for the current accounting year to date; no filters. |

</details>

<details>
<summary><strong>Projects</strong> (5/5)</summary>

[FreeAgent documentation](https://dev.freeagent.com/docs/projects)

| Endpoint | Go SDK | Notes |
| --- | --- | --- |
| `GET /projects` | `projects.List` | Lists projects by view. |
| `GET /projects/:id` | `projects.Get` | Fetches a project by internal ID, including its contact URL and currency. |
| `POST /projects` | `projects.Create` | Creates a project for a contact and returns the saved project. |
| `PUT /projects/:id` | `projects.Update` | Updates only the supplied fields by internal ID. |
| `DELETE /projects/:id` | `projects.Delete` | Deletes a project. |

</details>

<details>
<summary><strong>Properties</strong> (5/5)</summary>

[FreeAgent documentation](https://dev.freeagent.com/docs/properties)

| Endpoint | Go SDK | Notes |
| --- | --- | --- |
| `GET /properties` | `properties.List` | Paginates properties. Available only to unincorporated landlord companies. |
| `GET /properties/:id` | `properties.Get` | Fetches one property by internal numeric ID. |
| `POST /properties` | `properties.Create` | Creates a property. A Location-only response returns just the URL. |
| `PUT /properties/:id` | `properties.Update` | Updates supplied fields and returns the property. |
| `DELETE /properties/:id` | `properties.Delete` | Deletes a property. |

</details>

<details>
<summary><strong>Recurring Invoices</strong> (2/2)</summary>

[FreeAgent documentation](https://dev.freeagent.com/docs/recurring_invoices)

| Endpoint | Go SDK | Notes |
| --- | --- | --- |
| `GET /recurring_invoices` | `invoices.ListRecurring` | Paginates recurring invoice templates with optional view and contact filters. |
| `GET /recurring_invoices/:id` | `invoices.GetRecurring` | Fetches invoice details and the schedule by internal template ID. |

</details>

<details>
<summary><strong>Sales Tax</strong> (1/1)</summary>

[FreeAgent documentation](https://dev.freeagent.com/docs/sales_tax)

| Endpoint | Go SDK | Notes |
| --- | --- | --- |
| `GET /ec_moss/sales_tax_rates` | `salestax.List` | Lists EC VAT MOSS rates by country and transaction date. |

</details>

<details>
<summary><strong>Sales Tax Periods</strong> (5/5)</summary>

[FreeAgent documentation](https://dev.freeagent.com/docs/sales_tax_periods)

| Endpoint | Go SDK | Notes |
| --- | --- | --- |
| `GET /sales_tax_periods` | `salestaxperiods.List` | List all sales tax periods for a company |
| `GET /sales_tax_periods/:id` | `salestaxperiods.Get` | Get a single sales tax period |
| `POST /sales_tax_periods` | `salestaxperiods.Create` | Create a sales tax period |
| `PUT /sales_tax_periods/:id` | `salestaxperiods.Update` | Update a sales tax period |
| `DELETE /sales_tax_periods/:id` | `salestaxperiods.Delete` | Delete a sales tax period |

</details>

<details>
<summary><strong>Stock Items</strong> (2/2)</summary>

[FreeAgent documentation](https://dev.freeagent.com/docs/stock_items)

| Endpoint | Go SDK | Notes |
| --- | --- | --- |
| `GET /stock_items` | `stockitems.List` | Lists stock items with optional sorting. |
| `GET /stock_items/:id` | `stockitems.Get` | Fetches a stock item by numeric ID. |

</details>

<details>
<summary><strong>Tasks</strong> (5/5)</summary>

[FreeAgent documentation](https://dev.freeagent.com/docs/tasks)

| Endpoint | Go SDK | Notes |
| --- | --- | --- |
| `GET /tasks` | `tasks.List` | Lists tasks with an optional project filter. |
| `GET /tasks/:id` | `tasks.Get` | Fetches one task by internal numeric ID. |
| `POST /tasks?project=:project` | `tasks.Create` | Creates a task under a project using its numeric project ID. |
| `PUT /tasks/:id` | `tasks.Update` | Updates only the supplied fields by task ID. |
| `DELETE /tasks/:id` | `tasks.Delete` | Deletes a task by internal ID. |

</details>

<details>
<summary><strong>Timeslips</strong> (7/7)</summary>

[FreeAgent documentation](https://dev.freeagent.com/docs/timeslips)

| Endpoint | Go SDK | Notes |
| --- | --- | --- |
| `GET /timeslips` | `timeslips.List` | Supports view, user, project, task, and date filters. |
| `GET /timeslips/:id` | `timeslips.Get` | Fetches one time entry by internal numeric ID. |
| `POST /timeslips` | `timeslips.Create` | Creates a time entry. |
| `PUT /timeslips/:id` | `timeslips.Update` | Updates supplied fields and returns the timeslip if present, or a zero value on empty success. |
| `DELETE /timeslips/:id` | `timeslips.Delete` | Deletes a time entry. |
| `POST /timeslips/:id/timer` | `timeslips.StartTimer` | Starts the timer and returns the updated time entry. |
| `DELETE /timeslips/:id/timer` | `timeslips.StopTimer` | Stops the timer and returns the updated time entry. |

</details>

<details>
<summary><strong>Tracking Groups</strong> (2/2)</summary>

[FreeAgent documentation](https://dev.freeagent.com/docs/tracking_groups)

| Endpoint | Go SDK | Notes |
| --- | --- | --- |
| `GET /tracking_groups` | `trackinggroups.List` | Lists groups and labels with ordering and visibility options. |
| `GET /tracking_groups/:id` | `trackinggroups.Get` | Fetches a group by numeric ID, including hidden labels. |

</details>

<details>
<summary><strong>Transactions</strong> (2/2)</summary>

[FreeAgent documentation](https://dev.freeagent.com/docs/transactions)

| Endpoint | Go SDK | Notes |
| --- | --- | --- |
| `GET /accounting/transactions` | `transactions.List` | Paginates accounting entries with optional date and nominal code filters. |
| `GET /accounting/transactions/:id` | `transactions.Get` | Fetches an accounting entry by numeric ID, including foreign currency data when available. |

</details>

<details>
<summary><strong>Trial Balance</strong> (2/2)</summary>

[FreeAgent documentation](https://dev.freeagent.com/docs/trial_balance)

| Endpoint | Go SDK | Notes |
| --- | --- | --- |
| `GET /accounting/trial_balance/summary` | `accounting.GetTrialBalanceSummary` | Fetches account totals with optional `to_date` and `from_date` filters. |
| `GET /accounting/trial_balance/summary/opening_balances` | `accounting.GetTrialBalanceOpeningBalances` | Paginates opening trial balance entries. |

</details>

<details>
<summary><strong>Users</strong> (7/7)</summary>

[FreeAgent documentation](https://dev.freeagent.com/docs/users)

| Endpoint | Go SDK | Notes |
| --- | --- | --- |
| `GET /users` | `users.List` | Lists users in the default view. |
| `GET /users/:id` | `users.Get` | Fetches one user by internal numeric ID. |
| `GET /users/me` | `users.GetCurrent` | Fetches the authenticated user's profile. |
| `POST /users` | `users.Create` | Creates a user with optional invitation and access settings. |
| `PUT /users/:id` | `users.Update` | Updates selected fields by numeric user ID. |
| `PUT /users/me` | `users.UpdateCurrent` | Updates the authenticated profile without an ID lookup. |
| `DELETE /users/:id` | `users.Delete` | Deletes a user by internal ID. |

</details>

<details>
<summary><strong>VAT Returns</strong> (6/6)</summary>

[FreeAgent documentation](https://dev.freeagent.com/docs/vat_returns)

| Endpoint | Go SDK | Notes |
| --- | --- | --- |
| `GET /vat_returns` | `tax.ListVATReturns` | Lists VAT return summaries, including filing and payment or refund details. |
| `GET /vat_returns/:period_ends_on` | `tax.GetVATReturn` | Fetches a single VAT return by period-end date, including its breakdown when available. |
| `PUT /vat_returns/:period_ends_on/mark_as_filed` | `tax.SetVATFilingStatus` | Pass `tax.MarkAsFiled` to mark the return as filed. |
| `PUT /vat_returns/:period_ends_on/mark_as_unfiled` | `tax.SetVATFilingStatus` | Pass `tax.MarkAsUnfiled` to mark the return as unfiled. |
| `PUT /vat_returns/:period_ends_on/payments/:payment_date/mark_as_paid` | `tax.SetVATPaymentStatus` | Pass `tax.MarkAsPaid` to mark the payment identified by its due date as paid. |
| `PUT /vat_returns/:period_ends_on/payments/:payment_date/mark_as_unpaid` | `tax.SetVATPaymentStatus` | Pass `tax.MarkAsUnpaid` to mark the payment identified by its due date as unpaid. |

</details>

## Partially completed

No partially completed areas.

## Out of scope

| API | Endpoint | Operation |
| --- | --- | --- |
| [Accountancy Practice API](https://dev.freeagent.com/docs/accountancy_practice_api) | `GET /clients` | List clients |
| [Accountancy Practice API](https://dev.freeagent.com/docs/accountancy_practice_api) | `GET /account_managers` | List account managers |
| [Accountancy Practice API](https://dev.freeagent.com/docs/accountancy_practice_api) | `GET /account_managers/:id` | Get details of a single account manager |
| [Accountancy Practice API](https://dev.freeagent.com/docs/accountancy_practice_api) | `GET /account_managers/me` | Get details of the current account manager |
| [Accountancy Practice API](https://dev.freeagent.com/docs/accountancy_practice_api) | `GET /practice` | Get details of accountancy practice |
| [Bank Accounts](https://dev.freeagent.com/docs/bank_accounts) | `POST /bank_accounts` | Create a bank account |
| [Bank Accounts](https://dev.freeagent.com/docs/bank_accounts) | `PUT /bank_accounts/:id` | Update a bank account |
| [Bank Accounts](https://dev.freeagent.com/docs/bank_accounts) | `DELETE /bank_accounts/:id` | Delete a bank account |

## Not done

No outstanding in-scope endpoints.

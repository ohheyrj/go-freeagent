# Changelog

## [1.0.0](https://github.com/ohheyrj/go-freeagent/compare/v0.13.0...v1.0.0) (2027-01-02)


### ⚠ BREAKING CHANGES

* handle sandbox response formats and add read-only integration tests ([#81](https://github.com/ohheyrj/go-freeagent/issues/81))
* standardise resource URLs, ID helpers and update contracts ([#80](https://github.com/ohheyrj/go-freeagent/issues/80))
* remove bank account deletion and define SDK coverage scope ([#56](https://github.com/ohheyrj/go-freeagent/issues/56))

### Features

* add account locks support ([#54](https://github.com/ohheyrj/go-freeagent/issues/54)) ([5a77dd4](https://github.com/ohheyrj/go-freeagent/commit/5a77dd4d315c7e26d6bb971350d6a550e2b740f1))
* add bank feeds support ([#57](https://github.com/ohheyrj/go-freeagent/issues/57)) ([2ac0fa8](https://github.com/ohheyrj/go-freeagent/commit/2ac0fa85f3084cbd98351e94948ec970ad40dddc))
* add capital assets and capital asset types support ([#58](https://github.com/ohheyrj/go-freeagent/issues/58)) ([9c2ab30](https://github.com/ohheyrj/go-freeagent/commit/9c2ab30c2dc233fd623c91603a2ce3130daaa505))
* add category creation and update support ([#61](https://github.com/ohheyrj/go-freeagent/issues/61)) ([7865a8e](https://github.com/ohheyrj/go-freeagent/commit/7865a8e0299801b6bfca780f32b2a4ce3be4c76d))
* add CIS, estimates and properties support ([#67](https://github.com/ohheyrj/go-freeagent/issues/67)) ([5da38ed](https://github.com/ohheyrj/go-freeagent/commit/5da38ed0174eddf8f8a7e07d219525956a2139f5))
* add contact creation and update support ([#62](https://github.com/ohheyrj/go-freeagent/issues/62)) ([dfc4ba4](https://github.com/ohheyrj/go-freeagent/commit/dfc4ba444c03400c0ffe60a2a21318aef5bd6542))
* add Corporation Tax filing and payment status updates ([#63](https://github.com/ohheyrj/go-freeagent/issues/63)) ([5bb6fd4](https://github.com/ohheyrj/go-freeagent/commit/5bb6fd4a389ca36cbd0223e179af71c328bd78a0))
* add expense update support ([#66](https://github.com/ohheyrj/go-freeagent/issues/66)) ([ac90df8](https://github.com/ohheyrj/go-freeagent/commit/ac90df8dbb781074cc48ca8e8de45f209ac17e92))
* add final accounts reports and filing status updates ([#73](https://github.com/ohheyrj/go-freeagent/issues/73)) ([243e7f7](https://github.com/ohheyrj/go-freeagent/commit/243e7f70a64b2c78907bea0705ef8f3117353602))
* add historical cashflow summaries ([#59](https://github.com/ohheyrj/go-freeagent/issues/59)) ([d146ce8](https://github.com/ohheyrj/go-freeagent/commit/d146ce8cb3e71ac01ef49818197c01b388089bc3))
* add project creation and partial updates ([197ad2c](https://github.com/ohheyrj/go-freeagent/commit/197ad2cebd1f9b8237ac5ab69f7f16f867497605))
* add resource writes, timeslip timers, bank statement uploads and OAuth URLs ([e0257e3](https://github.com/ohheyrj/go-freeagent/commit/e0257e38bcdad0f4e13db0dd50e5d0fd203e143f))
* add Self Assessment filing and payment status updates ([#64](https://github.com/ohheyrj/go-freeagent/issues/64)) ([71aa8e0](https://github.com/ohheyrj/go-freeagent/commit/71aa8e0193706179e3b32220b083b94e3729e05e))
* add stock items, tracking groups and accounting transactions ([#75](https://github.com/ohheyrj/go-freeagent/issues/75)) ([f8c89a1](https://github.com/ohheyrj/go-freeagent/commit/f8c89a120e5eb29785c2a432a5b8de77dc4d557d))
* add task creation and partial updates ([7114d8f](https://github.com/ohheyrj/go-freeagent/commit/7114d8f5c704ac49504ea2223b403a506faf15e1))
* add timeslip timer start and stop operations ([913a2a5](https://github.com/ohheyrj/go-freeagent/commit/913a2a5932e2a5dd1b61c8833402ce2f54318d3c))
* add user creation and updates by ID or current profile ([e1418eb](https://github.com/ohheyrj/go-freeagent/commit/e1418ebbf1bf17b1616a752cf48ef4869159452a))
* add VAT filing and payment status updates ([#65](https://github.com/ohheyrj/go-freeagent/issues/65)) ([56053e7](https://github.com/ohheyrj/go-freeagent/commit/56053e7d49f68ddedb273687df65da2b376c302c))
* build OAuth authorization URLs for browser approval ([b63dc52](https://github.com/ohheyrj/go-freeagent/commit/b63dc5205e5aec7317736954c4961c338d540558))
* complete credit note endpoint support ([#69](https://github.com/ohheyrj/go-freeagent/issues/69)) ([e175a79](https://github.com/ohheyrj/go-freeagent/commit/e175a79f0e6c85c35f3e44832152f6dbd8843368))
* complete invoice endpoint support ([#68](https://github.com/ohheyrj/go-freeagent/issues/68)) ([a3f7385](https://github.com/ohheyrj/go-freeagent/commit/a3f738559241a81f9fe32718e7ec6bdc725f574c))
* complete SDK coverage for the remaining 27 in-scope endpoints ([#77](https://github.com/ohheyrj/go-freeagent/issues/77)) ([d8df2e9](https://github.com/ohheyrj/go-freeagent/commit/d8df2e9e57925eea720a19b894c66f169f6bd202))
* list and retrieve hire purchases ([#74](https://github.com/ohheyrj/go-freeagent/issues/74)) ([e79abe8](https://github.com/ohheyrj/go-freeagent/commit/e79abe86d24129bfe2bbaaace3652c92044d140f))
* list payroll profiles and EC VAT MOSS sales tax rates ([#76](https://github.com/ohheyrj/go-freeagent/issues/76)) ([464c533](https://github.com/ohheyrj/go-freeagent/commit/464c533ec980c0c4cc3848ff3b855e97a8265367))
* list verified sender email addresses ([89cf482](https://github.com/ohheyrj/go-freeagent/commit/89cf48212ae779d6d8a6ccb0ca87feec6b9ff2fd))
* list verified sender email addresses ([adbbacf](https://github.com/ohheyrj/go-freeagent/commit/adbbacfbff27a35c7bf9b932b19b5621323a6ff3))
* upload bank statements as transactions or multipart files ([554cc6e](https://github.com/ohheyrj/go-freeagent/commit/554cc6e6f8825f8c0feb0742c4be9ae16f18e258))


### Bug Fixes

* correct price list item deletion and add disposable sandbox write tests ([#82](https://github.com/ohheyrj/go-freeagent/issues/82)) ([2d052ea](https://github.com/ohheyrj/go-freeagent/commit/2d052ea12e12dd730ee47c6c287e33a4a5463ceb))
* handle pagination filters, refreshed credentials and relative Location headers ([#79](https://github.com/ohheyrj/go-freeagent/issues/79)) ([0d3983f](https://github.com/ohheyrj/go-freeagent/commit/0d3983f7242635b49e4225bcf47b852dd21ffb56))
* handle sandbox response formats and add read-only integration tests ([#81](https://github.com/ohheyrj/go-freeagent/issues/81)) ([fcfc217](https://github.com/ohheyrj/go-freeagent/commit/fcfc217626dc4b6310d740a5803af26a416f55dc))
* validate financial fields and reject conflicting line-item updates ([#78](https://github.com/ohheyrj/go-freeagent/issues/78)) ([fde8a65](https://github.com/ohheyrj/go-freeagent/commit/fde8a65876e78c0663bd89ccfdb9500b04dfee5d))


### Code Refactoring

* remove bank account deletion and define SDK coverage scope ([#56](https://github.com/ohheyrj/go-freeagent/issues/56)) ([5680490](https://github.com/ohheyrj/go-freeagent/commit/568049061d11d06d2184de5b2bfc249141d91a0b))
* standardise resource URLs, ID helpers and update contracts ([#80](https://github.com/ohheyrj/go-freeagent/issues/80)) ([7539e41](https://github.com/ohheyrj/go-freeagent/commit/7539e418e076afbfe9ce774683fd2a532611178b))

## [0.13.0](https://github.com/ohheyrj/go-freeagent/compare/v0.12.0...v0.13.0) (2026-12-24)


### ⚠ BREAKING CHANGES

* rename Go module to github.com/ohheyrj/go-freeagent ([#50](https://github.com/ohheyrj/go-freeagent/issues/50))

### Features

* add bills package with CRUD operations and nested line items ([#44](https://github.com/ohheyrj/go-freeagent/issues/44)) ([f6836da](https://github.com/ohheyrj/go-freeagent/commit/f6836da3ea5b43593a8b431a4f50b6d05cb26ef4))
* add delete support across resource packages ([#51](https://github.com/ohheyrj/go-freeagent/issues/51)) ([3ea165c](https://github.com/ohheyrj/go-freeagent/commit/3ea165ca7a134c9437131b5d622a7b0aaf79f725))
* add journal sets and opening balances support ([#48](https://github.com/ohheyrj/go-freeagent/issues/48)) ([6b34932](https://github.com/ohheyrj/go-freeagent/commit/6b34932b454c2cec2962cdcf2b60df8580477c62))
* add missing GET operations across resource packages ([#52](https://github.com/ohheyrj/go-freeagent/issues/52)) ([31950cf](https://github.com/ohheyrj/go-freeagent/commit/31950cf238b294ad6e035a537d6a7e7078933bed))
* add recurring invoice listing and retrieval ([#45](https://github.com/ohheyrj/go-freeagent/issues/45)) ([aba4260](https://github.com/ohheyrj/go-freeagent/commit/aba42601e5415772f87ef903efe5437ce76d69c0))
* add UK payroll support and shared date validation ([#47](https://github.com/ohheyrj/go-freeagent/issues/47)) ([443baa8](https://github.com/ohheyrj/go-freeagent/commit/443baa80341e5e21ff1c2692bccff9c6486d715a))


### Code Refactoring

* rename Go module to github.com/ohheyrj/go-freeagent ([#50](https://github.com/ohheyrj/go-freeagent/issues/50)) ([014ce5e](https://github.com/ohheyrj/go-freeagent/commit/014ce5e2d593c7f110d3ba6cfa376845c3827f76))

## [0.12.0](https://github.com/ohheyrj/go-freeagent/compare/v0.11.0...v0.12.0) (2026-12-20)


### ⚠ BREAKING CHANGES

* standardise resource types and invoice creation
* Pass context.Context first to resource operations, DoRequest, APIRequest, Paginate and ExchangeAuthorizationCode. Update token stores to implement Save(context.Context, freeagent.Tokens) error.
* Client credential fields are no longer exported. Supply credentials through Config and retrieve tokens using Client.Tokens().
* introduce explicit client configuration and consumer-managed authentication
* extract invoices into dedicated package
* extract expenses into dedicated package
* extract timeslips into dedicated package
* extract tasks into dedicated package
* extract projects into dedicated package
* extract attachments into dedicated package
* extract categories into dedicated package
* extract contacts into dedicated package
* extract company into dedicated package
* extract users into dedicated package
* extract tax returns into dedicated package
* extract accounting reports into dedicated package
* extract bank resources into dedicated package
* move shared FreeAgent client to module root
* remove CLI following migration to separate repository

### Bug Fixes

* harden pagination against invalid and excessive response counts ([ec5ed59](https://github.com/ohheyrj/go-freeagent/commit/ec5ed5936db924d7b2331a51b918c9392b0daaf3))
* limit token refresh to one retry per API request ([ef618f2](https://github.com/ohheyrj/go-freeagent/commit/ef618f29ecac088f0a253c2f0515c5e98e1c0dc9))
* standardise resource creation response handling ([2660e19](https://github.com/ohheyrj/go-freeagent/commit/2660e19db2b6a55085f2af1f7be7e15350707f62))
* validate resource IDs and reject incomplete API responses ([48c4f70](https://github.com/ohheyrj/go-freeagent/commit/48c4f70e95445fa7068d48976be47011a86f33c1))


### Code Refactoring

* add context support across the FreeAgent SDK ([79905da](https://github.com/ohheyrj/go-freeagent/commit/79905da38ea0c063e88439b8408cda4df313b7af))
* extract accounting reports into dedicated package ([958a93d](https://github.com/ohheyrj/go-freeagent/commit/958a93df9389dffae7613b2343c3352ce9060095))
* extract attachments into dedicated package ([ee249be](https://github.com/ohheyrj/go-freeagent/commit/ee249bec39d0e5d5c5ede9fc91d0e2c36ea00e4b))
* extract bank resources into dedicated package ([7cb66f9](https://github.com/ohheyrj/go-freeagent/commit/7cb66f976480e594d98b396f1c12e89d1b1b0dfa))
* extract categories into dedicated package ([79982db](https://github.com/ohheyrj/go-freeagent/commit/79982dba5df417c13b5f4549f288632cdada226f))
* extract company into dedicated package ([6392bf5](https://github.com/ohheyrj/go-freeagent/commit/6392bf5751c17d85d735382d3249a6494f4966d2))
* extract contacts into dedicated package ([84a6396](https://github.com/ohheyrj/go-freeagent/commit/84a63961e721bf3010e7cc3a2f86d290262b34e7))
* extract expenses into dedicated package ([85fb481](https://github.com/ohheyrj/go-freeagent/commit/85fb48115c3cf4ff9f7e9d11654134e3fc9cdd5e))
* extract invoices into dedicated package ([31d4017](https://github.com/ohheyrj/go-freeagent/commit/31d4017c4b2de4f262fbe3899210a607d5cc0315))
* extract projects into dedicated package ([a426a0f](https://github.com/ohheyrj/go-freeagent/commit/a426a0fe5f8936e98822c39a760630301952881c))
* extract tasks into dedicated package ([0d12988](https://github.com/ohheyrj/go-freeagent/commit/0d12988965dda7b1ab65cdffcf680217441402ce))
* extract tax returns into dedicated package ([c3bdb0e](https://github.com/ohheyrj/go-freeagent/commit/c3bdb0e030eaa923a23d2665f7dffd537cd6de66))
* extract timeslips into dedicated package ([ca79e0d](https://github.com/ohheyrj/go-freeagent/commit/ca79e0d5b3081c8fb5e6554e8f4d43829613bce5))
* extract users into dedicated package ([a996e98](https://github.com/ohheyrj/go-freeagent/commit/a996e985a94dfa4a048dbb122c6f824c0a01a855))
* harden HTTP requests and encapsulate client credentials ([e003ef4](https://github.com/ohheyrj/go-freeagent/commit/e003ef4902c0568bd8bcfebeab905a37ed46c752))
* introduce explicit client configuration and consumer-managed authentication ([ff169d8](https://github.com/ohheyrj/go-freeagent/commit/ff169d8d0884da5ee33fea92d2fd6f29f92e5c31))
* move shared FreeAgent client to module root ([7ba8e99](https://github.com/ohheyrj/go-freeagent/commit/7ba8e997b48bd6e22e102fb87804a461170c892c))
* remove CLI following migration to separate repository ([740eedc](https://github.com/ohheyrj/go-freeagent/commit/740eedc5b1e8c02777969ca3ddbb950b5f80d1df))
* standardise resource types and invoice creation ([e1ad050](https://github.com/ohheyrj/go-freeagent/commit/e1ad0504af0aeef4787989cb1ab93117b3425d8e))

## [0.11.0](https://github.com/ohheyrj/go-freeagent/compare/v0.10.1...v0.11.0) (2026-12-17)


### Features

* **sdk:** add bank transaction explanation retrieval and expand response model ([#34](https://github.com/ohheyrj/go-freeagent/issues/34)) ([da103fc](https://github.com/ohheyrj/go-freeagent/commit/da103fcdf66b386d1f4ffaac7c77e35c297fbf86))
* **sdk:** add support for listing, retrieving and creating expenses ([#37](https://github.com/ohheyrj/go-freeagent/issues/37)) ([34cbb17](https://github.com/ohheyrj/go-freeagent/commit/34cbb17658a5684749c7e7783008897fd3bab19d))
* **sdk:** download attachment content with a 20 MiB size limit ([#36](https://github.com/ohheyrj/go-freeagent/issues/36)) ([9975f93](https://github.com/ohheyrj/go-freeagent/commit/9975f93a9ebcd5159e86d37a9dd2cea7435bb346))
* **sdk:** retrieve invoice PDFs as raw bytes ([#39](https://github.com/ohheyrj/go-freeagent/issues/39)) ([dbd3cde](https://github.com/ohheyrj/go-freeagent/commit/dbd3cde1d73b9b0f9aad9f8cf1ba2b6d9af6a20c))
* **sdk:** support custom invoice line items and expanded draft invoice creation ([#38](https://github.com/ohheyrj/go-freeagent/issues/38)) ([3dc3dd7](https://github.com/ohheyrj/go-freeagent/commit/3dc3dd73251a5ad4150c7463e94dd7bf04acb721))

## [0.10.1](https://github.com/ohheyrj/go-freeagent/compare/v0.10.0...v0.10.1) (2026-12-16)


### Bug Fixes

* accept numeric company IDs while preserving the string field ([#32](https://github.com/ohheyrj/go-freeagent/issues/32)) ([2c9a5ba](https://github.com/ohheyrj/go-freeagent/commit/2c9a5ba0537cd6ad1f7a5d4c865200e64860e0ed))
* paginate trial balance summaries ([#31](https://github.com/ohheyrj/go-freeagent/issues/31)) ([0fcc2fb](https://github.com/ohheyrj/go-freeagent/commit/0fcc2fbc0b62609cc292fa3a1e0615331b12d2d4))

## [0.10.0](https://github.com/ohheyrj/go-freeagent/compare/v0.9.0...v0.10.0) (2026-12-15)


### Features

* added various read only accounting calls ([#29](https://github.com/ohheyrj/go-freeagent/issues/29)) ([91f4956](https://github.com/ohheyrj/go-freeagent/commit/91f4956699fc7ec96049d2f6eb68ebb98a5ee0f1))
* **freeagent:** add balance sheet API client implementation ([91f4956](https://github.com/ohheyrj/go-freeagent/commit/91f4956699fc7ec96049d2f6eb68ebb98a5ee0f1))
* **freeagent:** add company information and tax timeline API client ([91f4956](https://github.com/ohheyrj/go-freeagent/commit/91f4956699fc7ec96049d2f6eb68ebb98a5ee0f1))
* **profit_loss.go:** add profit and loss summary retrieval from ([91f4956](https://github.com/ohheyrj/go-freeagent/commit/91f4956699fc7ec96049d2f6eb68ebb98a5ee0f1))
* **trial_balance.go:** add trial balance summary retrieval with ([91f4956](https://github.com/ohheyrj/go-freeagent/commit/91f4956699fc7ec96049d2f6eb68ebb98a5ee0f1))

## [0.9.0](https://github.com/ohheyrj/go-freeagent/compare/v0.8.0...v0.9.0) (2026-12-14)


### Features

* add UpdateBankTransactionExplanation and DeleteBankTransactionExplanation methods ([#23](https://github.com/ohheyrj/go-freeagent/issues/23)) ([d679e33](https://github.com/ohheyrj/go-freeagent/commit/d679e33dfdcb9a036b4c03d127a9af08e99fc142))
* added corporation tax return get and list ([#27](https://github.com/ohheyrj/go-freeagent/issues/27)) ([3e495f7](https://github.com/ohheyrj/go-freeagent/commit/3e495f7972e8d1b1703f86fa16a3f1b42d794f2b))
* added self assessment list and get. ([#28](https://github.com/ohheyrj/go-freeagent/issues/28)) ([60ceb4a](https://github.com/ohheyrj/go-freeagent/commit/60ceb4a7b2c284b42c50239d870905b0aeb7ac30))
* added vat return listing and retrival ([#26](https://github.com/ohheyrj/go-freeagent/issues/26)) ([7861af3](https://github.com/ohheyrj/go-freeagent/commit/7861af3711f2c9e705192bf194a621dccb3cfc07))
* **sdk:** add attachment lookup and bank explanation attachment management ([#25](https://github.com/ohheyrj/go-freeagent/issues/25)) ([507b72a](https://github.com/ohheyrj/go-freeagent/commit/507b72a8657bc0a77faea8293e64670226c06afd))

## [0.8.0](https://github.com/ohheyrj/go-freeagent/compare/v0.7.0...v0.8.0) (2026-12-12)


### Features

* **bank_transactions:** add Explanations field to BankTransaction struct to support transaction explanations with review status from API response ([#21](https://github.com/ohheyrj/go-freeagent/issues/21)) ([f4666e6](https://github.com/ohheyrj/go-freeagent/commit/f4666e6474f718e39477d3c49b0261ee37cc5483))

## [0.7.0](https://github.com/ohheyrj/go-freeagent/compare/v0.6.0...v0.7.0) (2026-12-11)


### Features

* **cli:** show bank explanation details and review status ([#20](https://github.com/ohheyrj/go-freeagent/issues/20)) ([53bef12](https://github.com/ohheyrj/go-freeagent/commit/53bef12f3c51c12b94355825905be9c4bea4fc83))
* **sdk:** add read-only contacts support ([#18](https://github.com/ohheyrj/go-freeagent/issues/18)) ([8d0800e](https://github.com/ohheyrj/go-freeagent/commit/8d0800e53a3f1362b61364d8c86648556488642c)), closes [#17](https://github.com/ohheyrj/go-freeagent/issues/17)

## [0.6.0](https://github.com/ohheyrj/go-freeagent/compare/v0.5.0...v0.6.0) (2026-12-10)


### Features

* added categories to SDK and CLI for listing ([#11](https://github.com/ohheyrj/go-freeagent/issues/11)) ([131b824](https://github.com/ohheyrj/go-freeagent/commit/131b8247af7af69125a00a4485307db1860660b0))
* **cmd/bank_accounts:** add explanation-attachments command to list ([acf0aca](https://github.com/ohheyrj/go-freeagent/commit/acf0aca30b7e964357c2e4675040ed35d6d02362))
* **cmd/bank_accounts:** add explanations command to list transaction ([acf0aca](https://github.com/ohheyrj/go-freeagent/commit/acf0aca30b7e964357c2e4675040ed35d6d02362))
* create bank transaction explanations ([#15](https://github.com/ohheyrj/go-freeagent/issues/15)) ([ae41e81](https://github.com/ohheyrj/go-freeagent/commit/ae41e8175564755832903f431359c03e695a64ba))
* fetch transaction details when creating explanations ([#16](https://github.com/ohheyrj/go-freeagent/issues/16)) ([2bca5df](https://github.com/ohheyrj/go-freeagent/commit/2bca5df828d1631da5e556690a40b91cb91c652b))
* **freeagent:** add bank transaction explanations API support ([acf0aca](https://github.com/ohheyrj/go-freeagent/commit/acf0aca30b7e964357c2e4675040ed35d6d02362))
* **freeagent:** add bank transaction explanations API support ([#13](https://github.com/ohheyrj/go-freeagent/issues/13)) ([acf0aca](https://github.com/ohheyrj/go-freeagent/commit/acf0aca30b7e964357c2e4675040ed35d6d02362))

## [0.5.0](https://github.com/ohheyrj/go-freeagent/compare/v0.4.0...v0.5.0) (2026-12-08)


### Features

* **.goreleaser.yml:** add project name and improve release config ([e3fb2e2](https://github.com/ohheyrj/go-freeagent/commit/e3fb2e21cad54609a94d65a1555f1d58cd352f78))
* **.release-please-manifest.json:** add release version manifest ([e3fb2e2](https://github.com/ohheyrj/go-freeagent/commit/e3fb2e21cad54609a94d65a1555f1d58cd352f78))
* add invoice management API client for FreeAgent ([e3fb2e2](https://github.com/ohheyrj/go-freeagent/commit/e3fb2e21cad54609a94d65a1555f1d58cd352f78))
* add invoice management API client for FreeAgent ([#9](https://github.com/ohheyrj/go-freeagent/issues/9)) ([e3fb2e2](https://github.com/ohheyrj/go-freeagent/commit/e3fb2e21cad54609a94d65a1555f1d58cd352f78))
* **cmd/invoices/list.go:** add invoice list command with view filters ([e3fb2e2](https://github.com/ohheyrj/go-freeagent/commit/e3fb2e21cad54609a94d65a1555f1d58cd352f78))

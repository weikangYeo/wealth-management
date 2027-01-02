# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project overview

A personal wealth-management app tracking Gold, Stocks, and Unit Trust Funds. Backend is Go (Gin + MySQL), frontend is
Angular + Material + Tailwind. A separate scraper binary pulls prices/dividends/NAV from external sources (Bursa, KLSE
Screener, fund houses) using chromedp (headless Chrome) since some sources have bot detection.

## Commands

### First-time setup

- Start MySQL: `cd devops && docker-compose up` (exposes MySQL on `localhost:3307`, db name `wealth_management`)
- Create `backend/.env` with:
  ```
  DBUSER=<db username>
  DBPASS=<db password>
  ```
- DB schema migrations run automatically on server startup (`golang-migrate`, files in `devops/database/migrations`).
  There is no separate migrate CLI invocation in this repo — just start the server.

### Backend (`cd backend` first — required, since the module uses `internal/`)

- Run web server: `go run cmd/server/main.go` (port 8080; runs DB migrations on boot)
- Run scraper: `go run cmd/scraper/main.go` (does NOT run migrations; runs `gold.ScrapeGoldPrice`,
  `stock.ScrapeStockLastDonePrice`, then `fund.ScrapeFundNavAndIncomeDist`)
- Build: `go build ./...`
- Test: `go test ./...` (some tests hit live sites, e.g. `scrape-utils_test.go`'s `TestGetHtmlStringFromUrlViaChrome`;
  run a single one with `go test ./internal/fund/... -run TestName`)
- Vet/format: `go vet ./...`, `gofmt -l .`

### Frontend (`cd frontend` first)

- Dev server: `npm start` (`ng serve`)
- Build: `npm run build`
- Test: `npm test` (`ng test`, via vitest)

### Run everything

- `./start-all.sh` — brings up docker DB, then runs `ng serve` and the Go server together, tears both down on Ctrl+C.
- `start-scraper.sh` — brings up docker DB, then runs the scraper binary.

## Architecture

### Backend: package-by-feature

```
backend/
  cmd/
    server/main.go     # Gin HTTP API entry point; runs DB migrations, sets up CORS for http://localhost:4200
    scraper/main.go     # standalone scraper entry point (no HTTP server, no migrations)
  internal/
    fund/               # feature: Unit Trust Funds
    gold/                # feature: Gold holdings
    stock/               # feature: Stock holdings
    admin/               # health/ping route
    platform/            # shared infra, not feature-specific
      database/          # MySQL connection + migration runner
      config/             # .env loading via godotenv
      decimal/             # apd.Decimal parsing helpers (money uses cockroachdb/apd, not float)
      scrape/              # chromedp-based HTML fetch helper shared by scrapers
```

Each feature package (`fund`, `gold`, `stock`) follows the same internal shape: `model.go` (structs), `repository.go`
(raw SQL against `*sql.DB`), `handler.go` (Gin handlers), `route.go`/`routes.go` (registers routes on the shared
`*gin.Engine`), `scraper.go` (feature-specific scraping/business logic). Routes are wired centrally in
`internal/app/routes.go`.

Money/quantity values use `github.com/cockroachdb/apd/v3` (arbitrary-precision decimal) throughout models and
calculations — never plain `float64` for prices/units/amounts.

**`apd` footgun**: `Decimal.Set*` methods (`SetFloat64`, `SetString`, etc.) mutate the receiver *in place* and return
that same pointer — they don't allocate a new one. Never declare a `*apd.Decimal` once outside a loop and reuse it via
`Set*` each iteration when building a slice of results: every element ends up aliasing the *same* object, silently
frozen at the last iteration's value once the loop ends. (This exact bug existed in `aham.go`'s
`FetchIncomeDistribution` — every `DistributionResult.SenPerUnit` pointed at one shared `Decimal`, so every historical
distribution silently used the most recent one's rate. Fixed by allocating fresh per iteration.)

### Fund scraping: provider strategy pattern

`internal/fund/provider/provider.go` defines the `FundDataProvider` interface (`FetchNavByDate`,
`FetchIncomeDistribution`), both taking a `FundRef{Name, ScrapeParamValue}` rather than a bare fund code. Not every
provider uses every field — AHAM and Principal only need `ScrapeParamValue` (a `pf_code` query value / URL path
fragment that addresses the fund directly); TA needs `Name` too, since its NAV source is a shared listing of ~500
funds across multiple fund houses that has to be matched by display name rather than a direct per-fund address.
`ScrapeParamValue` is stored on `fund_info.scrape_param_value`, independent of `fund_code` (the stable, human-chosen
business identifier used for routing/display/FK — never repurposed as a scrape parameter) and `fsm_url` (the
Fund Supermarket display link, unrelated to scraping).

Each fund house gets its own implementation under `internal/fund/provider/`, and the three so far are genuinely
different shapes — not a template to copy mechanically:
- `aham.go` — a single JSON API, keyed by `pf_code`.
- `principal.go` — server-rendered HTML, scraped with `goquery`.
- `ta.go` — HTML (via `goquery`) for NAV, but income distribution requires downloading a PDF fact sheet and shelling
  out to the external `pdftotext` binary (see Notes) to get parseable text, since PDF layout varies enough between
  fund fact sheets that a pure-Go PDF text library wasn't reliable.

`fund.ScrapeFundNavAndIncomeDist` (in `internal/fund/scraper.go`) looks up the right provider by the fund's `Provider`
column and:

1. fetches latest NAV and inserts into price history,
2. fetches income distributions since the last processed date,
3. computes reinvested units (dividend payout ÷ NAV on payment date) and inserts a `REINVESTED` transaction per
   distribution.

This is incremental — it assumes prior transactions were computed correctly and only pulls/computes forward from the
last known state (see `getIncomeDistPullStartDate`). When adding a new fund house provider, implement
`FundDataProvider`, register it in the `scraperByProvider` map in `scraper.go` — and if the interface itself no longer
fits (as happened going from AHAM/Principal to TA), update this section along with it, not just the map registration.

In practice, this means dividend payout (`rate × totalUnitToDate`, see `getTotalUnitToDate` in `repository.go`) is
only as correct as the fund's full `BUY`/`SELL` history — a duplicate or fee-incomplete manually-entered `BUY` row for
that `fund_code` silently inflates every subsequent `REINVESTED` row computed from it. If a fund's reinvested amounts
look systematically off by a clean multiple (e.g. ~2×) against an external statement, check for duplicate/incomplete
rows in `fund_txn` before suspecting the provider's scraping logic.

### Fund transaction amounts: netInvestmentAmount vs totalAmount

`Txn` (`internal/fund/model.go`) has two derived money fields that are easy to conflate:

- `netInvestmentAmount` — value of the units transacted, always `unit × unitPrice`. Represents "how much of this
  actually became fund units," regardless of transaction type.
- `totalAmount` — actual cash that moved for the transaction: `netInvestmentAmount + salesCharge` on `BUY` (a fee is
  paid on top), `netInvestmentAmount − salesCharge` on `SELL` (a redemption fee reduces proceeds), or `0` on
  `REINVESTED` (a dividend reinvestment has no fresh cash in/out — the "cash" is the fund's own distribution,
  redirected into more units).

Both are computed together in `Txn.CalculateTxnTotals`, which branches on `TxnType`. `REINVESTED` transactions built
directly in `scraper.go` (not via the handler) set both fields inline rather than calling `CalculateTxnTotals`, so keep
the two in sync if the formula changes. `netInvestmentAmount` is what feeds "avg unit price" style calculations
(unaffected by fees); `totalAmount` is what feeds "cash invested" calculations (excludes reinvestment).

Stock's `Txn.TotalAmount` (`internal/stock/model.go`, `CalculateStockTxnTotalAmount`) follows the same "cash that
moved" meaning: `unit × unitPrice + brokerFee` on `BUY`, `− brokerFee` on `SELL`. Stock has no separate fee-exclusive
field.

### Stock aggregates: computed on read

Per-stock figures (units held, average price, realized gain, total dividend) are not stored. They are recomputed on
every request by pure functions in `internal/stock/overview.go`: `computePosition` replays a stock's transactions in
date order (stable sort, so same-day rows keep DB order) using the average-cost method, where a `SELL` removes
`cost × soldUnits / unitsHeld` from cost and realized gain = net proceeds − that removed cost. `computeOverview` builds
the `Overview` response from the position plus dividends. Transactions are entered and edited by hand, so a stored
aggregate would go stale; compute-on-read keeps it correct for free.

The loading lives in `internal/stock/service.go` (`Service`), not the handler. `GetOverviews(now)` (for `GET /stocks`)
loads all stocks, all transactions, all dividends and all latest prices with one query each, groups them by
`StockName` in Go, then calls `computeOverview` per stock. Don't add per-stock queries inside that loop (N+1).
`GetOverview(stockName, now)` (for `GET /stocks/:stockName`) reuses the same `computeOverview`, so list and detail
can't disagree; a missing stock comes back wrapping `sql.ErrNoRows` (handler maps it to 404), a missing price is not
an error (price-dependent fields become `null`). Service errors wrap with `%w` so `errors.Is` works upstream. The
handler keeps the repository only for create/update endpoints.

### Cross-module reads: export a Service, not the repository

Stock is the template for the other feature packages. A feature exposes its read model through an exported
`Service` (`NewService(db)` for other packages; unexported `newService(repo)` for its own route, so handler and service
share one repo) whose methods return per-item overviews (`[]Overview`), never raw rows. Repositories, row types and
calculation rules stay unexported, so each rule (ROI, units incl. fund `REINVESTED`, NAV × units) has one definition.
Overview fields grow with the feature's own page, not with outside callers; cross-module figures (allocation %,
portfolio totals) are computed in `portfolio`, which imports the features and must never be imported by them (import
cycle).

Fund follows the same shape (`internal/fund/service.go`, `overview.go`): units = BUY + REINVESTED − SELL; invested =
Σ BUY `totalAmount`; ROI = (market value + Σ SELL `totalAmount` − invested) / invested, which equals stock's
(unrealized + realized) / totalInvested without an average-cost replay. REINVESTED adds units but no cash flow (in
ROI or XIRR): its return is already inside the market value. A fund with no `fund_price_history` row gets `null`
NAV, market value, ROI and annualized return, not 0. XIRR maths is shared in `internal/platform/xirr`; each feature
only builds its own cash flows.

### Scraping infra

`internal/platform/scrape.GetHtmlStringFromUrlViaChrome` drives headless Chrome via chromedp to fetch a page's
rendered HTML (used for sources that need JS execution or have bot/challenge detection), including basic detection of
challenge/captcha pages in the response. Feature scrapers (`gold`, `stock`, fund providers) build on this rather than
issuing raw HTTP requests, since target sites often block naive scraping.

Against real bot detection (Imperva/Incapsula-style WAFs, confirmed working against a live-protected fund page — see
`scrape-utils_test.go`'s `TestGetHtmlStringFromUrlViaChrome`, a live-network check you can repoint at a new URL),
two flags matter beyond just running headless Chrome: `disable-blink-features=AutomationControlled` (CDP-driven Chrome
otherwise exposes `navigator.webdriver = true`, a direct signal these WAFs check) and setting the `user-agent` to
match the *actual* engine (a UA claiming a different browser than what's really running, e.g. Firefox while Chromium
executes the JS challenge, is itself a bot-detection signal).

### Database

MySQL, schema managed via numbered `golang-migrate` migration pairs (`N_description.up.sql` / `.down.sql`) in
`devops/database/migrations`. Migrations are applied automatically by `database.InitDbConnection(true)` when the server
starts (the scraper binary calls `InitDbConnection(false)` and does not run migrations). Table names are lowercased
(`--lower_case_table_names=1` in docker-compose).

One-off manual data fixes (e.g. reconstructing/correcting historical `fund_txn` rows for a specific fund) are plain,
**uncommitted** `.sql` files in the project root — never under `devops/database/migrations/`, since those auto-run on
every server boot and a one-off fix there would misfire (run once as a migration, or run every boot forever, never
"run once, whenever"). Apply manually, e.g.
`mysql -h 127.0.0.1 -P 3307 -u <DBUSER> -p wealth_management < fix.sql`, and delete the file once applied.

### Frontend

Angular (standalone components, no NgModules), Material for UI components, Tailwind for utility styling. Feature folders
under `frontend/src/app/` (`gold-mgmt`, `stock-mgmt`, `funds-mgmt`) each hold a `*.service.ts` (HTTP calls to the Go
backend), `*.model.ts` (TS interfaces mirroring backend structs), and page components. `interceptors/api.interceptor.ts`
handles outgoing API request concerns centrally.

### Backend testing conventions

No mocking library — tests use hand-written fakes:

- Interfaces are small and declared in the consuming file, not next to the implementation (e.g.
  `pullIncomeDistStartDateRepo` / `incomeDistributionRepo` in `fund/scraper.go`, embedded rather than one big repo
  interface). The concrete `*repository` satisfies them implicitly.
- Fakes are structs whose fields set each method's return value, with pointer receivers so they can record calls for
  assertions (e.g. `mockRepo.insertedFundTxn` in `fund/scraper_test.go`). Pass them as `&fake`.
- Tests are table-driven with `t.Run`; error cases are matched with `errors.Is` against sentinel errors (e.g.
  `errNoTxn`).
- Keep calculation logic in pure functions that take already-loaded data (like `computePosition`), so it's tested
  without a DB or a fake at all. Provider parsers are tested against saved HTML/PDF text in `testdata/`.

## Notes

- README.md's TODO list is the closest thing to a living roadmap/backlog for this project — check it for planned work
  and known design gaps (e.g. fund scraper still needs a recompute job, per-fund-house providers beyond AHAM, portfolio
  overview aggregation).
- On Windows, clone into a native WSL path (`~/...`), not a `/mnt/c/...` mount — I/O is much slower on the mount point.
- The scraper depends on a locally installed Chrome/Chromium (`chromedp` drives an existing browser, it doesn't bundle
  one) — if scraper runs fail with an exec/launch error, check that a browser is installed before debugging the
  scraping logic itself.
- TA's income-distribution scraping (`ta.go`) shells out to the `pdftotext` binary (poppler-utils —
  `brew install poppler` / `apt install poppler-utils`) — a second external-tool dependency beyond Chrome. If TA
  scraper runs fail with an `exec: "pdftotext": executable file not found` error, install poppler before debugging
  further.

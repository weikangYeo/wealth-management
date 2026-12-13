# Wealth Management

## Prerequisites

Install these before running the project:

- **Go** — version matching `go 1.26` in `backend/go.mod` (or newer). Check with `go version`.
- **Node.js + npm** — a version compatible with Angular CLI 21 (`frontend/package.json` pins `npm@11.9.0`). Check with
  `node -v` / `npm -v`; see https://angular.dev for Angular's current supported Node versions.
- **Docker + Docker Compose** — used to run the MySQL database (`devops/docker-compose.yml`). Check with `docker -v`.
- **Chrome or Chromium installed locally** — the scraper (`backend/internal/platform/scrape`) drives an existing browser
  install via `chromedp`/headless Chrome; it does not bundle its own browser.
- **poppler** to run `pdftotext` logic in scraper.

## Start project

- run `docker-compose up` in `/devops` folder
- create a file call `.env` in `backend` directory, which following content

```
DBUSER=<replace with your username>
DBPASS=<replace with your password>
```

- run `start-all.sh` to start BE (web server) + FE
- run `start-scraper.sh` to start scraper logic

### start BE alone

- `cd backend` (this is crucial because I have used `internal` in package)
- `go run cmd/scrapper/main.go ` to start scrapper logic
- `go` run cmd/server/main.go` to start web app logic

### start FE alone

- `cd frontend`
- `npm start`

> if using window, make sure clone into wsl dir (~/xx/xx) directly instead of mount point (/mnt/c/user/xxx), mount point
> perform is at least 3x slower in I/O

## TODO

- [ ] Main Modules
    - [ ] Wealth Overview
        - [ ] Widget
        - [ ] P&L
        - [ ] annualized return
        - [ ] calendar return
        - [ ] Investment type allocation
            - [ ] Gold
            - [ ] Funds
            - [ ] Stock (CARD BASE)
                - [ ] Total Dividends, Unrealized Profit, Realized Profit, annualized returned, average DY
            - [ ] Cash
        - [ ] AI Insight
    - [X] Gold
        - [X] Import/Export
            - [X] Upsert Gold Txn
        - [X] View and aggregated info
        - [X] Scrape gold price
        - [ ] Support more than 1 gold price providers by banks/seller of gold
    - [ ] Funds
        - [X] CRUD
        - [X] Scrapper
            - [x] Scrape fund dist base on latest data instead of always start from day 0
            - [ ] Fund House
                - [X] Aham (Affin Hwang)
                - [X] Principal
                - [X] TA
                - [ ] Maybank (Impl done, yet to test)
                - [ ] Vanguard
        - [ ] Clean and Recompute all income distribution job (because one error would cause cumulative cal error later)
        - [ ] Aggregated result
            - [ ] in listing, just list % allocation of each fund would do, details need to navigate in
            - [X] roi
            - [X] total unit
            - [ ] annualized return
            - [X] total cost
            - [X] total value
        - [ ] Widget - Total Cost, P&L, Annualized Return
    - [ ] Stock
        - [ ] Portfolio overview, group by sector (30 % bank, 20 % Tech etc)
        - [ ] Aggregated all stock info
            - [x] total dividends
            - [ ] DY (on market)
            - [ ] Dividend Yield on Cost
            - [X] Dividend Payback (cumulative dividends / cost basis)
            - [X] ROI/Total Return (unrealized P/L + realized P/L + dividends received) / total cost invested
            - [X] avg price
            - [X] total unit
            - [X] unrealized return
            - [X] realized return
            - [ ] Annualized return
            - [ ] in listing, just list % allocation of each stock would do, details need to navigate in
        - [x] Scrape Stock Price
            - [x] Scrape Stock Price from bursa
            - [x] Scrape Stock Price from klse screener
            - [x] set Scrape Stock Price from klse screener
            - [ ] Scrape News that might relate or might affect the stock
        - [X] Scrape Dividend info, so dont have to manual insert dividend every time
            - [X] add withholding tax if it is REIT
        - [X] Dividend Input fields (Stepper component)
        - [ ] Dividend Graph over the years
        - [ ] Capital Grow over the years/anuallized return per year since this stock is purchased ?
        - [ ] GET Stock API to include DY or other aggregated info I interested the most
        - [ ] Design a mechanism to calculate the aggregated info, on demand vs job vs app start vs etc...
    - [ ] Tax Planner
        - [ ] Pull Income Tax incentive up to current date
        - [ ] Chart to show % completeness
    - [ ] Admin Portal
        - [ ] Generate a Backup Output file
        - [ ] Import from Backup
- [ ] Watch list
    - [ ] The ETL process of web scraped data and how to process it
- [ ] Multi Profile
  - [ ] can view as my/wife profile, or a consolidate view to see household financial position
- [ ] AI Insight/AI suggestion, based on scrapped info, feed to LLM to provide suggestion
    - [ ] compare LLM rules and custom defined (by dev) rules
    - [ ] 2 ways to handle this at the moment, one use Ollama as model, then provide insight
    - [ ] Expose MCP, let Claude Client connect and handle, so the agent part (RAG, web search etc) happen in Claude
      side.
- [ ] Tech Debts
    - [ ] Fix KLCI Index Funds income dist and price.
    - [ ] Makefile
    - [ ] Stock - In dividend in spices case, make cost become non 0 by contra the original stock and dividend stock (e.g. stock A get "dividend" and calculate the cash value of it, stock B manual insert a "buy" txn to have cost)
    - [X] Setup DB and schema migration (golang-migrate/migrate or Goose or GORM)
    - [ ] Host privately in Home network
        - [ ] local domain name so it can be navigated via url
    - [ ] Host public
        - Azure Static Web Apps (FE, free forever) + Azure App Service F1 (Go/Java BE, free forever) + Neon or Supabase
          (PostgreSQL, free tier). This gets you a fully free, real SQL, real server stack indefinitely — just with the
          App Service CPU constraint.
    - [X] Revamp UI
    - [X] Onboard Data (to this system) and back up
    - [X] Run script to start everything via a script
    - [ ] register it as win/mac service so it auto start when pc boot
    - [ ] MCP support, allow AI to manipulate data for me, such as run
    - [ ] Performance enhancement, no-opt if duplicated run on the same day.
    - [ ] Vault/KV server to before host (probably package it and deploy as side-car container)
    - [X] scrape url moving from .env back to static value in go file, since we are building logic base on a specific
      url only.

## Note for future self

### Next todo

- [ ] Fund. It has the most domain rules (REINVESTED, NAV, the two amount fields). Build its overview page using the same pattern. Units come from all transactions including REINVESTED, and invested cash comes from totalAmount.
  - [ ] Annualized Return, refer stock, probably theu are the same
    - [ ] need to refactor
  - [ ] Fund aggregate API and FE integration
3. Gold. It's probably the simplest. It will show whether the Overview shape you settled on generalises.
4. Portfolio last. By then each module already has its []Overview, and portfolio becomes a pure computePortfolio(...) that sums them, calculates allocation percentages, and decides how to treat a missing market value.
- [ ] With that says, lets work on fund aggregate info and details page first!

- [ ] Portfolio Overview (refer draft.json)
  - [ ] start with allocation for each investment type act as a template
- [ ] AI Integration - Portfolio API
- [ ] What questions I want AI to answer, it influences I should prioritize MCP or integrate with Ollama
  - Next investment focus/next allocation
  - Monthly investment adjustment?
  - Can it relate with Global news? to suggest the possible impact
- MCP, to interact with Claude
    - Might need to do overall profolio APIs first
- [ ] Performance enhancement, read table for aggregated data (Yes please, do at scraper logic)

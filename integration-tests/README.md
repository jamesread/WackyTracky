# WackyTracky integration tests

Integration tests for the WackyTracky web UI using Mocha and Selenium WebDriver.

## Prerequisites

- Node.js (for npm, mocha, selenium-webdriver)
- Chrome or Chromium (for headless browser)
- Go (service is built before tests)
- Frontend and service must be buildable from repo root (`make frontend`, `make service`)

## Run

From repo root:

```bash
make integration-tests
```

Or from this directory:

```bash
npm install --no-fund
npx mocha tests --recursive -t 15000
```

The global setup builds the frontend and service once. Each test file then
starts its own server with `runner.start()` and stops it with `runner.stop()`.

Every `runner.start()` gets a fresh temporary directory (config from
`configs/default/`, an empty task store and IAM database) and a free port, so
test files never share data and your own `service/config.yaml` is not touched.

- `runner.start()` runs with `WACKYTRACKY_DEV_DISABLE_AUTH=true` (an anonymous
  superuser), for task-UI tests that don't need a login.
- `runner.start({ auth: true })` needs a real login. A fresh database creates
  the default `admin` / `admin` account; use `loginViaForm()` from
  `lib/elements.js`, or `new Api(url).login()` for API calls.

## Structure

- `configs/default/config.yaml` — config template for each server (paths relative to its temp directory).
- `lib/api.mjs` — small Connect JSON client for seeding data and checking results (`createList`, `createTask`, `listTasks`, `setNote`, ...).
- `lib/elements.js` — browser helpers: `loginViaForm`, `openList`, `clickRow`, `rowContents`, `pressKeys`, `pressShift`, `openDialog`, screenshots on failure.
- `mochaSetup.mjs` — global setup: builds once, starts headless Chrome, creates the runner.
- `runner.mjs` — starts/stops a WackyTracky server per test file.
- `tests/` — Mocha test files (e.g. `tests/visualMode/visualMode.mjs`).

### Writing tests

- PicoCrank dialogs stay in the page when closed. Find buttons inside the open
  one with `openDialog(title)`, not across the whole page.
- List shortcuts listen on the document: send them with `pressKeys(...)`.
- Rows re-render after background refreshes; read text with `rowContents()` /
  `textsOf()` (one in-page call) rather than holding element references.

## Single test

```bash
cd integration-tests && npx mocha tests/pageTitle/pageTitle.mjs -t 15000
```

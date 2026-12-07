# Tasklane web app

The Tasklane web app (Next.js App Router), with its end-to-end test suite. Pages:

- `/` - landing page
- `/dashboard` - the signed-in user's projects
- `/admin` - members and billing for the organization

There is no sign-in yet: every page is public and shows sample data from
`src/lib/data.ts`.

## Run

```sh
bun install
bun dev   # http://localhost:3000
```

## End-to-end tests

Playwright tests live in `tests/` (`playwright.config.ts`). They run against
Chromium and WebKit, start the app themselves, and write a JUnit report to
`test-results/junit.xml`.

```sh
bunx playwright install
bun run test:e2e
```

CI (`.github/workflows/ci.yml`) runs the same suite on every pull request.

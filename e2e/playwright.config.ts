import { defineConfig } from "@playwright/test";

/**
 * The end-to-end run goes through the app the way a person does: a real
 * browser, the real web app, the real API and a real PostgreSQL. `make e2e`
 * brings those up with docker compose first.
 *
 * It needs DEMO_SHOW_CODES on, which is how compose runs: the codes are read
 * off the screen rather than out of an inbox, so there is no mail server in
 * the loop.
 */
const baseURL = process.env.E2E_BASE_URL ?? "http://localhost:3000";

// Set when the machine already has a Chromium that Playwright did not install,
// which is how some CI images and sandboxes are set up.
const executablePath = process.env.PLAYWRIGHT_CHROMIUM || undefined;

export default defineConfig({
  testDir: ".",
  timeout: 60_000,
  expect: { timeout: 15_000 },
  // One worker: the scenario creates an event and counts its seats, so two
  // copies racing would be testing something else.
  workers: 1,
  forbidOnly: !!process.env.CI,
  reporter: [["list"]],
  use: {
    baseURL,
    trace: "off",
    launchOptions: {
      ...(executablePath ? { executablePath } : {}),
      args: ["--no-sandbox"],
    },
  },
});

import { expect, test, type Page } from "@playwright/test";

/**
 * The whole point of the product, end to end.
 *
 * An organiser makes an event with one seat. A takes it. B is too late and
 * joins the queue. The organiser removes A. B's ticket, which B has not
 * touched, turns into a confirmed seat by itself.
 *
 * Every step goes through the browser, so this covers the two sides agreeing
 * with each other, not just the API agreeing with itself.
 */

const ADMIN_TOKEN = process.env.E2E_ADMIN_TOKEN ?? "local-admin-token-not-for-production";

test("a removed attendee's seat goes to the first person waiting", async ({ browser }) => {
  const organiser = await browser.newPage();
  await signIn(organiser);

  // --- The organiser creates an event with exactly one seat ---
  const title = `E2E one-seat event ${Date.now()}`;
  await organiser.goto("/admin/events/new");
  await organiser.getByPlaceholder("Go meetup").fill(title);
  await organiser.locator('input[type="date"]').fill(inAMonth());
  await organiser.locator('input[type="time"]').fill("19:00");
  // The stepper starts at 20; one seat is what makes the waitlist happen.
  for (let i = 0; i < 19; i++) {
    await organiser.getByRole("button", { name: "Fewer seats" }).click();
  }
  await organiser.getByRole("button", { name: "Create Event" }).click();

  await organiser.waitForURL(/\/admin\/events\/[0-9a-f-]+$/);
  const eventId = organiser.url().split("/").pop()!;
  await expect(organiser.getByRole("heading", { name: title })).toBeVisible();

  // --- A takes the only seat ---
  const a = await (await browser.newContext()).newPage();
  const aEmail = `a.${Date.now()}@example.com`;
  await holdAndConfirm(a, eventId, "Attendee A", aEmail, "Reserve Your Seat", "Hold My Seat");
  await expect(a.getByRole("heading", { name: /You.re In/ })).toBeVisible();

  // --- B is too late and joins the queue ---
  const b = await (await browser.newContext()).newPage();
  const bEmail = `b.${Date.now()}@example.com`;
  await holdAndConfirm(b, eventId, "Attendee B", bEmail, "Join the Waitlist", "Join the Waitlist");
  await expect(b.getByText("Your place in line")).toBeVisible();
  await expect(b.getByText("You're next in line")).toBeVisible();

  // --- The organiser removes A ---
  await organiser.reload();
  await expect(organiser.getByText(aEmail)).toBeVisible();
  organiser.once("dialog", (dialog) => dialog.accept());
  await organiser.getByRole("button", { name: "Remove" }).first().click();
  await expect(
    organiser.getByText("The first person on the waitlist has the seat"),
  ).toBeVisible();
  await expect(organiser.getByText(bEmail)).toBeVisible();

  // --- B's ticket turns itself into a seat ---
  // No reload: the page polls while it is in front, so this is the promotion
  // arriving on its own.
  await expect(b.getByRole("heading", { name: /You.re In/ })).toBeVisible({ timeout: 30_000 });
  await expect(b.getByText("Confirmed", { exact: true })).toBeVisible();

  // --- And the public page agrees: one seat, taken, nobody waiting ---
  const anyone = await (await browser.newContext()).newPage();
  await anyone.goto(`/events/${eventId}`);
  await expect(anyone.getByText("1 of 1", { exact: true })).toBeVisible();
  // It names nobody, however many people it has been through.
  await expect(anyone.getByText(aEmail)).toHaveCount(0);
  await expect(anyone.getByText("Attendee B")).toHaveCount(0);
});

async function signIn(page: Page) {
  await page.goto("/admin");
  await page.getByPlaceholder("Paste the token").fill(ADMIN_TOKEN);
  await page.getByRole("button", { name: "Continue" }).click();
  await expect(page.getByRole("heading", { name: "Events" })).toBeVisible();
}

/** Sign up, read the code off the demo pill, and confirm. */
async function holdAndConfirm(
  page: Page,
  eventId: string,
  name: string,
  email: string,
  startLabel: string,
  submitLabel: string,
) {
  await page.goto(`/events/${eventId}`);
  await page.getByRole("link", { name: startLabel }).click();
  await page.getByLabel("Full name").fill(name);
  await page.getByLabel("Email").fill(email);
  await page.getByRole("button", { name: submitLabel }).click();

  await page.waitForURL(/\/verify$/);
  // The pill is there only because DEMO_SHOW_CODES is on; it is how this test
  // reads a code without a mailbox.
  const fill = page.getByRole("button", { name: /Fill demo code/ });
  await expect(fill).toBeVisible();
  await fill.click();
  await page.waitForURL(/\/ticket$/);
}

function inAMonth(): string {
  const d = new Date();
  d.setDate(d.getDate() + 30);
  return d.toISOString().slice(0, 10);
}

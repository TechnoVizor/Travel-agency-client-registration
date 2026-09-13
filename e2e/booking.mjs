// Booking flow e2e: register a throwaway client, reserve a real trip,
// confirm it shows up in the profile, then cancel it. Drives a real
// browser against a running stack, no app code imports - same harness as
// smoke.mjs, kept in a separate file since it mutates real data (a new
// client + booking row) rather than just reading pages.
//
//   node e2e/booking.mjs                      # http://localhost:3000
//   BASE_URL=http://localhost node e2e/booking.mjs
//
// A fresh client is registered every run (timestamped email) rather than
// relying on the SEED_DEMO_CLIENT flag, so this needs no special env setup
// beyond a running stack with a real Postgres.
//
// Exit code is non-zero if registration, reservation, the profile listing,
// or cancellation don't behave as expected.

import { chromium } from "playwright";

const BASE = (process.env.BASE_URL || "http://localhost:3000").replace(/\/$/, "");
const TOUR_SLUG = "santorini-caldera";
const TOUR_TITLE = "Santorini caldera";

const run = Date.now();
const EMAIL = `e2e-booking-${run}@example.com`;
const PASSWORD = "FarhavenE2E123";
const FULL_NAME = "Farhaven Tester";

async function launch() {
  const opts = { headless: true };
  if (process.env.E2E_CHROME) opts.executablePath = process.env.E2E_CHROME;
  try {
    return await chromium.launch(opts);
  } catch (e) {
    throw new Error(
      "could not launch Chromium. Run `npm --prefix e2e run setup` " +
        "(downloads the browser) or set E2E_CHROME=/path/to/chrome.\n" +
        e.message,
    );
  }
}

let problems = 0;
const ok = (msg) => console.log("  ✓ " + msg);
const fail = (msg) => {
  problems++;
  console.log("  ✗ " + msg);
};

const browser = await launch();
const ctx = await browser.newContext({ viewport: { width: 1280, height: 1000 } });
const page = await ctx.newPage();
const errs = [];
page.on("pageerror", (e) => errs.push("pageerror: " + e.message.split("\n")[0]));
page.on("console", (m) => {
  if (m.type() !== "error") return;
  const t = m.text();
  if (/favicon|Failed to load resource|net::ERR/i.test(t)) return;
  errs.push("console: " + t.slice(0, 160));
});

console.log(`Registering ${EMAIL} ...`);
try {
  await page.goto(`${BASE}/register`, { waitUntil: "networkidle" });
  await page.fill('input[name="fullName"]', FULL_NAME);
  await page.fill('input[name="email"]', EMAIL);
  await page.fill('input[name="password"]', PASSWORD);
  // The register/login tab switcher's own label is also "Create account",
  // so scope to the actual form submit button rather than any button with
  // that text.
  await page
    .locator('form button[type="submit"]')
    .filter({ hasText: "Create account" })
    .click();
  await page.getByText("You're all set", { exact: false }).waitFor({ timeout: 10000 });
  ok("registered and signed in");
} catch (e) {
  fail("registration: " + e.message.split("\n")[0]);
}

console.log(`Reserving "${TOUR_TITLE}" ...`);
try {
  await page.goto(`${BASE}/tours/${TOUR_SLUG}`, { waitUntil: "networkidle" });
  await page.getByRole("button", { name: "Reserve" }).click();
  await page.getByText("Reservation received", { exact: false }).waitFor({ timeout: 10000 });
  ok("reservation confirmed on the tour page");
} catch (e) {
  fail("reserve: " + e.message.split("\n")[0]);
}

console.log("Checking the profile's bookings list ...");
// Scoped to the "Your bookings" <section> specifically - the wishlist and
// trip-history sections further down the same page can reference the same
// tour, so matching on the tour title alone against the whole page is
// ambiguous. Within that section, match on the tour title only (not also
// "Pending"): the status text flips to "Cancelled" once we cancel below,
// and a locator re-evaluates its filter live, so filtering on status too
// would stop matching (and time out) the moment cancellation succeeds.
// `.first()`, not `.last()`: the outer BookingCard <div> is the first (and
// broadest) match in document order - `.last()` resolves to a narrower
// inner <div> (title + meta only) that doesn't carry the status badge or
// the cancel button.
let bookingRow = null;
try {
  await page.goto(`${BASE}/profile`, { waitUntil: "networkidle" });
  const bookingsSection = page.locator("section", {
    has: page.getByRole("heading", { name: "Your bookings" }),
  });
  await bookingsSection.waitFor({ timeout: 10000 });
  bookingRow = bookingsSection.locator("div").filter({ hasText: TOUR_TITLE }).first();
  await bookingRow.waitFor({ timeout: 10000 });
  const text = await bookingRow.textContent();
  if (!text?.includes("Pending")) throw new Error(`expected status Pending, got: ${text}`);
  ok("booking appears in the profile, status Pending");
} catch (e) {
  fail("profile listing: " + e.message.split("\n")[0]);
}

console.log("Cancelling the booking ...");
try {
  if (!bookingRow) throw new Error("no booking row to cancel (previous step failed)");
  await bookingRow.getByText("Cancel booking").click();
  await bookingRow.getByText("Confirm cancel").click();
  await bookingRow.getByText("Cancelled", { exact: true }).waitFor({ timeout: 10000 });
  ok("booking shows Cancelled after confirming");
} catch (e) {
  fail("cancel: " + e.message.split("\n")[0]);
}

for (const e of errs) fail("page error: " + e);

await ctx.close();
await browser.close();
console.log(`\n${problems === 0 ? "ALL CLEAN" : problems + " PROBLEM(S)"}`);
process.exit(problems ? 1 : 0);

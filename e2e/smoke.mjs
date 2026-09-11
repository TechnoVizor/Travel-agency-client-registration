// Cross-page smoke sweep: every public route in light AND dark theme, plus a
// wheel-scroll jank probe on the heaviest pages. No app code imports; drives
// a real browser against a running stack.
//
//   node e2e/smoke.mjs                      # http://localhost:3000
//   BASE_URL=http://localhost node e2e/smoke.mjs
//
// Browser: Playwright's bundled Chromium (`npm --prefix e2e run setup` once),
// or set E2E_CHROME=/path/to/chrome to use another build.
//
// Exit code is non-zero if any route errors, is covered by a click-blocking
// overlay, fails a representative navigation, renders the wrong theme, or the
// scroll probe drops frames. Wire it into CI once the stack is up.

import { chromium } from "playwright";

const BASE = (process.env.BASE_URL || "http://localhost:3000").replace(/\/$/, "");

// Public routes only (auth pages redirect; that's fine, they still must render).
const ROUTES = [
  "/",
  "/destinations",
  "/journal",
  "/journal/best-time-to-visit-the-greek-islands",
  "/tours/santorini-caldera",
  "/about",
  "/contact",
  "/login",
  "/register",
  "/help",
  "/accessibility",
  "/privacy",
  "/terms",
  "/trust-safety",
  "/cancellations",
  "/sitemap",
  "/this-route-does-not-exist",
];

// One representative in-page navigation per page that has links worth trusting.
const NAV_TARGET = {
  "/": 'a[href*="/tours/"]',
  "/destinations": 'a[href*="/tours/"]',
  "/journal": 'a[href*="/journal/"]',
  "/about": 'header a[href="/destinations"]',
  "/contact": 'header a[href="/journal"]',
};

const SCROLL_PAGES = ["/", "/journal", "/destinations"];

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
const fail = (msg) => {
  problems++;
  console.log("  ✗ " + msg);
};

const browser = await launch();

for (const theme of ["light", "dark"]) {
  console.log(`\n========== THEME: ${theme} ==========`);
  const ctx = await browser.newContext({ viewport: { width: 1400, height: 900 } });
  await ctx.addInitScript((t) => {
    try {
      localStorage.setItem("farhaven.theme", t);
    } catch {}
  }, theme);

  for (const route of ROUTES) {
    const page = await ctx.newPage();
    const errs = [];
    page.on("pageerror", (e) => errs.push("pageerror: " + e.message.split("\n")[0]));
    page.on("console", (m) => {
      if (m.type() !== "error") return;
      const t = m.text();
      if (/favicon|Failed to load resource|net::ERR/i.test(t)) return; // asset noise
      errs.push("console: " + t.slice(0, 160));
    });

    let status = 0;
    try {
      const r = await page.goto(BASE + route, { waitUntil: "networkidle", timeout: 20000 });
      status = r?.status() ?? 0;
    } catch (e) {
      errs.push("goto: " + e.message.split("\n")[0]);
    }

    const isDark = await page.evaluate(() =>
      document.documentElement.classList.contains("dark"),
    );

    // A fixed/sticky, near-fullscreen, pointer-catching layer over the content
    // is the classic "nothing clicks" regression - assert there isn't one.
    const hits = await page.evaluate(() => {
      const out = [];
      for (const [fx, fy] of [
        [0.5, 0.4],
        [0.5, 0.65],
        [0.3, 0.5],
      ]) {
        const x = innerWidth * fx;
        const y = innerHeight * fy;
        const el = document.elementFromPoint(x, y);
        if (!el) {
          out.push("null");
          continue;
        }
        let blocker = null;
        for (let n = el; n && n !== document.body; n = n.parentElement) {
          const cs = getComputedStyle(n);
          const r = n.getBoundingClientRect();
          if (
            (cs.position === "fixed" || cs.position === "sticky") &&
            Number(cs.zIndex) >= 20 &&
            cs.pointerEvents !== "none" &&
            r.width > innerWidth * 0.8 &&
            r.height > innerHeight * 0.8
          ) {
            blocker = `${n.tagName}.${String(n.className).slice(0, 40)} z=${cs.zIndex}`;
            break;
          }
        }
        out.push(blocker ? "BLOCKED:" + blocker : el.tagName);
      }
      return out;
    });
    const blocked = hits.some((h) => h.startsWith("BLOCKED"));

    let nav = "—";
    const sel = NAV_TARGET[route];
    if (sel) {
      try {
        const before = page.url();
        await page.locator(sel).first().click({ timeout: 4000 });
        await page.waitForURL((u) => u.toString() !== before, { timeout: 4000 });
        nav = "nav -> " + new URL(page.url()).pathname;
      } catch (e) {
        nav = "NAV FAIL: " + e.message.split("\n")[0];
      }
    }

    const is404 = route === "/this-route-does-not-exist";
    const bad =
      errs.length > 0 ||
      blocked ||
      (status >= 400 && !is404) ||
      nav.includes("FAIL") ||
      (theme === "dark" && !isDark) ||
      (theme === "light" && isDark);

    if (bad) problems++;
    console.log(
      `  ${bad ? "✗" : "✓"} ${route.padEnd(42)} [${status}] dark=${isDark} ${JSON.stringify(hits)} ${nav}`,
    );
    for (const e of errs) console.log("        " + e);
    await page.close();
  }
  await ctx.close();
}

console.log("\n========== SCROLL JANK PROBE ==========");
for (const route of SCROLL_PAGES) {
  const ctx = await browser.newContext({ viewport: { width: 1400, height: 900 } });
  const page = await ctx.newPage();
  await page.goto(BASE + route, { waitUntil: "networkidle" });
  await page.waitForTimeout(800);
  const cdp = await ctx.newCDPSession(page);
  await page.evaluate(() => {
    window.__frames = [];
    let last = performance.now();
    const loop = (t) => {
      window.__frames.push(t - last);
      last = t;
      requestAnimationFrame(loop);
    };
    requestAnimationFrame(loop);
  });
  const vp = page.viewportSize();
  for (let i = 0; i < 40; i++) {
    await cdp.send("Input.dispatchMouseEvent", {
      type: "mouseWheel",
      x: vp.width / 2,
      y: vp.height / 2,
      deltaX: 0,
      deltaY: 120,
    });
    await page.waitForTimeout(24);
  }
  await page.waitForTimeout(600);
  const s = await page.evaluate(() => {
    const f = window.__frames.slice(5);
    const over = (n) => f.filter((x) => x > n).length;
    return {
      n: f.length,
      max: Math.round(Math.max(...f)),
      avg: +(f.reduce((a, b) => a + b, 0) / f.length).toFixed(1),
      over50: over(50),
      over100: over(100),
      scrollY: Math.round(scrollY),
    };
  });
  const janky = s.over50 > 3 || s.max > 150 || s.scrollY < 200;
  if (janky) problems++;
  console.log(
    `  ${janky ? "✗" : "✓"} ${route.padEnd(14)} frames=${s.n} avg=${s.avg}ms max=${s.max}ms >50ms:${s.over50} >100ms:${s.over100} scrolledTo=${s.scrollY}`,
  );
  await ctx.close();
}

await browser.close();
console.log(`\n${problems === 0 ? "ALL CLEAN" : problems + " PROBLEM(S)"}`);
process.exit(problems ? 1 : 0);

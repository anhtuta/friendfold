// Takes real screenshots of a running Friendfold web app with Playwright.
//
// Usage: node shoot.mjs <outdir> <spec.json>
//
// Environment (all optional except SHOT_DEPS):
//   SHOT_DEPS  folder that contains node_modules/playwright-core. Keep it
//              outside the repo (for example the session scratchpad).
//   SHOT_JARS  folder of curl cookie jars, one file per user name used in the
//              spec ("user"). Reusing a session avoids the login rate limit.
//   CHROME     Chrome executable. Default: macOS Google Chrome.
//   BASE_URL   web app origin. Default: http://localhost:3000
//
// spec: array of
//   { name, user?, path, height?, full?, theme?: "dark" | "light",
//     route?:    { match, status, body? }            fail every matching request
//     routeNth?: { match, n, status, body, method? } fail only the nth one
//     actions?:  [ { click, role? } | { fill, value } | { select, value }
//                | { file: "css selector", files: [paths] } | { press }
//                | { waitText } | { wait: ms } ] }
import { createRequire } from "node:module";
import fs from "node:fs";
import path from "node:path";

const [outDir, specFile] = process.argv.slice(2);
if (!outDir || !specFile) {
  console.error("usage: node shoot.mjs <outdir> <spec.json>");
  process.exit(2);
}
const deps = process.env.SHOT_DEPS;
if (!deps) {
  console.error("set SHOT_DEPS to a folder with node_modules/playwright-core");
  process.exit(2);
}
const { chromium } = createRequire(path.join(path.resolve(deps), "x.js"))("playwright-core");
const baseUrl = process.env.BASE_URL ?? "http://localhost:3000";
const chrome =
  process.env.CHROME ?? "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome";

const spec = JSON.parse(fs.readFileSync(specFile, "utf8"));
fs.mkdirSync(outDir, { recursive: true });
const browser = await chromium.launch({ executablePath: chrome });

for (const shot of spec) {
  const context = await browser.newContext({
    viewport: { width: 1000, height: shot.height ?? 900 },
    deviceScaleFactor: 1,
    colorScheme: shot.theme ?? "dark",
    locale: "en-GB",
    timezoneId: "Asia/Ho_Chi_Minh", // fixed, so post times do not change between runs
  });
  if (shot.user) {
    const jarDir = process.env.SHOT_JARS;
    if (!jarDir) throw new Error("set SHOT_JARS to use a user in the spec");
    const jar = fs.readFileSync(path.join(jarDir, shot.user), "utf8");
    const line = jar.split("\n").find((l) => l.includes("friendfold_session"));
    if (!line) throw new Error(`no session for ${shot.user}`);
    const value = line.trim().split("\t").pop();
    await context.addCookies([
      { name: "friendfold_session", value, domain: new URL(baseUrl).hostname, path: "/", httpOnly: true, sameSite: "Lax" },
    ]);
  }
  const page = await context.newPage();
  if (shot.route) {
    await page.route(shot.route.match, (r) =>
      r.fulfill({
        status: shot.route.status,
        contentType: "application/json",
        body: shot.route.body ?? '{"error":{"code":"internal","message":"Something went wrong"}}',
      }),
    );
  }
  if (shot.routeNth) {
    let seen = 0;
    await page.route(shot.routeNth.match, (r) => {
      if (r.request().method() !== (shot.routeNth.method ?? "POST")) return r.continue();
      seen += 1;
      if (seen === shot.routeNth.n) {
        return r.fulfill({ status: shot.routeNth.status, contentType: "application/json", body: shot.routeNth.body });
      }
      return r.continue();
    });
  }
  await page.goto(`${baseUrl}${shot.path}`, { waitUntil: "networkidle" });
  for (const a of shot.actions ?? []) {
    if (a.click) await page.getByRole(a.role ?? "button", { name: a.click, exact: true }).first().click();
    if (a.fill) await page.getByLabel(a.fill, { exact: true }).fill(a.value);
    if (a.file) await page.locator(a.file).setInputFiles(a.files);
    if (a.select) await page.getByLabel(a.select, { exact: true }).selectOption(a.value);
    if (a.press) await page.keyboard.press(a.press);
    if (a.waitText) await page.getByText(a.waitText).first().waitFor();
    if (a.wait) await page.waitForTimeout(a.wait);
    await page.waitForLoadState("networkidle");
  }
  // The Next.js dev overlay is not part of the product.
  await page.addStyleTag({ content: "nextjs-portal{display:none!important}" });
  await page.waitForTimeout(300);
  await page.screenshot({ path: path.join(outDir, `${shot.name}.png`), fullPage: shot.full ?? true });
  console.log("saved", shot.name);
  await context.close();
}
await browser.close();

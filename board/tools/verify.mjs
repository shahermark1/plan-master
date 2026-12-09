// board 前端冒烟验证：登录后遍历全部页面，收集控制台错误并截图。
import fs from "node:fs";
import path from "node:path";
import puppeteer from "puppeteer-core";

const BASE = process.env.BOARD_URL || "http://127.0.0.1:5174";
const EDGE = process.env.EDGE_PATH || "C:\\Program Files (x86)\\Microsoft\\Edge\\Application\\msedge.exe";
const OUT = path.resolve("docs/screenshots/board");
fs.mkdirSync(OUT, { recursive: true });

const pages = [
  ["#/dashboard", "dashboard"],
  ["#/plans", "plans"],
  ["#/plans/1", "plan-detail"],
  ["#/plans/1/compare", "plan-compare"],
  ["#/flows", "flows"],
  ["#/boards", "boards"],
  ["#/std", "std"],
  ["#/admin/users", "admin-users"],
  ["#/admin/roles", "admin-roles"],
  ["#/admin/base", "admin-base"],
  ["#/admin/audit", "admin-audit"],
];

const errors = [];
const browser = await puppeteer.launch({
  executablePath: EDGE,
  headless: true,
  viewport: { width: 1440, height: 900 },
  args: ["--no-sandbox", "--disable-gpu"],
});
const page = await browser.newPage();
await page.setViewport({ width: 1440, height: 900, deviceScaleFactor: 1 });
page.on("console", (m) => {
  if (m.type() === "error") errors.push(`[console] ${m.text()}`);
});
page.on("pageerror", (e) => errors.push(`[pageerror] ${e.message}`));

await page.goto(`${BASE}/#/login`, { waitUntil: "networkidle0" });
await page.screenshot({ path: path.join(OUT, "login.png") });

const bodyText = await page.evaluate(() => document.body.innerText);
if (!bodyText.includes("登录")) console.log("WARN login page text:", bodyText.slice(0, 120));

// 登录
const form = await page.$$("input");
if (form.length < 2) throw new Error("登录表单输入框未找到");
await form[0].type("admin");
await form[1].type("Admin@123");
await page.evaluate(() => {
  const buttons = [...document.querySelectorAll("button")];
  const btn = buttons.find((b) => /登录|登 录/.test(b.textContent || ""));
  if (btn) btn.click();
});
await new Promise((r) => setTimeout(r, 2500));
await page.screenshot({ path: path.join(OUT, "after-login.png") });

const results = [];
for (const [route, name] of pages) {
  const before = errors.length;
  await page.goto(`${BASE}/${route}`, { waitUntil: "networkidle0", timeout: 30000 });
  await new Promise((r) => setTimeout(r, 900));
  const info = await page.evaluate(() => ({
    text: document.body.innerText.slice(0, 400).replace(/\s+/g, " "),
    h: document.body.scrollHeight,
  }));
  await page.screenshot({ path: path.join(OUT, `${name}.png`), fullPage: false });
  const newErrors = errors.slice(before);
  results.push({ name, ok: newErrors.length === 0, text: info.text.slice(0, 160), errors: newErrors });
  console.log(`${name}: ${newErrors.length === 0 ? "OK" : "ERRORS " + newErrors.length}`);
}

fs.writeFileSync(path.join(OUT, "verify.json"), JSON.stringify(results, null, 2));
console.log("\n=== summary ===");
for (const r of results) {
  console.log(`\n## ${r.name} ${r.ok ? "PASS" : "FAIL"}`);
  console.log(r.text);
  if (r.errors.length) for (const e of r.errors.slice(0, 4)) console.log("  " + e.slice(0, 300));
}
await browser.close();

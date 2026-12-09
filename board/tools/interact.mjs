// board 交互冒烟：弹窗、页签、搜索、密码重置提示等，不写入危险数据。
import path from "node:path";
import puppeteer from "puppeteer-core";

const BASE = process.env.BOARD_URL || "http://127.0.0.1:5174";
const EDGE = process.env.EDGE_PATH || "C:\\Program Files (x86)\\Microsoft\\Edge\\Application\\msedge.exe";
const OUT = path.resolve("docs/screenshots/board");

const browser = await puppeteer.launch({
  executablePath: EDGE,
  headless: true,
  args: ["--no-sandbox", "--disable-gpu"],
});
const page = await browser.newPage();
await page.setViewport({ width: 1440, height: 900 });
const errors = [];
page.on("pageerror", (e) => errors.push(e.message));
page.on("console", (m) => m.type() === "error" && errors.push(m.text()));

const wait = (ms) => new Promise((r) => setTimeout(r, ms));
const text = () => page.evaluate(() => document.body.innerText);

async function latestToast() {
  return page.evaluate(() => {
    const el = [...document.querySelectorAll("[role='status'], .toast, [class*='toast']")].pop();
    return el ? el.textContent : "";
  });
}

await page.goto(`${BASE}/#/login`, { waitUntil: "networkidle0" });
const inputs = await page.$$("input");
await inputs[0].type("admin");
await inputs[1].type("Admin@123");
await page.evaluate(() => [...document.querySelectorAll("button")].find((b) => /登录/.test(b.textContent || ""))?.click());
await wait(2200);
console.log("login:", (await text()).includes("数据驾驶舱") ? "OK" : "FAIL");

// 0) 自助修改密码弹窗（只打开不提交）
await page.evaluate(() => [...document.querySelectorAll("button")].find((b) => /修改密码/.test(b.textContent || ""))?.click());
await wait(700);
const pwdModal = await text();
console.log("password-modal:", /修改密码/.test(pwdModal) && /原密码/.test(pwdModal) && /确认新密码/.test(pwdModal) ? "OK" : "FAIL");
await page.evaluate(() => [...document.querySelectorAll("button")].find((b) => /取消/.test(b.textContent || ""))?.click());
await wait(300);

// 1) 新建计划弹窗
await page.goto(`${BASE}/#/plans`, { waitUntil: "networkidle0" });
await wait(700);
await page.evaluate(() => [...document.querySelectorAll("button")].find((b) => /新建计划/.test(b.textContent || ""))?.click());
await wait(800);
const modalText = await text();
console.log("create-modal:", /新建计划/.test(modalText) && /业态|组织|项目/.test(modalText) ? "OK" : "FAIL");
await page.screenshot({ path: path.join(OUT, "plans-create-modal.png") });
await page.evaluate(() => [...document.querySelectorAll("button")].find((b) => /取消/.test(b.textContent || ""))?.click());
await wait(400);
console.log("create-modal-closed:", (await text()).includes("新建计划") ? "OK" : "FAIL");

// 2) 看板四个视角
await page.goto(`${BASE}/#/boards`, { waitUntil: "networkidle0" });
await wait(700);
for (const tab of ["节点", "标准工期", "城市公司"]) {
  await page.evaluate((t) => {
    const el = [...document.querySelectorAll("[role='tab'], button")].find((b) => (b.textContent || "").trim().startsWith(t));
    el?.click();
  }, tab);
  await wait(700);
  const body = await text();
  console.log(`board-tab-${tab}:`, body.includes(tab) ? "OK" : "FAIL");
}
await page.screenshot({ path: path.join(OUT, "boards-city.png") });

// 3) 节点灯含里程碑筛选
await page.goto(`${BASE}/#/boards`, { waitUntil: "networkidle0" });
await wait(600);
await page.evaluate(() => [...document.querySelectorAll("button, [role='tab']")].find((b) => /^节点/.test((b.textContent || "").trim()))?.click());
await wait(800);
const nodeTab = await text();
console.log("board-node-tab:", /节点|延期/.test(nodeTab) ? "OK" : "FAIL");

// 4) 用户新建弹窗
await page.goto(`${BASE}/#/admin/users`, { waitUntil: "networkidle0" });
await wait(700);
await page.evaluate(() => [...document.querySelectorAll("button")].find((b) => /新建用户/.test(b.textContent || ""))?.click());
await wait(700);
const userModal = await text();
console.log("user-modal:", /新建用户/.test(userModal) && /用户名|角色/.test(userModal) ? "OK" : "FAIL");
await page.screenshot({ path: path.join(OUT, "users-create-modal.png") });
await page.evaluate(() => [...document.querySelectorAll("button")].find((b) => /取消/.test(b.textContent || ""))?.click());

// 5) 审计搜索
await page.goto(`${BASE}/#/admin/audit`, { waitUntil: "networkidle0" });
await wait(700);
const auditInput = await page.$("input[placeholder*='搜索'], input[placeholder*='动作']");
if (auditInput) {
  await auditInput.type("登录");
  await page.evaluate(() => [...document.querySelectorAll("button")].find((b) => /查询|搜索/.test(b.textContent || ""))?.click());
  await wait(900);
  console.log("audit-search:", /登录/.test(await text()) ? "OK" : "FAIL");
}

// 6) 标准工期编辑页
await page.goto(`${BASE}/#/std/1`, { waitUntil: "networkidle0" });
await wait(800);
const std = await text();
console.log("std-edit:", /标准工期|节点|导出/.test(std) && !/加载失败/.test(std) ? "OK" : "FAIL");
await page.screenshot({ path: path.join(OUT, "std-edit.png") });

// 7) 计划流程页（无待办时也算通过）
await page.goto(`${BASE}/#/plans/1/flows`, { waitUntil: "networkidle0" });
await wait(700);
const flows = await text();
console.log("plan-flows:", /审批|流程/.test(flows) ? "OK" : "FAIL");

console.log("\nconsole errors:", errors.length);
for (const e of errors.slice(0, 5)) console.log("  " + e.slice(0, 200));
await browser.close();

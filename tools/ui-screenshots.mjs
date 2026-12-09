// 真实浏览器界面验收：Microsoft Edge 无头模式逐个页面截图并断言关键内容。
// 用法（需要放宽沙箱以允许启动浏览器子进程）：
//   node tools/ui-screenshots.mjs [baseUrl]
import fs from 'node:fs'
import path from 'node:path'
import { createRequire } from 'node:module'

const require = createRequire(path.resolve('web/package.json'))
const puppeteer = require('puppeteer-core')

const base = (process.argv[2] || 'http://192.168.121.31:18080').replace(/\/$/, '')
const outDir = path.resolve('docs/screenshots')
fs.mkdirSync(outDir, { recursive: true })
const EDGE = 'C:\\Program Files (x86)\\Microsoft\\Edge\\Application\\msedge.exe'

// 预置一条待审批流程（截图用），并取得 token 供接口调用
const prelogin = await fetch(base + '/api/auth/login', {
  method: 'POST',
  headers: { 'Content-Type': 'application/json' },
  body: JSON.stringify({ username: 'admin', password: 'Admin@123' }),
}).then((r) => r.json())
const token = prelogin?.data?.token || ''

const browser = await puppeteer.launch({
  executablePath: EDGE,
  headless: 'new',
  args: ['--no-sandbox', '--disable-gpu', '--disable-dev-shm-usage', '--lang=zh-CN'],
  defaultViewport: { width: 1440, height: 900 },
})
const page = await browser.newPage()
const errors = []
page.on('pageerror', (e) => errors.push('pageerror: ' + e.message))
page.on('console', (m) => { if (m.type() === 'error') errors.push('console: ' + m.text()) })

const sleep = (ms) => new Promise((r) => setTimeout(r, ms))
const bodyText = () => page.evaluate(() => document.body.innerText.replace(/\s+/g, ' '))

async function gotoHash(hash, waitFor, timeout = 15000) {
  await page.evaluate((h) => { location.hash = h }, hash)
  const t0 = Date.now()
  while (Date.now() - t0 < timeout) {
    const t = await bodyText()
    if (t.includes(waitFor)) return true
    await sleep(250)
  }
  return false
}

async function shot(name) {
  await sleep(600)
  await page.screenshot({ path: path.join(outDir, name + '.png') })
}

const rows = []

// 准备一条待审批流程，让「审批中心」截图有数据（已有待办则跳过）
async function api(pathname, opts = {}) {
  const r = await fetch(base + '/api' + pathname, {
    ...opts,
    headers: { 'Content-Type': 'application/json', Authorization: 'Bearer ' + token, ...(opts.headers || {}) },
  })
  return r.json()
}
const pendingNow = await api('/flows/pending')
if (!(pendingNow.data || []).length) {
  const plans = await api('/plans')
  const plan = (plans.data || []).find((p) => p.state === 'baselined' || p.state === 'approved') || (plans.data || [])[0]
  if (plan) {
    const det = await api('/plans/' + plan.id)
    const vid = det.data?.version?.id
    if (vid) {
      const nv = await api('/plans/' + plan.id + '/versions', { method: 'POST', body: JSON.stringify({ from_version_id: vid, kind: 'adjustment', reason: '界面验收：待审批样例' }) })
      if (nv.data?.version_id) {
        await api('/plans/' + plan.id + '/versions/' + nv.data.version_id + '/submit', { method: 'POST', body: JSON.stringify({ biz_type: 'plan_adjust', reason: '界面验收：待审批样例' }) })
      }
    }
  }
}

async function check(name, hash, want, file) {
  const ok = await gotoHash(hash, want)
  const t = await bodyText()
  await shot(file)
  rows.push([name, ok, ok ? '' : (t || '(空白)').slice(0, 160)])
}

// 1. 登录页
await page.goto(base + '/', { waitUntil: 'networkidle2' })
await page.evaluate(() => { localStorage.clear() })
await page.goto(base + '/', { waitUntil: 'networkidle2' })
await sleep(800)
await shot('01-登录页')
const loginVisible = (await page.$$('input')).length >= 2
rows.push(['登录页', loginVisible, ''])

// 2. 真实输入登录
const inputs = await page.$$('input')
if (inputs.length >= 2) {
  await inputs[0].click({ clickCount: 3 })
  await page.keyboard.type('admin')
  await inputs[1].click({ clickCount: 3 })
  await page.keyboard.type('Admin@123')
  const btns = await page.$$('button')
  for (const b of btns) {
    const t = await page.evaluate((el) => el.innerText, b)
    if (/登\s*录/.test(t)) { await b.click(); break }
  }
}
const loggedIn = await gotoHash('#/project-plans', '项目计划', 15000)
await shot('02-项目计划列表')
rows.push(['登录并进入项目计划', loggedIn, ''])

await check('计划详情+甘特图', '#/plans/1', '甘特图', '03-计划详情甘特图')
// 切到「节点表」「依赖关系」各补一张截图
for (const [tab, file] of [['节点表', '03b-节点表'], ['依赖关系', '03c-依赖关系']]) {
  const clicked = await page.evaluate((label) => {
    const el = [...document.querySelectorAll('.el-tabs__item')].find((n) => n.textContent.trim() === label)
    if (el) { el.click(); return true }
    return false
  }, tab)
  if (clicked) await shot(file)
}
await check('标准工期库', '#/std', '标准工期', '04-标准工期库')
await check('标准工期详情', '#/std/1', '节点', '05-标准工期详情')
await check('计划看板', '#/boards', '看板', '06-计划看板')
await check('版本对比', '#/plans/1/compare', '对比', '07-版本对比')
await check('审批中心', '#/flows', '审批', '08-审批中心')
await check('计划审批记录', '#/plans/1/flows', '计划审批记录', '08b-计划审批记录')
await check('用户管理', '#/admin/users', '用户', '09-用户管理')
await check('角色权限', '#/admin/roles', '角色', '10-角色权限')
await check('组织/项目/日历', '#/admin/base', '日历', '11-组织项目日历')
await check('审计日志', '#/admin/audit', '审计', '12-审计日志')

await browser.close()

let bad = 0
for (const [name, ok, detail] of rows) {
  if (!ok) bad++
  console.log(`${ok ? 'PASS' : 'FAIL'}  ${name}${ok ? '' : '\n      ' + detail}`)
}
const real = errors.filter((e) => !/favicon|Failed to load resource/i.test(e))
console.log(`\n页面 ${rows.length - bad}/${rows.length} 通过；前端报错 ${real.length} 条`)
real.slice(0, 10).forEach((e) => console.log('  ! ' + e.slice(0, 200)))
process.exit(bad || real.length ? 1 : 0)



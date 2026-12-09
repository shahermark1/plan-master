// 无头界面冒烟测试：用 jsdom 加载 dist/index.html，真实请求后端接口，
// 逐个 hash 路由断言关键文字出现，并收集 console 报错。
// 用法： node tools/ui-smoke.mjs [baseUrl]
import fs from 'node:fs'
import path from 'node:path'
import { createRequire } from 'node:module'
const require = createRequire(path.resolve('web/package.json'))
const { JSDOM, VirtualConsole } = require('jsdom')

const base = (process.argv[2] || 'http://192.168.121.31:18080').replace(/\/$/, '')
const dist = path.resolve('web/dist')
const html = fs.readFileSync(path.join(dist, 'index.html'), 'utf8')

const login = await fetch(base + '/api/auth/login', {
  method: 'POST',
  headers: { 'Content-Type': 'application/json' },
  body: JSON.stringify({ username: 'admin', password: 'Admin@123' }),
}).then((r) => r.json())
const token = login.data.token
const user = JSON.stringify(login.data.user)

const errors = []
const vc = new VirtualConsole()
vc.on('jsdomError', (e) => errors.push('jsdomError: ' + e.message))
vc.on('error', (...a) => errors.push('console.error: ' + a.join(' ')))

const dom = new JSDOM(html, {
  url: base + '/',
  runScripts: 'dangerously',
  resources: 'usable',
  pretendToBeVisual: true,
  virtualConsole: vc,
  beforeParse(window) {
    window.localStorage.setItem('pm_token', token)
    window.localStorage.setItem('pm_user', user)
    window.matchMedia = window.matchMedia || (() => ({ matches: false, addListener() {}, removeListener() {}, addEventListener() {}, removeEventListener() {} }))
    window.ResizeObserver = class { observe() {} unobserve() {} disconnect() {} }
    window.IntersectionObserver = class { observe() {} unobserve() {} disconnect() {} }
    window.scrollTo = () => {}
    window.URL.createObjectURL = () => 'blob:x'
    window.URL.revokeObjectURL = () => {}
  },
})

const { window } = dom
const text = () => window.document.body.textContent.replace(/\s+/g, ' ')
const sleep = (ms) => new Promise((r) => setTimeout(r, ms))

async function waitText(want, timeout = 15000) {
  const t0 = Date.now()
  while (Date.now() - t0 < timeout) {
    if (text().includes(want)) return true
    await sleep(200)
  }
  return false
}

const results = []
async function check(name, hash, want) {
  window.location.hash = hash
  const ok = await waitText(want)
  results.push([name, hash, ok, ok ? '' : text().slice(0, 180)])
}

await sleep(1500)
results.push(['首屏渲染', '#/project-plans', await waitText('项目计划'), text().slice(0, 120)])
await check('项目计划列表', '#/project-plans', '滨海')
await check('计划详情', '#/plans/1', 'WBS')
await check('看板', '#/boards', '看板')
await check('审批中心', '#/flows', '审批中心')
await check('用户管理', '#/admin/users', '用户管理')
await check('角色权限', '#/admin/roles', '角色权限')
await check('组织/项目/日历', '#/admin/base', '工作日历')
await check('审计日志', '#/admin/audit', '审计日志')
await check('标准工期库', '#/std', '标准工期')

let bad = 0
for (const [name, hash, ok, detail] of results) {
  if (!ok) bad++
  console.log(`${ok ? 'PASS' : 'FAIL'}  ${name}  ${hash}${ok ? '' : '\n      ' + detail}`)
}
const real = errors.filter((e) => !/Failed to load resource|Not implemented|Could not parse CSS/i.test(e))
console.log(`\n页面 ${results.length - bad}/${results.length} 通过；运行时报错 ${real.length} 条`)
real.slice(0, 8).forEach((e) => console.log('  ! ' + e.slice(0, 220)))
window.close()
process.exit(bad || real.length ? 1 : 0)


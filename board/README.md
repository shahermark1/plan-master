# 计划管理系统前端（React + BoardUI）

计划管理系统的生产主界面：用 React 19 + Tailwind CSS v4 + [BoardUI](https://www.boardui.com) 重写了原 Vue 3 + Element Plus 前端，功能与原系统一致，复用 `plan-master` 的账号、权限与全部 `/api` 接口。

生产环境只有**一个容器、一个端口**：Docker 构建时把本目录的静态产物打进 `plan-master` 镜像，由 Go 服务同源托管在 `http://<服务器IP>:8080`。

```
浏览器 ──> 8080（plan-master 容器：Go API + 本应用静态文件）
              └─ /api/* ──> 同一进程
```

本地开发时，Vite 在 5174 提供热更新，并把 `/api/*` 代理到 8080：

```
浏览器 ──> 5174（Vite dev）
              └─ /api/* 反向代理 ──> 8080（plan-master）
```

- 登录、权限、数据全部来自主系统：本应用不直连数据库，只调用 `/api/*`。
- 侧栏不再默认显示「旧版系统」入口；如仍需回退 Vue 页面，构建时设置 `VITE_LEGACY_APP`。
- 已内置当前账号的「修改密码」入口（修改后需重新登录）。

## 启动

生产部署（在上级 `plan-master` 目录执行）：

```bash
cd plan-master
docker compose up -d --build
# 访问 http://<服务器IP>:8080
```

本地开发：

```powershell
# 1) 先启动主系统（plan-master 仓库根目录）
go run ./cmd/server -spa board/dist  # 默认 :8080

# 2) 启动本应用
cd board
npm install
npm run dev                          # http://127.0.0.1:5174，/api 自动代理到 :8080
```

生产预览：

```powershell
npm run build                   # 产物在 board/dist
npm run preview                 # 本机预览（同样代理 /api，端口 5174）
```

如需保留「旧版系统」跳转入口，构建时指定地址：

```powershell
$env:VITE_LEGACY_APP="http://192.168.1.10:8080"; npm run build
```

演示账号：`admin / Admin@123`。

## 页面

| 页面 | 路由 | 能力 |
| --- | --- | --- |
| 数据驾驶舱 | `#/dashboard` | 在建项目/延期节点/预警节点/待审批 4 张 KPI；节点健康度红黄绿汇总；最需要跟进的里程碑；待审批列表；项目计划状态网格 |
| 项目计划 | `#/plans` | 搜索/组织筛选/排序/分页；新建计划（项目 + 标准工期 + 名称/编码/编号/开始日期） |
| 计划详情 | `#/plans/:id` | 版本切换、导出/导入 Excel、新增版本、设为基线、提交审批、版本对比；甘特图（适应/天/周/月、里程碑、依赖箭头、关键路径、今日线）、节点表、依赖表；草稿/调整版本可直接编辑节点与实际值 |
| 版本对比 | `#/plans/:id/compare` | A/B 双版本对比：新增/删除/修改、完成日偏差、工期变化 |
| 审批中心 | `#/flows` | 我审批的待办 + 我提交的流程；同意/退回并填写意见 |
| 计划看板 | `#/boards` | 项目/节点/标准工期/城市公司四个视角，支持组织、里程碑、亮灯筛选；导出当前看板 Excel |
| 标准工期 | `#/std`、`#/std/:id` | 模板列表；新建草稿、节点与依赖编辑（FS/SS/FF/SF、lag、弱依赖）、发布、导出 Excel |
| 用户管理 | `#/admin/users` | 新建/编辑/重置密码/删除；角色、组织、状态、项目授权 |
| 角色权限 | `#/admin/roles` | 6 角色 × 18 权限矩阵，勾选即保存；系统管理员只读 |
| 基础数据 | `#/admin/base` | 组织树（三级）、项目档案、工作日历（工作日/节假日） |
| 审计日志 | `#/admin/audit` | 按关键词搜索、上下页；动作/对象/详情/IP |

## 目录结构

```
board/
├─ components/            # BoardUI 安装的组件源码（base/ application/ foundations/）
├─ styles/                # BoardUI 设计令牌（theme.css / typography.css / globals.css）
├─ src/
│  ├─ lib/api.ts          # fetch 封装、token 持久化、文件下载
│  ├─ lib/auth.tsx        # 登录态、权限判断、登录页守卫
│  ├─ lib/types.ts        # 与后端 JSON 对齐的类型
│  ├─ lib/labels.ts       # 状态/版本/角色/权限等中文文案映射
│  ├─ components/         # AppShell（侧栏+顶栏）、ui.tsx 公共组件、Gantt、LightMeter
│  ├─ views/              # 13 个页面（含 admin/ 子目录）
│  └─ App.tsx             # HashRouter 路由表与权限守卫
├─ tools/verify.mjs       # Edge 无头冒烟：登录 + 11 个页面截图与 console 错误收集
├─ tools/interact.mjs     # 交互冒烟：弹窗、页签、筛选、搜索、标准工期编辑
└─ AGENTS.md              # BoardUI 设计规则（语义 token、复合字号、组件优先）
```

## 验证

```powershell
npm run verify   # 需要主系统已在 :8080 运行，且本机装有 Microsoft Edge
npm run smoke    # 交互冒烟，同样依赖 :8080 与 Edge
```

`verify` 会依次访问 11 个路由并截图到 `docs/screenshots/board/`，同时把每个页面的 console 错误汇总到 `verify.json`；`smoke` 覆盖新建计划弹窗、看板四视角、用户弹窗、审计搜索、角色保存、标准工期编辑等交互。

## 设计约定

- 只用 BoardUI 语义 token：`text-text-primary`、`bg-background-full`、`border-border-button-default`、`accent-*`、`chart-*`，不写原始色板与 `dark:` 覆盖。
- 字号只用复合工具类：`text-title-1-medium`、`text-body-medium`、`text-caption-1-semibold` 等。
- 类名用 `cx()` 合并；图标用 `@remixicon/react` 组件引用；表单基于 react-aria 组件。
- 卡片 `rounded-3xl` + `border-border-button-default`；表格细节样式在 `styles/globals.css` 的 `.bui-table`。

## 与主系统保持一致

- 所有请求沿用主系统的 JSON 信封 `{code, message, data}`，`code === 0` 为成功。
- 错误统一用 `errorMessage(err)` 取后端 `message`，toast 展示。
- 权限点与主系统 `internal/authz` 完全一致（`plan.read`、`std.publish`、`admin.role` 等），由 `/api/auth/me` 下发。

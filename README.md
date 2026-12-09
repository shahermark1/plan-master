# 房地产项目计划管理系统（plan-master）

面向房地产集团「集团—区域—城市公司」三级组织架构的项目计划管理系统。以标准工期模板为源头，实现项目计划编排、CPM 自动推算、版本与基线管理、亮灯预警、审批流转、计划看板、审计日志，最终 Docker Compose 一键部署。

## 功能清单

| 模块 | 能力 |
|---|---|
| 组织与权限 | 三级组织树；6 个内置角色（管理员/集团计划/区域计划/城市公司计划/项目经理/只读）；权限点按角色配置；数据范围（全部/本组织/授权项目/本人） |
| 标准工期 | 模板 + 版本（草稿/发布）；节点与 FS/SS/FF/SF 四种依赖（支持负 lag）；里程碑；Excel 导入导出 |
| 项目计划 | 从标准工期生成总控计划；拖拽前先校验；CPM 正推/反推（工作日历 + 节假日）；关键路径、浮动时间；弱依赖仅提示不改日期 |
| 版本管理 | 一计划多版本；基线版本；版本对比（新增/删除/修改、完成日偏差）；审批通过版本可设为基线 |
| 实际填报 | 实际开始/完成/进度；自动计算偏差天数与亮灯（绿/黄/红/灰） |
| 审批 | 计划提交/调整审批链（城市公司→区域→集团按角色逐级），同意/退回/撤回 |
| 看板 | 项目计划看板、节点看板（只看里程碑/按亮灯筛选）、标准工期应用统计、组织覆盖与风险看板；全部可导出 Excel |
| 系统管理 | 用户、角色权限、组织/项目/日历、审计日志 |

## 技术栈

- 后端 Go 1.27 + Gin + sqlx + modernc SQLite（纯 Go，单文件二进制，无 CGO）
- 前端 React 19 + Tailwind CSS v4 + BoardUI 源码级组件（`board/`），构建产物由后端同源托管
- 旧版 Vue 3 + Element Plus 源码保留在 `web/`，仅作回退参考，生产构建不再使用
- 部署 Docker 多阶段构建 / docker compose（一个容器同时提供 API 与前端）

## 目录结构

```
plan-master/
├── cmd/server/          # 服务入口
├── internal/
│   ├── authz/           # 权限点与角色定义
│   ├── config/          # 环境变量配置
│   ├── cpm/             # 关键路径算法（正推/反推/日历）
│   ├── db/              # 连接与迁移
│   ├── domain/          # 领域模型
│   ├── httpapi/         # HTTP 接口（路由/认证/各模块 handler）
│   ├── migrations/      # SQL 迁移（0001_init.sql）
│   ├── service/         # 业务逻辑（计划/审批/看板/种子数据）
│   ├── store/           # 数据访问
│   └── xlsxio/          # Excel 导入导出（标准表/计划表）
├── board/               # 生产前端（React 19 + BoardUI），由本目录 Dockerfile 构建
├── web/                 # 旧版 Vue 前端源码（仅回退参考，不参与生产构建）
├── deploy/              # entrypoint.sh / nginx.conf
├── Dockerfile
├── docker-compose.yml
├── start.ps1            # Windows 一键运行
└── start.sh             # Linux/macOS 一键运行
```

## 快速开始

### 方式一：Docker Compose（推荐）

```bash
cd plan-master
docker compose up -d --build
# 浏览器访问 http://<服务器IP>:8080
# 8080 被占用时：APP_PORT=18080 docker compose up -d --build
```

> 生产镜像会把 `board/`（React + BoardUI 前端）一起构建进镜像，部署包只需上传本目录。

- 数据持久化在宿主机 `./data/planmaster.db`（首次启动自动建库并写入演示数据）
- 默认管理员：`admin / Admin@123`（**上线后请立即用侧栏「修改密码」改成强密码**）
- 健康检查：`GET /api/health`；容器内 `wget -qO- http://127.0.0.1:8080/api/health`

### 方式二：本机直接运行

```powershell
# Windows PowerShell
.\start.ps1                       # 首次会自动构建前端与后端
.\start.ps1 -Port 9000            # 指定端口
```

```bash
# Linux / macOS
./start.sh 8080 ./data
```

### 方式三：手动构建

```bash
# 前端
(cd board && npm ci && npm run build)
CGO_ENABLED=0 go build -o planmaster ./cmd/server
PORT=8080 PLAN_DATA_DIR=./data SEED_DEMO=1 ./planmaster -spa board/dist
```

## 配置项（环境变量）

| 变量 | 默认值 | 说明 |
|---|---|---|
| `PORT` | `8080` | 服务监听端口（容器内，`Addr=:PORT`） |
| `APP_PORT` | `8080` | Compose 映射到宿主机的端口，如 `APP_PORT=18080` |
| `PLAN_DATA_DIR` | `./data` | 数据目录（SQLite 数据库文件、备份） |
| `SEED_DEMO` | `1` | 首次启动是否写入演示数据（0 关闭） |
| `DB_DSN` | 空 | 预留：外部数据库 DSN（`postgres://` 开头走 PostgreSQL） |
| `SPA_DIR`(命令行 `-spa`) | `web/dist` | 前端静态资源目录（生产使用 `board/dist`） |

## 默认账号与角色

| 角色 | 编码 | 数据范围 | 主要权限 |
|---|---|---|---|
| 系统管理员 | `admin` | 全部 | 全部权限 |
| 集团计划管理员 | `group` | 全部 | 标准工期、项目、计划、看板、审计 |
| 区域计划管理员 | `region` | 本组织 | 计划、看板（本区域） |
| 城市公司计划员 | `city` | 本组织 | 计划、看板（本公司） |
| 项目经理 | `pm` | 授权项目 | 计划查看、实际填报、提交审批 |
| 只读用户 | `viewer` | 本组织 | 只读 |

演示账号（密码均为 `Pass@123`，可用 `SEED_DEMO=1` 生成）：`group1`、`region1`、`city1`、`pm1`、`viewer1`。

## API 概览

| 分组 | 路径 |
|---|---|
| 认证 | `POST /api/auth/login`、`GET /api/auth/me`、`PUT /api/auth/password`、`POST /api/auth/logout` |
| 基础数据 | `GET/POST/PUT/DELETE /api/orgs`、`/api/projects`、`GET /api/calendars`、`PUT /api/calendars/:id` |
| 用户与角色 | `GET/POST/PUT/DELETE /api/users`、`POST /api/users/:id/reset`、`GET /api/roles`、`PUT /api/roles/:code`、`GET /api/perms`、`GET /api/audit` |
| 标准工期 | `GET/POST /api/std`、`GET/PUT /api/std/:id`、`POST /api/std/:id/state`、`POST /api/std/:id/drafts`、`GET /api/std/versions/:vid`、`PUT /api/std/versions/:vid/content`、`POST /api/std/versions/:vid/publish`、`GET/POST /api/std/versions/:vid/export|import` |
| 项目计划 | `GET/POST /api/plans`、`GET /api/plans/:id`、`PUT /api/plans/:id/versions/:vid/content`、`PUT /api/plans/:id/versions/:vid/items/:code`、`POST /api/plans/:id/versions`、`POST .../baseline`、`POST .../submit`、`GET .../export`、`POST .../import`、`GET /api/plans/:id/compare`、`GET /api/plans/:id/flows` |
| 审批 | `GET /api/flows/pending`、`GET /api/flows/:id`、`POST /api/flows/:id/approve|reject|cancel` |
| 看板 | `GET /api/boards/project|node|std|org`、`GET /api/boards/:name/export` |

## 数据备份与恢复

```bash
# 备份（停写或低峰期执行，WAL 模式下建议先 checkpoint）
sqlite3 data/planmaster.db "PRAGMA wal_checkpoint(TRUNCATE);"
cp data/planmaster.db data/planmaster-$(date +%F).db

# 恢复：停止服务 → 覆盖 planmaster.db → 启动
```

## 自动化验收

```powershell
# 服务启动后（默认 http://127.0.0.1:18080）
pwsh tools/acceptance.ps1 -BaseUrl http://127.0.0.1:18080   # 35 项接口验收

# 界面与交互冒烟（需本机 Edge）
cd board
npm run verify   # 11 个路由渲染 + 截图 + console 错误
npm run smoke    # 修改密码、弹窗、看板四视角、审计搜索等交互
```

界面截图输出到 `board/docs/screenshots/board/`，覆盖登录、计划列表、甘特图、标准工期、四类看板、版本对比、
审批、用户/角色/组织/日历/审计。验收结果见 [docs/验收报告.md](docs/验收报告.md)。

## 生产前端（board/，React + BoardUI）

`board/` 是用 React 19 + Tailwind CSS v4 + BoardUI 重写的整站前端，**已作为生产主界面**：Docker 构建时打包进镜像，由后端同源托管在 `http://<服务器IP>:8080`，复用同一套账号、权限与全部 `/api`，覆盖原 Vue 前端的全部页面与操作。

```powershell
# 本地开发（主系统需先运行在 :8080）
cd board
npm install
npm run dev        # http://127.0.0.1:5174，/api 代理到 http://localhost:8080
npm run build      # 纯静态产物 board/dist，生产镜像直接使用
npm run verify     # Edge 无头冒烟：登录 + 11 个页面截图与 console 错误
npm run smoke      # 交互冒烟：修改密码、弹窗、看板四视角、审计搜索等
```

页面：数据驾驶舱、项目计划、计划详情（甘特图/节点/依赖/导入导出/版本对比/审批）、审批中心、计划看板（项目/节点/标准/城市公司）、标准工期、用户/角色/组织/日历/审计。设计约定与目录结构见 [board/README.md](board/README.md)，截图在 `board/docs/screenshots/board/`。

## 部署与验收文档

- 详细部署教程：[docs/部署教程.md](docs/部署教程.md)
- 交付验收报告（含实测记录）：[docs/验收报告.md](docs/验收报告.md)

## 说明

- SQLite 采用 WAL 模式，适合单机部署（数百人内）；更高并发可切换 PostgreSQL（`DB_DSN` 已预留）。
- Excel 导出为文本日期（`YYYY-MM-DD`），导入兼容真实 Excel 日期序列号格式。
- 弱依赖（`weak`）只参与提醒，不改变日期推算结果。



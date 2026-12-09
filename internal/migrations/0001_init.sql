-- 0001_init.sql —— 计划管理系统初始结构
-- 约定：日期/时间一律 TEXT；布尔用 INTEGER 0/1；百分比用 REAL 0-100。

CREATE TABLE IF NOT EXISTS schema_migrations (
  version    TEXT PRIMARY KEY,
  applied_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS meta (
  key   TEXT PRIMARY KEY,
  value TEXT NOT NULL
);

-- ---------- 组织与项目 ----------
CREATE TABLE IF NOT EXISTS org_units (
  id         INTEGER PRIMARY KEY AUTOINCREMENT,
  parent_id  INTEGER NOT NULL DEFAULT 0,
  level      INTEGER NOT NULL DEFAULT 1,      -- 1 集团 2 区域 3 城市公司
  code       TEXT    NOT NULL DEFAULT '',
  name       TEXT    NOT NULL,
  sort       INTEGER NOT NULL DEFAULT 0,
  status     TEXT    NOT NULL DEFAULT 'active',
  created_at TEXT    NOT NULL DEFAULT '',
  updated_at TEXT    NOT NULL DEFAULT ''
);
CREATE INDEX IF NOT EXISTS idx_org_parent ON org_units(parent_id);

CREATE TABLE IF NOT EXISTS projects (
  id             INTEGER PRIMARY KEY AUTOINCREMENT,
  org_id         INTEGER NOT NULL DEFAULT 0,
  name           TEXT    NOT NULL,
  code           TEXT    NOT NULL DEFAULT '',
  business_type  TEXT    NOT NULL DEFAULT '住宅',
  status         TEXT    NOT NULL DEFAULT '筹建',   -- 筹建/在建/售罄/交付
  planned_start  TEXT    NOT NULL DEFAULT '',
  planned_end    TEXT    NOT NULL DEFAULT '',
  address        TEXT    NOT NULL DEFAULT '',
  note           TEXT    NOT NULL DEFAULT '',
  created_at     TEXT    NOT NULL DEFAULT '',
  updated_at     TEXT    NOT NULL DEFAULT ''
);
CREATE INDEX IF NOT EXISTS idx_projects_org ON projects(org_id);
CREATE UNIQUE INDEX IF NOT EXISTS uq_project_code ON projects(code);

-- ---------- 标准工期基线库 ----------
CREATE TABLE IF NOT EXISTS std_templates (
  id                 INTEGER PRIMARY KEY AUTOINCREMENT,
  name               TEXT    NOT NULL,
  business_type      TEXT    NOT NULL DEFAULT '住宅',
  state              TEXT    NOT NULL DEFAULT 'draft',  -- draft/published/archived
  current_version_id INTEGER NOT NULL DEFAULT 0,
  note               TEXT    NOT NULL DEFAULT '',
  created_at         TEXT    NOT NULL DEFAULT '',
  updated_at         TEXT    NOT NULL DEFAULT ''
);

CREATE TABLE IF NOT EXISTS std_versions (
  id           INTEGER PRIMARY KEY AUTOINCREMENT,
  template_id  INTEGER NOT NULL,
  version_no   INTEGER NOT NULL,
  state        TEXT    NOT NULL DEFAULT 'draft',   -- draft/published/stopped
  published_at TEXT    NOT NULL DEFAULT '',
  published_by TEXT    NOT NULL DEFAULT '',
  change_note  TEXT    NOT NULL DEFAULT '',
  created_at   TEXT    NOT NULL DEFAULT ''
);
CREATE UNIQUE INDEX IF NOT EXISTS uq_std_version ON std_versions(template_id, version_no);

CREATE TABLE IF NOT EXISTS std_nodes (
  id            INTEGER PRIMARY KEY AUTOINCREMENT,
  version_id    INTEGER NOT NULL,
  parent_code   TEXT    NOT NULL DEFAULT '',
  code          TEXT    NOT NULL,
  name          TEXT    NOT NULL,
  wbs           TEXT    NOT NULL DEFAULT '',
  is_milestone  INTEGER NOT NULL DEFAULT 0,
  duration_days INTEGER NOT NULL DEFAULT 0,
  duty_role     TEXT    NOT NULL DEFAULT '',
  sort          INTEGER NOT NULL DEFAULT 0
);
CREATE UNIQUE INDEX IF NOT EXISTS uq_std_node ON std_nodes(version_id, code);

CREATE TABLE IF NOT EXISTS std_deps (
  id         INTEGER PRIMARY KEY AUTOINCREMENT,
  version_id INTEGER NOT NULL,
  pred_code  TEXT    NOT NULL,
  succ_code  TEXT    NOT NULL,
  dep_type   TEXT    NOT NULL DEFAULT 'FS',
  lag_days   INTEGER NOT NULL DEFAULT 0,
  strength   TEXT    NOT NULL DEFAULT 'strong'
);
CREATE INDEX IF NOT EXISTS idx_std_deps_version ON std_deps(version_id);

-- ---------- 计划 ----------
CREATE TABLE IF NOT EXISTS calendars (
  id         INTEGER PRIMARY KEY AUTOINCREMENT,
  name       TEXT    NOT NULL,
  workdays   TEXT    NOT NULL DEFAULT '1,1,1,1,1,1,0',  -- 周一..周日
  holidays   TEXT    NOT NULL DEFAULT '',
  updated_at TEXT    NOT NULL DEFAULT ''
);

CREATE TABLE IF NOT EXISTS plans (
  id                  INTEGER PRIMARY KEY AUTOINCREMENT,
  project_id          INTEGER NOT NULL,
  name                TEXT    NOT NULL,
  state               TEXT    NOT NULL DEFAULT 'draft', -- draft/in_review/baselined/adjusting/closed
  current_version_id  INTEGER NOT NULL DEFAULT 0,
  based_on_version_id INTEGER NOT NULL DEFAULT 0,
  baseline_version_id INTEGER NOT NULL DEFAULT 0,
  calendar_id         INTEGER NOT NULL DEFAULT 1,
  created_at          TEXT    NOT NULL DEFAULT '',
  updated_at          TEXT    NOT NULL DEFAULT ''
);
CREATE INDEX IF NOT EXISTS idx_plans_project ON plans(project_id);

CREATE TABLE IF NOT EXISTS plan_versions (
  id                    INTEGER PRIMARY KEY AUTOINCREMENT,
  plan_id               INTEGER NOT NULL,
  version_no            INTEGER NOT NULL,
  kind                  TEXT    NOT NULL DEFAULT 'draft', -- draft/baseline/adjustment
  state                 TEXT    NOT NULL DEFAULT 'draft', -- draft/in_review/approved/rejected/superseded
  source_std_version_id INTEGER NOT NULL DEFAULT 0,
  created_by            TEXT    NOT NULL DEFAULT '',
  created_at            TEXT    NOT NULL DEFAULT '',
  approved_at           TEXT    NOT NULL DEFAULT '',
  change_reason         TEXT    NOT NULL DEFAULT '',
  change_category       TEXT    NOT NULL DEFAULT ''
);
CREATE UNIQUE INDEX IF NOT EXISTS uq_plan_version ON plan_versions(plan_id, version_no);

CREATE TABLE IF NOT EXISTS plan_items (
  id               INTEGER PRIMARY KEY AUTOINCREMENT,
  version_id       INTEGER NOT NULL,
  parent_code      TEXT    NOT NULL DEFAULT '',
  code             TEXT    NOT NULL,
  name             TEXT    NOT NULL,
  wbs              TEXT    NOT NULL DEFAULT '',
  is_milestone     INTEGER NOT NULL DEFAULT 0,
  duration_days    INTEGER NOT NULL DEFAULT 0,
  start_date       TEXT    NOT NULL DEFAULT '',
  finish_date      TEXT    NOT NULL DEFAULT '',
  constraint_start TEXT    NOT NULL DEFAULT '',
  actual_start     TEXT    NOT NULL DEFAULT '',
  actual_finish    TEXT    NOT NULL DEFAULT '',
  planned_progress REAL    NOT NULL DEFAULT 0,
  actual_progress  REAL    NOT NULL DEFAULT 0,
  duty_role        TEXT    NOT NULL DEFAULT '',
  owner            TEXT    NOT NULL DEFAULT '',
  source_std_code  TEXT    NOT NULL DEFAULT '',
  sort             INTEGER NOT NULL DEFAULT 0
);
CREATE UNIQUE INDEX IF NOT EXISTS uq_plan_item ON plan_items(version_id, code);

CREATE TABLE IF NOT EXISTS plan_deps (
  id         INTEGER PRIMARY KEY AUTOINCREMENT,
  version_id INTEGER NOT NULL,
  pred_code  TEXT    NOT NULL,
  succ_code  TEXT    NOT NULL,
  dep_type   TEXT    NOT NULL DEFAULT 'FS',
  lag_days   INTEGER NOT NULL DEFAULT 0,
  strength   TEXT    NOT NULL DEFAULT 'strong'
);
CREATE INDEX IF NOT EXISTS idx_plan_deps_version ON plan_deps(version_id);

-- ---------- 审批 ----------
CREATE TABLE IF NOT EXISTS flows (
  id           INTEGER PRIMARY KEY AUTOINCREMENT,
  biz_type     TEXT    NOT NULL,   -- plan_submit / plan_adjust
  plan_id      INTEGER NOT NULL,
  version_id   INTEGER NOT NULL,
  state        TEXT    NOT NULL DEFAULT 'pending', -- pending/approved/rejected/cancelled
  current_step INTEGER NOT NULL DEFAULT 1,
  reason       TEXT    NOT NULL DEFAULT '',
  created_by   TEXT    NOT NULL DEFAULT '',
  created_at   TEXT    NOT NULL DEFAULT '',
  closed_at    TEXT    NOT NULL DEFAULT ''
);
CREATE INDEX IF NOT EXISTS idx_flows_state ON flows(state);

CREATE TABLE IF NOT EXISTS flow_steps (
  id               INTEGER PRIMARY KEY AUTOINCREMENT,
  flow_id          INTEGER NOT NULL,
  seq              INTEGER NOT NULL,
  approver_role    TEXT    NOT NULL,
  approver_user_id INTEGER NOT NULL DEFAULT 0,
  action           TEXT    NOT NULL DEFAULT 'pending', -- pending/approved/rejected
  comment          TEXT    NOT NULL DEFAULT '',
  acted_at         TEXT    NOT NULL DEFAULT ''
);
CREATE INDEX IF NOT EXISTS idx_flow_steps ON flow_steps(flow_id);

-- ---------- 系统 ----------
CREATE TABLE IF NOT EXISTS roles (
  code       TEXT PRIMARY KEY,
  name       TEXT NOT NULL,
  data_scope TEXT NOT NULL DEFAULT 'project',  -- all/org/project
  sort       INTEGER NOT NULL DEFAULT 0,
  is_system  INTEGER NOT NULL DEFAULT 1
);

CREATE TABLE IF NOT EXISTS role_perms (
  role_code TEXT NOT NULL,
  perm      TEXT NOT NULL,
  PRIMARY KEY (role_code, perm)
);

CREATE TABLE IF NOT EXISTS users (
  id              INTEGER PRIMARY KEY AUTOINCREMENT,
  username        TEXT    NOT NULL UNIQUE,
  password_hash   TEXT    NOT NULL,
  display_name    TEXT    NOT NULL DEFAULT '',
  role_code       TEXT    NOT NULL,
  org_id          INTEGER NOT NULL DEFAULT 0,
  status          TEXT    NOT NULL DEFAULT 'enabled',   -- enabled/disabled
  must_change_pwd INTEGER NOT NULL DEFAULT 0,
  last_login      TEXT    NOT NULL DEFAULT '',
  created_at      TEXT    NOT NULL DEFAULT '',
  updated_at      TEXT    NOT NULL DEFAULT ''
);

CREATE TABLE IF NOT EXISTS user_projects (
  user_id    INTEGER NOT NULL,
  project_id INTEGER NOT NULL,
  PRIMARY KEY (user_id, project_id)
);

CREATE TABLE IF NOT EXISTS sessions (
  token      TEXT PRIMARY KEY,
  user_id    INTEGER NOT NULL,
  created_at TEXT NOT NULL,
  expires_at TEXT NOT NULL,
  ip         TEXT NOT NULL DEFAULT '',
  user_agent TEXT NOT NULL DEFAULT ''
);
CREATE INDEX IF NOT EXISTS idx_sessions_user ON sessions(user_id);

CREATE TABLE IF NOT EXISTS audit_log (
  id         INTEGER PRIMARY KEY AUTOINCREMENT,
  username   TEXT    NOT NULL DEFAULT '',
  role_code  TEXT    NOT NULL DEFAULT '',
  action     TEXT    NOT NULL,
  target     TEXT    NOT NULL DEFAULT '',
  detail     TEXT    NOT NULL DEFAULT '',
  ip         TEXT    NOT NULL DEFAULT '',
  created_at TEXT    NOT NULL DEFAULT ''
);
CREATE INDEX IF NOT EXISTS idx_audit_created ON audit_log(created_at);

CREATE TABLE IF NOT EXISTS releases (
  id         INTEGER PRIMARY KEY AUTOINCREMENT,
  version    TEXT NOT NULL,
  title      TEXT NOT NULL DEFAULT '',
  notes      TEXT NOT NULL DEFAULT '',
  created_by TEXT NOT NULL DEFAULT '',
  created_at TEXT NOT NULL DEFAULT ''
);

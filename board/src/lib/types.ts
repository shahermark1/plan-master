/** 接口数据类型：与 plan-master 后端 JSON 字段保持一致。 */

export interface User {
  id: number;
  username: string;
  display_name: string;
  role_code: string;
  org_id: number;
  org_name?: string;
  status: string;
  last_login?: string;
}

export interface Me {
  user: User;
  perms: string[];
  all: boolean;
  org_ids: number[];
  project_ids: number[];
}

export interface LoginResult {
  token: string;
  user: User;
  perms?: string[];
  all?: boolean;
}

/** GET /api/plans 行（store.PlanRow + domain.Plan 扩展字段）。 */
export interface PlanRow {
  id: number;
  project_id: number;
  name: string;
  calendar_id: number;
  state: string;
  current_version_id: number;
  project_name: string;
  project_code: string;
  org_id: number;
  org_name: string;
  version_no: number;
  version_kind: string;
  item_count: number;
  project_start: string;
  project_finish: string;
}

export interface PlanVersion {
  id: number;
  plan_id: number;
  version_no: number;
  kind: string;
  state: string;
  source_std_version_id: number;
  created_by: string;
  created_at: string;
  approved_at: string;
  change_reason: string;
  change_category: string;
}

export interface PlanItem {
  id: number;
  version_id: number;
  parent_code: string;
  code: string;
  name: string;
  wbs: string;
  is_milestone: number;
  duration_days: number;
  start_date: string;
  finish_date: string;
  constraint_start: string;
  actual_start: string;
  actual_finish: string;
  planned_progress: number;
  actual_progress: number;
  duty_role: string;
  owner: string;
  source_std_code: string;
  sort: number;
  /** 以下为 ItemView 计算字段 */
  es: string;
  ef: string;
  ls: string;
  lf: string;
  float_days: number;
  critical: boolean;
  light: string;
  light_text: string;
  overdue_days: number;
}

export interface DepView {
  pred_code: string;
  succ_code: string;
  dep_type: string;
  lag_days: number;
  strength: string;
}

export interface FlowRow {
  id: number;
  biz_type: string;
  plan_id: number;
  version_id: number;
  state: string;
  current_step: number;
  reason: string;
  created_by: string;
  created_at: string;
  closed_at: string;
  plan_name: string;
  project_name: string;
  org_name: string;
  version_no: number;
  step_count: number;
}

export interface FlowStep {
  id: number;
  flow_id: number;
  seq: number;
  approver_role: string;
  approver_user_id: number;
  action: string;
  comment: string;
  acted_at: string;
}

export interface PlanDetail {
  plan: PlanRow;
  project: {
    id: number;
    name: string;
    code: string;
    org_id: number;
    org_name: string;
    business_type: string;
    planned_start: string;
    planned_end: string;
  };
  versions: PlanVersion[];
  version: PlanVersion;
  baseline: PlanVersion | null;
  items: PlanItem[];
  deps: DepView[];
  project_start: string;
  project_finish: string;
  critical: number[];
  conflicts: Array<{ Msg?: string; msg?: string; Pred?: string; Succ?: string }>;
  warnings: string[];
  editable: boolean;
  flow?: FlowRow;
}

export interface StdRow {
  id: number;
  name: string;
  business_type: string;
  state: string;
  current_version_id: number;
  note: string;
  version_no: number;
  node_count: number;
  version_count: number;
  published_at: string;
  used_projects?: number;
  avg_deviation?: number;
  total_days?: number;
  milestones?: number;
}

export interface StdVersion {
  id: number;
  template_id: number;
  version_no: number;
  state: string;
  published_at: string;
  published_by: string;
  change_note: string;
  created_at: string;
}

export interface StdNode {
  id: number;
  version_id: number;
  parent_code: string;
  code: string;
  name: string;
  wbs: string;
  is_milestone: number;
  duration_days: number;
  duty_role: string;
  sort: number;
}

export interface StdDetail {
  template: StdRow;
  versions: StdVersion[];
  version: StdVersion | null;
  nodes: StdNode[];
  deps: DepView[];
  editable: boolean;
}

export interface Project {
  id: number;
  org_id: number;
  name: string;
  code: string;
  business_type: string;
  status: string;
  planned_start: string;
  planned_end: string;
  address: string;
  note: string;
  org_name?: string;
  org_level?: number;
}

export interface Org {
  id: number;
  parent_id: number;
  level: number;
  code: string;
  name: string;
  sort: number;
  status: string;
}

export interface Calendar {
  id: number;
  name: string;
  workdays: string;
  holidays: string;
  updated_at: string;
}

export interface Role {
  code: string;
  name: string;
  data_scope: string;
  builtin: number;
  perms: string[];
}

export interface Perm {
  code: string;
  name: string;
}

export interface AuditRow {
  id: number;
  created_at: string;
  username: string;
  role_code: string;
  action: string;
  target: string;
  detail: string;
  ip: string;
}

export interface CompareRow {
  code: string;
  name: string;
  state: string;
  a_start: string;
  a_finish: string;
  b_start: string;
  b_finish: string;
  delta_days: number;
  a_progress: number;
  b_progress: number;
}

/** 看板：项目计划行。 */
export interface ProjectStat {
  plan_id: number;
  project_id: number;
  project_name: string;
  project_code: string;
  org_id: number;
  org_name: string;
  business_type: string;
  plan_state: string;
  version_no: number;
  version_state: string;
  version_kind: string;
  project_start: string;
  project_finish: string;
  total: number;
  done: number;
  milestones: number;
  milestones_done: number;
  red: number;
  yellow: number;
  green: number;
  gray: number;
  planned_progress: number;
  actual_progress: number;
  max_overdue: number;
  light: string;
}

/** 看板：节点行。 */
export interface NodeBoardRow {
  project_id: number;
  project_name: string;
  org_name: string;
  plan_id: number;
  code: string;
  name: string;
  wbs: string;
  is_milestone: number;
  es: string;
  ef: string;
  actual_start: string;
  actual_finish: string;
  planned_progress: number;
  actual_progress: number;
  light: string;
  light_text: string;
  overdue_days: number;
  duty_role: string;
  owner: string;
}

/** 看板：标准工期行。 */
export interface StdBoardRow {
  name: string;
  business_type: string;
  state: string;
  version_no: number;
  node_count: number;
  milestones: number;
  total_days: number;
  used_projects: number;
  avg_deviation: number;
  published_at: string;
}

/** 看板：城市公司行。 */
export interface OrgBoardRow {
  org_name: string;
  level: number;
  projects: number;
  with_plan: number;
  coverage: number;
  done_nodes: number;
  total_nodes: number;
  avg_planned: number;
  avg_actual: number;
  red_nodes: number;
  overdue_nodes: number;
  risk_projects: number;
}

/** 旧版（Vue）系统地址；未配置时侧栏不显示入口。 */
export const MAIN_APP = (import.meta.env.VITE_LEGACY_APP as string | undefined) ?? "";

export type ItemView = PlanItem;
export type PlanCompareRow = CompareRow;
export type Audit = AuditRow;
export interface FlowDetail {
  flow: FlowRow;
  steps: FlowStep[];
}


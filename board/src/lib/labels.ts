/** 状态、字典与格式化映射：后端枚举 → 中文与视觉 tone。 */

export type Tone = "success" | "warning" | "danger" | "info";

export const planStateText = (s: string) =>
  ({ none: "未建计划", draft: "草稿", in_review: "审批中", baselined: "已生效", adjusting: "调整中", closed: "已关闭", archived: "已归档" })[s] || s || "-";
export const planStateTone = (s: string): Tone =>
  (({ none: "info", draft: "info", in_review: "warning", baselined: "success", adjusting: "warning", closed: "info", archived: "info" }) as Record<string, Tone>)[s] || "info";

export const versionKindText = (k: string) =>
  ({ draft: "草稿版", baseline: "基线版", adjustment: "调整版", adjust: "调整版", published: "已发布" })[k] || k || "-";
export const versionStateText = (s: string) =>
  ({ draft: "草稿", in_review: "审批中", approved: "已生效", published: "已发布", rejected: "已退回", superseded: "已替代", stopped: "已停用", baselined: "已基线" })[s] || s || "-";
export const versionStateTone = (s: string): Tone =>
  (({ approved: "success", baselined: "success", in_review: "warning", rejected: "danger" }) as Record<string, Tone>)[s] || "info";

export const flowStateText = (s: string) =>
  ({ pending: "审批中", approved: "已通过", rejected: "已退回", cancelled: "已撤回", withdrawn: "已撤回" })[s] || s || "-";
export const flowStateTone = (s: string): Tone =>
  (({ pending: "warning", approved: "success", rejected: "danger", cancelled: "info", withdrawn: "info" }) as Record<string, Tone>)[s] || "info";

export const bizTypeText = (b: string) => ({ plan_submit: "计划提交", plan_adjust: "计划调整" })[b] || b || "-";

export const lightText = (l: string) => ({ green: "绿灯", yellow: "黄灯", red: "红灯", gray: "灰灯" })[l] || "-";
export const lightTone = (l: string): Tone =>
  (({ green: "success", yellow: "warning", red: "danger", gray: "info" }) as Record<string, Tone>)[l] || "info";
export const lightDotClass = (l: string) =>
  ({ green: "bg-notification-success-foreground", yellow: "bg-chart-8-active", red: "bg-notification-error-foreground", gray: "bg-foreground-icon-quaternary" })[l] || "bg-foreground-icon-quaternary";

export const stdStateText = (s: string) =>
  ({ published: "已发布", draft: "草稿", disabled: "停用", archived: "已归档", stopped: "已停用" })[s] || s || "-";
export const stdStateTone = (s: string): Tone =>
  (({ published: "success", draft: "warning", disabled: "danger", archived: "info", stopped: "info" }) as Record<string, Tone>)[s] || "info";

export const roleNameText = (code: string) =>
  ({ admin: "系统管理员", group: "集团计划主管", region: "区域计划专员", city: "城市公司计划专员", pm: "项目总", viewer: "只读查看" })[code] || code || "-";
export const scopeText = (scope: string) => ({ all: "全部", org: "本组织", project: "授权项目" })[scope] || "-";

export const weekNames = ["周一", "周二", "周三", "周四", "周五", "周六", "周日"];

/** 版本种类（用于对比页简称）。 */
export const kindShort = (k: string) => ({ draft: "草稿版", baseline: "基线版", adjustment: "调整版", adjust: "调整版" })[k] || k || "-";

export function progressText(v: number): string {
  const n = Number(v || 0);
  return `${Number.isInteger(n) ? n : n.toFixed(1)}%`;
}

export function signedDays(v: number): string {
  return v > 0 ? `+${v} 天` : `${v} 天`;
}

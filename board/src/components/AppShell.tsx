/** 应用外壳：左侧导航、移动端横向导航、底部账号区。 */
import { useState } from "react";
import { NavLink, Outlet, useNavigate } from "react-router-dom";
import {
  RiArrowRightUpLine,
  RiBarChartBoxLine,
  RiCalendarTodoLine,
  RiDashboardLine,
  RiDatabase2Line,
  RiFileHistoryLine,
  RiFileList3Line,
  RiGitPullRequestLine,
  RiLockPasswordLine,
  RiLogoutBoxRLine,
  RiShieldUserLine,
  RiTeamLine,
} from "@remixicon/react";
import { Button } from "@/components/base/buttons/button";
import { FormModal, TextInput } from "./ui";
import { cx } from "@/utils/cx";
import { changePassword } from "../lib/api";
import { useAuth } from "../lib/auth";
import { useToast } from "../lib/useToast";
import { MAIN_APP } from "../lib/types";
import { roleNameText } from "../lib/labels";

interface NavItem {
  to: string;
  label: string;
  icon: typeof RiDashboardLine;
  perm?: string;
  end?: boolean;
}

interface NavGroup {
  label?: string;
  items: NavItem[];
}

const groups: NavGroup[] = [
  { items: [{ to: "/dashboard", label: "数据驾驶舱", icon: RiDashboardLine, end: true }] },
  {
    label: "计划管理",
    items: [
      { to: "/plans", label: "项目计划", icon: RiFileList3Line, perm: "plan.read" },
      { to: "/std", label: "标准工期", icon: RiCalendarTodoLine, perm: "std.read" },
      { to: "/boards", label: "计划看板", icon: RiBarChartBoxLine, perm: "board.project" },
      { to: "/flows", label: "审批中心", icon: RiGitPullRequestLine, perm: "plan.read" },
    ],
  },
  {
    label: "系统管理",
    items: [
      { to: "/admin/users", label: "用户管理", icon: RiTeamLine, perm: "admin.user" },
      { to: "/admin/roles", label: "角色权限", icon: RiShieldUserLine, perm: "admin.role" },
      { to: "/admin/base", label: "基础数据", icon: RiDatabase2Line, perm: "admin.org" },
      { to: "/admin/audit", label: "审计日志", icon: RiFileHistoryLine, perm: "admin.audit" },
    ],
  },
];

export function AppShell() {
  const { user, can, logout } = useAuth();
  const navigate = useNavigate();
  const toast = useToast();
  const [open, setOpen] = useState(false);
  const [pwdOpen, setPwdOpen] = useState(false);
  const [pwd, setPwd] = useState({ old: "", next: "", confirm: "" });
  const [pwdBusy, setPwdBusy] = useState(false);

  const visibleGroups = groups
    .map((group) => ({ ...group, items: group.items.filter((item) => !item.perm || can(item.perm)) }))
    .filter((group) => group.items.length > 0);

  const onLogout = () => {
    logout();
    navigate("/login", { replace: true });
  };

  const openPassword = () => {
    setPwd({ old: "", next: "", confirm: "" });
    setPwdOpen(true);
    setOpen(false);
  };

  const submitPassword = async () => {
    if (!pwd.old) {
      toast("请输入原密码", "error");
      return;
    }
    if (pwd.next.length < 6) {
      toast("新密码至少 6 位", "error");
      return;
    }
    if (pwd.next !== pwd.confirm) {
      toast("两次输入的新密码不一致", "error");
      return;
    }
    setPwdBusy(true);
    try {
      await changePassword(pwd.old, pwd.next);
      setPwdOpen(false);
      toast("密码已修改，请重新登录", "success");
      logout();
      navigate("/login", { replace: true });
    } catch (err) {
      toast(err instanceof Error ? err.message : "修改密码失败", "error");
    } finally {
      setPwdBusy(false);
    }
  };

  const nav = (
    <nav className="flex flex-col gap-6">
      {visibleGroups.map((group, gi) => (
        <div key={gi} className="flex flex-col gap-1">
          {group.label ? <p className="px-2 pb-1 text-caption-2-semibold uppercase tracking-wider text-text-quaternary">{group.label}</p> : null}
          {group.items.map((item) => (
            <NavLink
              key={item.to}
              to={item.to}
              end={item.end}
              onClick={() => setOpen(false)}
              className={({ isActive }: { isActive: boolean }) =>
                cx(
                  "group flex items-center gap-2.5 rounded-lg px-2.5 py-2 text-body-medium transition-colors",
                  isActive
                    ? "bg-background-secondary-hover font-medium text-text-primary"
                    : "text-text-tertiary hover:bg-background-secondary-hover hover:text-text-primary",
                )
              }
            >
              {({ isActive }) => (
                <>
                  <item.icon className={cx("size-4.5 shrink-0", isActive ? "text-accent-600" : "text-foreground-icon-tertiary group-hover:text-text-secondary")} aria-hidden />
                  <span className="truncate">{item.label}</span>
                </>
              )}
            </NavLink>
          ))}
        </div>
      ))}
    </nav>
  );

  const footer = (
    <div className="flex flex-col gap-2 border-t border-separator-border pt-4">
      <div className="flex items-center gap-2.5 px-1">
        <span className="flex size-8 shrink-0 items-center justify-center rounded-full bg-accent-50 text-caption-1-semibold text-accent-700">
          {(user?.display_name || user?.username || "?").slice(0, 1)}
        </span>
        <div className="min-w-0 flex-1">
          <p className="truncate text-caption-1-semibold text-text-primary">{user?.display_name || user?.username}</p>
          <p className="truncate text-caption-2-regular text-text-tertiary">{roleNameText(user?.role_code || "")}</p>
        </div>
      </div>
      <div className="flex flex-wrap items-center gap-1">
        {MAIN_APP ? (
          <a
            href={MAIN_APP}
            target="_blank"
            rel="noreferrer"
            className="flex items-center gap-1 rounded-lg px-2 py-1.5 text-caption-1-medium text-text-tertiary transition-colors hover:bg-background-secondary-hover hover:text-text-primary"
          >
            旧版系统
            <RiArrowRightUpLine className="size-3.5" aria-hidden />
          </a>
        ) : null}
        <button
          type="button"
          onClick={openPassword}
          className="flex items-center gap-1 rounded-lg px-2 py-1.5 text-caption-1-medium text-text-tertiary transition-colors hover:bg-background-secondary-hover hover:text-text-primary"
        >
          <RiLockPasswordLine className="size-3.5" aria-hidden />
          修改密码
        </button>
        <button
          type="button"
          onClick={onLogout}
          className="flex items-center gap-1 rounded-lg px-2 py-1.5 text-caption-1-medium text-text-tertiary transition-colors hover:bg-background-secondary-hover hover:text-text-error-primary"
        >
          <RiLogoutBoxRLine className="size-3.5" aria-hidden />
          退出
        </button>
      </div>
    </div>
  );

  return (
    <div className="min-h-dvh bg-background-full">
      {/* 桌面侧栏 */}
      <aside className="fixed inset-y-0 start-0 z-30 hidden w-60 flex-col justify-between gap-6 border-e border-separator-border bg-background-primary-default px-4 py-5 lg:flex">
        <div className="flex min-h-0 flex-1 flex-col gap-6 overflow-y-auto">
          <Brand />
          {nav}
        </div>
        {footer}
      </aside>

      {/* 移动端顶部条 */}
      <header className="sticky top-0 z-20 border-b border-separator-border bg-background-primary-default/95 backdrop-blur lg:hidden">
        <div className="flex items-center justify-between px-4 py-3">
          <Brand compact />
          <Button variant="ghost" size="small" onClick={() => setOpen((v) => !v)} aria-expanded={open}>
            {open ? "收起" : "菜单"}
          </Button>
        </div>
        {open ? (
          <div className="border-t border-separator-border px-4 py-4">
            {nav}
            <div className="mt-4">{footer}</div>
          </div>
        ) : null}
      </header>

      <main className="lg:ms-60">
        <div className="mx-auto flex max-w-7xl flex-col gap-6 px-4 py-6 sm:px-6 lg:px-8 lg:py-8">
          <Outlet />
        </div>
      </main>

      <FormModal
        open={pwdOpen}
        title="修改密码"
        description="修改成功后当前登录会失效，需要使用新密码重新登录。"
        onClose={() => setPwdOpen(false)}
        onSubmit={() => void submitPassword()}
        footer={
          <>
            <Button variant="secondary" size="small" type="button" onClick={() => setPwdOpen(false)}>
              取消
            </Button>
            <Button size="small" type="button" disabled={pwdBusy} onClick={() => void submitPassword()}>
              {pwdBusy ? "提交中…" : "确认修改"}
            </Button>
          </>
        }
      >
        <div className="flex flex-col gap-3">
          <TextInput
            label="原密码"
            type="password"
            autoComplete="current-password"
            value={pwd.old}
            onChange={(e) => setPwd({ ...pwd, old: e.target.value })}
          />
          <TextInput
            label="新密码"
            type="password"
            autoComplete="new-password"
            hint="至少 6 位"
            value={pwd.next}
            onChange={(e) => setPwd({ ...pwd, next: e.target.value })}
          />
          <TextInput
            label="确认新密码"
            type="password"
            autoComplete="new-password"
            value={pwd.confirm}
            onChange={(e) => setPwd({ ...pwd, confirm: e.target.value })}
          />
        </div>
      </FormModal>
    </div>
  );
}

function Brand({ compact }: { compact?: boolean }) {
  return (
    <div className="flex items-center gap-2.5">
      <span className="flex size-9 items-center justify-center rounded-xl bg-accent-600 text-body-medium font-semibold text-text-white">计</span>
      <div className="flex flex-col leading-tight">
        <span className="text-body-medium font-semibold text-text-primary">计划管理系统</span>
        {!compact ? <span className="text-caption-2-regular text-text-tertiary">项目计划 · 标准工期 · 看板</span> : null}
      </div>
    </div>
  );
}

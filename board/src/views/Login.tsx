import { useState } from "react";
import type { FormEvent } from "react";
import { Navigate, useLocation, useNavigate } from "react-router-dom";
import { Button } from "@/components/base/buttons/button";
import { TextInput } from "../components/ui";
import { useAuth } from "../lib/auth";
import { getToken } from "../lib/api";

export function LoginView() {
  const { login, user } = useAuth();
  const navigate = useNavigate();
  const location = useLocation();
  const [username, setUsername] = useState("");
  const [password, setPassword] = useState("");
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");

  const from = (location.state as { from?: string } | null)?.from || "/dashboard";
  if (getToken() && user) return <Navigate to={from} replace />;

  const submit = async (e: FormEvent) => {
    e.preventDefault();
    if (!username.trim() || !password) {
      setError("请输入用户名和密码");
      return;
    }
    setBusy(true);
    setError("");
    try {
      await login(username.trim(), password);
      navigate(from, { replace: true });
    } catch (err) {
      setError(err instanceof Error ? err.message : "登录失败");
    } finally {
      setBusy(false);
    }
  };

  return (
    <div className="grid min-h-dvh bg-background-full lg:grid-cols-2">
      <div className="hidden flex-col justify-between border-e border-separator-border bg-background-primary-default p-10 lg:flex">
        <div className="flex items-center gap-2.5">
          <span className="flex size-9 items-center justify-center rounded-xl bg-accent-600 text-body-medium font-semibold text-text-white">计</span>
          <span className="text-body-medium font-semibold text-text-primary">计划管理系统</span>
        </div>
        <div className="flex max-w-md flex-col gap-4">
          <h1 className="text-display-2-semibold tracking-tight text-text-primary">项目计划，一条主线管到底。</h1>
          <p className="text-body-medium text-text-tertiary">
            标准工期模板、CPM 自动排期、多版本基线对比、三级审批与红黄绿灯看板。集团、区域、城市公司与项目的计划数据集中在一处。
          </p>
          <div className="grid grid-cols-2 gap-3 pt-2">
            {[
              ["CPM 自动排期", "FS/SS/FF/SF 与滞后量"],
              ["版本基线对比", "草稿、调整与基线留痕"],
              ["三级审批流", "区域 → 城市 → 集团"],
              ["红黄绿灯", "偏差与延误一眼可见"],
            ].map(([title, desc]) => (
              <div key={title} className="rounded-2xl border border-border-button-default bg-background-secondary-default p-3">
                <p className="text-caption-1-semibold text-text-primary">{title}</p>
                <p className="mt-0.5 text-caption-2-regular text-text-tertiary">{desc}</p>
              </div>
            ))}
          </div>
        </div>
        <p className="text-caption-1 text-text-tertiary">房地产项目计划管理 · 内网部署</p>
      </div>

      <div className="flex items-center justify-center px-6 py-16">
        <form onSubmit={submit} className="flex w-full max-w-sm flex-col gap-5" noValidate>
          <div className="flex flex-col gap-1.5">
            <span className="flex size-9 items-center justify-center rounded-xl bg-accent-600 text-body-medium font-semibold text-text-white lg:hidden">计</span>
            <h2 className="mt-2 text-title-2-semibold text-text-primary">登录</h2>
            <p className="text-body-medium text-text-tertiary">使用系统账号登录，初始密码见管理员通知。</p>
          </div>
          <TextInput label="用户名" value={username} autoComplete="username" autoFocus placeholder="如 admin" onChange={(e) => setUsername(e.target.value)} />
          <TextInput
            label="密码"
            type="password"
            value={password}
            autoComplete="current-password"
            placeholder="请输入密码"
            onChange={(e) => setPassword(e.target.value)}
          />
          {error ? <p className="rounded-lg bg-utility-error-50 px-3 py-2 text-caption-1-semibold text-text-error-primary">{error}</p> : null}
          <Button type="submit" size="medium" disabled={busy}>
            {busy ? "登录中…" : "登录"}
          </Button>
          <p className="text-caption-1 text-text-tertiary">忘记密码请联系系统管理员重置。</p>
        </form>
      </div>
    </div>
  );
}

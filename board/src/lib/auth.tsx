/** 登录态与权限上下文：token 持久化在 pm_token，/api/auth/me 提供用户、权限与可见范围。 */
import { createContext, useCallback, useContext, useEffect, useMemo, useState } from "react";
import type { ReactNode } from "react";
import { api, ApiError, cachedUser, getToken, logoutRemote, me as fetchMe, setToken, cacheUser } from "./api";
import type { LoginResult, Me, User } from "./types";

type AuthUser = User & { perms: string[]; all?: boolean; org_ids?: number[]; project_ids?: number[] };

function toAuthUser(me: Me): AuthUser {
  return { ...me.user, perms: me.perms || [], all: me.all, org_ids: me.org_ids, project_ids: me.project_ids };
}

interface AuthState {
  user: AuthUser | null;
  loading: boolean;
  /** 请求被拒（401/403）时置为 true，页面可跳登录。 */
  expired: boolean;
  can: (code: string) => boolean;
  login: (username: string, password: string) => Promise<void>;
  logout: () => void;
  refresh: () => Promise<void>;
}

const AuthContext = createContext<AuthState | null>(null);

export function AuthProvider({ children }: { children: ReactNode }) {
  const [user, setUser] = useState<AuthUser | null>(() => {
    if (!getToken()) return null;
    const cached = cachedUser();
    return cached ? { ...cached, perms: cached.perms || [] } : null;
  });
  const [loading, setLoading] = useState(Boolean(getToken()));
  const [expired, setExpired] = useState(false);

  const load = useCallback(async () => {
    if (!getToken()) {
      setUser(null);
      setLoading(false);
      return;
    }
    try {
      const data = await fetchMe();
      setUser(toAuthUser(data));
      cacheUser(toAuthUser(data));
      setExpired(false);
    } catch (err) {
      if (err instanceof ApiError && (err.status === 401 || err.status === 403)) {
        setToken(null);
        setUser(null);
        setExpired(true);
      }
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    void load();
  }, [load]);

  useEffect(() => {
    const onFocus = () => {
      if (!getToken()) setExpired(true);
    };
    window.addEventListener("focus", onFocus);
    return () => window.removeEventListener("focus", onFocus);
  }, []);

  const login = useCallback(async (username: string, password: string) => {
    const result: LoginResult = await api.post<LoginResult>("/api/auth/login", { username, password });
    if (!result?.token) throw new Error("登录响应缺少 token");
    setToken(result.token);
    cacheUser(result.user);
    const data = await fetchMe();
    setUser(toAuthUser(data));
    cacheUser(toAuthUser(data));
    setExpired(false);
  }, []);

  const logout = useCallback(() => {
    logoutRemote();
    setToken(null);
    try {
      localStorage.removeItem("pm_user");
      localStorage.removeItem("pm_token");
    } catch {
      /* ignore */
    }
    setUser(null);
    setExpired(false);
  }, []);

  const can = useCallback(
    (code: string) => {
      if (!user) return false;
      if (user.all) return true;
      const perms = user.perms || [];
      return perms.includes("*") || perms.includes(code);
    },
    [user],
  );

  const value = useMemo<AuthState>(
    () => ({ user, loading, expired, can, login, logout, refresh: load }),
    [user, loading, expired, can, login, logout, load],
  );

  return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>;
}

export function useAuth(): AuthState {
  const ctx = useContext(AuthContext);
  if (!ctx) throw new Error("useAuth 必须在 AuthProvider 内使用");
  return ctx;
}

/** 权限不足的占位页。 */
export function NoPermission({ perm }: { perm: string }) {
  return (
    <div className="flex flex-col items-center justify-center gap-2 py-24 text-center">
      <p className="text-title-3-semibold text-text-primary">没有访问权限</p>
      <p className="text-body-medium text-text-tertiary">
        当前账号缺少 <code className="rounded bg-background-secondary-default px-1.5 py-0.5 text-caption-1">{perm}</code>，请联系系统管理员分配。
      </p>
    </div>
  );
}

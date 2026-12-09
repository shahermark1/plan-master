/** 与 plan-master 后端交互的统一封装：JSON 信封 {code,msg,data}、Bearer token、下载与上传。 */
import type { LoginResult, Me, User } from "./types";

export { MAIN_APP } from "./types";

const TOKEN_KEY = "pm_token";
const USER_KEY = "pm_user";

export class ApiError extends Error {
  status: number;
  code?: number;
  constructor(status: number, message: string, code?: number) {
    super(message);
    this.status = status;
    this.code = code;
  }
}

export function getToken(): string | null {
  try {
    return localStorage.getItem(TOKEN_KEY);
  } catch {
    return null;
  }
}

export function setToken(token: string | null) {
  try {
    if (token) localStorage.setItem(TOKEN_KEY, token);
    else localStorage.removeItem(TOKEN_KEY);
  } catch {
    /* 隐私模式忽略 */
  }
}

export function cacheUser(payload: unknown) {
  try {
    localStorage.setItem(USER_KEY, JSON.stringify(payload));
  } catch {
    /* ignore */
  }
}

export function cachedUser(): (User & { perms?: string[]; all?: boolean; org_ids?: number[]; project_ids?: number[] }) | null {
  try {
    const raw = localStorage.getItem(USER_KEY);
    return raw ? JSON.parse(raw) : null;
  } catch {
    return null;
  }
}

interface Envelope<T> {
  code: number;
  msg: string;
  data: T;
}

type Query = Record<string, string | number | boolean | null | undefined>;

function withQuery(path: string, query?: Query): string {
  if (!query) return path;
  const parts: string[] = [];
  for (const [k, v] of Object.entries(query)) {
    if (v === undefined || v === null || v === "") continue;
    parts.push(`${encodeURIComponent(k)}=${encodeURIComponent(String(v))}`);
  }
  return parts.length ? `${path}?${parts.join("&")}` : path;
}

function unauthorized() {
  setToken(null);
  try {
    localStorage.removeItem(USER_KEY);
  } catch {
    /* ignore */
  }
  const hash = window.location.hash || "";
  if (!hash.startsWith("#/login")) window.location.hash = "#/login";
}

async function request<T>(method: string, path: string, body?: unknown, query?: Query): Promise<T> {
  const headers: Record<string, string> = {};
  const token = getToken();
  if (token) headers.Authorization = `Bearer ${token}`;
  let payload: BodyInit | undefined;
  if (body instanceof FormData) {
    payload = body;
  } else if (body !== undefined) {
    headers["Content-Type"] = "application/json";
    payload = JSON.stringify(body);
  }

  const res = await fetch(withQuery(path, query), { method, headers, body: payload });
  let envelope: Envelope<T> | null = null;
  try {
    envelope = (await res.json()) as Envelope<T>;
  } catch {
    envelope = null;
  }
  if (res.status === 401 || res.status === 403) unauthorized();
  if (!res.ok) throw new ApiError(res.status, envelope?.msg || `请求失败（HTTP ${res.status}）`, envelope?.code);
  if (!envelope) throw new ApiError(res.status, "响应不是有效的 JSON");
  if (envelope.code !== 0) throw new ApiError(res.status, envelope.msg || "请求失败", envelope.code);
  return envelope.data;
}

export const api = {
  get: <T>(path: string, query?: Query) => request<T>("GET", path, undefined, query),
  post: <T = unknown>(path: string, body?: unknown, query?: Query) => request<T>("POST", path, body, query),
  put: <T = unknown>(path: string, body?: unknown, query?: Query) => request<T>("PUT", path, body, query),
  del: <T = unknown>(path: string) => request<T>("DELETE", path),
  upload: <T = unknown>(path: string, file: File) => {
    const form = new FormData();
    form.append("file", file);
    return request<T>("POST", path, form);
  },
};

export async function login(username: string, password: string): Promise<LoginResult> {
  const data = await request<LoginResult>("POST", "/api/auth/login", { username, password });
  if (!data?.token) throw new ApiError(200, "登录响应缺少 token");
  return data;
}

export function me(): Promise<Me> {
  return api.get<Me>("/api/auth/me");
}

/** 当前账号自助修改密码。 */
export function changePassword(oldPassword: string, newPassword: string): Promise<unknown> {
  return api.put("/api/auth/password", { old_password: oldPassword, new_password: newPassword });
}

/** 通知服务端注销 token；失败不阻塞本地退出。 */
export function logoutRemote(): void {
  void api.post("/api/auth/logout").catch(() => undefined);
}

/** 带 token 的导出下载。 */
export async function downloadFile(path: string): Promise<void> {
  const token = getToken() || "";
  const sep = path.includes("?") ? "&" : "?";
  const res = await fetch(`/api${path}${sep}token=${encodeURIComponent(token)}`);
  if (!res.ok) {
    let msg = "导出失败";
    try {
      const body = (await res.json()) as { msg?: string };
      if (body.msg) msg = body.msg;
    } catch {
      /* ignore */
    }
    throw new Error(msg);
  }
  const blob = await res.blob();
  const disposition = res.headers.get("Content-Disposition") || "";
  let name = "export.xlsx";
  const match = disposition.match(/filename\*=UTF-8''([^;]+)/i);
  if (match) name = decodeURIComponent(match[1]);
  const url = URL.createObjectURL(blob);
  const a = document.createElement("a");
  a.href = url;
  a.download = name;
  a.click();
  URL.revokeObjectURL(url);
}

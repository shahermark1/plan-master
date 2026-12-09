import { useEffect, useMemo, useState } from "react";
import { RiAddLine, RiRefreshLine } from "@remixicon/react";
import { Button } from "@/components/base/buttons/button";
import { useAuth } from "../../lib/auth";
import { api } from "../../lib/api";
import type { Org, Project, Role, User } from "../../lib/types";
import { roleNameText, scopeText } from "../../lib/labels";
import { EmptyState, ErrorState, FormGrid, FormModal, LoadingState, PageHeader, SelectBox, SimpleTable, TextInput, ToneChip, useConfirm } from "../../components/ui";
import type { Column } from "../../components/ui";
import { useToast } from "../../lib/useToast";

interface UserItem extends User {
  project_ids?: number[];
}

export function AdminUsersView() {
  const toast = useToast();
  const { user: me } = useAuth();
  const { confirm, node: confirmNode } = useConfirm();
  const [users, setUsers] = useState<UserItem[]>([]);
  const [projects, setProjects] = useState<Project[]>([]);
  const [orgs, setOrgs] = useState<Org[]>([]);
  const [roles, setRoles] = useState<Role[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");
  const [q, setQ] = useState("");

  const [edit, setEdit] = useState<UserItem | null>(null);
  const [createOpen, setCreateOpen] = useState(false);
  const [resetUser, setResetUser] = useState<UserItem | null>(null);
  const [password, setPassword] = useState("");
  const [busy, setBusy] = useState(false);

  const emptyForm = { username: "", display_name: "", password: "", role_code: "city", org_id: 0, status: "active", project_ids: [] as number[] };
  const [form, setForm] = useState(emptyForm);

  const load = () => {
    setLoading(true);
    setError("");
    Promise.all([
      api.get<{ users: UserItem[]; projects?: Record<string, number[]> }>("/api/users"),
      api.get<Project[]>("/api/projects"),
      api.get<Org[]>("/api/orgs"),
      api.get<Role[]>("/api/roles"),
    ])
      .then(([userData, projectList, orgList, roleList]) => {
        const map = userData.projects || {};
        setUsers(
          (userData.users || []).map((u) => ({
            ...u,
            project_ids: u.project_ids?.length ? u.project_ids : map[String(u.id)] || [],
          })),
        );
        setProjects(projectList || []);
        setOrgs(orgList || []);
        setRoles(roleList || []);
      })
      .catch((err) => setError(err instanceof Error ? err.message : "加载失败"))
      .finally(() => setLoading(false));
  };

  useEffect(load, []);

  const filtered = useMemo(() => {
    const key = q.trim().toLowerCase();
    if (!key) return users;
    return users.filter((u) => [u.username, u.display_name, u.role_code].some((v) => String(v || "").toLowerCase().includes(key)));
  }, [users, q]);

  const create = async () => {
    setBusy(true);
    try {
      const payload: Record<string, unknown> = {
        username: form.username.trim(),
        display_name: form.display_name.trim(),
        role_code: form.role_code,
        org_id: form.org_id || null,
      };
      if (form.password.trim()) payload.password = form.password.trim();
      if (form.project_ids.length) payload.project_ids = form.project_ids;
      await api.post("/api/users", payload);
      toast("用户已创建", "success");
      setCreateOpen(false);
      setForm(emptyForm);
      load();
    } catch (err) {
      toast(err instanceof Error ? err.message : "创建失败", "error");
    } finally {
      setBusy(false);
    }
  };

  const saveEdit = async () => {
    if (!edit) return;
    setBusy(true);
    try {
      await api.put(`/api/users/${edit.id}`, {
        display_name: form.display_name.trim(),
        role_code: form.role_code,
        org_id: form.org_id || null,
        status: form.status,
        project_ids: form.project_ids,
      });
      toast("已保存", "success");
      setEdit(null);
      load();
    } catch (err) {
      toast(err instanceof Error ? err.message : "保存失败", "error");
    } finally {
      setBusy(false);
    }
  };

  const resetPassword = async () => {
    if (!resetUser || !password.trim()) {
      toast("请输入新密码", "error");
      return;
    }
    setBusy(true);
    try {
      await api.post(`/api/users/${resetUser.id}/reset`, { password: password.trim() });
      toast("密码已重置", "success");
      setResetUser(null);
      setPassword("");
    } catch (err) {
      toast(err instanceof Error ? err.message : "重置失败", "error");
    } finally {
      setBusy(false);
    }
  };

  const removeUser = (u: UserItem) => {
    confirm(
      `删除用户 ${u.username}？`,
      async () => {
        try {
          await api.del(`/api/users/${u.id}`);
          toast("已删除", "success");
          load();
        } catch (err) {
          toast(err instanceof Error ? err.message : "删除失败", "error");
        }
      },
      "删除后该账号无法登录，历史审计记录保留。",
      true,
    );
  };

  const openEdit = (u: UserItem) => {
    setEdit(u);
    setForm({
      username: u.username,
      display_name: u.display_name,
      password: "",
      role_code: u.role_code,
      org_id: u.org_id || 0,
      status: u.status || "active",
      project_ids: u.project_ids || [],
    });
  };

  const columns: Column<UserItem>[] = [
    {
      key: "username",
      title: "账号",
      render: (row) => (
        <div>
          <p className="font-medium text-text-primary">{row.username}</p>
          <p className="text-caption-2-regular text-text-tertiary">{row.display_name || "—"}</p>
        </div>
      ),
    },
    {
      key: "role",
      title: "角色",
      render: (row) => (
        <div className="flex flex-col">
          <span className="text-caption-1 text-text-primary">{roleNameText(row.role_code)}</span>
          <span className="text-caption-2-regular text-text-tertiary">{scopeText(roles.find((r) => r.code === row.role_code)?.data_scope || "")}</span>
        </div>
      ),
    },
    { key: "org", title: "组织", render: (row) => <span className="text-caption-1 text-text-secondary">{orgs.find((o) => o.id === row.org_id)?.name || "—"}</span> },
    { key: "status", title: "状态", render: (row) => <ToneChip tone={row.status === "enabled" || row.status === "active" ? "success" : "danger"}>{row.status === "enabled" || row.status === "active" ? "启用" : "停用"}</ToneChip> },
    {
      key: "projects",
      title: "项目授权",
      render: (row) =>
        row.role_code === "city" ? (
          <span className="text-caption-1 text-text-tertiary">{row.project_ids?.length ? `${row.project_ids.length} 个` : "全部"}</span>
        ) : (
          <span className="text-caption-1 text-text-tertiary">—</span>
        ),
    },
    { key: "login", title: "最后登录", render: (row) => <span className="whitespace-nowrap text-caption-1 text-text-tertiary">{row.last_login || "—"}</span> },
    {
      key: "actions",
      title: "操作",
      align: "end",
      render: (row) => (
        <div className="flex items-center justify-end gap-1">
          <Button variant="ghost" size="small" onClick={() => openEdit(row)}>
            编辑
          </Button>
          <Button variant="ghost" size="small" onClick={() => setResetUser(row)}>
            重置密码
          </Button>
          <Button variant="ghost" size="small" onClick={() => removeUser(row)} disabled={row.id === me?.id}>
            删除
          </Button>
        </div>
      ),
    },
  ];

  if (loading) return <LoadingState />;
  if (error) return <ErrorState text={error} onRetry={load} />;

  const projectPicker = (value: number[], onChange: (v: number[]) => void) => (
    <div className="max-h-48 overflow-auto rounded-xl border border-border-button-default p-2">
      {projects.length ? (
        projects.map((p) => (
          <label key={p.id} className="flex items-center gap-2 rounded px-1 py-1 text-caption-1 text-text-secondary">
            <input
              type="checkbox"
              checked={value.includes(p.id)}
              onChange={(e) => onChange(e.target.checked ? [...value, p.id] : value.filter((v) => v !== p.id))}
              className="size-4 accent-accent-600"
            />
            {p.name}
          </label>
        ))
      ) : (
        <p className="px-1 py-2 text-caption-1 text-text-tertiary">暂无项目</p>
      )}
    </div>
  );

  return (
    <div className="flex flex-col gap-6">
      <PageHeader
        title="用户管理"
        description="账号、角色、组织与项目授权；城市公司专员按项目授权过滤数据范围。"
        actions={
          <>
            <Button variant="secondary" size="small" leadingIcon={RiRefreshLine} onClick={load}>
              刷新
            </Button>
            <Button size="small" leadingIcon={RiAddLine} onClick={() => (setForm(emptyForm), setCreateOpen(true))}>
              新建用户
            </Button>
          </>
        }
      />

      <section className="rounded-3xl border border-border-button-default bg-background-primary-default p-5 shadow-xs">
        <div className="mb-4 flex items-center gap-2">
          <input
            value={q}
            onChange={(e) => setQ(e.target.value)}
            placeholder="搜索账号或姓名"
            className="h-9 w-full max-w-xs rounded-md border border-border-button-default bg-background-primary-default px-2.5 text-body-medium shadow-xs outline-none placeholder:text-text-placeholder focus-visible:ring-2 focus-visible:ring-border-focus-ring/60"
          />
          <span className="text-caption-1 text-text-tertiary">{filtered.length} 个账号</span>
        </div>
        <SimpleTable columns={columns} rows={filtered} rowKey={(row) => row.id} empty={<EmptyState text="没有匹配的用户" />} />
      </section>

      <FormModal
        open={createOpen}
        title="新建用户"
        description="密码缺省为 Pass@123，首次登录后应立即修改。"
        onClose={() => setCreateOpen(false)}
        onSubmit={create}
        footer={
          <>
            <Button variant="secondary" size="small" type="button" onClick={() => setCreateOpen(false)}>
              取消
            </Button>
            <Button size="small" type="button" onClick={create} disabled={busy}>
              {busy ? "创建中…" : "创建"}
            </Button>
          </>
        }
      >
        <div className="flex flex-col gap-4">
          <FormGrid>
            <TextInput label="登录账号" required value={form.username} onChange={(e) => setForm({ ...form, username: e.target.value })} />
            <TextInput label="姓名" value={form.display_name} onChange={(e) => setForm({ ...form, display_name: e.target.value })} />
          </FormGrid>
          <FormGrid>
            <SelectBox label="角色" value={form.role_code} onChange={(v) => setForm({ ...form, role_code: v })} options={roles.map((r) => ({ value: r.code, label: r.name }))} />
            <SelectBox
              label="组织"
              value={String(form.org_id)}
              onChange={(v) => setForm({ ...form, org_id: Number(v) })}
              options={[{ value: "0", label: "不指定" }, ...orgs.map((o) => ({ value: String(o.id), label: `${"　".repeat(Math.max(o.level - 1, 0))}${o.name}` }))]}
            />
          </FormGrid>
          <TextInput label="初始密码（缺省 Pass@123）" value={form.password} onChange={(e) => setForm({ ...form, password: e.target.value })} />
          <div>
            <p className="mb-1 text-caption-1-semibold text-text-secondary">项目授权（城市公司专员）</p>
            {projectPicker(form.project_ids, (v) => setForm({ ...form, project_ids: v }))}
          </div>
        </div>
      </FormModal>

      <FormModal
        open={Boolean(edit)}
        title={`编辑用户 · ${edit?.username || ""}`}
        onClose={() => setEdit(null)}
        onSubmit={saveEdit}
        footer={
          <>
            <Button variant="secondary" size="small" type="button" onClick={() => setEdit(null)}>
              取消
            </Button>
            <Button size="small" type="button" onClick={saveEdit} disabled={busy}>
              {busy ? "保存中…" : "保存"}
            </Button>
          </>
        }
      >
        <div className="flex flex-col gap-4">
          <FormGrid>
            <TextInput label="姓名" value={form.display_name} onChange={(e) => setForm({ ...form, display_name: e.target.value })} />
            <SelectBox label="角色" value={form.role_code} onChange={(v) => setForm({ ...form, role_code: v })} options={roles.map((r) => ({ value: r.code, label: r.name }))} />
          </FormGrid>
          <FormGrid>
            <SelectBox
              label="组织"
              value={String(form.org_id)}
              onChange={(v) => setForm({ ...form, org_id: Number(v) })}
              options={[{ value: "0", label: "不指定" }, ...orgs.map((o) => ({ value: String(o.id), label: `${"　".repeat(Math.max(o.level - 1, 0))}${o.name}` }))]}
            />
            <SelectBox
              label="状态"
              value={form.status}
              onChange={(v) => setForm({ ...form, status: v })}
              options={[
                { value: "active", label: "启用" },
                { value: "disabled", label: "停用" },
              ]}
            />
          </FormGrid>
          <div>
            <p className="mb-1 text-caption-1-semibold text-text-secondary">项目授权</p>
            {projectPicker(form.project_ids, (v) => setForm({ ...form, project_ids: v }))}
          </div>
        </div>
      </FormModal>

      <FormModal
        open={Boolean(resetUser)}
        title={`重置密码 · ${resetUser?.username || ""}`}
        onClose={() => {
          setResetUser(null);
          setPassword("");
        }}
        onSubmit={resetPassword}
        size="sm"
        footer={
          <>
            <Button variant="secondary" size="small" type="button" onClick={() => setResetUser(null)}>
              取消
            </Button>
            <Button size="small" type="button" onClick={resetPassword} disabled={busy}>
              {busy ? "重置中…" : "重置"}
            </Button>
          </>
        }
      >
        <TextInput label="新密码" type="text" value={password} onChange={(e) => setPassword(e.target.value)} />
      </FormModal>

      {confirmNode}
    </div>
  );
}

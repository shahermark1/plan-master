import { Fragment, useEffect, useMemo, useState } from "react";
import { RiSaveLine } from "@remixicon/react";
import { Button } from "@/components/base/buttons/button";
import { api } from "../../lib/api";
import type { Perm, Role } from "../../lib/types";
import { scopeText } from "../../lib/labels";
import { ErrorState, LoadingState, PageHeader, ToneChip } from "../../components/ui";
import { useToast } from "../../lib/useToast";

const GROUP_LABEL: Record<string, string> = {
  std: "标准工期",
  project: "项目",
  plan: "计划",
  board: "看板",
  admin: "系统管理",
};

export function AdminRolesView() {
  const toast = useToast();
  const [perms, setPerms] = useState<Perm[]>([]);
  const [roles, setRoles] = useState<Role[]>([]);
  const [draft, setDraft] = useState<Record<string, string[]>>({});
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");
  const [busy, setBusy] = useState("");

  const load = () => {
    setLoading(true);
    setError("");
    Promise.all([api.get<Perm[]>("/api/perms"), api.get<Role[]>("/api/roles")])
      .then(([permList, roleList]) => {
        setPerms(permList || []);
        setRoles(roleList || []);
        const map: Record<string, string[]> = {};
        for (const r of roleList || []) map[r.code] = [...(r.perms || [])];
        setDraft(map);
      })
      .catch((err) => setError(err instanceof Error ? err.message : "加载失败"))
      .finally(() => setLoading(false));
  };

  useEffect(load, []);

  const groups = useMemo(() => {
    const map = new Map<string, Perm[]>();
    for (const p of perms) {
      const key = p.code.split(".")[0] || "other";
      const list = map.get(key) || [];
      list.push(p);
      map.set(key, list);
    }
    return Array.from(map.entries());
  }, [perms]);

  const toggle = (roleCode: string, perm: string, checked: boolean) => {
    setDraft((d) => {
      const list = d[roleCode] || [];
      return { ...d, [roleCode]: checked ? Array.from(new Set([...list, perm])) : list.filter((v) => v !== perm) };
    });
  };

  const save = async (role: Role) => {
    setBusy(role.code);
    try {
      await api.put(`/api/roles/${role.code}`, { perms: draft[role.code] || [] });
      toast(`已保存「${role.name}」的权限`, "success");
      setRoles((list) => list.map((r) => (r.code === role.code ? { ...r, perms: draft[role.code] || [] } : r)));
    } catch (err) {
      toast(err instanceof Error ? err.message : "保存失败", "error");
    } finally {
      setBusy("");
    }
  };

  const isOn = (roleCode: string, perm: string) => {
    const list = draft[roleCode] || [];
    return list.includes("*") || list.includes(perm);
  };

  if (loading) return <LoadingState />;
  if (error) return <ErrorState text={error} onRetry={load} />;

  return (
    <div className="flex flex-col gap-6">
      <PageHeader title="角色权限" description="勾选即生效；系统管理员固定拥有全部权限，不可修改。" />

      <section className="overflow-hidden rounded-3xl border border-border-button-default bg-background-primary-default shadow-xs">
        <div className="flex items-center justify-between gap-3 border-b border-border-separator-border px-5 py-4">
          <div>
            <h2 className="text-title-3-semibold text-text-primary">权限矩阵</h2>
            <p className="text-caption-1 text-text-tertiary">共 {roles.length} 个角色 · {perms.length} 项权限</p>
          </div>
          <ToneChip tone="info">数据范围：全集团 / 本组织 / 授权项目</ToneChip>
        </div>
        <div className="bui-table overflow-auto">
          <table className="w-full border-separate border-spacing-0">
            <thead className="sticky top-0 z-10 bg-background-secondary-default">
              <tr>
                <th className="min-w-52 border-b border-border-separator-border px-4 py-2.5 text-start text-caption-1-semibold text-text-tertiary">权限</th>
                {roles.map((r) => (
                  <th key={r.code} className="min-w-32 border-b border-border-separator-border px-3 py-2 text-center">
                    <p className="text-caption-1-semibold text-text-primary">{r.name}</p>
                    <p className="text-caption-2-regular text-text-tertiary">{scopeText(r.data_scope)}</p>
                  </th>
                ))}
              </tr>
            </thead>
            <tbody>
              {groups.map(([key, group]) => (
                <Fragment key={key}>
                  <tr>
                    <td colSpan={roles.length + 1} className="border-b border-border-separator-border bg-background-secondary-default px-4 py-1.5 text-caption-2-semibold uppercase tracking-wide text-text-tertiary">
                      {GROUP_LABEL[key] || key}
                    </td>
                  </tr>
                  {group.map((perm) => (
                    <tr key={perm.code} className="hover:bg-background-secondary-hover">
                      <td className="border-b border-border-separator-border px-4 py-2">
                        <p className="text-caption-1 text-text-primary">{perm.name}</p>
                        <p className="font-mono text-caption-2-regular text-text-quaternary">{perm.code}</p>
                      </td>
                      {roles.map((r) => {
                        const builtinAdmin = r.builtin === 1 && r.code === "admin";
                        return (
                          <td key={r.code} className="border-b border-border-separator-border px-3 py-2 text-center">
                            <input
                              type="checkbox"
                              aria-label={`${r.name} ${perm.name}`}
                              checked={isOn(r.code, perm.code)}
                              disabled={builtinAdmin}
                              onChange={(e) => toggle(r.code, perm.code, e.target.checked)}
                              className="size-4 accent-accent-600 disabled:opacity-40"
                            />
                          </td>
                        );
                      })}
                    </tr>
                  ))}
                </Fragment>
              ))}
            </tbody>
          </table>
        </div>
        <div className="flex flex-wrap items-center gap-2 border-t border-border-separator-border px-5 py-3">
          {roles
            .filter((r) => r.code !== "admin")
            .map((r) => (
              <Button key={r.code} variant="secondary" size="small" leadingIcon={RiSaveLine} onClick={() => save(r)} disabled={busy === r.code}>
                {busy === r.code ? "保存中…" : `保存 ${r.name}`}
              </Button>
            ))}
        </div>
      </section>
    </div>
  );
}

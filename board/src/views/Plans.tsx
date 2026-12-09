import { useEffect, useMemo, useState } from "react";
import { Link, useNavigate, useSearchParams } from "react-router-dom";
import { RiAddLine, RiGitPullRequestLine, RiSearchLine, RiSortAsc, RiSortDesc } from "@remixicon/react";
import { Button } from "@/components/base/buttons/button";
import { useAuth } from "../lib/auth";
import { api } from "../lib/api";
import type { Calendar, Org, PlanRow, Project, StdRow } from "../lib/types";
import { planStateText, planStateTone, versionKindText } from "../lib/labels";
import { EmptyState, ErrorState, FormGrid, FormModal, LoadingState, PageHeader, Section, SelectBox, SimpleTable, TextInput, ToneChip } from "../components/ui";
import type { Column } from "../components/ui";
import { useToast } from "../lib/useToast";

export function PlansView() {
  const { can } = useAuth();
  const navigate = useNavigate();
  const toast = useToast();
  const [params] = useSearchParams();
  const [rows, setRows] = useState<PlanRow[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");
  const [q, setQ] = useState("");
  const [org, setOrg] = useState("");
  const [orgs, setOrgs] = useState<Org[]>([]);
  const [sort, setSort] = useState<{ key: "project_start" | "project_finish" | "item_count" | "id"; desc: boolean }>({ key: "id", desc: true });
  const [page, setPage] = useState(1);
  const size = 12;

  const [createOpen, setCreateOpen] = useState(false);
  const [projects, setProjects] = useState<Project[]>([]);
  const [stds, setStds] = useState<StdRow[]>([]);
  const [calendars, setCalendars] = useState<Calendar[]>([]);
  const [form, setForm] = useState({ project_id: 0, std_version_id: 0, calendar_id: 1, name: "" });
  const [creating, setCreating] = useState(false);
  const [formError, setFormError] = useState("");

  useEffect(() => {
    let alive = true;
    setLoading(true);
    api
      .get<PlanRow[]>("/api/plans")
      .then((data) => alive && setRows(data || []))
      .catch((err) => alive && setError(err instanceof Error ? err.message : "加载失败"))
      .finally(() => alive && setLoading(false));
    api
      .get<Org[]>("/api/orgs")
      .then((data) => alive && setOrgs(data || []))
      .catch(() => undefined);
    return () => {
      alive = false;
    };
  }, []);

  useEffect(() => {
    const projectId = Number(params.get("project") || 0);
    if (projectId) setQ(String(projectId));
    if (params.get("create") === "1") void openCreate();
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [params]);

  const filtered = useMemo(() => {
    const key = q.trim().toLowerCase();
    const list = rows.filter((row) => {
      if (org && String(row.org_id) !== org) return false;
      if (!key) return true;
      return [row.project_name, row.project_code, row.name, row.org_name, String(row.id)].some((v) => String(v || "").toLowerCase().includes(key));
    });
    return list.sort((a, b) => {
      const dir = sort.desc ? -1 : 1;
      const av = (a[sort.key] as string | number) ?? "";
      const bv = (b[sort.key] as string | number) ?? "";
      return av > bv ? dir : av < bv ? -dir : 0;
    });
  }, [rows, q, org, sort]);

  const pages = Math.max(Math.ceil(filtered.length / size), 1);
  const current = filtered.slice((page - 1) * size, page * size);

  async function openCreate() {
    setCreateOpen(true);
    setFormError("");
    if (!projects.length) {
      api
        .get<Project[]>("/api/projects")
        .then((data) => setProjects(data || []))
        .catch(() => undefined);
    }
    if (!stds.length) {
      api.get<StdRow[]>("/api/std")
        .then((data) => setStds((data || []).filter((s) => s.current_version_id)))
        .catch(() => undefined);
    }
    if (!calendars.length) {
      api
        .get<Calendar[]>("/api/calendars")
        .then((data) => setCalendars(data || []))
        .catch(() => undefined);
    }
  }

  async function submitCreate() {
    if (!form.project_id) {
      setFormError("请选择项目");
      return;
    }
    if (!form.std_version_id) {
      setFormError("请选择标准工期版本");
      return;
    }
    setCreating(true);
    setFormError("");
    try {
      const payload: Record<string, unknown> = {
        project_id: form.project_id,
        std_version_id: form.std_version_id,
        calendar_id: form.calendar_id || 1,
      };
      if (form.name.trim()) payload.name = form.name.trim();
      const data = await api.post<{ id: number }>("/api/plans", payload);
      toast("计划已创建", "success");
      setCreateOpen(false);
      navigate(`/plans/${data?.id}`);
    } catch (err) {
      setFormError(err instanceof Error ? err.message : "创建失败");
    } finally {
      setCreating(false);
    }
  }

  const columns: Column<PlanRow>[] = [
    {
      key: "project",
      title: "项目",
      render: (row) => (
        <div className="min-w-40">
          <Link to={`/plans/${row.id}`} className="font-medium text-text-primary hover:text-accent-700">
            {row.project_name}
          </Link>
          <p className="text-caption-2-regular text-text-tertiary">
            {row.org_name || "-"}
            {row.project_code ? ` · ${row.project_code}` : ""}
          </p>
        </div>
      ),
    },
    {
      key: "name",
      title: "计划名称",
      render: (row) => <span className="text-text-secondary">{row.name || `${row.project_name} 实施计划`}</span>,
    },
    {
      key: "version",
      title: "版本",
      render: (row) => (
        <span className="whitespace-nowrap text-caption-1 text-text-tertiary">
          V{row.version_no} · {versionKindText(row.version_kind)}
        </span>
      ),
    },
    {
      key: "state",
      title: "状态",
      render: (row) => <ToneChip tone={planStateTone(row.state)}>{planStateText(row.state)}</ToneChip>,
    },
    {
      key: "items",
      title: "节点",
      align: "end",
      render: (row) => <span className="tabular-nums text-text-secondary">{row.item_count}</span>,
    },
    {
      key: "window",
      title: "计划周期",
      render: (row) => (
        <span className="whitespace-nowrap text-caption-1 text-text-tertiary">
          {row.project_start || "—"} ~ {row.project_finish || "—"}
        </span>
      ),
    },
    {
      key: "actions",
      title: "操作",
      align: "end",
      render: (row) => (
        <div className="flex items-center justify-end gap-1">
          <Button variant="ghost" size="small" onClick={() => navigate(`/plans/${row.id}`)}>
            详情
          </Button>
          <Button variant="ghost" size="small" onClick={() => navigate(`/plans/${row.id}/compare`)}>
            对比
          </Button>
          <Button variant="ghost" size="small" leadingIcon={RiGitPullRequestLine} onClick={() => navigate(`/plans/${row.id}/flows`)}>
            流程
          </Button>
        </div>
      ),
    },
  ];

  if (loading) return <LoadingState />;
  if (error) return <ErrorState text={error} />;

  return (
    <div className="flex flex-col gap-6">
      <PageHeader
        title="项目计划"
        description="从标准工期生成实施计划，按 CPM 自动排期；版本可调整为基线或调整版，提交审批后生效。"
        actions={
          can("plan.write") || can("plan.adjust") ? (
            <Button size="small" leadingIcon={RiAddLine} onClick={openCreate}>
              新建计划
            </Button>
          ) : undefined
        }
      />

      <Section>
        <div className="mb-4 flex flex-wrap items-center gap-2">
          <div className="relative min-w-56 flex-1">
            <RiSearchLine className="pointer-events-none absolute start-2.5 top-1/2 size-4 -translate-y-1/2 text-foreground-icon-quaternary" aria-hidden />
            <input
              value={q}
              onChange={(e) => {
                setQ(e.target.value);
                setPage(1);
              }}
              placeholder="搜索项目、计划名称或项目编号"
              className="h-9 w-full rounded-md border border-border-button-default bg-background-primary-default ps-8 pe-2.5 text-body-medium text-text-primary shadow-xs outline-none transition placeholder:text-text-placeholder hover:border-border-button-hover focus-visible:border-border-focus-ring focus-visible:ring-2 focus-visible:ring-border-focus-ring/60"
            />
          </div>
          <select
            value={org}
            onChange={(e) => {
              setOrg(e.target.value);
              setPage(1);
            }}
            className="h-9 rounded-md border border-border-button-default bg-background-primary-default px-2.5 text-body-medium text-text-primary shadow-xs outline-none"
            aria-label="按组织筛选"
          >
            <option value="">全部组织</option>
            {orgs.map((o) => (
              <option key={o.id} value={String(o.id)}>
                {o.name}
              </option>
            ))}
          </select>
          <Button
            variant="secondary"
            size="small"
            leadingIcon={sort.desc ? RiSortDesc : RiSortAsc}
            onClick={() => setSort({ key: sort.key === "id" ? "project_start" : "id", desc: !sort.desc })}
          >
            排序：{sort.key === "id" ? "最新创建" : sort.key === "project_start" ? "开始日期" : sort.key === "project_finish" ? "完成日期" : "节点数"}
          </Button>
        </div>

        <SimpleTable
          columns={columns}
          rows={current}
          rowKey={(row) => row.id}
          empty={<EmptyState text="还没有项目计划，从“新建计划”开始。" />}
        />

        <div className="mt-4 flex flex-wrap items-center justify-between gap-2 text-caption-1 text-text-tertiary">
          <span>
            共 {filtered.length} 条，第 {page}/{pages} 页
          </span>
          <div className="flex items-center gap-1">
            <Button variant="secondary" size="small" disabled={page <= 1} onClick={() => setPage((p) => Math.max(1, p - 1))}>
              上一页
            </Button>
            <Button variant="secondary" size="small" disabled={page >= pages} onClick={() => setPage((p) => Math.min(pages, p + 1))}>
              下一页
            </Button>
          </div>
        </div>
      </Section>

      <FormModal
        open={createOpen}
        title="新建项目计划"
        description="以某个已发布标准工期版本为模板生成节点；创建后可编辑并提交审批。"
        onClose={() => setCreateOpen(false)}
        onSubmit={submitCreate}
        footer={
          <>
            <Button variant="secondary" size="small" onClick={() => setCreateOpen(false)}>
              取消
            </Button>
            <Button type="submit" size="small" onClick={submitCreate} disabled={creating}>
              {creating ? "创建中…" : "创建"}
            </Button>
          </>
        }
      >
        <div className="flex flex-col gap-4">
          <SelectBox
            label="项目"
            required
            value={String(form.project_id)}
            onChange={(v) => setForm({ ...form, project_id: Number(v) })}
            options={[{ value: "0", label: "请选择项目" }, ...projects.map((p) => ({ value: String(p.id), label: `${p.name}（${p.code}）` }))]}
          />
          <FormGrid>
            <SelectBox
              label="标准工期版本"
              required
              value={String(form.std_version_id)}
              onChange={(v) => setForm({ ...form, std_version_id: Number(v) })}
              options={[{ value: "0", label: "请选择标准工期" }, ...stds.map((s) => ({ value: String(s.current_version_id), label: `${s.name}（V${s.version_no}）` }))]}
            />
            <SelectBox
              label="工作日历"
              value={String(form.calendar_id)}
              onChange={(v) => setForm({ ...form, calendar_id: Number(v) })}
              options={calendars.map((c) => ({ value: String(c.id), label: c.name }))}
            />
          </FormGrid>
          <TextInput label="计划名称（可选）" value={form.name} placeholder="缺省为“项目名 实施计划”" onChange={(e) => setForm({ ...form, name: e.target.value })} />
          {formError ? <p className="text-caption-1-semibold text-text-error-primary">{formError}</p> : null}
          {!stds.length ? <p className="text-caption-1 text-text-tertiary">还没有已发布的标准工期版本，请先在“标准工期”中发布。</p> : null}
        </div>
      </FormModal>
    </div>
  );
}


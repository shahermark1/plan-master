import { useEffect, useMemo, useState } from "react";
import { RiAddLine, RiRefreshLine, RiSaveLine } from "@remixicon/react";
import { Button } from "@/components/base/buttons/button";
import { api } from "../../lib/api";
import type { Calendar, Org, Project } from "../../lib/types";
import { bizTypeText } from "../../lib/labels";
import {
  Checkbox,
  EmptyState,
  ErrorState,
  FormGrid,
  FormModal,
  LoadingState,
  PageHeader,
  SelectBox,
  SimpleTable,
  Tabs,
  TextArea,
  TextInput,
  ToneChip,
  useConfirm,
} from "../../components/ui";
import type { Column } from "../../components/ui";
import { useToast } from "../../lib/useToast";

const BIZ_TYPES = ["住宅", "商业", "写字楼", "产业园"];
const PROJECT_STATUS = ["在建", "筹备", "已交付", "暂停"];
const WEEK_LABELS = ["周一", "周二", "周三", "周四", "周五", "周六", "周日"];

export function AdminBaseView() {
  const toast = useToast();
  const { confirm, node: confirmNode } = useConfirm();
  const [tab, setTab] = useState<"orgs" | "projects" | "calendars">("orgs");
  const [orgs, setOrgs] = useState<Org[]>([]);
  const [projects, setProjects] = useState<Project[]>([]);
  const [calendar, setCalendar] = useState<Calendar | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);

  const [orgModal, setOrgModal] = useState<Partial<Org> | null>(null);
  const [projectModal, setProjectModal] = useState<Partial<Project> | null>(null);

  const load = () => {
    setLoading(true);
    setError("");
    Promise.all([api.get<Org[]>("/api/orgs"), api.get<Project[]>("/api/projects"), api.get<Calendar | Calendar[]>("/api/calendars")])
      .then(([orgList, projectList, calData]) => {
        setOrgs(orgList || []);
        setProjects(projectList || []);
        const cal = Array.isArray(calData) ? calData[0] : calData;
        setCalendar(cal || null);
      })
      .catch((err) => setError(err instanceof Error ? err.message : "加载失败"))
      .finally(() => setLoading(false));
  };

  useEffect(load, []);

  const orgMap = useMemo(() => new Map(orgs.map((o) => [o.id, o])), [orgs]);
  const orgOptions = useMemo(() => [{ value: "0", label: "顶级组织" }, ...orgs.map((o) => ({ value: String(o.id), label: `${"　".repeat(Math.max(o.level - 1, 0))}${o.name}` }))], [orgs]);

  async function saveOrg() {
    if (!orgModal) return;
    setBusy(true);
    try {
      const payload = {
        id: orgModal.id || 0,
        parent_id: orgModal.parent_id || 0,
        code: orgModal.code || "",
        name: orgModal.name || "",
        sort: orgModal.sort || 0,
        status: orgModal.status || "active",
      };
      if (payload.id) await api.put(`/api/orgs/${payload.id}`, payload);
      else await api.post("/api/orgs", payload);
      toast("组织已保存", "success");
      setOrgModal(null);
      load();
    } catch (err) {
      toast(err instanceof Error ? err.message : "保存失败", "error");
    } finally {
      setBusy(false);
    }
  }

  function removeOrg(org: Org) {
    confirm(
      `删除组织「${org.name}」？`,
      async () => {
        try {
          await api.del(`/api/orgs/${org.id}`);
          toast("已删除", "success");
          load();
        } catch (err) {
          toast(err instanceof Error ? err.message : "删除失败", "error");
        }
      },
      "存在下级组织、项目或用户时不能删除。",
      true,
    );
  }

  async function saveProject() {
    if (!projectModal) return;
    setBusy(true);
    try {
      const payload = {
        id: projectModal.id || 0,
        org_id: projectModal.org_id || 0,
        name: projectModal.name || "",
        code: projectModal.code || "",
        business_type: projectModal.business_type || "住宅",
        status: projectModal.status || "在建",
        planned_start: projectModal.planned_start || "",
        planned_end: projectModal.planned_end || "",
        address: projectModal.address || "",
        note: projectModal.note || "",
      };
      if (payload.id) await api.put(`/api/projects/${payload.id}`, payload);
      else await api.post("/api/projects", payload);
      toast("项目已保存", "success");
      setProjectModal(null);
      load();
    } catch (err) {
      toast(err instanceof Error ? err.message : "保存失败", "error");
    } finally {
      setBusy(false);
    }
  }

  function removeProject(project: Project) {
    confirm(
      `删除项目「${project.name}」？`,
      async () => {
        try {
          await api.del(`/api/projects/${project.id}`);
          toast("已删除", "success");
          load();
        } catch (err) {
          toast(err instanceof Error ? err.message : "删除失败", "error");
        }
      },
      "项目下的计划与版本将一并删除，操作不可恢复。",
      true,
    );
  }

  const workdayParts = (calendar?.workdays || "1,1,1,1,1,0,0").split(",");
  const workdays = WEEK_LABELS.map((_, i) => workdayParts[i] === "1");
  const setWorkday = (index: number, value: boolean) => {
    const next = workdays.map((v, i) => (i === index ? value : v));
    setCalendar((c) => (c ? { ...c, workdays: next.map((v) => (v ? 1 : 0)).join(",") } : c));
  };

  async function saveCalendar() {
    if (!calendar) return;
    setBusy(true);
    try {
      await api.put(`/api/calendars/${calendar.id}`, {
        id: calendar.id,
        name: calendar.name,
        workdays: calendar.workdays,
        holidays: calendar.holidays,
      });
      toast("日历已保存", "success");
      load();
    } catch (err) {
      toast(err instanceof Error ? err.message : "保存失败", "error");
    } finally {
      setBusy(false);
    }
  }

  const orgColumns: Column<Org>[] = [
    {
      key: "name",
      title: "组织名称",
      render: (row) => (
        <div style={{ paddingLeft: `${Math.max(row.level - 1, 0) * 16}px` }}>
          <p className="text-caption-1 text-text-primary">{row.name}</p>
          <p className="text-caption-2-regular text-text-tertiary">{row.code || "—"}</p>
        </div>
      ),
    },
    { key: "level", title: "层级", align: "center", render: (row) => <ToneChip tone="info">{["集团", "区域", "城市"][row.level - 1] || `L${row.level}`}</ToneChip> },
    { key: "parent", title: "上级组织", render: (row) => <span className="text-caption-1 text-text-tertiary">{orgMap.get(row.parent_id)?.name || "—"}</span> },
    { key: "status", title: "状态", render: (row) => <ToneChip tone={row.status === "active" ? "success" : "danger"}>{row.status === "active" ? "启用" : "停用"}</ToneChip> },
    {
      key: "actions",
      title: "操作",
      align: "end",
      render: (row) => (
        <div className="flex justify-end gap-1">
          <Button variant="ghost" size="small" onClick={() => setOrgModal({ ...row })}>
            编辑
          </Button>
          <Button variant="ghost" size="small" onClick={() => removeOrg(row)}>
            删除
          </Button>
        </div>
      ),
    },
  ];

  const projectColumns: Column<Project>[] = [
    {
      key: "name",
      title: "项目",
      render: (row) => (
        <div>
          <p className="text-caption-1 text-text-primary">{row.name}</p>
          <p className="text-caption-2-regular text-text-tertiary">{row.code}</p>
        </div>
      ),
    },
    { key: "org", title: "归属组织", render: (row) => <span className="text-caption-1 text-text-secondary">{orgMap.get(row.org_id)?.name || "—"}</span> },
    { key: "biz", title: "业态", render: (row) => <ToneChip tone="info">{bizTypeText(row.business_type)}</ToneChip> },
    { key: "status", title: "状态", render: (row) => <ToneChip tone={row.status === "在建" ? "success" : row.status === "已交付" ? "info" : "warning"}>{row.status || "—"}</ToneChip> },
    { key: "period", title: "计划周期", render: (row) => <span className="whitespace-nowrap text-caption-1 tabular-nums text-text-tertiary">{row.planned_start || "—"} ~ {row.planned_end || "—"}</span> },
    {
      key: "actions",
      title: "操作",
      align: "end",
      render: (row) => (
        <div className="flex justify-end gap-1">
          <Button variant="ghost" size="small" onClick={() => setProjectModal({ ...row })}>
            编辑
          </Button>
          <Button variant="ghost" size="small" onClick={() => removeProject(row)}>
            删除
          </Button>
        </div>
      ),
    },
  ];

  if (loading) return <LoadingState />;
  if (error) return <ErrorState text={error} onRetry={load} />;

  return (
    <div className="flex flex-col gap-6">
      <PageHeader
        title="基础数据"
        description="组织架构、项目档案与工作日历。计划推算使用日历中的工作日与节假日。"
        actions={
          <Button variant="secondary" size="small" leadingIcon={RiRefreshLine} onClick={load}>
            刷新
          </Button>
        }
      />

      <Tabs
        value={tab}
        onChange={setTab}
        tabs={[
          { key: "orgs", label: "组织架构", count: orgs.length },
          { key: "projects", label: "项目档案", count: projects.length },
          { key: "calendars", label: "工作日历" },
        ]}
      />

      {tab === "orgs" ? (
        <section className="rounded-3xl border border-border-button-default bg-background-primary-default p-5 shadow-xs">
          <div className="mb-4 flex items-center justify-between">
            <p className="text-caption-1 text-text-tertiary">集团 → 区域 → 城市三级组织</p>
            <Button size="small" leadingIcon={RiAddLine} onClick={() => setOrgModal({ parent_id: 0, status: "active", sort: orgs.length + 1 })}>
              新增组织
            </Button>
          </div>
          <SimpleTable columns={orgColumns} rows={orgs} rowKey={(row) => row.id} empty={<EmptyState text="暂无组织" />} />
        </section>
      ) : null}

      {tab === "projects" ? (
        <section className="rounded-3xl border border-border-button-default bg-background-primary-default p-5 shadow-xs">
          <div className="mb-4 flex items-center justify-between">
            <p className="text-caption-1 text-text-tertiary">项目按组织归属，项目计划从项目档案发起</p>
            <Button size="small" leadingIcon={RiAddLine} onClick={() => setProjectModal({ org_id: orgs.find((o) => o.level === 3)?.id || 0, business_type: "住宅", status: "在建" })}>
              新增项目
            </Button>
          </div>
          <SimpleTable columns={projectColumns} rows={projects} rowKey={(row) => row.id} empty={<EmptyState text="暂无项目" />} />
        </section>
      ) : null}

      {tab === "calendars" ? (
        <section className="rounded-3xl border border-border-button-default bg-background-primary-default p-5 shadow-xs">
          {calendar ? (
            <div className="flex max-w-3xl flex-col gap-5">
              <div>
                <h2 className="text-title-3-semibold text-text-primary">{calendar.name}</h2>
                <p className="text-caption-1 text-text-tertiary">工作日决定 CPM 推算；节假日在工作日中剔除。</p>
              </div>
              <TextInput label="日历名称" value={calendar.name} onChange={(e) => setCalendar({ ...calendar, name: e.target.value })} />
              <div>
                <p className="mb-2 text-caption-1-semibold text-text-secondary">每周工作日</p>
                <div className="flex flex-wrap gap-4">
                  {WEEK_LABELS.map((label, i) => (
                    <Checkbox key={label} label={label} checked={workdays[i]} onChange={(v) => setWorkday(i, v)} />
                  ))}
                </div>
              </div>
              <TextArea
                label="节假日（逗号分隔，YYYY-MM-DD）"
                rows={4}
                value={calendar.holidays || ""}
                onChange={(e) => setCalendar({ ...calendar, holidays: e.target.value })}
                hint="例如：2027-01-01,2027-02-06"
              />
              <div>
                <Button size="small" leadingIcon={RiSaveLine} onClick={saveCalendar} disabled={busy}>
                  {busy ? "保存中…" : "保存日历"}
                </Button>
              </div>
            </div>
          ) : (
            <EmptyState text="暂无日历数据" />
          )}
        </section>
      ) : null}

      <FormModal
        open={Boolean(orgModal)}
        title={orgModal?.id ? "编辑组织" : "新增组织"}
        onClose={() => setOrgModal(null)}
        onSubmit={saveOrg}
        footer={
          <>
            <Button variant="secondary" size="small" type="button" onClick={() => setOrgModal(null)}>
              取消
            </Button>
            <Button size="small" type="button" onClick={saveOrg} disabled={busy}>
              {busy ? "保存中…" : "保存"}
            </Button>
          </>
        }
      >
        <div className="flex flex-col gap-4">
          <FormGrid>
            <TextInput label="组织名称" required value={orgModal?.name || ""} onChange={(e) => setOrgModal({ ...orgModal, name: e.target.value })} />
            <TextInput label="组织编码" value={orgModal?.code || ""} onChange={(e) => setOrgModal({ ...orgModal, code: e.target.value })} />
          </FormGrid>
          <FormGrid>
            <SelectBox label="上级组织" value={String(orgModal?.parent_id || 0)} onChange={(v) => setOrgModal({ ...orgModal, parent_id: Number(v) })} options={orgOptions} />
            <SelectBox
              label="状态"
              value={orgModal?.status || "active"}
              onChange={(v) => setOrgModal({ ...orgModal, status: v })}
              options={[
                { value: "active", label: "启用" },
                { value: "disabled", label: "停用" },
              ]}
            />
          </FormGrid>
        </div>
      </FormModal>

      <FormModal
        open={Boolean(projectModal)}
        title={projectModal?.id ? "编辑项目" : "新增项目"}
        onClose={() => setProjectModal(null)}
        onSubmit={saveProject}
        footer={
          <>
            <Button variant="secondary" size="small" type="button" onClick={() => setProjectModal(null)}>
              取消
            </Button>
            <Button size="small" type="button" onClick={saveProject} disabled={busy}>
              {busy ? "保存中…" : "保存"}
            </Button>
          </>
        }
      >
        <div className="flex flex-col gap-4">
          <FormGrid>
            <TextInput label="项目名称" required value={projectModal?.name || ""} onChange={(e) => setProjectModal({ ...projectModal, name: e.target.value })} />
            <TextInput label="项目编码" required value={projectModal?.code || ""} onChange={(e) => setProjectModal({ ...projectModal, code: e.target.value })} />
          </FormGrid>
          <FormGrid>
            <SelectBox
              label="归属组织"
              value={String(projectModal?.org_id || 0)}
              onChange={(v) => setProjectModal({ ...projectModal, org_id: Number(v) })}
              options={[{ value: "0", label: "未指定" }, ...orgs.map((o) => ({ value: String(o.id), label: `${"　".repeat(Math.max(o.level - 1, 0))}${o.name}` }))]}
            />
            <SelectBox label="业态" value={projectModal?.business_type || "住宅"} onChange={(v) => setProjectModal({ ...projectModal, business_type: v })} options={BIZ_TYPES.map((b) => ({ value: b, label: bizTypeText(b) }))} />
          </FormGrid>
          <FormGrid>
            <SelectBox label="状态" value={projectModal?.status || "在建"} onChange={(v) => setProjectModal({ ...projectModal, status: v })} options={PROJECT_STATUS.map((s) => ({ value: s, label: s }))} />
            <TextInput label="项目地址" value={projectModal?.address || ""} onChange={(e) => setProjectModal({ ...projectModal, address: e.target.value })} />
          </FormGrid>
          <FormGrid>
            <TextInput label="计划开始" type="date" value={projectModal?.planned_start || ""} onChange={(e) => setProjectModal({ ...projectModal, planned_start: e.target.value })} />
            <TextInput label="计划结束" type="date" value={projectModal?.planned_end || ""} onChange={(e) => setProjectModal({ ...projectModal, planned_end: e.target.value })} />
          </FormGrid>
          <TextArea label="备注" rows={2} value={projectModal?.note || ""} onChange={(e) => setProjectModal({ ...projectModal, note: e.target.value })} />
        </div>
      </FormModal>

      {confirmNode}
    </div>
  );
}

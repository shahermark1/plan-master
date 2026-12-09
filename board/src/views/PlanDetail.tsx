import { useEffect, useMemo, useRef, useState } from "react";
import { useNavigate, useParams, useSearchParams } from "react-router-dom";
import { RiDownloadLine, RiFileAddLine, RiGitPullRequestLine, RiRefreshLine, RiSaveLine, RiScales3Line, RiUploadLine } from "@remixicon/react";
import { Button } from "@/components/base/buttons/button";
import { useAuth } from "../lib/auth";
import { api, downloadFile } from "../lib/api";
import type { DepView, ItemView, PlanDetail } from "../lib/types";
import { lightDotClass, planStateText, planStateTone, progressText, versionKindText, versionStateText } from "../lib/labels";
import {
  EmptyState,
  ErrorState,
  FormModal,
  LoadingState,
  NumberInput,
  PageHeader,
  SelectBox,
  SimpleTable,
  Tabs,
  TextArea,
  ToneChip,
} from "../components/ui";
import type { Column } from "../components/ui";
import { Gantt } from "../components/Gantt";
import { useToast } from "../lib/useToast";

type TabKey = "gantt" | "table" | "deps";

const depTypes = ["FS", "SS", "FF", "SF"] as const;

export function PlanDetailView() {
  const { id } = useParams();
  const planId = Number(id);
  const [params, setParams] = useSearchParams();
  const navigate = useNavigate();
  const toast = useToast();
  const { can } = useAuth();
  const versionParam = Number(params.get("version") || 0);

  const [detail, setDetail] = useState<PlanDetail | null>(null);
  const [items, setItems] = useState<ItemView[]>([]);
  const [deps, setDeps] = useState<DepView[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");
  const [tab, setTab] = useState<TabKey>("gantt");
  const [selected, setSelected] = useState<string>("");
  const [saving, setSaving] = useState(false);
  const [dirty, setDirty] = useState(false);

  const [versionOpen, setVersionOpen] = useState(false);
  const [versionForm, setVersionForm] = useState({ kind: "adjustment", reason: "", category: "新增节点" });
  const [submitOpen, setSubmitOpen] = useState(false);
  const [submitForm, setSubmitForm] = useState({ reason: "" });
  const [busy, setBusy] = useState(false);
  const [importErrors, setImportErrors] = useState<string[]>([]);
  const fileRef = useRef<HTMLInputElement | null>(null);

  const load = async (versionId?: number) => {
    setLoading(true);
    setError("");
    try {
      const path = versionId ? `/api/plans/${planId}/versions/${versionId}` : `/api/plans/${planId}`;
      const data = await api.get<PlanDetail>(path);
      setDetail(data);
      setItems((data.items || []).map((item) => ({ ...item })));
      setDeps((data.deps || []).map((dep) => ({ ...dep })));
      setDirty(false);
      if (versionId) {
        const next = new URLSearchParams(params);
        next.set("version", String(versionId));
        setParams(next, { replace: true });
      }
    } catch (err) {
      setError(err instanceof Error ? err.message : "加载失败");
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    if (planId) void load(versionParam || undefined);
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [planId, versionParam]);

  const version = detail?.version;
  const plan = detail?.plan;
  const editable = Boolean(detail?.editable) && can("plan.write");
  const canSubmit = Boolean(detail?.editable) && version?.state === "draft" && can("plan.submit");

  const activeVersionId = version?.id || versionParam || 0;

  const updateItem = (code: string, patch: Partial<ItemView>) => {
    setItems((list) => list.map((item) => (item.code === code ? { ...item, ...patch } : item)));
    setDirty(true);
  };

  async function save() {
    if (!detail || !version) return;
    setSaving(true);
    try {
      const payloadItems = items.map((item) => ({
        id: item.id,
        version_id: item.version_id,
        parent_code: item.parent_code,
        code: item.code,
        name: item.name,
        wbs: item.wbs,
        is_milestone: item.is_milestone ? 1 : 0,
        duration_days: item.is_milestone ? 0 : Number(item.duration_days) || 0,
        start_date: item.start_date,
        finish_date: item.finish_date,
        constraint_start: item.constraint_start || "",
        actual_start: item.actual_start || "",
        actual_finish: item.actual_finish || "",
        planned_progress: Number(item.planned_progress) || 0,
        actual_progress: Number(item.actual_progress) || 0,
        duty_role: item.duty_role || "",
        owner: item.owner || "",
        sort: item.sort,
      }));
      const payloadDeps = deps.filter((dep) => {
        const pred = rowsMap.get(dep.pred_code);
        const succ = rowsMap.get(dep.succ_code);
        return Boolean(pred && succ && pred.code !== succ.code);
      });
      await api.put(`/api/plans/${planId}/versions/${version.id}/content`, { items: payloadItems, deps: payloadDeps });
      toast("已保存，进度计算已刷新", "success");
      await load(version.id);
    } catch (err) {
      toast(err instanceof Error ? err.message : "保存失败", "error");
    } finally {
      setSaving(false);
    }
  }

  const rowsMap = useMemo(() => new Map(items.map((item) => [item.code, item])), [items]);

  async function createVersion() {
    setBusy(true);
    try {
      const data = await api.post<{ version_id: number }>(`/api/plans/${planId}/versions`, {
        from_version_id: activeVersionId,
        kind: versionForm.kind,
        reason: versionForm.reason,
        category: versionForm.kind === "adjustment" ? versionForm.category : "",
      });
      toast("版本已创建", "success");
      setVersionOpen(false);
      setVersionForm({ kind: "adjustment", reason: "", category: "新增节点" });
      if (data?.version_id) navigate(`/plans/${planId}?version=${data.version_id}`);
    } catch (err) {
      toast(err instanceof Error ? err.message : "创建版本失败", "error");
    } finally {
      setBusy(false);
    }
  }

  async function setBaseline() {
    if (!version) return;
    setBusy(true);
    try {
      await api.post(`/api/plans/${planId}/versions/${version.id}/baseline`);
      toast("已设为基线版本", "success");
      await load(version.id);
    } catch (err) {
      toast(err instanceof Error ? err.message : "设为基线失败", "error");
    } finally {
      setBusy(false);
    }
  }

  async function submitFlow() {
    if (!version) return;
    setBusy(true);
    try {
      const bizType = version.kind === "adjustment" || version.kind === "adjust" ? "plan_adjust" : "plan_submit";
      const data = await api.post<{ flow_id: number }>(`/api/plans/${planId}/versions/${version.id}/submit`, {
        biz_type: bizType,
        reason: submitForm.reason,
      });
      toast("已提交审批", "success");
      setSubmitOpen(false);
      if (data?.flow_id) navigate(`/plans/${planId}/flows`);
    } catch (err) {
      toast(err instanceof Error ? err.message : "提交失败", "error");
    } finally {
      setBusy(false);
    }
  }

  async function doImport(file: File) {
    if (!version) return;
    setBusy(true);
    setImportErrors([]);
    try {
      const result = await api.upload<{ errors?: string[] }>(`/api/plans/${planId}/versions/${version.id}/import`, file);
      if (result?.errors?.length) {
        setImportErrors(result.errors);
        toast(`导入完成，但有 ${result.errors.length} 处问题`, "information");
      } else {
        toast("导入成功", "success");
      }
      await load(version.id);
    } catch (err) {
      toast(err instanceof Error ? err.message : "导入失败", "error");
    } finally {
      setBusy(false);
      if (fileRef.current) fileRef.current.value = "";
    }
  }

  const addDep = (dep: DepView) => {
    setDeps((list) => [...list, dep]);
    setDirty(true);
  };

  if (loading) return <LoadingState />;
  if (error || !detail) return <ErrorState text={error || "计划不存在"} onRetry={() => void load(versionParam || undefined)} />;

  const itemColumns: Column<ItemView>[] = [
    { key: "wbs", title: "WBS", render: (row) => <span className="whitespace-nowrap text-caption-1 tabular-nums text-text-tertiary">{row.wbs}</span> },
    {
      key: "name",
      title: "节点名称",
      render: (row) => (
        <div className="flex min-w-44 items-center gap-1.5">
          {row.light ? <span aria-label={row.light} className={`size-2 shrink-0 rounded-full ${lightDotClass(row.light)}`} /> : null}
          {editable ? (
            <input
              value={row.name}
              onChange={(e) => updateItem(row.code, { name: e.target.value })}
              className="w-full min-w-36 rounded border border-transparent bg-transparent px-1 py-0.5 text-caption-1 text-text-primary hover:border-border-button-default focus:border-border-focus-ring focus:outline-none"
            />
          ) : (
            <span className="text-caption-1 text-text-primary">
              {row.name}
              {row.critical ? <span className="ms-1.5 rounded bg-utility-error-50 px-1 text-caption-2-semibold text-text-error-primary">关键</span> : null}
            </span>
          )}
        </div>
      ),
    },
    {
      key: "duration",
      title: "工期",
      align: "end",
      render: (row) =>
        editable ? (
          <input
            type="number"
            min={0}
            value={row.is_milestone ? 0 : row.duration_days}
            disabled={Boolean(row.is_milestone)}
            onChange={(e) => updateItem(row.code, { duration_days: Number(e.target.value) })}
            className="w-16 rounded border border-border-button-default bg-background-primary-default px-1 py-0.5 text-end text-caption-1 tabular-nums"
          />
        ) : (
          <span className="tabular-nums text-caption-1 text-text-secondary">{row.is_milestone ? "里程碑" : `${row.duration_days} 天`}</span>
        ),
    },
    {
      key: "es",
      title: "排期",
      render: (row) => (
        <span className="whitespace-nowrap text-caption-1 text-text-tertiary">
          {row.es || "—"} ~ {row.ef || "—"}
        </span>
      ),
    },
    {
      key: "constraint",
      title: "限制开始",
      render: (row) =>
        editable ? (
          <input
            type="date"
            value={row.constraint_start || ""}
            onChange={(e) => updateItem(row.code, { constraint_start: e.target.value })}
            className="rounded border border-border-button-default bg-background-primary-default px-1 py-0.5 text-caption-1"
          />
        ) : (
          <span className="text-caption-1 text-text-tertiary">{row.constraint_start || "—"}</span>
        ),
    },
    {
      key: "planned",
      title: "计划%",
      align: "end",
      render: (row) =>
        editable ? (
          <input
            type="number"
            min={0}
            max={100}
            value={row.planned_progress}
            onChange={(e) => updateItem(row.code, { planned_progress: Number(e.target.value) })}
            className="w-16 rounded border border-border-button-default bg-background-primary-default px-1 py-0.5 text-end text-caption-1 tabular-nums"
          />
        ) : (
          <span className="tabular-nums text-caption-1 text-text-secondary">{progressText(row.planned_progress)}</span>
        ),
    },
    {
      key: "actual",
      title: "实际%",
      align: "end",
      render: (row) =>
        editable ? (
          <input
            type="number"
            min={0}
            max={100}
            value={row.actual_progress}
            onChange={(e) => updateItem(row.code, { actual_progress: Number(e.target.value) })}
            className="w-16 rounded border border-border-button-default bg-background-primary-default px-1 py-0.5 text-end text-caption-1 tabular-nums"
          />
        ) : (
          <span className="tabular-nums text-caption-1 font-medium text-text-primary">{progressText(row.actual_progress)}</span>
        ),
    },
    {
      key: "actualDates",
      title: "实际开始/完成",
      render: (row) =>
        editable ? (
          <div className="flex items-center gap-1">
            <input
              type="date"
              value={row.actual_start || ""}
              onChange={(e) => updateItem(row.code, { actual_start: e.target.value })}
              className="rounded border border-border-button-default bg-background-primary-default px-1 py-0.5 text-caption-1"
            />
            <input
              type="date"
              value={row.actual_finish || ""}
              onChange={(e) => updateItem(row.code, { actual_finish: e.target.value })}
              className="rounded border border-border-button-default bg-background-primary-default px-1 py-0.5 text-caption-1"
            />
          </div>
        ) : (
          <span className="whitespace-nowrap text-caption-1 text-text-tertiary">
            {row.actual_start || "—"} / {row.actual_finish || "—"}
          </span>
        ),
    },
    {
      key: "owner",
      title: "责任人",
      render: (row) =>
        editable ? (
          <input
            value={row.owner}
            placeholder="姓名"
            onChange={(e) => updateItem(row.code, { owner: e.target.value })}
            className="w-24 rounded border border-border-button-default bg-background-primary-default px-1 py-0.5 text-caption-1"
          />
        ) : (
          <span className="text-caption-1 text-text-secondary">{row.owner || "—"}</span>
        ),
    },
    {
      key: "float",
      title: "时差",
      align: "end",
      render: (row) => <span className="tabular-nums text-caption-1 text-text-tertiary">{row.float_days ?? "—"}</span>,
    },
    {
      key: "light",
      title: "灯",
      align: "center",
      render: (row) => (
        <span className="whitespace-nowrap text-caption-2-regular text-text-tertiary">
          <span className={`me-1 inline-block size-2 rounded-full ${lightDotClass(row.light || "gray")}`} />
          {row.light_text || ""}
        </span>
      ),
    },
  ];

  const depColumns: Column<DepView>[] = [
    {
      key: "pred",
      title: "前置",
      render: (row) => <span className="text-caption-1 text-text-primary">{rowsMap.get(row.pred_code)?.name || row.pred_code}</span>,
    },
    {
      key: "succ",
      title: "后置",
      render: (row) => <span className="text-caption-1 text-text-primary">{rowsMap.get(row.succ_code)?.name || row.succ_code}</span>,
    },
    { key: "type", title: "类型", render: (row) => <ToneChip tone="info">{row.dep_type}</ToneChip> },
    { key: "lag", title: "滞后", align: "end", render: (row) => <span className="tabular-nums text-caption-1 text-text-tertiary">{row.lag_days} 天</span> },
    { key: "strength", title: "强度", render: (row) => <span className="text-caption-1 text-text-tertiary">{row.strength === "weak" ? "弱依赖" : "强依赖"}</span> },
    ...(editable
      ? [
          {
            key: "del",
            title: "",
            align: "end" as const,
            render: (row: DepView) => (
              <Button
                variant="ghost"
                size="xs"
                onClick={() => {
                  setDeps((list) => list.filter((dep) => !(dep.pred_code === row.pred_code && dep.succ_code === row.succ_code && dep.dep_type === row.dep_type)));
                  setDirty(true);
                }}
              >
                删除
              </Button>
            ),
          },
        ]
      : []),
  ];

  const versionOptions = [
    { value: "0", label: "当前版本" },
    ...(detail.versions || []).map((v) => ({
      value: String(v.id),
      label: `V${v.version_no} · ${versionKindText(v.kind)} · ${versionStateText(v.state)}${detail.baseline && detail.baseline.id === v.id ? " · 基线" : ""}`,
    })),
  ];

  return (
    <div className="flex flex-col gap-6">
      <PageHeader
        back={{ label: "返回项目计划", onClick: () => navigate("/plans") }}
        title={
          <span className="flex flex-wrap items-center gap-2">
            {plan?.project_name || "项目计划"}
            <ToneChip tone={planStateTone(plan?.state || "")}>{planStateText(plan?.state || "")}</ToneChip>
          </span>
        }
        description={
          <span className="flex flex-wrap items-center gap-x-4 gap-y-1">
            <span>计划：{plan?.name || "-"}</span>
            <span>组织：{detail.project?.org_name || "-"}</span>
            <span>
              版本：V{version?.version_no} · {versionKindText(version?.kind || "")} · {versionStateText(version?.state || "")}
            </span>
            <span>
              周期：{detail.project_start || "—"} ~ {detail.project_finish || "—"}
            </span>
          </span>
        }
        actions={
          <>
            <select
              aria-label="切换版本"
              value={String(versionParam || version?.id || 0)}
              onChange={(e) => {
                const v = Number(e.target.value);
                if (v) setParams({ ...Object.fromEntries(params), version: String(v) });
              }}
              className="h-9 rounded-md border border-border-button-default bg-background-primary-default px-2.5 text-caption-1 text-text-primary shadow-xs"
            >
              {versionOptions.map((opt) => (
                <option key={opt.value} value={opt.value}>
                  {opt.label}
                </option>
              ))}
            </select>
            {editable ? (
              <Button size="small" leadingIcon={RiSaveLine} onClick={save} disabled={saving || !dirty} title={dirty ? "保存修改" : "没有待保存的修改"}>
                {saving ? "保存中…" : dirty ? "保存修改" : "已保存"}
              </Button>
            ) : null}
            <Button
              variant="secondary"
              size="small"
              leadingIcon={RiDownloadLine}
              onClick={() => void downloadFile(`/plans/${planId}/versions/${activeVersionId}/export`)}
            >
              导出
            </Button>
            {editable ? (
              <>
                <Button variant="secondary" size="small" leadingIcon={RiUploadLine} onClick={() => fileRef.current?.click()} disabled={busy}>
                  导入
                </Button>
                <input
                  ref={fileRef}
                  type="file"
                  accept=".xlsx"
                  className="hidden"
                  onChange={(e) => {
                    const file = e.target.files?.[0];
                    if (file) void doImport(file);
                  }}
                />
              </>
            ) : null}
            <Button variant="secondary" size="small" leadingIcon={RiFileAddLine} onClick={() => setVersionOpen(true)} disabled={!can("plan.adjust") && !can("plan.write")}>
              新增版本
            </Button>
            {version?.state === "draft" || version?.state === "in_review" || version?.state === "approved" ? (
              <Button variant="secondary" size="small" leadingIcon={RiScales3Line} onClick={setBaseline} disabled={busy || detail.baseline?.id === version?.id}>
                {detail.baseline?.id === version?.id ? "已是基线" : "设为基线"}
              </Button>
            ) : null}
            {canSubmit ? (
              <Button size="small" leadingIcon={RiGitPullRequestLine} onClick={() => setSubmitOpen(true)} disabled={busy}>
                提交审批
              </Button>
            ) : null}
            <Button variant="secondary" size="small" leadingIcon={RiScales3Line} onClick={() => navigate(`/plans/${planId}/compare`)}>
              版本对比
            </Button>
            <Button variant="secondary" size="small" leadingIcon={RiRefreshLine} onClick={() => void load(versionParam || undefined)}>
              刷新
            </Button>
          </>
        }
      />

      {detail.warnings?.length ? (
        <div className="rounded-2xl border border-border-button-default bg-background-secondary-default px-4 py-3">
          <p className="text-caption-1-semibold text-text-secondary">排期提示</p>
          <ul className="mt-1 list-disc ps-5 text-caption-1 text-text-tertiary">
            {detail.warnings.map((w, i) => (
              <li key={i}>{w}</li>
            ))}
          </ul>
        </div>
      ) : null}
      {detail.conflicts?.length ? (
        <div className="rounded-2xl border border-border-error-default bg-background-primary-default px-4 py-3">
          <p className="text-caption-1-semibold text-text-error-primary">依赖冲突（约束无法同时满足，已取较晚日期）</p>
          <ul className="mt-1 list-disc ps-5 text-caption-1 text-text-tertiary">
            {detail.conflicts.map((c, i) => (
              <li key={i}>{c.msg || c.Msg}</li>
            ))}
          </ul>
        </div>
      ) : null}
      {importErrors.length ? (
        <div className="rounded-2xl border border-border-button-default bg-background-secondary-default px-4 py-3">
          <p className="text-caption-1-semibold text-text-secondary">导入问题（{importErrors.length}）</p>
          <ul className="mt-1 max-h-40 list-disc overflow-auto ps-5 text-caption-1 text-text-tertiary">
            {importErrors.map((e, i) => (
              <li key={i}>{e}</li>
            ))}
          </ul>
        </div>
      ) : null}

      <div className="flex flex-wrap items-center justify-between gap-2">
        <Tabs
          value={tab}
          onChange={setTab}
          tabs={[
            { key: "gantt", label: "甘特图" },
            { key: "table", label: "节点表", count: items.length },
            { key: "deps", label: "依赖", count: deps.length },
          ]}
        />
        <span className="text-caption-1 text-text-tertiary">
          {dirty ? "有未保存的修改" : editable ? "修改节点后点击“保存修改”重新排期" : "当前版本只读（非草稿/调整版本或已生效）"}
        </span>
      </div>

      {tab === "gantt" ? (
        <div className="rounded-3xl border border-border-button-default bg-background-primary-default p-4 shadow-xs">
          <Gantt items={items} deps={deps} selected={selected} onSelect={setSelected} />
        </div>
      ) : null}

      {tab === "table" ? (
        <div className="rounded-3xl border border-border-button-default bg-background-primary-default p-4 shadow-xs">
          <SimpleTable columns={itemColumns} rows={items} rowKey={(row) => row.code} empty={<EmptyState text="暂无节点" />} />
        </div>
      ) : null}

      {tab === "deps" ? (
        <div className="flex flex-col gap-4 rounded-3xl border border-border-button-default bg-background-primary-default p-4 shadow-xs">
          {editable ? <AddDepForm items={items} onAdd={addDep} deps={deps} /> : null}
          <SimpleTable columns={depColumns} rows={deps} rowKey={(row, i) => `${row.pred_code}-${row.succ_code}-${row.dep_type}-${i}`} empty={<EmptyState text="暂无依赖关系" />} />
        </div>
      ) : null}

      <FormModal
        open={versionOpen}
        title="新增版本"
        description="从当前版本派生一个草稿版；调整版提交后走调整审批，基线版用于重新设定基线。"
        onClose={() => setVersionOpen(false)}
        onSubmit={createVersion}
        footer={
          <>
            <Button variant="secondary" size="small" onClick={() => setVersionOpen(false)}>
              取消
            </Button>
            <Button size="small" onClick={createVersion} disabled={busy}>
              {busy ? "创建中…" : "创建"}
            </Button>
          </>
        }
      >
        <div className="flex flex-col gap-4">
          <SelectBox
            label="版本类型"
            value={versionForm.kind}
            onChange={(v) => setVersionForm({ ...versionForm, kind: v })}
            options={[
              { value: "adjustment", label: "调整版（调整审批）" },
              { value: "baseline", label: "基线版（设定基线）" },
            ]}
          />
          {versionForm.kind === "adjustment" ? (
            <SelectBox
              label="调整类别"
              value={versionForm.category}
              onChange={(v) => setVersionForm({ ...versionForm, category: v })}
              options={["新增节点", "修改节点", "删除节点", "工期调整", "依赖调整", "其他"].map((v) => ({ value: v, label: v }))}
            />
          ) : null}
          <TextArea label="调整原因" rows={3} value={versionForm.reason} onChange={(e) => setVersionForm({ ...versionForm, reason: e.target.value })} />
        </div>
      </FormModal>

      <FormModal
        open={submitOpen}
        title="提交审批"
        description="提交后版本锁定，审批通过后成为生效版本；被退回后可修改再提交。"
        onClose={() => setSubmitOpen(false)}
        onSubmit={submitFlow}
        footer={
          <>
            <Button variant="secondary" size="small" onClick={() => setSubmitOpen(false)}>
              取消
            </Button>
            <Button size="small" onClick={submitFlow} disabled={busy}>
              {busy ? "提交中…" : "提交"}
            </Button>
          </>
        }
      >
        <TextArea label="提交说明" rows={3} value={submitForm.reason} onChange={(e) => setSubmitForm({ ...submitForm, reason: e.target.value })} />
        <p className="mt-2 text-caption-1 text-text-tertiary">
          {version?.kind === "adjustment" || version?.kind === "adjust" ? "业务类型：计划调整（plan_adjust）" : "业务类型：计划提交（plan_submit）"}
        </p>
      </FormModal>
    </div>
  );
}

function AddDepForm({ items, deps, onAdd }: { items: ItemView[]; deps: DepView[]; onAdd: (dep: DepView) => void }) {
  const [form, setForm] = useState<{ pred: string; succ: string; type: string; lag: number; strength: "strong" | "weak" }>({
    pred: "",
    succ: "",
    type: "FS",
    lag: 0,
    strength: "strong",
  });
  const [error, setError] = useState("");

  const submit = () => {
    setError("");
    if (!form.pred || !form.succ) {
      setError("请选择前置和后置节点");
      return;
    }
    if (form.pred === form.succ) {
      setError("前置与后置不能相同");
      return;
    }
    if (deps.some((d) => d.pred_code === form.pred && d.succ_code === form.succ && d.dep_type === form.type)) {
      setError("该依赖已存在");
      return;
    }
    onAdd({ pred_code: form.pred, succ_code: form.succ, dep_type: form.type, lag_days: Number(form.lag) || 0, strength: form.strength });
  };

  return (
    <div className="rounded-2xl border border-border-button-default bg-background-secondary-default p-3">
      <div className="grid grid-cols-2 items-end gap-2 lg:grid-cols-6">
        <SelectBox label="前置节点" value={form.pred} onChange={(v) => setForm({ ...form, pred: v })} options={[{ value: "", label: "选择" }, ...items.map((i) => ({ value: i.code, label: i.name }))]} />
        <SelectBox label="后置节点" value={form.succ} onChange={(v) => setForm({ ...form, succ: v })} options={[{ value: "", label: "选择" }, ...items.map((i) => ({ value: i.code, label: i.name }))]} />
        <SelectBox label="类型" value={form.type} onChange={(v) => setForm({ ...form, type: v })} options={depTypes.map((t) => ({ value: t, label: t }))} />
        <NumberInput label="滞后（天）" value={form.lag} onChange={(v) => setForm({ ...form, lag: Number(v) || 0 })} />
        <SelectBox
          label="强度"
          value={form.strength}
          onChange={(v) => setForm({ ...form, strength: v as "strong" | "weak" })}
          options={[
            { value: "strong", label: "强依赖" },
            { value: "weak", label: "弱依赖" },
          ]}
        />
        <Button size="small" onClick={submit}>
          添加依赖
        </Button>
      </div>
      {error ? <p className="mt-1 text-caption-1 text-text-error-primary">{error}</p> : null}
    </div>
  );
}

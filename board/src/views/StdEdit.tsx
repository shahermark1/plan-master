import { useEffect, useMemo, useRef, useState } from "react";
import { useNavigate, useParams, useSearchParams } from "react-router-dom";
import { RiAddLine, RiDownloadLine, RiRefreshLine, RiSaveLine, RiSendPlane2Line, RiUploadLine } from "@remixicon/react";
import { Button } from "@/components/base/buttons/button";
import { useAuth } from "../lib/auth";
import { api, downloadFile } from "../lib/api";
import type { DepView, StdDetail, StdNode } from "../lib/types";
import { stdStateText, stdStateTone, versionStateText } from "../lib/labels";
import {
  Checkbox,
  EmptyState,
  ErrorState,
  FormGrid,
  FormModal,
  LoadingState,
  NumberInput,
  PageHeader,
  SelectBox,
  SimpleTable,
  Tabs,
  TextArea,
  TextInput,
  ToneChip,
} from "../components/ui";
import type { Column } from "../components/ui";
import { useToast } from "../lib/useToast";

export function StdEditView() {
  const { id } = useParams();
  const templateId = Number(id);
  const [params, setParams] = useSearchParams();
  const navigate = useNavigate();
  const toast = useToast();
  const { can } = useAuth();
  const versionParam = Number(params.get("version") || 0);

  const [detail, setDetail] = useState<StdDetail | null>(null);
  const [nodes, setNodes] = useState<StdNode[]>([]);
  const [deps, setDeps] = useState<DepView[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");
  const [dirty, setDirty] = useState(false);
  const [saving, setSaving] = useState(false);
  const [tab, setTab] = useState<"nodes" | "deps">("nodes");
  const [addOpen, setAddOpen] = useState(false);
  const [addForm, setAddForm] = useState({ name: "", code: "", is_milestone: false, duration_days: 5, duty_role: "" });
  const [publishOpen, setPublishOpen] = useState(false);
  const [note, setNote] = useState("");
  const [busy, setBusy] = useState(false);
  const fileRef = useRef<HTMLInputElement | null>(null);

  const load = async (versionId?: number) => {
    setLoading(true);
    setError("");
    try {
      const path = versionId ? `/api/std/versions/${versionId}` : `/api/std/${templateId}`;
      const data = await api.get<StdDetail>(path);
      setDetail(data);
      setNodes((data.nodes || []).map((n) => ({ ...n })));
      setDeps((data.deps || []).map((d) => ({ ...d })));
      setDirty(false);
    } catch (err) {
      setError(err instanceof Error ? err.message : "加载失败");
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    if (templateId) void load(versionParam || undefined);
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [templateId, versionParam]);

  const version = detail?.version;
  const editable = Boolean(detail?.editable) && can("std.write");
  const rowsMap = useMemo(() => new Map(nodes.map((n) => [n.code, n])), [nodes]);

  const updateNode = (code: string, patch: Partial<StdNode>) => {
    setNodes((list) => list.map((n) => (n.code === code ? { ...n, ...patch } : n)));
    setDirty(true);
  };

  async function save() {
    if (!version) return;
    setSaving(true);
    try {
      const payloadNodes = nodes.map((n, index) => ({
        id: n.id,
        version_id: n.version_id,
        parent_code: n.parent_code,
        code: n.code,
        name: n.name,
        wbs: n.wbs,
        is_milestone: n.is_milestone ? 1 : 0,
        duration_days: n.is_milestone ? 0 : Number(n.duration_days) || 0,
        duty_role: n.duty_role || "",
        sort: index,
      }));
      const payloadDeps = deps.filter((d) => rowsMap.has(d.pred_code) && rowsMap.has(d.succ_code) && d.pred_code !== d.succ_code);
      await api.put(`/api/std/versions/${version.id}/content`, { nodes: payloadNodes, deps: payloadDeps });
      toast("已保存", "success");
      await load(version.id);
    } catch (err) {
      toast(err instanceof Error ? err.message : "保存失败", "error");
    } finally {
      setSaving(false);
    }
  }

  async function publish() {
    if (!version) return;
    setBusy(true);
    try {
      if (dirty) await save();
      await api.post(`/api/std/versions/${version.id}/publish`, { note });
      toast("版本已发布", "success");
      setPublishOpen(false);
      setNote("");
      await load(version.id);
    } catch (err) {
      toast(err instanceof Error ? err.message : "发布失败", "error");
    } finally {
      setBusy(false);
    }
  }

  async function newDraft() {
    setBusy(true);
    try {
      await api.post(`/api/std/${templateId}/drafts`, { note: "从当前版本创建草稿" });
      toast("已创建新的草稿版本", "success");
      setParams({});
      await load();
    } catch (err) {
      toast(err instanceof Error ? err.message : "创建草稿失败", "error");
    } finally {
      setBusy(false);
    }
  }

  async function doImport(file: File) {
    if (!version) return;
    setBusy(true);
    try {
      await api.upload(`/api/std/versions/${version.id}/import`, file);
      toast("导入成功", "success");
      await load(version.id);
    } catch (err) {
      toast(err instanceof Error ? err.message : "导入失败", "error");
    } finally {
      setBusy(false);
      if (fileRef.current) fileRef.current.value = "";
    }
  }

  const addNode = () => {
    if (!version) return;
    const name = addForm.name.trim();
    if (!name) {
      toast("请填写节点名称", "error");
      return;
    }
    const code = (addForm.code.trim() || name).slice(0, 40);
    if (rowsMap.has(code)) {
      toast("节点编码已存在", "error");
      return;
    }
    const count = nodes.length + 1;
    setNodes((list) => [
      ...list,
      {
        id: 0,
        version_id: version.id,
        parent_code: "",
        code,
        name,
        wbs: `${count}`,
        is_milestone: addForm.is_milestone ? 1 : 0,
        duration_days: addForm.is_milestone ? 0 : Number(addForm.duration_days) || 0,
        duty_role: addForm.duty_role,
        sort: count,
      },
    ]);
    setDirty(true);
    setAddOpen(false);
    setAddForm({ name: "", code: "", is_milestone: false, duration_days: 5, duty_role: "" });
  };

  const removeNode = (node: StdNode) => {
    setNodes((list) => list.filter((n) => n.code !== node.code).map((n) => (n.parent_code === node.code ? { ...n, parent_code: "" } : n)));
    setDeps((list) => list.filter((d) => d.pred_code !== node.code && d.succ_code !== node.code));
    setDirty(true);
  };

  const nodeColumns: Column<StdNode>[] = [
    { key: "wbs", title: "WBS", render: (row) => <span className="whitespace-nowrap text-caption-1 tabular-nums text-text-tertiary">{row.wbs}</span> },
    {
      key: "name",
      title: "节点名称",
      render: (row) =>
        editable ? (
          <input
            value={row.name}
            onChange={(e) => updateNode(row.code, { name: e.target.value })}
            className="w-full min-w-48 rounded border border-transparent bg-transparent px-1 py-0.5 text-caption-1 text-text-primary hover:border-border-button-default focus:border-border-focus-ring focus:outline-none"
          />
        ) : (
          <span className="text-caption-1 text-text-primary">{row.name}</span>
        ),
    },
    { key: "code", title: "编码", render: (row) => <span className="whitespace-nowrap font-mono text-caption-2-regular text-text-tertiary">{row.code}</span> },
    {
      key: "milestone",
      title: "里程碑",
      align: "center",
      render: (row) =>
        editable ? (
          <input
            type="checkbox"
            checked={Boolean(row.is_milestone)}
            onChange={(e) => updateNode(row.code, { is_milestone: e.target.checked ? 1 : 0, duration_days: e.target.checked ? 0 : row.duration_days })}
            className="size-4 accent-accent-600"
          />
        ) : (
          <span className="text-caption-1 text-text-tertiary">{row.is_milestone ? "是" : "—"}</span>
        ),
    },
    {
      key: "duration",
      title: "工期（天）",
      align: "end",
      render: (row) =>
        editable && !row.is_milestone ? (
          <input
            type="number"
            min={0}
            value={row.duration_days}
            onChange={(e) => updateNode(row.code, { duration_days: Number(e.target.value) })}
            className="w-20 rounded border border-border-button-default bg-background-primary-default px-1 py-0.5 text-end text-caption-1 tabular-nums"
          />
        ) : (
          <span className="tabular-nums text-caption-1 text-text-secondary">{row.is_milestone ? "0（里程碑）" : `${row.duration_days} 天`}</span>
        ),
    },
    {
      key: "role",
      title: "责任角色",
      render: (row) =>
        editable ? (
          <input
            value={row.duty_role}
            placeholder="如 项目经理"
            onChange={(e) => updateNode(row.code, { duty_role: e.target.value })}
            className="w-32 rounded border border-border-button-default bg-background-primary-default px-1 py-0.5 text-caption-1"
          />
        ) : (
          <span className="text-caption-1 text-text-tertiary">{row.duty_role || "—"}</span>
        ),
    },
    ...(editable
      ? [{ key: "del", title: "", align: "end" as const, render: (row: StdNode) => <Button variant="ghost" size="xs" onClick={() => removeNode(row)}>删除</Button> }]
      : []),
  ];

  const depColumns: Column<DepView>[] = [
    { key: "pred", title: "前置", render: (row) => <span className="text-caption-1 text-text-primary">{rowsMap.get(row.pred_code)?.name || row.pred_code}</span> },
    { key: "succ", title: "后置", render: (row) => <span className="text-caption-1 text-text-primary">{rowsMap.get(row.succ_code)?.name || row.succ_code}</span> },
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
                  setDeps((list) => list.filter((d) => !(d.pred_code === row.pred_code && d.succ_code === row.succ_code && d.dep_type === row.dep_type)));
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

  const versionOptions = (detail?.versions || []).map((v) => ({
    value: String(v.id),
    label: `V${v.version_no} · ${versionStateText(v.state)}${v.id === detail?.template.current_version_id ? " · 当前发布" : ""}`,
  }));

  if (loading) return <LoadingState />;
  if (error || !detail) return <ErrorState text={error || "标准工期不存在"} onRetry={() => void load(versionParam || undefined)} />;

  return (
    <div className="flex flex-col gap-6">
      <PageHeader
        back={{ label: "返回标准工期", onClick: () => navigate("/std") }}
        title={
          <span className="flex flex-wrap items-center gap-2">
            {detail.template.name}
            <ToneChip tone={stdStateTone(detail.template.state)}>{stdStateText(detail.template.state)}</ToneChip>
          </span>
        }
        description={
          <span className="flex flex-wrap items-center gap-x-4 gap-y-1">
            <span>业态：{detail.template.business_type}</span>
            <span>版本：V{version?.version_no ?? "?"} · {versionStateText(version?.state || "")}</span>
            <span>{nodes.length} 个节点</span>
            {detail.template.note ? <span>备注：{detail.template.note}</span> : null}
          </span>
        }
        actions={
          <>
            <select
              aria-label="切换版本"
              value={String(version?.id || 0)}
              onChange={(e) => setParams({ version: e.target.value })}
              className="h-9 rounded-md border border-border-button-default bg-background-primary-default px-2.5 text-caption-1 text-text-primary shadow-xs"
            >
              {versionOptions.map((opt) => (
                <option key={opt.value} value={opt.value}>
                  {opt.label}
                </option>
              ))}
            </select>
            {editable ? (
              <Button size="small" leadingIcon={RiSaveLine} onClick={save} disabled={saving || !dirty}>
                {saving ? "保存中…" : dirty ? "保存修改" : "已保存"}
              </Button>
            ) : null}
            {version ? (
              <Button variant="secondary" size="small" leadingIcon={RiDownloadLine} onClick={() => void downloadFile(`/std/versions/${version.id}/export`)}>
                导出
              </Button>
            ) : null}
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
                <Button variant="secondary" size="small" leadingIcon={RiAddLine} onClick={() => setAddOpen(true)}>
                  新增节点
                </Button>
              </>
            ) : null}
            {editable && detail.template.state !== "published" ? (
              <Button size="small" leadingIcon={RiSendPlane2Line} onClick={() => setPublishOpen(true)} disabled={busy || !can("std.publish")}>
                发布版本
              </Button>
            ) : null}
            {can("std.edit") || can("std.write") ? (
              <Button variant="secondary" size="small" leadingIcon={RiRefreshLine} onClick={newDraft} disabled={busy}>
                新建草稿
              </Button>
            ) : null}
          </>
        }
      />

      <div className="flex flex-wrap items-center justify-between gap-2">
        <Tabs
          value={tab}
          onChange={setTab}
          tabs={[
            { key: "nodes", label: "节点模板", count: nodes.length },
            { key: "deps", label: "依赖关系", count: deps.length },
          ]}
        />
        <span className="text-caption-1 text-text-tertiary">{editable ? "草稿版本可编辑；发布后版本冻结，需要变更请新建草稿。" : "当前版本只读。"}</span>
      </div>

      {tab === "nodes" ? <SimpleTable columns={nodeColumns} rows={nodes} rowKey={(row) => row.code} empty={<EmptyState text="还没有节点，点击“新增节点”开始。" />} /> : null}

      {tab === "deps" ? (
        <div className="flex flex-col gap-4">
          {editable ? <DepEditor nodes={nodes} deps={deps} onAdd={(dep) => { setDeps((l) => [...l, dep]); setDirty(true); }} /> : null}
          <SimpleTable columns={depColumns} rows={deps} rowKey={(row, i) => `${row.pred_code}-${row.succ_code}-${row.dep_type}-${i}`} empty={<EmptyState text="暂无依赖关系" />} />
        </div>
      ) : null}

      <FormModal
        open={addOpen}
        title="新增节点"
        onClose={() => setAddOpen(false)}
        onSubmit={addNode}
        footer={
          <>
            <Button variant="secondary" size="small" type="button" onClick={() => setAddOpen(false)}>
              取消
            </Button>
            <Button size="small" type="button" onClick={addNode}>
              添加
            </Button>
          </>
        }
      >
        <div className="flex flex-col gap-4">
          <TextInput label="节点名称" required value={addForm.name} onChange={(e) => setAddForm({ ...addForm, name: e.target.value })} />
          <FormGrid>
            <TextInput label="节点编码（可选）" value={addForm.code} placeholder="缺省使用名称" onChange={(e) => setAddForm({ ...addForm, code: e.target.value })} />
            <TextInput label="责任角色" value={addForm.duty_role} onChange={(e) => setAddForm({ ...addForm, duty_role: e.target.value })} />
          </FormGrid>
          <FormGrid>
            <NumberInput label="工期（天）" value={addForm.duration_days} disabled={addForm.is_milestone} onChange={(v) => setAddForm({ ...addForm, duration_days: Number(v) || 0 })} />
            <div className="flex items-end pb-2">
              <Checkbox label="里程碑节点（工期为 0）" checked={addForm.is_milestone} onChange={(v) => setAddForm({ ...addForm, is_milestone: v })} />
            </div>
          </FormGrid>
        </div>
      </FormModal>

      <FormModal
        open={publishOpen}
        title="发布版本"
        description="发布前会自动保存当前修改；发布后的版本不可再编辑，并成为模板当前版本。"
        onClose={() => setPublishOpen(false)}
        onSubmit={publish}
        footer={
          <>
            <Button variant="secondary" size="small" type="button" onClick={() => setPublishOpen(false)}>
              取消
            </Button>
            <Button size="small" type="button" onClick={publish} disabled={busy}>
              {busy ? "发布中…" : "确认发布"}
            </Button>
          </>
        }
      >
        <TextArea label="变更说明" rows={3} value={note} onChange={(e) => setNote(e.target.value)} />
      </FormModal>
    </div>
  );
}

function DepEditor({ nodes, deps, onAdd }: { nodes: StdNode[]; deps: DepView[]; onAdd: (dep: DepView) => void }) {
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
        <SelectBox label="前置节点" value={form.pred} onChange={(v) => setForm({ ...form, pred: v })} options={[{ value: "", label: "选择" }, ...nodes.map((n) => ({ value: n.code, label: n.name }))]} />
        <SelectBox label="后置节点" value={form.succ} onChange={(v) => setForm({ ...form, succ: v })} options={[{ value: "", label: "选择" }, ...nodes.map((n) => ({ value: n.code, label: n.name }))]} />
        <SelectBox label="类型" value={form.type} onChange={(v) => setForm({ ...form, type: v })} options={["FS", "SS", "FF", "SF"].map((t) => ({ value: t, label: t }))} />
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
        <Button size="small" type="button" onClick={submit}>
          添加依赖
        </Button>
      </div>
      {error ? <p className="mt-1 text-caption-1 text-text-error-primary">{error}</p> : null}
    </div>
  );
}

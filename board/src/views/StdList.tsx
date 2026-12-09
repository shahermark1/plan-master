import { useEffect, useState } from "react";
import { useNavigate } from "react-router-dom";
import { RiAddLine, RiDownloadLine, RiRefreshLine } from "@remixicon/react";
import { Button } from "@/components/base/buttons/button";
import { useAuth } from "../lib/auth";
import { api, downloadFile } from "../lib/api";
import type { StdRow } from "../lib/types";
import { stdStateText, stdStateTone } from "../lib/labels";
import { EmptyState, ErrorState, FormGrid, FormModal, LoadingState, PageHeader, SelectBox, SimpleTable, TextArea, TextInput, ToneChip } from "../components/ui";
import type { Column } from "../components/ui";
import { useToast } from "../lib/useToast";

const bizTypes = ["住宅", "商业", "写字楼", "产业园"];

export function StdListView() {
  const navigate = useNavigate();
  const toast = useToast();
  const { can } = useAuth();
  const [rows, setRows] = useState<StdRow[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");
  const [createOpen, setCreateOpen] = useState(false);
  const [form, setForm] = useState({ name: "", business_type: "住宅", note: "" });
  const [busy, setBusy] = useState(false);

  const load = () => {
    setLoading(true);
    api
      .get<StdRow[]>("/api/std")
      .then((data) => setRows(data || []))
      .catch((err) => setError(err instanceof Error ? err.message : "加载失败"))
      .finally(() => setLoading(false));
  };

  useEffect(load, []);

  const create = async () => {
    if (!form.name.trim()) {
      toast("请填写标准工期名称", "error");
      return;
    }
    setBusy(true);
    try {
      const data = await api.post<{ id: number }>("/api/std", { name: form.name.trim(), business_type: form.business_type, note: form.note });
      toast("标准工期已创建", "success");
      setCreateOpen(false);
      setForm({ name: "", business_type: "住宅", note: "" });
      if (data?.id) navigate(`/std/${data.id}`);
    } catch (err) {
      toast(err instanceof Error ? err.message : "创建失败", "error");
    } finally {
      setBusy(false);
    }
  };

  const toggleState = async (row: StdRow) => {
    const next = row.state === "published" ? "archived" : "published";
    try {
      await api.post(`/api/std/${row.id}/state`, { state: next });
      toast(next === "published" ? "已启用" : "已停用", "success");
      load();
    } catch (err) {
      toast(err instanceof Error ? err.message : "操作失败", "error");
    }
  };

  const columns: Column<StdRow>[] = [
    {
      key: "name",
      title: "标准工期",
      render: (row) => (
        <button type="button" className="text-start font-medium text-text-primary hover:text-accent-700" onClick={() => navigate(`/std/${row.id}`)}>
          {row.name}
        </button>
      ),
    },
    { key: "biz", title: "业态", render: (row) => <span className="text-caption-1 text-text-secondary">{row.business_type}</span> },
    { key: "state", title: "状态", render: (row) => <ToneChip tone={stdStateTone(row.state)}>{stdStateText(row.state)}</ToneChip> },
    {
      key: "version",
      title: "当前版本",
      render: (row) => (
        <span className="whitespace-nowrap text-caption-1 text-text-tertiary">
          V{row.version_no} {row.current_version_id ? "" : "（未发布）"}
        </span>
      ),
    },
    { key: "nodes", title: "节点", align: "end", render: (row) => <span className="tabular-nums text-caption-1 text-text-secondary">{row.node_count}</span> },
    { key: "updated", title: "发布日期", render: (row) => <span className="whitespace-nowrap text-caption-1 text-text-tertiary">{row.published_at || "—"}</span> },
    { key: "note", title: "备注", render: (row) => <span className="text-caption-1 text-text-tertiary">{row.note || "—"}</span> },
    {
      key: "actions",
      title: "操作",
      align: "end",
      render: (row) => (
        <div className="flex items-center justify-end gap-1">
          <Button variant="ghost" size="small" onClick={() => navigate(`/std/${row.id}`)}>
            编辑
          </Button>
          {row.current_version_id ? (
            <Button variant="ghost" size="small" leadingIcon={RiDownloadLine} onClick={() => downloadFile(`/std/versions/${row.current_version_id}/export`)}>
              导出
            </Button>
          ) : null}
          <Button variant="ghost" size="small" onClick={() => toggleState(row)}>
            {row.state === "published" ? "停用" : "启用"}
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
        title="标准工期"
        description="按业态维护节点模板；发布后的版本才能用于生成项目计划，历史版本保留可追溯。"
        actions={
          <>
            <Button variant="secondary" size="small" leadingIcon={RiRefreshLine} onClick={load}>
              刷新
            </Button>
            {can("std.edit") || can("std.write") ? (
              <Button size="small" leadingIcon={RiAddLine} onClick={() => setCreateOpen(true)}>
                新建标准工期
              </Button>
            ) : null}
          </>
        }
      />

      <SimpleTable columns={columns} rows={rows} rowKey={(row) => row.id} empty={<EmptyState text="还没有标准工期，先创建一个模板。" />} />

      <FormModal
        open={createOpen}
        title="新建标准工期"
        description="创建后自动生成 V1 草稿版本，编辑节点并发布后可供项目建计划。"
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
          <TextInput label="名称" required value={form.name} placeholder="如 住宅标准工期（高层）" onChange={(e) => setForm({ ...form, name: e.target.value })} />
          <FormGrid>
            <SelectBox label="业态" value={form.business_type} onChange={(v) => setForm({ ...form, business_type: v })} options={bizTypes.map((b) => ({ value: b, label: b }))} />
          </FormGrid>
          <TextArea label="备注" rows={2} value={form.note} onChange={(e) => setForm({ ...form, note: e.target.value })} />
        </div>
      </FormModal>
    </div>
  );
}

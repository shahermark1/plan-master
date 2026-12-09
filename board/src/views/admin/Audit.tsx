import { useEffect, useState } from "react";
import { RiRefreshLine } from "@remixicon/react";
import { Button } from "@/components/base/buttons/button";
import { api } from "../../lib/api";
import type { Audit } from "../../lib/types";
import { roleNameText } from "../../lib/labels";
import { EmptyState, ErrorState, LoadingState, PageHeader, SimpleTable, ToneChip } from "../../components/ui";
import type { Column } from "../../components/ui";

const ACTION_LABEL: Record<string, { text: string; tone: "success" | "warning" | "danger" | "info" }> = {
  login: { text: "登录", tone: "info" },
  login_failed: { text: "登录失败", tone: "danger" },
  create: { text: "创建", tone: "success" },
  update: { text: "修改", tone: "info" },
  delete: { text: "删除", tone: "danger" },
  import: { text: "导入", tone: "info" },
  export: { text: "导出", tone: "info" },
  submit: { text: "提交审批", tone: "warning" },
  approve: { text: "审批通过", tone: "success" },
  reject: { text: "退回", tone: "danger" },
  publish: { text: "发布", tone: "success" },
  baseline: { text: "设基线", tone: "info" },
  reset: { text: "重置密码", tone: "warning" },
  export_board: { text: "看板导出", tone: "info" },
};

function actionMeta(action: string) {
  return ACTION_LABEL[action] || { text: action, tone: "info" as const };
}

export function AdminAuditView() {
  const [q, setQ] = useState("");
  const [page, setPage] = useState(1);
  const [size] = useState(20);
  const [logs, setLogs] = useState<Audit[]>([]);
  const [total, setTotal] = useState(0);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");

  const load = (targetPage = page, keyword = q) => {
    setLoading(true);
    setError("");
    api
      .get<{ logs: Audit[]; total: number }>(`/api/audit?page=${targetPage}&size=${size}&q=${encodeURIComponent(keyword.trim())}`)
      .then((data) => {
        setLogs(data.logs || []);
        setTotal(data.total || 0);
      })
      .catch((err) => setError(err instanceof Error ? err.message : "加载失败"))
      .finally(() => setLoading(false));
  };

  useEffect(() => {
    load(1, "");
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);

  const totalPages = Math.max(1, Math.ceil(total / size));

  const columns: Column<Audit>[] = [
    { key: "time", title: "时间", render: (row) => <span className="whitespace-nowrap text-caption-1 tabular-nums text-text-tertiary">{row.created_at}</span> },
    {
      key: "user",
      title: "操作人",
      render: (row) => (
        <div>
          <p className="text-caption-1 text-text-primary">{row.username || "—"}</p>
          <p className="text-caption-2-regular text-text-tertiary">{roleNameText(row.role_code)}</p>
        </div>
      ),
    },
    { key: "action", title: "动作", render: (row) => <ToneChip tone={actionMeta(row.action).tone}>{actionMeta(row.action).text}</ToneChip> },
    { key: "target", title: "对象", render: (row) => <span className="text-caption-1 text-text-secondary">{row.target || "—"}</span> },
    { key: "detail", title: "详情", render: (row) => <span className="line-clamp-2 max-w-xl text-caption-1 text-text-tertiary">{row.detail || "—"}</span> },
    { key: "ip", title: "IP", render: (row) => <span className="whitespace-nowrap font-mono text-caption-2-regular text-text-quaternary">{row.ip || "—"}</span> },
  ];

  return (
    <div className="flex flex-col gap-6">
      <PageHeader
        title="审计日志"
        description="登录、审批、导入导出与数据变更全量留痕。"
        actions={
          <Button variant="secondary" size="small" leadingIcon={RiRefreshLine} onClick={() => load(page)}>
            刷新
          </Button>
        }
      />

      <section className="rounded-3xl border border-border-button-default bg-background-primary-default p-5 shadow-xs">
        <div className="mb-4 flex flex-wrap items-center gap-3">
          <input
            value={q}
            onChange={(e) => setQ(e.target.value)}
            onKeyDown={(e) => {
              if (e.key === "Enter") {
                setPage(1);
                load(1, q);
              }
            }}
            placeholder="搜索操作人 / 动作 / 对象 / 详情"
            className="h-9 w-full max-w-sm rounded-md border border-border-button-default bg-background-primary-default px-2.5 text-body-medium shadow-xs outline-none placeholder:text-text-placeholder focus-visible:ring-2 focus-visible:ring-border-focus-ring/60"
          />
          <Button
            variant="secondary"
            size="small"
            onClick={() => {
              setPage(1);
              load(1, q);
            }}
          >
            搜索
          </Button>
          <span className="text-caption-1 text-text-tertiary">共 {total} 条记录</span>
        </div>

        {loading ? (
          <LoadingState />
        ) : error ? (
          <ErrorState text={error} onRetry={() => load(page)} />
        ) : (
          <>
            <SimpleTable columns={columns} rows={logs} rowKey={(row) => row.id} empty={<EmptyState text="暂无审计记录" />} />
            <div className="mt-3 flex items-center justify-between">
              <span className="text-caption-1 text-text-tertiary">
                第 {page} / {totalPages} 页
              </span>
              <div className="flex items-center gap-2">
                <Button variant="secondary" size="small" onClick={() => { const p = Math.max(1, page - 1); setPage(p); load(p); }} disabled={page <= 1}>
                  上一页
                </Button>
                <Button variant="secondary" size="small" onClick={() => { const p = Math.min(totalPages, page + 1); setPage(p); load(p); }} disabled={page >= totalPages}>
                  下一页
                </Button>
              </div>
            </div>
          </>
        )}
      </section>
    </div>
  );
}

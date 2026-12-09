import { useEffect, useMemo, useState } from "react";
import { useNavigate, useParams } from "react-router-dom";
import { api } from "../lib/api";
import type { PlanCompareRow, PlanDetail, PlanVersion } from "../lib/types";
import { kindShort, signedDays, versionKindText, versionStateText } from "../lib/labels";
import { EmptyState, ErrorState, LoadingState, PageHeader, Section, SelectBox, SimpleTable, ToneChip } from "../components/ui";
import type { Column } from "../components/ui";
import { RiArrowLeftRightLine } from "@remixicon/react";
import { Button } from "@/components/base/buttons/button";

export function PlanCompareView() {
  const { id } = useParams();
  const planId = Number(id);
  const navigate = useNavigate();
  const [detail, setDetail] = useState<PlanDetail | null>(null);
  const [rows, setRows] = useState<PlanCompareRow[] | null>(null);
  const [a, setA] = useState(0);
  const [b, setB] = useState(0);
  const [loading, setLoading] = useState(true);
  const [comparing, setComparing] = useState(false);
  const [error, setError] = useState("");

  useEffect(() => {
    let alive = true;
    api
      .get<PlanDetail>(`/api/plans/${planId}`)
      .then((data) => {
        if (!alive) return;
        setDetail(data);
        const versions = data.versions || [];
        const newer = versions[0]?.id || 0;
        const older = versions[1]?.id || newer;
        setA(newer);
        setB(older);
      })
      .catch((err) => alive && setError(err instanceof Error ? err.message : "加载失败"))
      .finally(() => alive && setLoading(false));
    return () => {
      alive = false;
    };
  }, [planId]);

  useEffect(() => {
    if (!a || !b) return;
    let alive = true;
    setComparing(true);
    api
      .get<PlanCompareRow[]>(`/api/plans/${planId}/compare`, { a, b })
      .then((data) => alive && setRows(data || []))
      .catch((err) => alive && setError(err instanceof Error ? err.message : "对比失败"))
      .finally(() => alive && setComparing(false));
    return () => {
      alive = false;
    };
  }, [planId, a, b]);

  const options = useMemo(
    () =>
      (detail?.versions || []).map((v: PlanVersion) => ({
        value: String(v.id),
        label: `V${v.version_no} · ${versionKindText(v.kind)} · ${versionStateText(v.state)}`,
      })),
    [detail],
  );

  const changed = (rows || []).filter((r) => r.state !== "same").length;

  const columns: Column<PlanCompareRow>[] = [
    { key: "code", title: "编号", render: (row) => <span className="text-caption-1 tabular-nums text-text-tertiary">{row.code}</span> },
    {
      key: "name",
      title: "节点",
      render: (row) => (
        <div className="flex items-center gap-1.5">
          <span className="text-caption-1 text-text-primary">{row.name || "（已删除）"}</span>
          <CompareState state={row.state} />
        </div>
      ),
    },
    { key: "a", title: `对比版本 A / ${kindShort(detail?.versions?.find((v) => v.id === a)?.kind || "")}`, render: (row) => <DateCell start={row.a_start} finish={row.a_finish} progress={row.a_progress} /> },
    { key: "b", title: "基准版本 B", render: (row) => <DateCell start={row.b_start} finish={row.b_finish} progress={row.b_progress} /> },
    {
      key: "delta",
      title: "工期差",
      align: "end",
      render: (row) => <span className={`tabular-nums text-caption-1 font-semibold ${row.delta_days > 0 ? "text-text-error-primary" : row.delta_days < 0 ? "text-notification-success-foreground" : "text-text-tertiary"}`}>{signedDays(row.delta_days)}</span>,
    },
  ];

  if (loading) return <LoadingState />;
  if (error) return <ErrorState text={error} onRetry={() => navigate(0)} />;

  return (
    <div className="flex flex-col gap-6">
      <PageHeader
        back={{ label: "返回计划", onClick: () => navigate(`/plans/${planId}`) }}
        title="版本对比"
        description={detail?.plan ? `${detail.project?.name || ""} · ${detail.plan.name || "实施计划"}` : undefined}
        actions={
          <Button variant="secondary" size="small" leadingIcon={RiArrowLeftRightLine} onClick={() => navigate(`/plans/${planId}`)}>
            返回甘特
          </Button>
        }
      />
      <Section className="flex flex-col gap-4">
        <div className="grid gap-3 sm:grid-cols-2">
          <SelectBox label="对比版本 A（新）" value={String(a)} onChange={(v) => setA(Number(v))} options={options} />
          <SelectBox label="基准版本 B（旧）" value={String(b)} onChange={(v) => setB(Number(v))} options={options} />
        </div>
        <p className="text-caption-1 text-text-tertiary">
          绿色/红色数字表示 A 相对 B 的工期变化；{changed} 个节点有差异（{rows?.length || 0} 个节点参与对比）。
        </p>
        {comparing ? <LoadingState text="正在对比…" /> : null}
        {!comparing && rows ? (
          rows.length ? (
            <SimpleTable columns={columns} rows={rows} rowKey={(row) => row.code} empty={<EmptyState text="两个版本没有可比节点" />} />
          ) : (
            <EmptyState text="两个版本没有可比节点" />
          )
        ) : null}
      </Section>
    </div>
  );
}

function DateCell({ start, finish, progress }: { start: string; finish: string; progress: number }) {
  return (
    <div className="flex flex-col gap-0.5">
      <span className="whitespace-nowrap text-caption-1 text-text-primary">
        {start || "—"} ~ {finish || "—"}
      </span>
      <span className="text-caption-2-regular text-text-tertiary">实际 {Math.round(progress || 0)}%</span>
    </div>
  );
}

function CompareState({ state }: { state: string }) {
  if (state === "added") return <ToneChip tone="success">新增</ToneChip>;
  if (state === "removed") return <ToneChip tone="danger">删除</ToneChip>;
  if (state === "changed") return <ToneChip tone="warning">变更</ToneChip>;
  return <ToneChip tone="info">{"未变"}</ToneChip>;
}


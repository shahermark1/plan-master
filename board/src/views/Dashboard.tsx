import { useEffect, useMemo, useState } from "react";
import { Link } from "react-router-dom";
import { RiArrowRightSLine, RiFlowChart, RiRefreshLine } from "@remixicon/react";
import { Button } from "@/components/base/buttons/button";
import { useAuth } from "../lib/auth";
import { api } from "../lib/api";
import type { FlowRow, NodeBoardRow, PlanRow, ProjectStat } from "../lib/types";
import { flowStateText, flowStateTone, planStateText, planStateTone, signedDays, versionKindText } from "../lib/labels";
import { EmptyState, ErrorState, KpiCard, LoadingState, PageHeader, Section, SectionHead, ToneChip } from "../components/ui";

export function DashboardView() {
  const { user, can } = useAuth();
  const [stats, setStats] = useState<ProjectStat | null>(null);
  const [nodes, setNodes] = useState<NodeBoardRow[]>([]);
  const [flows, setFlows] = useState<FlowRow[]>([]);
  const [plans, setPlans] = useState<PlanRow[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");
  const [seq, setSeq] = useState(0);

  useEffect(() => {
    let alive = true;
    setLoading(true);
    setError("");
    const jobs: Promise<unknown>[] = [
      api
        .get<FlowRow[]>("/api/flows/pending")
        .then((rows) => alive && setFlows(rows || []))
        .catch(() => undefined),
      api
        .get<NodeBoardRow[]>("/api/boards/node", { milestone: 1 })
        .then((rows) => alive && setNodes(rows || []))
        .catch(() => undefined),
      api
        .get<PlanRow[]>("/api/plans")
        .then((rows) => alive && setPlans(rows || []))
        .catch((err) => {
          if (alive) setError(err instanceof Error ? err.message : "计划列表加载失败");
        }),
    ];
    if (can("board.project")) {
      jobs.push(
        api
          .get<ProjectStat>("/api/boards/project")
          .then((row) => alive && setStats(row || null))
          .catch(() => undefined),
      );
    }
    Promise.allSettled(jobs).finally(() => alive && setLoading(false));
    return () => {
      alive = false;
    };
  }, [can, seq]);

  const totals = useMemo(() => {
    const red = stats?.red ?? 0;
    const yellow = stats?.yellow ?? 0;
    const green = stats?.green ?? 0;
    const total = red + yellow + green;
    return { red, yellow, green, total };
  }, [stats]);

  const overdue = useMemo(() => nodes.filter((n) => n.overdue_days > 0).sort((a, b) => b.overdue_days - a.overdue_days).slice(0, 6), [nodes]);

  if (loading && !plans.length) return <LoadingState text="正在汇总驾驶舱数据…" />;
  if (error) return <ErrorState text={error} onRetry={() => setSeq((v) => v + 1)} />;

  return (
    <div className="flex flex-col gap-6">
      <PageHeader
        title={`${user?.display_name || user?.username || "你好"}，这是今天的计划全景`}
        description="没做计划的项目给灰灯，不代表现场顺利；计划内的红黄灯才是需要跟进的偏差信号。"
        actions={
          <Button variant="secondary" size="small" leadingIcon={RiRefreshLine} onClick={() => setSeq((v) => v + 1)}>
            刷新
          </Button>
        }
      />

      <div className="grid grid-cols-2 gap-3 lg:grid-cols-4">
        <KpiCard label="在建项目" value={stats?.total ?? plans.length} hint={<span>{stats?.milestones ?? nodes.length} 个里程碑</span>} />
        <KpiCard label="延期节点" value={totals.red} delta={<span className="text-text-error-primary">优先处理</span>} hint={<span>红灯节点</span>} />
        <KpiCard label="预警节点" value={totals.yellow} hint={<span>黄灯节点</span>} />
        <KpiCard label="待审批流程" value={flows.length} hint={<span>计划提交 / 调整</span>} />
      </div>

      <div className="grid gap-4 lg:grid-cols-5">
        <Section className="lg:col-span-3">
          <SectionHead title="节点健康度" hint="按计划内节点灯光统计：红 = 延期、黄 = 预警、绿 = 正常。" />
          <div className="flex h-3 w-full overflow-hidden rounded-full bg-background-secondary-default">
            <div className="bg-notification-error-foreground" style={{ width: `${totals.total ? (totals.red / totals.total) * 100 : 0}%` }} />
            <div className="bg-chart-8-active" style={{ width: `${totals.total ? (totals.yellow / totals.total) * 100 : 0}%` }} />
            <div className="bg-notification-success-foreground" style={{ width: `${totals.total ? (totals.green / totals.total) * 100 : 0}%` }} />
          </div>
          <div className="mt-3 grid grid-cols-3 gap-2 text-center">
            {[
              ["红灯", totals.red, "text-text-error-primary"],
              ["黄灯", totals.yellow, "text-chart-8-active"],
              ["绿灯", totals.green, "text-notification-success-foreground"],
            ].map(([label, value, cls]) => (
              <div key={label} className="rounded-xl border border-border-button-default py-2">
                <p className={`text-title-3-semibold tabular-nums ${cls}`}>{value}</p>
                <p className="text-caption-1 text-text-tertiary">{label}</p>
              </div>
            ))}
          </div>
          <div className="mt-4 flex flex-col gap-2">
            <p className="text-caption-1-semibold text-text-secondary">最需要跟进（里程碑）</p>
            {overdue.length ? (
              overdue.map((row) => (
                <Link
                  key={`${row.plan_id}-${row.code}`}
                  to={`/plans/${row.plan_id}`}
                  className="flex items-center justify-between gap-3 rounded-xl border border-border-button-default px-3 py-2 transition-colors hover:bg-background-secondary-hover"
                >
                  <div className="min-w-0">
                    <p className="truncate text-caption-1-semibold text-text-primary">{row.name}</p>
                    <p className="truncate text-caption-2-regular text-text-tertiary">
                      {row.project_name} · {row.duty_role || "未指定责任人"}
                    </p>
                  </div>
                  <span className="shrink-0 text-caption-1-semibold text-text-error-primary">{signedDays(row.overdue_days)}</span>
                </Link>
              ))
            ) : (
              <p className="rounded-xl border border-dashed border-border-button-default px-3 py-6 text-center text-caption-1 text-text-tertiary">暂无延期里程碑</p>
            )}
          </div>
        </Section>

        <Section className="lg:col-span-2">
          <SectionHead
            title="待审批流程"
            hint="按提交时间先后排队。"
            actions={
              <Link to="/flows" className="flex items-center gap-0.5 text-caption-1-semibold text-accent-700 hover:text-accent-800">
                全部 <RiArrowRightSLine className="size-3.5" aria-hidden />
              </Link>
            }
          />
          <ol className="flex flex-col divide-y divide-separator-border">
            {flows.slice(0, 6).map((flow) => (
              <li key={flow.id} className="py-3 first:pt-0 last:pb-0">
                <div className="flex items-center justify-between gap-2">
                  <p className="truncate text-caption-1-semibold text-text-primary">{flow.project_name}</p>
                  <ToneChip tone={flowStateTone(flow.state)}>{flowStateText(flow.state)}</ToneChip>
                </div>
                <p className="mt-0.5 flex items-center gap-1.5 text-caption-2-regular text-text-tertiary">
                  <RiFlowChart className="size-3.5" aria-hidden />
                  {flow.plan_name} · V{flow.version_no}
                </p>
                <p className="text-caption-2-regular text-text-tertiary">
                  {flow.created_by} 提交 · 当前第 {flow.current_step}/{Math.max(flow.step_count, 1)} 步
                </p>
              </li>
            ))}
            {!flows.length ? <EmptyState text="暂无待审批流程" /> : null}
          </ol>
        </Section>
      </div>

      <Section>
        <SectionHead title="项目计划" hint="每个项目的当前版本与状态。" />
        {plans.length ? (
          <div className="grid gap-2 md:grid-cols-2">
            {plans.slice(0, 8).map((plan) => (
              <Link
                key={plan.id}
                to={`/plans/${plan.id}`}
                className="group flex items-center justify-between gap-3 rounded-xl border border-border-button-default px-3 py-2.5 transition-colors hover:bg-background-secondary-hover"
              >
                <div className="min-w-0">
                  <p className="truncate text-caption-1-semibold text-text-primary group-hover:text-accent-700">{plan.project_name}</p>
                  <p className="truncate text-caption-2-regular text-text-tertiary">
                    {plan.org_name || "未归属组织"} · V{plan.version_no} {versionKindText(plan.version_kind)} · {plan.item_count} 项
                  </p>
                </div>
                <ToneChip tone={planStateTone(plan.state)}>{planStateText(plan.state)}</ToneChip>
              </Link>
            ))}
          </div>
        ) : (
          <EmptyState text="暂无项目计划" />
        )}
      </Section>
    </div>
  );
}

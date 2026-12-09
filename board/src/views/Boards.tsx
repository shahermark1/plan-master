import { useEffect, useMemo, useState } from "react";
import { RiDownloadLine, RiRefreshLine } from "@remixicon/react";
import { Button } from "@/components/base/buttons/button";
import { api, downloadFile } from "../lib/api";
import type { NodeBoardRow, OrgBoardRow, ProjectStat, StdBoardRow } from "../lib/types";
import { lightText, planStateText, progressText, stdStateText, stdStateTone } from "../lib/labels";
import { Checkbox, EmptyState, ErrorState, LoadingState, PageHeader, Section, SelectBox, SimpleTable, Tabs, ToneChip } from "../components/ui";
import type { Column } from "../components/ui";
import { useToast } from "../lib/useToast";

type TabKey = "project" | "node" | "std" | "org";

export function BoardsView() {
  const toast = useToast();
  const [tab, setTab] = useState<TabKey>("project");
  const [projects, setProjects] = useState<ProjectStat[]>([]);
  const [nodes, setNodes] = useState<NodeBoardRow[]>([]);
  const [stds, setStds] = useState<StdBoardRow[]>([]);
  const [orgs, setOrgs] = useState<OrgBoardRow[]>([]);
  const [loading, setLoading] = useState(true);
  const [exporting, setExporting] = useState(false);
  const [error, setError] = useState("");
  const [seq, setSeq] = useState(0);
  const [milestoneOnly, setMilestoneOnly] = useState(false);
  const [light, setLight] = useState("");

  useEffect(() => {
    let alive = true;
    setLoading(true);
    setError("");
    const jobs: Promise<unknown>[] = [
      api.get<ProjectStat[]>("/api/boards/project").then((d) => alive && setProjects(d || [])),
      api.get<StdBoardRow[]>("/api/boards/std").then((d) => alive && setStds(d || [])),
      api.get<OrgBoardRow[]>("/api/boards/org").then((d) => alive && setOrgs(d || [])),
    ];
    Promise.allSettled(jobs).then((results) => {
      const failed = results.find((r) => r.status === "rejected");
      if (alive && failed && failed.status === "rejected") setError(String((failed.reason as Error)?.message || "看板加载失败"));
      if (alive) setLoading(false);
    });
    return () => {
      alive = false;
    };
  }, [seq]);

  useEffect(() => {
    let alive = true;
    const params: Record<string, string | number> = {};
    if (milestoneOnly) params.milestone = 1;
    if (light) params.light = light;
    api
      .get<NodeBoardRow[]>("/api/boards/node", params)
      .then((d) => alive && setNodes(d || []))
      .catch(() => undefined);
    return () => {
      alive = false;
    };
  }, [milestoneOnly, light, seq]);

  const exportBoard = async () => {
    setExporting(true);
    try {
      await downloadFile(`/boards/${tab}/export`);
      toast("看板已导出", "success");
    } catch (err) {
      toast(err instanceof Error ? err.message : "导出失败", "error");
    } finally {
      setExporting(false);
    }
  };

  const projectColumns: Column<ProjectStat>[] = [
    {
      key: "project",
      title: "项目",
      render: (row) => (
        <div className="min-w-44">
          <a href={`#/plans/${row.plan_id}`} className="font-medium text-text-primary hover:text-accent-700">
            {row.project_name}
          </a>
          <p className="text-caption-2-regular text-text-tertiary">
            {row.org_name} · {row.project_code}
          </p>
        </div>
      ),
    },
    { key: "state", title: "计划状态", render: (row) => <span className="whitespace-nowrap text-caption-1 text-text-secondary">{planStateText(row.plan_state)}</span> },
    {
      key: "progress",
      title: "计划/实际",
      render: (row) => (
        <div className="flex min-w-28 flex-col gap-1">
          <div className="h-1.5 w-full overflow-hidden rounded-full bg-background-tertiary-default">
            <div className="h-full bg-accent-500" style={{ width: `${Math.min(row.actual_progress, 100)}%` }} />
          </div>
          <span className="text-caption-2-regular tabular-nums text-text-tertiary">
            计划 {progressText(row.planned_progress)} / 实际 {progressText(row.actual_progress)}
          </span>
        </div>
      ),
    },
    {
      key: "nodes",
      title: "节点",
      align: "end",
      render: (row) => (
        <span className="whitespace-nowrap text-caption-1 tabular-nums text-text-secondary">
          {row.done}/{row.total}
        </span>
      ),
    },
    {
      key: "lights",
      title: "红黄绿",
      render: (row) => (
        <span className="flex items-center gap-1.5 whitespace-nowrap text-caption-1 tabular-nums">
          <span className="text-text-error-primary">{row.red}</span>/
          <span className="text-chart-8-active">{row.yellow}</span>/
          <span className="text-notification-success-foreground">{row.green}</span>
        </span>
      ),
    },
    {
      key: "milestone",
      title: "里程碑",
      align: "end",
      render: (row) => <span className="whitespace-nowrap text-caption-1 tabular-nums text-text-tertiary">{row.milestones_done}/{row.milestones}</span>,
    },
    {
      key: "window",
      title: "计划周期",
      render: (row) => (
        <span className="whitespace-nowrap text-caption-1 text-text-tertiary">
          {row.project_start} ~ {row.project_finish}
        </span>
      ),
    },
    {
      key: "overdue",
      title: "最大延期",
      align: "end",
      render: (row) => <span className={`tabular-nums text-caption-1 ${row.max_overdue > 0 ? "font-semibold text-text-error-primary" : "text-text-tertiary"}`}>{row.max_overdue > 0 ? `${row.max_overdue} 天` : "—"}</span>,
    },
  ];

  const nodeColumns: Column<NodeBoardRow>[] = [
    {
      key: "project",
      title: "项目",
      render: (row) => (
        <div className="min-w-40">
          <p className="text-caption-1 font-medium text-text-primary">{row.project_name}</p>
          <p className="text-caption-2-regular text-text-tertiary">{row.org_name}</p>
        </div>
      ),
    },
    { key: "wbs", title: "WBS", render: (row) => <span className="whitespace-nowrap text-caption-1 tabular-nums text-text-tertiary">{row.wbs}</span> },
    {
      key: "name",
      title: "节点",
      render: (row) => (
        <a href={`#/plans/${row.plan_id}`} className="flex min-w-40 items-center gap-1.5 text-caption-1 text-text-primary hover:text-accent-700">
          {row.name}
          {row.is_milestone ? <span className="rounded bg-background-tertiary-default px-1 text-caption-2-regular text-text-tertiary">里程碑</span> : null}
        </a>
      ),
    },
    {
      key: "window",
      title: "排期",
      render: (row) => (
        <span className="whitespace-nowrap text-caption-1 text-text-tertiary">
          {row.es} ~ {row.ef}
        </span>
      ),
    },
    {
      key: "actual",
      title: "实际",
      render: (row) => (
        <span className="whitespace-nowrap text-caption-1 text-text-tertiary">
          {row.actual_start || "—"} / {row.actual_finish || "—"}
        </span>
      ),
    },
    {
      key: "progress",
      title: "计划/实际",
      align: "end",
      render: (row) => (
        <span className="whitespace-nowrap text-caption-1 tabular-nums text-text-secondary">
          {progressText(row.planned_progress)} / {progressText(row.actual_progress)}
        </span>
      ),
    },
    {
      key: "light",
      title: "灯",
      render: (row) => (
        <ToneChip tone={row.light === "red" ? "danger" : row.light === "yellow" ? "warning" : row.light === "green" ? "success" : "info"}>
          {lightText(row.light)}
          {row.light_text ? ` · ${row.light_text}` : ""}
        </ToneChip>
      ),
    },
    {
      key: "overdue",
      title: "延期",
      align: "end",
      render: (row) => <span className={`tabular-nums text-caption-1 ${row.overdue_days > 0 ? "font-semibold text-text-error-primary" : "text-text-tertiary"}`}>{row.overdue_days > 0 ? `${row.overdue_days} 天` : "—"}</span>,
    },
    { key: "owner", title: "责任人", render: (row) => <span className="whitespace-nowrap text-caption-1 text-text-secondary">{row.owner || row.duty_role || "—"}</span> },
  ];

  const stdColumns: Column<StdBoardRow>[] = [
    { key: "name", title: "标准工期", render: (row) => <span className="font-medium text-text-primary">{row.name}</span> },
    { key: "biz", title: "业态", render: (row) => <span className="text-caption-1 text-text-secondary">{row.business_type}</span> },
    { key: "state", title: "状态", render: (row) => <ToneChip tone={stdStateTone(row.state)}>{stdStateText(row.state)}</ToneChip> },
    { key: "version", title: "版本", align: "end", render: (row) => <span className="tabular-nums text-caption-1 text-text-tertiary">V{row.version_no}</span> },
    { key: "nodes", title: "节点", align: "end", render: (row) => <span className="tabular-nums text-caption-1 text-text-secondary">{row.node_count}</span> },
    { key: "milestones", title: "里程碑", align: "end", render: (row) => <span className="tabular-nums text-caption-1 text-text-secondary">{row.milestones}</span> },
    { key: "days", title: "标准总天", align: "end", render: (row) => <span className="tabular-nums text-caption-1 text-text-secondary">{row.total_days}</span> },
    { key: "used", title: "使用项目", align: "end", render: (row) => <span className="tabular-nums text-caption-1 text-text-secondary">{row.used_projects}</span> },
    {
      key: "deviation",
      title: "平均偏差",
      align: "end",
      render: (row) => <span className={`tabular-nums text-caption-1 ${row.avg_deviation > 0 ? "text-text-error-primary" : "text-text-tertiary"}`}>{row.avg_deviation > 0 ? `+${row.avg_deviation.toFixed(1)} 天` : `${row.avg_deviation.toFixed(1)} 天`}</span>,
    },
  ];

  const orgColumns: Column<OrgBoardRow>[] = [
    { key: "org", title: "组织", render: (row) => <span className="font-medium text-text-primary">{row.org_name}</span> },
    { key: "level", title: "层级", render: (row) => <span className="text-caption-1 text-text-tertiary">{row.level}</span> },
    { key: "coverage", title: "计划覆盖率", render: (row) => <Coverage value={row.coverage} with1={row.with_plan} total={row.projects} /> },
    { key: "nodes", title: "节点完成", align: "end", render: (row) => <span className="tabular-nums text-caption-1 text-text-secondary">{row.done_nodes}/{row.total_nodes}</span> },
    {
      key: "progress",
      title: "计划/实际",
      align: "end",
      render: (row) => (
        <span className="whitespace-nowrap text-caption-1 tabular-nums text-text-secondary">
          {progressText(row.avg_planned)} / {progressText(row.avg_actual)}
        </span>
      ),
    },
    { key: "red", title: "红灯节点", align: "end", render: (row) => <span className={`tabular-nums text-caption-1 ${row.red_nodes > 0 ? "font-semibold text-text-error-primary" : "text-text-tertiary"}`}>{row.red_nodes}</span> },
    { key: "overdue", title: "延期节点", align: "end", render: (row) => <span className={`tabular-nums text-caption-1 ${row.overdue_nodes > 0 ? "font-semibold text-text-error-primary" : "text-text-tertiary"}`}>{row.overdue_nodes}</span> },
    { key: "risk", title: "风险项目", align: "end", render: (row) => <span className={`tabular-nums text-caption-1 ${row.risk_projects > 0 ? "font-semibold text-text-error-primary" : "text-text-tertiary"}`}>{row.risk_projects}</span> },
  ];

  const counts = useMemo(() => ({ project: projects.length, node: nodes.length, std: stds.length, org: orgs.length }), [projects, nodes, stds, orgs]);

  if (loading && !counts.project) return <LoadingState text="正在汇总看板…" />;
  if (error) return <ErrorState text={error} onRetry={() => setSeq((v) => v + 1)} />;

  return (
    <div className="flex flex-col gap-6">
      <PageHeader
        title="计划看板"
        description="四个视角看同一批数据：项目、节点、标准工期模板与城市公司覆盖率；导出即当前筛选结果。"
        actions={
          <>
            <Button variant="secondary" size="small" leadingIcon={RiRefreshLine} onClick={() => setSeq((v) => v + 1)}>
              刷新
            </Button>
            <Button variant="secondary" size="small" leadingIcon={RiDownloadLine} onClick={exportBoard} disabled={exporting}>
              {exporting ? "导出中…" : "导出当前看板"}
            </Button>
          </>
        }
      />

      <div className="flex flex-wrap items-center justify-between gap-3">
        <Tabs
          value={tab}
          onChange={setTab}
          tabs={[
            { key: "project", label: "项目", count: counts.project },
            { key: "node", label: "节点", count: counts.node },
            { key: "std", label: "标准工期", count: counts.std },
            { key: "org", label: "城市公司", count: counts.org },
          ]}
        />
        {tab === "node" ? (
          <div className="flex flex-wrap items-center gap-3">
            <Checkbox label="只看里程碑" checked={milestoneOnly} onChange={setMilestoneOnly} />
            <div className="w-36">
              <SelectBox
                value={light}
                onChange={setLight}
                options={[
                  { value: "", label: "全部灯色" },
                  { value: "red", label: "红灯" },
                  { value: "yellow", label: "黄灯" },
                  { value: "green", label: "绿灯" },
                  { value: "gray", label: "灰灯" },
                ]}
              />
            </div>
          </div>
        ) : null}
      </div>

      <Section>
        {tab === "project" ? <SimpleTable columns={projectColumns} rows={projects} rowKey={(row) => row.plan_id} empty={<EmptyState text="暂无项目看板数据" />} /> : null}
        {tab === "node" ? <SimpleTable columns={nodeColumns} rows={nodes} rowKey={(row, i) => `${row.plan_id}-${row.code}-${i}`} empty={<EmptyState text="没有符合条件的节点" />} /> : null}
        {tab === "std" ? <SimpleTable columns={stdColumns} rows={stds} rowKey={(row) => row.name} empty={<EmptyState text="暂无标准工期看板数据" />} /> : null}
        {tab === "org" ? <SimpleTable columns={orgColumns} rows={orgs} rowKey={(row) => row.org_name} empty={<EmptyState text="暂无城市公司看板数据" />} /> : null}
      </Section>
    </div>
  );
}

function Coverage({ value, with1, total }: { value: number; with1: number; total: number }) {
  const pct = Math.max(0, Math.min(value, 100));
  return (
    <div className="flex min-w-32 flex-col gap-1">
      <div className="h-1.5 w-full overflow-hidden rounded-full bg-background-tertiary-default">
        <div className={`h-full ${pct >= 80 ? "bg-notification-success-foreground" : pct >= 50 ? "bg-chart-8-active" : "bg-notification-error-foreground"}`} style={{ width: `${pct}%` }} />
      </div>
      <span className="text-caption-2-regular tabular-nums text-text-tertiary">
        {pct.toFixed(0)}%（{with1}/{total} 个项目）
      </span>
    </div>
  );
}

import { useEffect, useState } from "react";
import { Link, useNavigate, useParams } from "react-router-dom";
import { RiArrowRightLine, RiCheckLine, RiCloseLine, RiRefreshLine, RiUserLine } from "@remixicon/react";
import { Button } from "@/components/base/buttons/button";
import { useAuth } from "../lib/auth";
import { api } from "../lib/api";
import type { FlowDetail, FlowRow, FlowStep } from "../lib/types";
import { bizTypeText, flowStateText, flowStateTone, roleNameText } from "../lib/labels";
import { EmptyState, ErrorState, FormModal, LoadingState, PageHeader, Section, TextArea, ToneChip } from "../components/ui";
import { useToast } from "../lib/useToast";

export function FlowsView() {
  const { id } = useParams();
  const planId = id ? Number(id) : 0;
  const navigate = useNavigate();
  const toast = useToast();
  const { user, can } = useAuth();
  const [rows, setRows] = useState<FlowRow[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");
  const [active, setActive] = useState<FlowDetail | null>(null);
  const [busy, setBusy] = useState(false);
  const [action, setAction] = useState<{ kind: "approve" | "reject" | "cancel" } | null>(null);
  const [comment, setComment] = useState("");

  const load = () => {
    setLoading(true);
    setError("");
    api
      .get<FlowRow[]>(planId ? `/api/plans/${planId}/flows` : "/api/flows/pending")
      .then((data) => setRows(data || []))
      .catch((err) => setError(err instanceof Error ? err.message : "加载失败"))
      .finally(() => setLoading(false));
  };

  useEffect(load, [planId]);

  const open = async (flow: FlowRow) => {
    try {
      const data = await api.get<FlowDetail>(`/api/flows/${flow.id}`);
      setActive(data);
    } catch (err) {
      toast(err instanceof Error ? err.message : "加载流程失败", "error");
    }
  };

  const decide = async (kind: "approve" | "reject" | "cancel") => {
    if (!active) return;
    setBusy(true);
    try {
      await api.post(`/api/flows/${active.flow.id}/${kind}`, { comment });
      toast(kind === "approve" ? "已通过" : kind === "reject" ? "已退回" : "已撤回", "success");
      setAction(null);
      setComment("");
      setActive(null);
      load();
    } catch (err) {
      toast(err instanceof Error ? err.message : "操作失败", "error");
    } finally {
      setBusy(false);
    }
  };

  if (loading) return <LoadingState />;
  if (error) return <ErrorState text={error} onRetry={load} />;

  return (
    <div className="flex flex-col gap-6">
      <PageHeader
        back={planId ? { label: "返回计划", onClick: () => navigate(`/plans/${planId}`) } : undefined}
        title={planId ? "计划审批流程" : "审批中心"}
        description={planId ? "该计划的全部审批记录。" : "你被指定为审批人的待办流程，以及当前账号提交且仍在审批中的流程。"}
        actions={
          <Button variant="secondary" size="small" leadingIcon={RiRefreshLine} onClick={load}>
            刷新
          </Button>
        }
      />

      {!rows.length ? (
        <Section>
          <EmptyState text={planId ? "该计划暂无审批流程" : "暂无待审批流程"} />
        </Section>
      ) : (
        <div className="flex flex-col gap-3">
          {rows.map((flow) => (
            <Section key={flow.id} className="p-4">
              <div className="flex flex-wrap items-start justify-between gap-3">
                <div className="flex min-w-0 flex-col gap-1">
                  <div className="flex flex-wrap items-center gap-2">
                    <Link to={`/plans/${flow.plan_id}`} className="text-body-medium font-semibold text-text-primary hover:text-accent-700">
                      {flow.project_name}
                    </Link>
                    <ToneChip tone={flowStateTone(flow.state)}>{flowStateText(flow.state)}</ToneChip>
                    <ToneChip tone="info">{bizTypeText(flow.biz_type)}</ToneChip>
                  </div>
                  <p className="text-caption-1 text-text-tertiary">
                    {flow.plan_name} · V{flow.version_no} · 第 {flow.current_step}/{Math.max(flow.step_count, 1)} 步
                  </p>
                  <p className="text-caption-1 text-text-tertiary">
                    {flow.created_by} 提交 · {flow.created_at}
                    {flow.closed_at ? ` · 关闭于 ${flow.closed_at}` : ""}
                  </p>
                  {flow.reason ? <p className="text-caption-1 text-text-secondary">说明：{flow.reason}</p> : null}
                </div>
                <div className="flex items-center gap-1">
                  <Button variant="secondary" size="small" onClick={() => void open(flow)} leadingIcon={RiArrowRightLine}>
                    处理
                  </Button>
                </div>
              </div>
            </Section>
          ))}
        </div>
      )}

      <FormModal
        open={Boolean(active)}
        title={active ? `${active.flow.project_name} · ${bizTypeText(active.flow.biz_type)}` : "流程详情"}
        description={
          active
            ? `${active.flow.plan_name} · V${active.flow.version_no} · ${flowStateText(active.flow.state)} · 第 ${active.flow.current_step}/${active.steps.length || 1} 步`
            : undefined
        }
        onClose={() => setActive(null)}
        size="lg"
        footer={active ? <FlowFooter detail={active} user={user?.username || ""} canApprove={can("plan.approve") || Boolean(user?.all)} onAction={setAction} /> : null}
      >
        {active ? (
          <div className="flex flex-col gap-4">
            {active.flow.reason ? <p className="rounded-xl bg-background-secondary-default px-3 py-2 text-caption-1 text-text-secondary">提交说明：{active.flow.reason}</p> : null}
            <ol className="flex flex-col gap-0">
              {active.steps.map((step, index) => {
                const done = step.action && step.action !== "pending";
                const isCurrent = !done && step.seq === active.flow.current_step && active.flow.state === "pending";
                return (
                  <li key={step.id || index} className="relative flex gap-3 pb-5 last:pb-0">
                    {index < active.steps.length - 1 ? <span className="absolute inset-y-0 start-4 top-8 w-px bg-separator-border" aria-hidden /> : null}
                    <span
                      className={`relative z-10 mt-0.5 flex size-8 shrink-0 items-center justify-center rounded-full border text-caption-2-semibold ${
                        done
                          ? step.action === "approved"
                            ? "border-notification-success-foreground bg-notification-success-foreground text-text-white"
                            : "border-notification-error-foreground bg-notification-error-foreground text-text-white"
                          : isCurrent
                            ? "border-accent-500 bg-accent-50 text-accent-700"
                            : "border-border-button-default bg-background-primary-default text-text-tertiary"
                      }`}
                    >
                      {done ? step.action === "approved" ? <RiCheckLine className="size-4" aria-hidden /> : <RiCloseLine className="size-4" aria-hidden /> : step.seq}
                    </span>
                    <div className="min-w-0 flex-1 pt-0.5">
                      <p className="flex flex-wrap items-center gap-1.5 text-caption-1-semibold text-text-primary">
                        第 {step.seq} 步 · {roleNameText(step.approver_role)}
                        {isCurrent ? <ToneChip tone="warning">待处理</ToneChip> : null}
                      </p>
                      <p className="text-caption-1 text-text-tertiary">
                        <RiUserLine className="me-1 inline size-3" aria-hidden />
                        {step.approver_user_id ? `审批人 ID ${step.approver_user_id}` : "按角色匹配审批人"}
                        {step.acted_at ? ` · ${step.acted_at}` : ""}
                      </p>
                      {step.comment ? <p className="mt-0.5 text-caption-1 text-text-secondary">意见：{step.comment}</p> : null}
                    </div>
                  </li>
                );
              })}
            </ol>
          </div>
        ) : null}
      </FormModal>

      <FormModal
        open={Boolean(action)}
        title={action?.kind === "approve" ? "通过审批" : action?.kind === "reject" ? "退回流程" : "撤回流程"}
        onClose={() => setAction(null)}
        onSubmit={() => action && decide(action.kind)}
        size="sm"
        footer={
          <>
            <Button variant="secondary" size="small" onClick={() => setAction(null)}>
              取消
            </Button>
            <Button
              size="small"
              variant={action?.kind === "reject" ? "danger" : "primary"}
              disabled={busy}
              onClick={() => action && decide(action.kind)}
            >
              {busy ? "处理中…" : "确认"}
            </Button>
          </>
        }
      >
        <TextArea label="意见（可选）" rows={3} value={comment} onChange={(e) => setComment(e.target.value)} />
      </FormModal>
    </div>
  );
}

function FlowFooter({
  detail,
  user,
  canApprove,
  onAction,
}: {
  detail: FlowDetail;
  user: string;
  canApprove: boolean;
  onAction: (a: { kind: "approve" | "reject" | "cancel" }) => void;
}) {
  const flow = detail.flow;
  const pending = flow.state === "pending";
  const current = detail.steps.find((s: FlowStep) => s.seq === flow.current_step);
  const isSubmitter = flow.created_by === user;
  return (
    <div className="flex flex-wrap items-center justify-end gap-2">
      {pending && isSubmitter ? (
        <Button variant="secondary" size="small" onClick={() => onAction({ kind: "cancel" })}>
          撤回
        </Button>
      ) : null}
      {pending && canApprove ? (
        <>
          <Button variant="secondary" size="small" onClick={() => onAction({ kind: "reject" })}>
            退回
          </Button>
          <Button size="small" onClick={() => onAction({ kind: "approve" })}>
            通过
          </Button>
        </>
      ) : null}
      {!pending ? <p className="text-caption-1 text-text-tertiary">流程已结束</p> : null}
      {pending && !canApprove && !isSubmitter ? <p className="text-caption-1 text-text-tertiary">{current ? `等待 ${roleNameText(current.approver_role)} 审批` : "等待审批"}</p> : null}
    </div>
  );
}

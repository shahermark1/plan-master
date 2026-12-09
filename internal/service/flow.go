package service

import (
	"bytes"
	"encoding/json"
	"net/http"
	"time"

	"planmaster/internal/authz"
	"planmaster/internal/domain"
	"planmaster/internal/store"
)

// SubmitPlan 提交审批：生成审批流并把版本置为 in_review。
func (s *Service) SubmitPlan(p *Principal, planID, vid int64, bizType, reason string) (int64, error) {
	plan, err := s.St.PlanByID(planID)
	if err != nil {
		return 0, ErrNotFound
	}
	proj, err := s.St.ProjectByID(plan.ProjectID)
	if err != nil {
		return 0, ErrNotFound
	}
	if !s.CanSeeProject(p, proj) {
		return 0, ErrForbidden
	}
	if !p.HasPerm(authz.PermPlanSubmit) {
		return 0, ErrForbidden
	}
	v, err := s.St.PlanVersionByID(vid)
	if err != nil || v.PlanID != planID {
		return 0, ErrNotFound
	}
	if v.State != "draft" {
		return 0, Invalid("只有草稿版本可以提交审批")
	}
	items, err := s.St.PlanItems(vid)
	if err != nil {
		return 0, err
	}
	if len(items) == 0 {
		return 0, Invalid("计划还没有节点，无法提交")
	}
	if bizType == "" {
		bizType = "plan_submit"
	}
	if bizType == "plan_adjust" {
		if v.Kind != "adjustment" {
			return 0, Invalid("只有调整版本可以走调整审批")
		}
	}
	chain := authz.ApproveChain(p.User.RoleCode, bizType)
	steps := make([]domain.FlowStep, 0, len(chain))
	for _, role := range chain {
		steps = append(steps, domain.FlowStep{ApproverRole: role})
	}
	flowID, err := s.St.CreateFlow(&domain.Flow{
		BizType: bizType, PlanID: planID, VersionID: vid, State: "pending",
		Reason: reason, CreatedBy: p.User.Username,
	}, steps)
	if err != nil {
		return 0, err
	}
	if err := s.St.SetPlanVersionState(vid, "in_review", ""); err != nil {
		return 0, err
	}
	if err := s.St.SetPlanState(planID, "in_review"); err != nil {
		return 0, err
	}
	_ = s.St.AddAudit(p.User.Username, p.User.RoleCode, "提交审批", "plan", reason, "")
	go s.notifyOA(flowID)
	return flowID, nil
}

// ActFlow 审批动作：action=approve|reject。
func (s *Service) ActFlow(p *Principal, flowID int64, action, comment string) error {
	if action != "approve" && action != "reject" {
		return Invalid("动作不合法")
	}
	if !p.HasPerm(authz.PermPlanApprove) {
		return ErrForbidden
	}
	flow, err := s.St.FlowByID(flowID)
	if err != nil {
		return ErrNotFound
	}
	if flow.State != "pending" {
		return Invalid("该审批已结束")
	}
	step, err := s.St.StepBySeq(flowID, flow.CurrentStep)
	if err != nil {
		return ErrNotFound
	}
	if p.User.RoleCode != step.ApproverRole && p.User.RoleCode != "admin" {
		return ErrForbidden
	}
	if err := s.St.ActStep(step.ID, p.User.ID, action, comment); err != nil {
		return err
	}
	_ = s.St.AddAudit(p.User.Username, p.User.RoleCode, map[string]string{"approve": "审批通过", "reject": "审批驳回"}[action], "flow", comment, "")

	if action == "reject" {
		if err := s.St.AdvanceFlow(flowID, "rejected", flow.CurrentStep); err != nil {
			return err
		}
		if err := s.St.SetPlanVersionState(flow.VersionID, "rejected", ""); err != nil {
			return err
		}
		return s.restorePlanState(flow.PlanID)
	}

	next, err := s.St.NextPendingStep(flowID, flow.CurrentStep)
	if err == nil && next != nil {
		return s.St.AdvanceFlow(flowID, "pending", flow.CurrentStep+1)
	}
	// 全部通过
	if err := s.St.AdvanceFlow(flowID, "approved", flow.CurrentStep); err != nil {
		return err
	}
	if err := s.St.SetPlanVersionState(flow.VersionID, "approved", Now()); err != nil {
		return err
	}
	// 审批通过即生效：设为基准
	if err := s.St.SetPlanBaseline(flow.PlanID, flow.VersionID); err != nil {
		return err
	}
	if err := s.St.SetPlanState(flow.PlanID, "baselined"); err != nil {
		return err
	}
	return nil
}

// restorePlanState 驳回后，有基准则回到 baselined，否则 draft。
func (s *Service) restorePlanState(planID int64) error {
	plan, err := s.St.PlanByID(planID)
	if err != nil {
		return err
	}
	if plan.BaselineVersionID > 0 {
		return s.St.SetPlanState(planID, "baselined")
	}
	return s.St.SetPlanState(planID, "draft")
}

// CancelFlow 提交人撤回审批。
func (s *Service) CancelFlow(p *Principal, flowID int64) error {
	flow, err := s.St.FlowByID(flowID)
	if err != nil {
		return ErrNotFound
	}
	if flow.State != "pending" {
		return Invalid("该审批已结束")
	}
	if flow.CreatedBy != p.User.Username && p.User.RoleCode != "admin" {
		return ErrForbidden
	}
	if err := s.St.AdvanceFlow(flowID, "cancelled", flow.CurrentStep); err != nil {
		return err
	}
	if err := s.St.SetPlanVersionState(flow.VersionID, "draft", ""); err != nil {
		return err
	}
	return s.restorePlanState(flow.PlanID)
}

// PendingFlows 待我审批列表。
func (s *Service) PendingFlows(p *Principal) ([]store.FlowRow, error) {
	roles := []string{p.User.RoleCode}
	if p.User.RoleCode == "admin" {
		return s.St.ListFlows("pending", 100)
	}
	return s.St.PendingFlows(roles)
}

// FlowDetail 审批单详情。
func (s *Service) FlowDetail(flowID int64) (*store.FlowRow, []domain.FlowStep, error) {
	f, err := s.St.FlowByID(flowID)
	if err != nil {
		return nil, nil, ErrNotFound
	}
	steps, err := s.St.StepsByFlow(flowID)
	if err != nil {
		return nil, nil, err
	}
	return f, steps, nil
}

// PlanFlows 计划相关审批历史。
func (s *Service) PlanFlows(planID int64) ([]store.FlowRow, error) {
	all, err := s.St.ListFlows("", 500)
	if err != nil {
		return nil, err
	}
	out := []store.FlowRow{}
	for _, f := range all {
		if f.PlanID == planID {
			out = append(out, f)
		}
	}
	return out, nil
}

// notifyOA 对接 OA：OA_MODE=http 时推送到端点，失败只记日志不阻塞。
func (s *Service) notifyOA(flowID int64) {
	if s.C.OAMode != "http" || s.C.OAEndpoint == "" {
		return
	}
	defer func() { _ = recover() }()
	f, steps, err := s.FlowDetail(flowID)
	if err != nil {
		return
	}
	payload := map[string]any{
		"biz_type": f.BizType, "plan_id": f.PlanID, "version_id": f.VersionID,
		"title": f.PlanName + " 计划审批", "project": f.ProjectName,
		"submitter": f.CreatedBy, "reason": f.Reason, "steps": steps,
	}
	raw, _ := json.Marshal(payload)
	req, err := http.NewRequest(http.MethodPost, s.C.OAEndpoint, bytes.NewReader(raw))
	if err != nil {
		return
	}
	req.Header.Set("Content-Type", "application/json")
	if s.C.OAToken != "" {
		req.Header.Set("Authorization", "Bearer "+s.C.OAToken)
	}
	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return
	}
	_ = resp.Body.Close()
}

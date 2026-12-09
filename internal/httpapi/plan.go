package httpapi

import (
	"strconv"

	"github.com/gin-gonic/gin"

	"planmaster/internal/authz"
	"planmaster/internal/domain"
	"planmaster/internal/service"
)

// ---- 项目计划 ----

func (s *Server) listPlans(c *gin.Context) {
	var projectID int64
	if v := c.Query("project_id"); v != "" {
		projectID, _ = strconv.ParseInt(v, 10, 64)
	}
	rows, err := s.svc.ListPlans(principal(c), projectID)
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, rows)
}

func (s *Server) createPlan(c *gin.Context) {
	var req struct {
		ProjectID    int64  `json:"project_id"`
		StdVersionID int64  `json:"std_version_id"`
		CalendarID   int64  `json:"calendar_id"`
		Name         string `json:"name"`
	}
	if !bind(c, &req) {
		return
	}
	p := principal(c)
	if !p.HasPerm(authz.PermPlanWrite) || !s.svc.CanSeeProjectID(p, req.ProjectID) {
		fail(c, service.ErrForbidden)
		return
	}
	id, err := s.svc.CreatePlan(p, req.ProjectID, req.StdVersionID, req.CalendarID, req.Name, operator(c))
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, gin.H{"id": id})
}

// planReadable 校验计划存在且当前用户可见。
func (s *Server) planReadable(c *gin.Context, planID int64) bool {
	p := principal(c)
	if !p.HasPerm(authz.PermPlanRead) {
		fail(c, service.ErrForbidden)
		return false
	}
	plan, err := s.svc.St.PlanByID(planID)
	if err != nil {
		fail(c, err)
		return false
	}
	if !s.svc.CanSeeProjectID(p, plan.ProjectID) {
		fail(c, service.ErrForbidden)
		return false
	}
	return true
}

// planWritable 校验写权限、计划可见与版本可编辑。
func (s *Server) planWritable(c *gin.Context, planID int64, perm string) bool {
	p := principal(c)
	if !p.HasPerm(perm) {
		fail(c, service.ErrForbidden)
		return false
	}
	plan, err := s.svc.St.PlanByID(planID)
	if err != nil {
		fail(c, err)
		return false
	}
	if !s.svc.CanSeeProjectID(p, plan.ProjectID) {
		fail(c, service.ErrForbidden)
		return false
	}
	return true
}

func (s *Server) planDetail(c *gin.Context) {
	planID := pathID(c, "id")
	if !s.planReadable(c, planID) {
		return
	}
	vid := pathID(c, "vid")
	d, err := s.svc.PlanDetailOf(principal(c), planID, vid)
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, d)
}

func (s *Server) savePlanContent(c *gin.Context) {
	planID := pathID(c, "id")
	vid := pathID(c, "vid")
	if !s.planWritable(c, planID, authz.PermPlanWrite) {
		return
	}
	var req struct {
		Items []domain.PlanItem `json:"items"`
		Deps  []domain.Dep      `json:"deps"`
	}
	if !bind(c, &req) {
		return
	}
	if err := s.svc.SavePlanContent(planID, vid, req.Items, req.Deps); err != nil {
		fail(c, err)
		return
	}
	d, err := s.svc.PlanDetailOf(principal(c), planID, vid)
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, d)
}

func (s *Server) updateItemActual(c *gin.Context) {
	planID := pathID(c, "id")
	vid := pathID(c, "vid")
	if !s.planWritable(c, planID, authz.PermPlanWrite) {
		return
	}
	var req struct {
		ActualStart  string  `json:"actual_start"`
		ActualFinish string  `json:"actual_finish"`
		Progress     float64 `json:"progress"`
	}
	if !bind(c, &req) {
		return
	}
	code := c.Param("code")
	if err := s.svc.UpdateItemActual(principal(c), planID, vid, code, req.ActualStart, req.ActualFinish, req.Progress); err != nil {
		fail(c, err)
		return
	}
	ok(c, gin.H{"ok": true})
}

func (s *Server) newPlanVersion(c *gin.Context) {
	planID := pathID(c, "id")
	if !s.planWritable(c, planID, authz.PermPlanWrite) {
		return
	}
	var req struct {
		FromVersionID int64  `json:"from_version_id"`
		Kind          string `json:"kind"`
		Reason        string `json:"reason"`
		Category      string `json:"category"`
	}
	if !bind(c, &req) {
		return
	}
	vid, err := s.svc.NewPlanVersion(planID, req.FromVersionID, req.Kind, req.Reason, req.Category, operator(c))
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, gin.H{"version_id": vid})
}

func (s *Server) setPlanBaseline(c *gin.Context) {
	planID := pathID(c, "id")
	vid := pathID(c, "vid")
	if !s.planWritable(c, planID, authz.PermPlanAdjust) {
		return
	}
	if err := s.svc.SetPlanBaseline(planID, vid); err != nil {
		fail(c, err)
		return
	}
	ok(c, gin.H{"ok": true})
}

func (s *Server) submitPlan(c *gin.Context) {
	planID := pathID(c, "id")
	vid := pathID(c, "vid")
	if !s.planWritable(c, planID, authz.PermPlanSubmit) {
		return
	}
	var req struct {
		BizType string `json:"biz_type"`
		Reason  string `json:"reason"`
	}
	if !bind(c, &req) {
		return
	}
	if req.BizType == "" {
		req.BizType = "plan_submit"
	}
	id, err := s.svc.SubmitPlan(principal(c), planID, vid, req.BizType, req.Reason)
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, gin.H{"flow_id": id})
}

func (s *Server) exportPlan(c *gin.Context) {
	planID := pathID(c, "id")
	if !s.planReadable(c, planID) {
		return
	}
	data, name, err := s.svc.ExportPlan(pathID(c, "vid"))
	if err != nil {
		fail(c, err)
		return
	}
	download(c, data, name)
}

func (s *Server) importPlan(c *gin.Context) {
	planID := pathID(c, "id")
	vid := pathID(c, "vid")
	if !s.planWritable(c, planID, authz.PermPlanWrite) {
		return
	}
	raw, err := readUpload(c, "file")
	if err != nil {
		fail(c, err)
		return
	}
	errs, err := s.svc.ImportPlanFile(planID, vid, raw)
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, gin.H{"errors": errs, "count": len(errs)})
}

func (s *Server) compareVersions(c *gin.Context) {
	planID := pathID(c, "id")
	if !s.planReadable(c, planID) {
		return
	}
	a, _ := strconv.ParseInt(c.Query("a"), 10, 64)
	b, _ := strconv.ParseInt(c.Query("b"), 10, 64)
	rows, err := s.svc.CompareVersions(planID, a, b)
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, arr(rows))
}

func (s *Server) planFlows(c *gin.Context) {
	planID := pathID(c, "id")
	if !s.planReadable(c, planID) {
		return
	}
	rows, err := s.svc.PlanFlows(planID)
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, arr(rows))
}

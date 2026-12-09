package httpapi

import (
	"github.com/gin-gonic/gin"

	"planmaster/internal/authz"
	"planmaster/internal/service"
)

func (s *Server) pendingFlows(c *gin.Context) {
	p := principal(c)
	if !p.HasPerm(authz.PermPlanApprove) {
		// 无审批权限也允许查看自己提交的流程。
		rows, err := s.svc.PendingFlows(p)
		if err != nil {
			fail(c, err)
			return
		}
		ok(c, arr(rows))
		return
	}
	rows, err := s.svc.PendingFlows(p)
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, arr(rows))
}

func (s *Server) flowDetail(c *gin.Context) {
	p := principal(c)
	fl, steps, err := s.svc.FlowDetail(pathID(c, "id"))
	if err != nil {
		fail(c, err)
		return
	}
	if !p.HasPerm(authz.PermAdminAudit) {
		plan, perr := s.svc.St.PlanByID(fl.PlanID)
		if perr != nil || !s.svc.CanSeeProjectID(p, plan.ProjectID) {
			fail(c, service.ErrForbidden)
			return
		}
	}
	ok(c, gin.H{"flow": fl, "steps": arr(steps)})
}

func (s *Server) approveFlow(c *gin.Context) {
	if !principal(c).HasPerm(authz.PermPlanApprove) {
		fail(c, service.ErrForbidden)
		return
	}
	var req struct {
		Comment string `json:"comment"`
	}
	if !bind(c, &req) {
		return
	}
	if err := s.svc.ActFlow(principal(c), pathID(c, "id"), "approve", req.Comment); err != nil {
		fail(c, err)
		return
	}
	ok(c, gin.H{"ok": true})
}

func (s *Server) rejectFlow(c *gin.Context) {
	if !principal(c).HasPerm(authz.PermPlanApprove) {
		fail(c, service.ErrForbidden)
		return
	}
	var req struct {
		Comment string `json:"comment"`
	}
	if !bind(c, &req) {
		return
	}
	if err := s.svc.ActFlow(principal(c), pathID(c, "id"), "reject", req.Comment); err != nil {
		fail(c, err)
		return
	}
	ok(c, gin.H{"ok": true})
}

func (s *Server) cancelFlow(c *gin.Context) {
	if !principal(c).HasPerm(authz.PermPlanSubmit) {
		fail(c, service.ErrForbidden)
		return
	}
	if err := s.svc.CancelFlow(principal(c), pathID(c, "id")); err != nil {
		fail(c, err)
		return
	}
	ok(c, gin.H{"ok": true})
}

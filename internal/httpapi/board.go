package httpapi

import (
	"github.com/gin-gonic/gin"

	"planmaster/internal/authz"
	"planmaster/internal/service"
)

func (s *Server) boardProject(c *gin.Context) {
	p := principal(c)
	if !p.HasPerm(authz.PermBoardProject) {
		fail(c, service.ErrForbidden)
		return
	}
	rows, err := s.svc.ProjectBoard(p)
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, rows)
}

func (s *Server) boardNode(c *gin.Context) {
	p := principal(c)
	if !p.HasPerm(authz.PermBoardNode) {
		fail(c, service.ErrForbidden)
		return
	}
	onlyMilestone := c.Query("milestone") == "1" || c.Query("milestone") == "true"
	rows, err := s.svc.NodeBoard(p, onlyMilestone, c.Query("light"))
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, rows)
}

func (s *Server) boardStd(c *gin.Context) {
	p := principal(c)
	if !p.HasPerm(authz.PermBoardStd) {
		fail(c, service.ErrForbidden)
		return
	}
	rows, err := s.svc.StdBoard(p)
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, rows)
}

func (s *Server) boardOrg(c *gin.Context) {
	p := principal(c)
	if !p.HasPerm(authz.PermBoardOrg) {
		fail(c, service.ErrForbidden)
		return
	}
	rows, err := s.svc.OrgBoard(p)
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, rows)
}

// exportBoard 看板导出：/api/boards/:name/export?token=xxx
func (s *Server) exportBoard(c *gin.Context) {
	name := c.Param("name")
	perm := map[string]string{
		"project": authz.PermBoardProject,
		"node":    authz.PermBoardNode,
		"std":     authz.PermBoardStd,
		"org":     authz.PermBoardOrg,
	}[name]
	if perm == "" {
		fail(c, service.ErrNotFound)
		return
	}
	p := principal(c)
	if !p.HasPerm(perm) {
		fail(c, service.ErrForbidden)
		return
	}
	data, filename, err := s.svc.ExportBoard(name, p)
	if err != nil {
		fail(c, err)
		return
	}
	download(c, data, filename)
}

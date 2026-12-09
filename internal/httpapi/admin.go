package httpapi

import (
	"strconv"

	"github.com/gin-gonic/gin"

	"planmaster/internal/domain"
	"planmaster/internal/service"
)

// ---- 组织 ----

func (s *Server) listOrgs(c *gin.Context) {
	list, err := s.svc.Orgs(principal(c))
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, list)
}

func (s *Server) saveOrg(c *gin.Context) {
	var o domain.Org
	if !bind(c, &o) {
		return
	}
	if id := pathID(c, "id"); id > 0 {
		o.ID = id
	}
	id, err := s.svc.SaveOrg(principal(c), &o)
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, gin.H{"id": id})
}

func (s *Server) deleteOrg(c *gin.Context) {
	if err := s.svc.DeleteOrg(principal(c), pathID(c, "id")); err != nil {
		fail(c, err)
		return
	}
	ok(c, gin.H{"ok": true})
}

// ---- 项目 ----

func (s *Server) listProjects(c *gin.Context) {
	list, err := s.svc.VisibleProjects(principal(c))
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, list)
}

func (s *Server) saveProject(c *gin.Context) {
	var pr domain.Project
	if !bind(c, &pr) {
		return
	}
	if id := pathID(c, "id"); id > 0 {
		pr.ID = id
	}
	id, err := s.svc.SaveProject(principal(c), &pr)
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, gin.H{"id": id})
}

func (s *Server) deleteProject(c *gin.Context) {
	if err := s.svc.DeleteProject(principal(c), pathID(c, "id")); err != nil {
		fail(c, err)
		return
	}
	ok(c, gin.H{"ok": true})
}

// ---- 日历 ----

func (s *Server) listCalendars(c *gin.Context) {
	list, err := s.svc.Calendars()
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, list)
}

func (s *Server) saveCalendar(c *gin.Context) {
	var cal domain.Calendar
	if !bind(c, &cal) {
		return
	}
	cal.ID = pathID(c, "id")
	if err := s.svc.SaveCalendar(principal(c), &cal); err != nil {
		fail(c, err)
		return
	}
	ok(c, gin.H{"ok": true})
}

// ---- 用户 ----

func (s *Server) listUsers(c *gin.Context) {
	rows, projects, err := s.svc.Users(principal(c))
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, gin.H{"users": rows, "projects": projects})
}

func (s *Server) createUser(c *gin.Context) {
	var req struct {
		Username    string  `json:"username"`
		DisplayName string  `json:"display_name"`
		RoleCode    string  `json:"role_code"`
		OrgID       int64   `json:"org_id"`
		Password    string  `json:"password"`
		ProjectIDs  []int64 `json:"project_ids"`
	}
	if !bind(c, &req) {
		return
	}
	id, err := s.svc.CreateUser(principal(c), req.Username, req.DisplayName, req.RoleCode,
		req.OrgID, req.Password, req.ProjectIDs)
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, gin.H{"id": id})
}

func (s *Server) updateUser(c *gin.Context) {
	var req struct {
		DisplayName string  `json:"display_name"`
		RoleCode    string  `json:"role_code"`
		OrgID       int64   `json:"org_id"`
		Status      string  `json:"status"`
		ProjectIDs  []int64 `json:"project_ids"`
	}
	if !bind(c, &req) {
		return
	}
	err := s.svc.UpdateUser(principal(c), pathID(c, "id"), req.DisplayName, req.RoleCode,
		req.OrgID, req.Status, req.ProjectIDs)
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, gin.H{"ok": true})
}

func (s *Server) deleteUser(c *gin.Context) {
	if err := s.svc.DeleteUser(principal(c), pathID(c, "id")); err != nil {
		fail(c, err)
		return
	}
	ok(c, gin.H{"ok": true})
}

func (s *Server) resetPassword(c *gin.Context) {
	var req struct {
		Password string `json:"password"`
	}
	if !bind(c, &req) {
		return
	}
	if err := s.svc.ResetPassword(principal(c), pathID(c, "id"), req.Password); err != nil {
		fail(c, err)
		return
	}
	ok(c, gin.H{"ok": true})
}

// ---- 角色 / 权限 / 审计 / 发版 ----

func (s *Server) listRoles(c *gin.Context) {
	rows, err := s.svc.Roles(principal(c))
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, rows)
}

func (s *Server) saveRolePerms(c *gin.Context) {
	var req struct {
		Perms []string `json:"perms"`
	}
	if !bind(c, &req) {
		return
	}
	if err := s.svc.SetRolePerms(principal(c), c.Param("code"), req.Perms); err != nil {
		fail(c, err)
		return
	}
	ok(c, gin.H{"ok": true})
}

func (s *Server) listPerms(c *gin.Context) { ok(c, service.AllPerms()) }

func (s *Server) listAudit(c *gin.Context) {
	page, _ := strconv.Atoi(c.Query("page"))
	size, _ := strconv.Atoi(c.Query("size"))
	rows, total, err := s.svc.Audit(principal(c), c.Query("q"), page, size)
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, gin.H{"logs": arr(rows), "total": total})
}

func (s *Server) listReleases(c *gin.Context) {
	rows, err := s.svc.Releases(50)
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, rows)
}

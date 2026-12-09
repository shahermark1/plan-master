package httpapi

import (
	"github.com/gin-gonic/gin"

	"planmaster/internal/service"
)

func bind(c *gin.Context, v any) bool {
	if err := c.ShouldBindJSON(v); err != nil {
		fail(c, service.Invalid("请求参数格式错误"))
		return false
	}
	return true
}

func (s *Server) login(c *gin.Context) {
	var req struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if !bind(c, &req) {
		return
	}
	u, token, err := s.svc.Login(req.Username, req.Password, c.ClientIP(), c.GetHeader("User-Agent"))
	if err != nil {
		fail(c, err)
		return
	}
	p, err := s.svc.PrincipalOf(u)
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, gin.H{"token": token, "user": p.User, "perms": p.Perms, "all": p.All,
		"org_ids": p.OrgIDs, "project_ids": p.ProjectIDs})
}

func (s *Server) me(c *gin.Context) {
	p := principal(c)
	if p == nil {
		fail(c, service.ErrForbidden)
		return
	}
	projects := []int64{}
	if !p.All {
		projects = p.ProjectIDs
	}
	ok(c, gin.H{"user": p.User, "perms": p.Perms, "all": p.All,
		"org_ids": p.OrgIDs, "project_ids": projects})
}

func (s *Server) logout(c *gin.Context) {
	if t, okv := c.Get(ctxToken); okv {
		if token, _ := t.(string); token != "" {
			s.svc.Logout(token)
		}
	}
	ok(c, gin.H{"ok": true})
}

func (s *Server) changePassword(c *gin.Context) {
	var req struct {
		Old string `json:"old_password"`
		New string `json:"new_password"`
	}
	if !bind(c, &req) {
		return
	}
	p := principal(c)
	if err := s.svc.ChangePassword(p.User.ID, req.Old, req.New); err != nil {
		fail(c, err)
		return
	}
	ok(c, gin.H{"ok": true})
}

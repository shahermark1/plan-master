// Package httpapi 提供 Gin 路由、会话鉴权、权限校验与业务接口。
package httpapi

import (
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/gin-gonic/gin"

	"planmaster/internal/authz"
	"planmaster/internal/service"
	"planmaster/internal/store"
)

// Server HTTP 服务。
type Server struct {
	svc    *service.Service
	engine *gin.Engine
	spaDir string
}

// New 构造路由。
func New(svc *service.Service, spaDir string) *Server {
	gin.SetMode(gin.ReleaseMode)
	s := &Server{svc: svc, engine: gin.New(), spaDir: spaDir}
	s.engine.Use(gin.Recovery(), s.cors())
	s.routes()
	return s
}

// Handler 返回 http.Handler。
func (s *Server) Handler() http.Handler { return s.engine }

// ---- 路由 ----

func (s *Server) routes() {
	r := s.engine
	r.GET("/api/health", func(c *gin.Context) { ok(c, gin.H{"status": "ok"}) })
	r.POST("/api/auth/login", s.login)

	api := r.Group("/api")
	api.Use(s.auth())
	{
		api.GET("/auth/me", s.me)
		api.POST("/auth/logout", s.logout)
		api.PUT("/auth/password", s.changePassword)

		api.GET("/orgs", s.listOrgs)
		api.POST("/orgs", s.perm(authz.PermAdminOrg), s.saveOrg)
		api.PUT("/orgs/:id", s.perm(authz.PermAdminOrg), s.saveOrg)
		api.DELETE("/orgs/:id", s.perm(authz.PermAdminOrg), s.deleteOrg)

		api.GET("/projects", s.listProjects)
		api.POST("/projects", s.saveProject)
		api.PUT("/projects/:id", s.saveProject)
		api.DELETE("/projects/:id", s.deleteProject)

		api.GET("/calendars", s.listCalendars)
		api.PUT("/calendars/:id", s.saveCalendar)

		api.GET("/users", s.listUsers)
		api.POST("/users", s.createUser)
		api.PUT("/users/:id", s.updateUser)
		api.DELETE("/users/:id", s.deleteUser)
		api.POST("/users/:id/reset", s.resetPassword)
		api.GET("/roles", s.listRoles)
		api.PUT("/roles/:code", s.saveRolePerms)
		api.GET("/perms", s.listPerms)
		api.GET("/audit", s.listAudit)
		api.GET("/releases", s.listReleases)

		api.GET("/std", s.listStd)
		api.POST("/std", s.perm(authz.PermStdWrite), s.createStd)
		api.GET("/std/:id", s.stdDetail)
		api.PUT("/std/:id", s.perm(authz.PermStdWrite), s.updateStd)
		api.POST("/std/:id/state", s.perm(authz.PermStdWrite), s.stdState)
		api.POST("/std/:id/drafts", s.perm(authz.PermStdWrite), s.newStdDraft)
		api.GET("/std/versions/:vid", s.stdVersionDetail)
		api.PUT("/std/versions/:vid/content", s.perm(authz.PermStdWrite), s.saveStdContent)
		api.POST("/std/versions/:vid/publish", s.perm(authz.PermStdPublish), s.publishStd)
		api.DELETE("/std/versions/:vid", s.perm(authz.PermStdWrite), s.deleteStdDraft)
		api.GET("/std/versions/:vid/export", s.exportStd)
		api.POST("/std/versions/:vid/import", s.perm(authz.PermStdWrite), s.importStd)

		api.GET("/plans", s.listPlans)
		api.POST("/plans", s.createPlan)
		api.GET("/plans/:id", s.planDetail)
		api.GET("/plans/:id/versions/:vid", s.planDetail)
		api.PUT("/plans/:id/versions/:vid/content", s.savePlanContent)
		api.PUT("/plans/:id/versions/:vid/items/:code", s.updateItemActual)
		api.POST("/plans/:id/versions", s.newPlanVersion)
		api.POST("/plans/:id/versions/:vid/baseline", s.setPlanBaseline)
		api.POST("/plans/:id/versions/:vid/submit", s.submitPlan)
		api.GET("/plans/:id/versions/:vid/export", s.exportPlan)
		api.POST("/plans/:id/versions/:vid/import", s.importPlan)
		api.GET("/plans/:id/compare", s.compareVersions)
		api.GET("/plans/:id/flows", s.planFlows)

		api.GET("/flows/pending", s.pendingFlows)
		api.GET("/flows/:id", s.flowDetail)
		api.POST("/flows/:id/approve", s.approveFlow)
		api.POST("/flows/:id/reject", s.rejectFlow)
		api.POST("/flows/:id/cancel", s.cancelFlow)

		api.GET("/boards/project", s.boardProject)
		api.GET("/boards/node", s.boardNode)
		api.GET("/boards/std", s.boardStd)
		api.GET("/boards/org", s.boardOrg)
		api.GET("/boards/:name/export", s.exportBoard)
	}

	// 单页应用静态资源 + 前端路由回退。
	if s.spaDir != "" {
		r.NoRoute(s.serveSPA)
	}
}

func (s *Server) serveSPA(c *gin.Context) {
	p := c.Request.URL.Path
	if strings.HasPrefix(p, "/api/") {
		fail(c, service.ErrNotFound)
		return
	}
	// 构建产物带内容哈希，可长期缓存；入口页与前端路由回退不缓存，保证发版即时生效。
	if strings.HasPrefix(p, "/assets/") {
		c.Header("Cache-Control", "public, max-age=31536000, immutable")
	} else {
		c.Header("Cache-Control", "no-cache")
	}
	c.Header("X-Content-Type-Options", "nosniff")
	file := filepath.Join(s.spaDir, filepath.Clean("/"+p))
	if st, err := os.Stat(file); err == nil && !st.IsDir() {
		c.File(file)
		return
	}
	index := filepath.Join(s.spaDir, "index.html")
	if _, err := os.Stat(index); err != nil {
		c.String(http.StatusNotFound, "前端资源未构建，请先执行 npm run build")
		return
	}
	c.File(index)
}

// ---- 中间件 ----

func (s *Server) cors() gin.HandlerFunc {
	return func(c *gin.Context) {
		origin := c.GetHeader("Origin")
		if origin != "" {
			c.Header("Access-Control-Allow-Origin", origin)
			c.Header("Vary", "Origin")
			c.Header("Access-Control-Allow-Credentials", "true")
			c.Header("Access-Control-Allow-Headers", "Authorization,Content-Type")
			c.Header("Access-Control-Allow-Methods", "GET,POST,PUT,DELETE,OPTIONS")
		}
		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
		c.Next()
	}
}

// tokenOf 优先 Authorization 头，其次 ?token=（导出下载用）。
func tokenOf(c *gin.Context) string {
	h := c.GetHeader("Authorization")
	if strings.HasPrefix(strings.ToLower(h), "bearer ") {
		return strings.TrimSpace(h[7:])
	}
	return c.Query("token")
}

func (s *Server) auth() gin.HandlerFunc {
	return func(c *gin.Context) {
		token := tokenOf(c)
		if token == "" {
			fail(c, service.ErrForbidden)
			return
		}
		p, err := s.svc.PrincipalByToken(token)
		if err != nil {
			fail(c, service.ErrForbidden)
			return
		}
		c.Set(ctxPrincipal, p)
		c.Set(ctxToken, token)
		c.Next()
	}
}

func (s *Server) perm(code string) gin.HandlerFunc {
	return func(c *gin.Context) {
		p := principal(c)
		if p == nil || !p.HasPerm(code) {
			fail(c, service.ErrForbidden)
			return
		}
		c.Next()
	}
}

const (
	ctxPrincipal = "principal"
	ctxToken     = "token"
)

func principal(c *gin.Context) *service.Principal {
	v, ok := c.Get(ctxPrincipal)
	if !ok {
		return nil
	}
	p, _ := v.(*service.Principal)
	return p
}

// arr 保证切片序列化为 [] 而不是 null（前端列表处理更简单）。
func arr[T any](v []T) []T {
	if v == nil {
		return []T{}
	}
	return v
}

// ---- 响应 ----

type resp struct {
	Code int    `json:"code"`
	Msg  string `json:"msg"`
	Data any    `json:"data,omitempty"`
}

func ok(c *gin.Context, data any) { c.JSON(http.StatusOK, resp{Code: 0, Data: data}) }

func fail(c *gin.Context, err error) {
	status := http.StatusBadRequest
	msg := err.Error()
	switch {
	case errors.Is(err, service.ErrForbidden):
		status, msg = http.StatusForbidden, "无权限或登录已失效"
	case errors.Is(err, service.ErrNotFound):
		status, msg = http.StatusNotFound, "资源不存在"
	case errors.Is(err, service.ErrConflict):
		status, msg = http.StatusConflict, "状态冲突"
	}
	if msg == "" {
		msg = "请求失败"
	}
	c.JSON(status, resp{Code: status, Msg: msg})
}

func pathID(c *gin.Context, key string) int64 {
	var id int64
	for _, ch := range c.Param(key) {
		if ch < '0' || ch > '9' {
			return 0
		}
		id = id*10 + int64(ch-'0')
	}
	return id
}

// readUpload 读取上传文件内容（限制 20MB）。
func readUpload(c *gin.Context, field string) ([]byte, error) {
	fh, err := c.FormFile(field)
	if err != nil {
		return nil, service.Invalid("请选择要上传的 Excel 文件")
	}
	if fh.Size > 20<<20 {
		return nil, service.Invalid("文件不能超过 20MB")
	}
	f, err := fh.Open()
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()
	return io.ReadAll(io.LimitReader(f, 20<<20))
}

// download 以附件形式输出。
func download(c *gin.Context, data []byte, filename string) {
	c.Header("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	c.Header("Content-Disposition", "attachment; filename*=UTF-8''"+urlEncode(filename))
	c.Data(http.StatusOK, "application/octet-stream", data)
}

func urlEncode(s string) string {
	const hex = "0123456789ABCDEF"
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		ch := s[i]
		if ch >= 'a' && ch <= 'z' || ch >= 'A' && ch <= 'Z' || ch >= '0' && ch <= '9' ||
			ch == '-' || ch == '_' || ch == '.' || ch == '~' {
			b.WriteByte(ch)
			continue
		}
		b.WriteByte('%')
		b.WriteByte(hex[ch>>4])
		b.WriteByte(hex[ch&0x0f])
	}
	return b.String()
}

var _ = store.ErrReferenced

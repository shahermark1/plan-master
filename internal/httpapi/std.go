package httpapi

import (
	"github.com/gin-gonic/gin"

	"planmaster/internal/domain"
	"planmaster/internal/service"
)

// ---- 标准工期 ----

func (s *Server) listStd(c *gin.Context) {
	rows, err := s.svc.ListStdTemplates()
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, rows)
}

func (s *Server) createStd(c *gin.Context) {
	var req struct {
		Name         string `json:"name"`
		BusinessType string `json:"business_type"`
		Note         string `json:"note"`
	}
	if !bind(c, &req) {
		return
	}
	id, err := s.svc.CreateStdTemplate(req.Name, req.BusinessType, req.Note, operator(c))
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, gin.H{"id": id})
}

func (s *Server) stdDetail(c *gin.Context) {
	d, err := s.svc.StdDetail(pathID(c, "id"))
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, d)
}

func (s *Server) updateStd(c *gin.Context) {
	var req struct {
		Name         string `json:"name"`
		BusinessType string `json:"business_type"`
		Note         string `json:"note"`
	}
	if !bind(c, &req) {
		return
	}
	if err := s.svc.UpdateStdTemplate(pathID(c, "id"), req.Name, req.BusinessType, req.Note); err != nil {
		fail(c, err)
		return
	}
	ok(c, gin.H{"ok": true})
}

func (s *Server) stdState(c *gin.Context) {
	var req struct {
		State string `json:"state"`
	}
	if !bind(c, &req) {
		return
	}
	if err := s.svc.SetStdTemplateState(pathID(c, "id"), req.State); err != nil {
		fail(c, err)
		return
	}
	ok(c, gin.H{"ok": true})
}

func (s *Server) newStdDraft(c *gin.Context) {
	var req struct {
		Note string `json:"note"`
	}
	if !bind(c, &req) {
		return
	}
	if err := s.svc.NewStdDraft(pathID(c, "id"), operator(c), req.Note); err != nil {
		fail(c, err)
		return
	}
	ok(c, gin.H{"ok": true})
}

func (s *Server) stdVersionDetail(c *gin.Context) {
	d, err := s.svc.StdVersionDetail(pathID(c, "vid"))
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, d)
}

func (s *Server) saveStdContent(c *gin.Context) {
	var req struct {
		Nodes []domain.StdNode `json:"nodes"`
		Deps  []domain.Dep     `json:"deps"`
	}
	if !bind(c, &req) {
		return
	}
	if err := s.svc.SaveStdContent(pathID(c, "vid"), req.Nodes, req.Deps, operator(c)); err != nil {
		fail(c, err)
		return
	}
	ok(c, gin.H{"ok": true})
}

func (s *Server) publishStd(c *gin.Context) {
	var req struct {
		Note string `json:"note"`
	}
	if !bind(c, &req) {
		return
	}
	if err := s.svc.PublishStdVersion(pathID(c, "vid"), operator(c), req.Note); err != nil {
		fail(c, err)
		return
	}
	ok(c, gin.H{"ok": true})
}

func (s *Server) deleteStdDraft(c *gin.Context) {
	if err := s.svc.DeleteStdDraft(pathID(c, "vid")); err != nil {
		fail(c, err)
		return
	}
	ok(c, gin.H{"ok": true})
}

func (s *Server) exportStd(c *gin.Context) {
	data, name, err := s.svc.ExportStdVersion(pathID(c, "vid"))
	if err != nil {
		fail(c, err)
		return
	}
	download(c, data, name)
}

func (s *Server) importStd(c *gin.Context) {
	raw, err := readUpload(c, "file")
	if err != nil {
		fail(c, err)
		return
	}
	errs, err := s.svc.ImportStdFile(pathID(c, "vid"), raw, operator(c))
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, gin.H{"errors": errs, "count": len(errs)})
}

func operator(c *gin.Context) string {
	if p := principal(c); p != nil {
		return p.User.Username
	}
	return "system"
}

var _ = service.ErrConflict

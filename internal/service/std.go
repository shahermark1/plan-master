package service

import (
	"bytes"
	"fmt"
	"strings"

	"planmaster/internal/domain"
	"planmaster/internal/store"
	"planmaster/internal/xlsxio"
)

// StdDetail 模板详情（含当前可编辑版本内容）。
type StdDetail struct {
	Template *domain.StdTemplate `json:"template"`
	Versions []domain.StdVersion `json:"versions"`
	Version  *domain.StdVersion  `json:"version"`
	Nodes    []domain.StdNode    `json:"nodes"`
	Deps     []domain.Dep        `json:"deps"`
	Editable bool                `json:"editable"`
}

// ListStdTemplates 模板列表。
func (s *Service) ListStdTemplates() ([]store.TemplateRow, error) {
	return s.St.ListTemplates()
}

// StdDetail 读取模板与最新版本内容；无版本时返回空内容。
func (s *Service) StdDetail(tid int64) (*StdDetail, error) {
	t, err := s.St.TemplateByID(tid)
	if err != nil {
		return nil, ErrNotFound
	}
	versions, err := s.St.VersionsByTemplate(tid)
	if err != nil {
		return nil, err
	}
	d := &StdDetail{Template: t, Versions: versions}
	if len(versions) == 0 {
		d.Nodes = []domain.StdNode{}
		d.Deps = []domain.Dep{}
		return d, nil
	}
	v := versions[0]
	d.Version = &v
	d.Nodes, err = s.St.StdNodesByVersion(v.ID)
	if err != nil {
		return nil, err
	}
	d.Deps, err = s.St.StdDepsByVersion(v.ID)
	if err != nil {
		return nil, err
	}
	if d.Nodes == nil {
		d.Nodes = []domain.StdNode{}
	}
	if d.Deps == nil {
		d.Deps = []domain.Dep{}
	}
	d.Editable = v.State == "draft"
	return d, nil
}

// StdVersionDetail 指定版本内容（查看历史）。
func (s *Service) StdVersionDetail(vid int64) (*StdDetail, error) {
	v, err := s.St.StdVersionByID(vid)
	if err != nil {
		return nil, ErrNotFound
	}
	t, err := s.St.TemplateByID(v.TemplateID)
	if err != nil {
		return nil, ErrNotFound
	}
	versions, err := s.St.VersionsByTemplate(v.TemplateID)
	if err != nil {
		return nil, err
	}
	nodes, err := s.St.StdNodesByVersion(vid)
	if err != nil {
		return nil, err
	}
	deps, err := s.St.StdDepsByVersion(vid)
	if err != nil {
		return nil, err
	}
	dd := &StdDetail{Template: t, Versions: versions, Version: v, Nodes: nodes, Deps: deps, Editable: v.State == "draft"}
	if dd.Nodes == nil {
		dd.Nodes = []domain.StdNode{}
	}
	if dd.Deps == nil {
		dd.Deps = []domain.Dep{}
	}
	return dd, nil
}

// CreateStdTemplate 新建模板，同时生成 1.0 草稿版本。
func (s *Service) CreateStdTemplate(name, businessType, note, by string) (int64, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return 0, Invalid("请填写模板名称")
	}
	if businessType == "" {
		businessType = "住宅"
	}
	tid, err := s.St.CreateTemplate(&domain.StdTemplate{
		Name: name, BusinessType: businessType, State: "draft", Note: note,
	})
	if err != nil {
		return 0, err
	}
	return tid, s.NewStdDraft(tid, by, "初始版本")
}

// UpdateStdTemplate 编辑模板元信息。
func (s *Service) UpdateStdTemplate(tid int64, name, businessType, note string) error {
	if strings.TrimSpace(name) == "" {
		return Invalid("请填写模板名称")
	}
	return s.St.UpdateTemplateMeta(tid, strings.TrimSpace(name), businessType, note)
}

// SetStdTemplateState 启用/停用模板（停用后不可被引用生成计划）。
func (s *Service) SetStdTemplateState(tid int64, state string) error {
	if state != "published" && state != "archived" && state != "draft" {
		return Invalid("状态不合法")
	}
	if state == "published" {
		d, err := s.StdDetail(tid)
		if err != nil {
			return err
		}
		if d.Version == nil || d.Version.State != "published" {
			return Invalid("请先发布一个版本再启用模板")
		}
	}
	return s.St.SetTemplateState(tid, state)
}

// NewStdDraft 基于当前最新版本派生草稿；已有草稿则直接返回。
func (s *Service) NewStdDraft(tid int64, by, note string) error {
	if _, err := s.St.TemplateByID(tid); err != nil {
		return ErrNotFound
	}
	versions, err := s.St.VersionsByTemplate(tid)
	if err != nil {
		return err
	}
	if len(versions) > 0 && versions[0].State == "draft" {
		return Invalid("已存在未发布的草稿版本")
	}
	no, err := s.St.NextStdVersionNo(tid)
	if err != nil {
		return err
	}
	v := &domain.StdVersion{TemplateID: tid, VersionNo: no, State: "draft", ChangeNote: note, PublishedBy: by}
	vid, err := s.St.InsertStdVersion(v)
	if err != nil {
		return err
	}
	// 从最新已发布版本复制内容
	for _, old := range versions {
		if old.State == "published" {
			if err := s.St.CopyStdContent(old.ID, vid); err != nil {
				return err
			}
			break
		}
	}
	return nil
}

// SaveStdContent 保存模板节点与依赖（仅草稿可写）。
func (s *Service) SaveStdContent(vid int64, nodes []domain.StdNode, deps []domain.Dep, by string) error {
	v, err := s.St.StdVersionByID(vid)
	if err != nil {
		return ErrNotFound
	}
	if v.State != "draft" {
		return Invalid("已发布的版本不能修改，请先创建新草稿")
	}
	if err := ValidateStdNodes(nodes, deps); err != nil {
		return err
	}
	for i := range nodes {
		nodes[i].VersionID = vid
		if nodes[i].Sort == 0 {
			nodes[i].Sort = i + 1
		}
	}
	for i := range deps {
		deps[i].VersionID = vid
	}
	return s.St.ReplaceStdContent(vid, nodes, deps)
}

// ValidateStdNodes 节点与依赖的基础校验。
func ValidateStdNodes(nodes []domain.StdNode, deps []domain.Dep) error {
	if len(nodes) == 0 {
		return Invalid("至少需要一个节点")
	}
	if len(nodes) > 2000 {
		return Invalid("节点数量超过上限 2000")
	}
	codes := map[string]bool{}
	for i, n := range nodes {
		code := strings.TrimSpace(n.Code)
		if code == "" {
			return Invalid(fmt.Sprintf("第 %d 个节点缺少编码", i+1))
		}
		if strings.TrimSpace(n.Name) == "" {
			return Invalid(fmt.Sprintf("节点 %s 缺少名称", code))
		}
		if codes[code] {
			return Invalid(fmt.Sprintf("节点编码重复：%s", code))
		}
		codes[code] = true
		if n.DurationDays < 0 {
			return Invalid(fmt.Sprintf("节点 %s 工期不能为负数", code))
		}
	}
	for _, n := range nodes {
		if n.ParentCode != "" && !codes[n.ParentCode] {
			return Invalid(fmt.Sprintf("节点 %s 的上级编码 %s 不存在", n.Code, n.ParentCode))
		}
	}
	seen := map[string]bool{}
	for _, d := range deps {
		if !codes[d.PredCode] || !codes[d.SuccCode] {
			return Invalid(fmt.Sprintf("依赖 %s → %s 引用了不存在的节点", d.PredCode, d.SuccCode))
		}
		if d.PredCode == d.SuccCode {
			return Invalid("节点不能依赖自己")
		}
		key := d.PredCode + "|" + d.SuccCode + "|" + d.DepType
		if seen[key] {
			return Invalid("存在重复的依赖关系")
		}
		seen[key] = true
		switch d.DepType {
		case "FS", "SS", "FF", "SF":
		default:
			return Invalid(fmt.Sprintf("依赖类型 %s 不合法", d.DepType))
		}
		if d.Strength != "" && d.Strength != "strong" && d.Strength != "weak" {
			return Invalid(fmt.Sprintf("依赖强度 %s 不合法", d.Strength))
		}
	}
	return nil
}

// PublishStdVersion 发布草稿：原已发布版本置为 stopped。
func (s *Service) PublishStdVersion(vid int64, by, note string) error {
	v, err := s.St.StdVersionByID(vid)
	if err != nil {
		return ErrNotFound
	}
	if v.State != "draft" {
		return Invalid("只有草稿版本可以发布")
	}
	nodes, err := s.St.StdNodesByVersion(vid)
	if err != nil {
		return err
	}
	if len(nodes) == 0 {
		return Invalid("请先维护节点再发布")
	}
	versions, err := s.St.VersionsByTemplate(v.TemplateID)
	if err != nil {
		return err
	}
	for _, old := range versions {
		if old.State == "published" {
			if err := s.St.SetStdVersionState(old.ID, "stopped", "", "", ""); err != nil {
				return err
			}
		}
	}
	if err := s.St.SetStdVersionState(vid, "published", Now(), by, note); err != nil {
		return err
	}
	if err := s.St.SetTemplateCurrentVersion(v.TemplateID, vid); err != nil {
		return err
	}
	return s.St.SetTemplateState(v.TemplateID, "published")
}

// DeleteStdDraft 删除草稿版本。
func (s *Service) DeleteStdDraft(vid int64) error {
	v, err := s.St.StdVersionByID(vid)
	if err != nil {
		return ErrNotFound
	}
	if v.State != "draft" {
		return Invalid("只能删除草稿版本")
	}
	versions, err := s.St.VersionsByTemplate(v.TemplateID)
	if err != nil {
		return err
	}
	if len(versions) <= 1 {
		return Invalid("至少保留一个版本")
	}
	t, err := s.St.TemplateByID(v.TemplateID)
	if err != nil {
		return err
	}
	if t.CurrentVersionID == vid {
		for _, vv := range versions {
			if vv.ID != vid {
				if err := s.St.SetTemplateCurrentVersion(t.ID, vv.ID); err != nil {
					return err
				}
				break
			}
		}
	}
	return s.St.DeleteStdVersion(vid)
}

// ExportStdVersion 导出模板节点为 Excel。
func (s *Service) ExportStdVersion(vid int64) ([]byte, string, error) {
	v, err := s.St.StdVersionByID(vid)
	if err != nil {
		return nil, "", ErrNotFound
	}
	nodes, err := s.St.StdNodesByVersion(vid)
	if err != nil {
		return nil, "", err
	}
	deps, err := s.St.StdDepsByVersion(vid)
	if err != nil {
		return nil, "", err
	}
	depRows := StdRowsFromNodes(nodes, deps)
	buf := &bytes.Buffer{}
	if err := xlsxio.ExportStd(buf, depRows); err != nil {
		return nil, "", err
	}
	name := fmt.Sprintf("标准工期_版本%d.xlsx", v.VersionNo)
	return buf.Bytes(), name, nil
}

// ImportStdFile 导入 Excel 到草稿版本（覆盖）。
func (s *Service) ImportStdFile(vid int64, r []byte, by string) ([]xlsxio.RowError, error) {
	v, err := s.St.StdVersionByID(vid)
	if err != nil {
		return nil, ErrNotFound
	}
	if v.State != "draft" {
		return nil, Invalid("已发布版本不能导入，请新建草稿")
	}
	rows, errs, err := xlsxio.ImportStd(bytes.NewReader(r))
	if err != nil {
		return nil, err
	}
	if len(errs) > 0 {
		return errs, nil
	}
	nodes, deps := StdFromRows(rows)
	if err := ValidateStdNodes(nodes, deps); err != nil {
		return nil, err
	}
	if err := s.St.ReplaceStdContent(vid, nodes, deps); err != nil {
		return nil, err
	}
	return nil, nil
}

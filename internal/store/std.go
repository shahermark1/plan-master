package store

import (
	"time"

	"planmaster/internal/domain"
)

// TemplateRow 模板列表行（含当前版本摘要）。
type TemplateRow struct {
	domain.StdTemplate
	VersionNo    int    `db:"version_no" json:"version_no"`
	NodeCount    int    `db:"node_count" json:"node_count"`
	VersionCount int    `db:"version_count" json:"version_count"`
	PublishedAt  string `db:"published_at" json:"published_at"`
}

func (s *Store) ListTemplates() ([]TemplateRow, error) {
	const q = `SELECT t.*,
		COALESCE((SELECT v.version_no FROM std_versions v WHERE v.id = t.current_version_id), 0) AS version_no,
		COALESCE((SELECT v.published_at FROM std_versions v WHERE v.id = t.current_version_id), '') AS published_at,
		COALESCE((SELECT COUNT(1) FROM std_nodes n WHERE n.version_id = t.current_version_id), 0) AS node_count,
		COALESCE((SELECT COUNT(1) FROM std_versions v WHERE v.template_id = t.id), 0) AS version_count
		FROM std_templates t ORDER BY t.id`
	var rows []TemplateRow
	err := s.DB.Select(&rows, q)
	return rows, err
}

func (s *Store) TemplateByID(id int64) (*domain.StdTemplate, error) {
	var t domain.StdTemplate
	if err := s.DB.Get(&t, `SELECT * FROM std_templates WHERE id = ?`, id); err != nil {
		return nil, err
	}
	return &t, nil
}

func (s *Store) CreateTemplate(t *domain.StdTemplate) (int64, error) {
	now := time.Now().Format("2006-01-02 15:04:05")
	res, err := s.DB.Exec(`INSERT INTO std_templates(name, business_type, state, note, created_at, updated_at)
		VALUES (?,?,?,?,?,?)`, t.Name, t.BusinessType, t.State, t.Note, now, now)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (s *Store) UpdateTemplateMeta(id int64, name, businessType, note string) error {
	_, err := s.DB.Exec(`UPDATE std_templates SET name=?, business_type=?, note=?, updated_at=? WHERE id=?`,
		name, businessType, note, time.Now().Format("2006-01-02 15:04:05"), id)
	return err
}

func (s *Store) SetTemplateState(id int64, state string) error {
	_, err := s.DB.Exec(`UPDATE std_templates SET state=?, updated_at=? WHERE id=?`,
		state, time.Now().Format("2006-01-02 15:04:05"), id)
	return err
}

func (s *Store) SetTemplateCurrentVersion(id, versionID int64) error {
	_, err := s.DB.Exec(`UPDATE std_templates SET current_version_id=?, updated_at=? WHERE id=?`,
		versionID, time.Now().Format("2006-01-02 15:04:05"), id)
	return err
}

func (s *Store) VersionsByTemplate(tid int64) ([]domain.StdVersion, error) {
	var rows []domain.StdVersion
	err := s.DB.Select(&rows, `SELECT * FROM std_versions WHERE template_id = ? ORDER BY version_no DESC`, tid)
	return rows, err
}

func (s *Store) StdVersionByID(id int64) (*domain.StdVersion, error) {
	var v domain.StdVersion
	if err := s.DB.Get(&v, `SELECT * FROM std_versions WHERE id = ?`, id); err != nil {
		return nil, err
	}
	return &v, nil
}

func (s *Store) NextStdVersionNo(tid int64) (int, error) {
	var n int
	err := s.DB.Get(&n, `SELECT COALESCE(MAX(version_no),0) FROM std_versions WHERE template_id = ?`, tid)
	return n + 1, err
}

func (s *Store) InsertStdVersion(v *domain.StdVersion) (int64, error) {
	res, err := s.DB.Exec(`INSERT INTO std_versions(template_id, version_no, state, change_note, published_by, created_at)
		VALUES (?,?,?,?,?,?)`, v.TemplateID, v.VersionNo, v.State, v.ChangeNote, v.PublishedBy,
		time.Now().Format("2006-01-02 15:04:05"))
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (s *Store) SetStdVersionState(vid int64, state, publishedAt, by, note string) error {
	_, err := s.DB.Exec(`UPDATE std_versions SET state=?, published_at=?, published_by=?, change_note=?
		WHERE id=?`, state, publishedAt, by, note, vid)
	return err
}

func (s *Store) DeleteStdVersion(vid int64) error {
	_, err := s.DB.Exec(`DELETE FROM std_versions WHERE id = ?`, vid)
	return err
}

func (s *Store) StdNodesByVersion(vid int64) ([]domain.StdNode, error) {
	var rows []domain.StdNode
	err := s.DB.Select(&rows, `SELECT * FROM std_nodes WHERE version_id = ? ORDER BY sort, id`, vid)
	return rows, err
}

func (s *Store) StdDepsByVersion(vid int64) ([]domain.Dep, error) {
	var rows []domain.Dep
	err := s.DB.Select(&rows, `SELECT * FROM std_deps WHERE version_id = ? ORDER BY id`, vid)
	return rows, err
}

// ReplaceStdContent 覆盖式写入模板节点与依赖。
func (s *Store) ReplaceStdContent(vid int64, nodes []domain.StdNode, deps []domain.Dep) error {
	tx, err := s.DB.Beginx()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.Exec(`DELETE FROM std_deps WHERE version_id = ?`, vid); err != nil {
		return err
	}
	if _, err := tx.Exec(`DELETE FROM std_nodes WHERE version_id = ?`, vid); err != nil {
		return err
	}
	for _, n := range nodes {
		if _, err := tx.Exec(`INSERT INTO std_nodes(version_id, parent_code, code, name, wbs, is_milestone,
			duration_days, duty_role, sort) VALUES (?,?,?,?,?,?,?,?,?)`,
			vid, n.ParentCode, n.Code, n.Name, n.WBS, n.IsMilestone, n.DurationDays, n.DutyRole, n.Sort); err != nil {
			return err
		}
	}
	for _, d := range deps {
		if _, err := tx.Exec(`INSERT INTO std_deps(version_id, pred_code, succ_code, dep_type, lag_days, strength)
			VALUES (?,?,?,?,?,?)`, vid, d.PredCode, d.SuccCode, d.DepType, d.LagDays, d.Strength); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// CopyStdContent 复制模板内容（新版本从已发布版本派生）。
func (s *Store) CopyStdContent(srcVid, dstVid int64) error {
	nodes, err := s.StdNodesByVersion(srcVid)
	if err != nil {
		return err
	}
	deps, err := s.StdDepsByVersion(srcVid)
	if err != nil {
		return err
	}
	return s.ReplaceStdContent(dstVid, nodes, deps)
}

// StdUsageRow 模板被计划引用情况。
type StdUsageRow struct {
	ProjectID   int64  `db:"project_id" json:"project_id"`
	ProjectName string `db:"project_name" json:"project_name"`
	PlanID      int64  `db:"plan_id" json:"plan_id"`
	VersionNo   int    `db:"version_no" json:"version_no"`
	State       string `db:"state" json:"state"`
}

func (s *Store) StdUsage(tid int64) ([]StdUsageRow, error) {
	var rows []StdUsageRow
	err := s.DB.Select(&rows, `SELECT pj.id AS project_id, pj.name AS project_name, p.id AS plan_id,
		pv.version_no, pv.state
		FROM plan_versions pv
		JOIN plans p ON p.id = pv.plan_id
		JOIN projects pj ON pj.id = p.project_id
		JOIN std_versions sv ON sv.id = pv.source_std_version_id
		WHERE sv.template_id = ?
		ORDER BY pj.id, pv.version_no DESC`, tid)
	return rows, err
}

// StdVersionUsageIDs 统计模板的引用项目数（用于看板偏差）。
func (s *Store) StdVersionUsageIDs(tid int64) ([]int64, error) {
	var ids []int64
	err := s.DB.Select(&ids, `SELECT DISTINCT pj.id FROM plan_versions pv
		JOIN plans p ON p.id = pv.plan_id JOIN projects pj ON pj.id = p.project_id
		JOIN std_versions sv ON sv.id = pv.source_std_version_id
		WHERE sv.template_id = ?`, tid)
	return ids, err
}

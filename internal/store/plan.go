package store

import (
	"time"

	"planmaster/internal/domain"
)

// PlanRow 计划列表行。
type PlanRow struct {
	domain.Plan
	ProjectName   string `db:"project_name" json:"project_name"`
	ProjectCode   string `db:"project_code" json:"project_code"`
	OrgID         int64  `db:"org_id" json:"org_id"`
	OrgName       string `db:"org_name" json:"org_name"`
	VersionNo     int    `db:"version_no" json:"version_no"`
	VersionKind   string `db:"version_kind" json:"version_kind"`
	ItemCount     int    `db:"item_count" json:"item_count"`
	ProjectStart  string `db:"project_start" json:"project_start"`
	ProjectFinish string `db:"project_finish" json:"project_finish"`
}

const planSelect = `SELECT pl.*, pj.name AS project_name, pj.code AS project_code,
	pj.org_id AS org_id, COALESCE(o.name,'') AS org_name,
	COALESCE(v.version_no,0) AS version_no, COALESCE(v.kind,'') AS version_kind,
	COALESCE((SELECT COUNT(1) FROM plan_items i WHERE i.version_id = v.id),0) AS item_count,
	COALESCE((SELECT MIN(i.start_date) FROM plan_items i WHERE i.version_id = v.id),'') AS project_start,
	COALESCE((SELECT MAX(i.finish_date) FROM plan_items i WHERE i.version_id = v.id),'') AS project_finish
	FROM plans pl
	JOIN projects pj ON pj.id = pl.project_id
	LEFT JOIN org_units o ON o.id = pj.org_id
	LEFT JOIN plan_versions v ON v.id = pl.current_version_id`

// ListPlans 计划列表。
func (s *Store) ListPlans(all bool, orgIDs []int64, projectID int64) ([]PlanRow, error) {
	var rows []PlanRow
	where := ""
	args := []any{}
	if !all {
		if len(orgIDs) == 0 {
			return []PlanRow{}, nil
		}
		where += ` WHERE pj.org_id IN (` + In(orgIDs) + `)`
		args = append(args, Int64Slice(orgIDs)...)
	}
	if projectID > 0 {
		if where == "" {
			where = ` WHERE pl.project_id = ?`
		} else {
			where += ` AND pl.project_id = ?`
		}
		args = append(args, projectID)
	}
	err := s.DB.Select(&rows, planSelect+where+` ORDER BY pl.id DESC`, args...)
	return rows, err
}

func (s *Store) PlanByID(id int64) (*PlanRow, error) {
	var p PlanRow
	if err := s.DB.Get(&p, planSelect+` WHERE pl.id = ?`, id); err != nil {
		return nil, err
	}
	return &p, nil
}

func (s *Store) PlansByProject(projectID int64) ([]domain.Plan, error) {
	var rows []domain.Plan
	err := s.DB.Select(&rows, `SELECT * FROM plans WHERE project_id = ? ORDER BY id`, projectID)
	return rows, err
}

func (s *Store) CreatePlan(p *domain.Plan) (int64, error) {
	now := time.Now().Format("2006-01-02 15:04:05")
	res, err := s.DB.Exec(`INSERT INTO plans(project_id, name, state, calendar_id, created_at, updated_at)
		VALUES (?,?,?,?,?,?)`, p.ProjectID, p.Name, p.State, p.CalendarID, now, now)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (s *Store) UpdatePlanHeader(id int64, name string, calendarID int64) error {
	_, err := s.DB.Exec(`UPDATE plans SET name=?, calendar_id=?, updated_at=? WHERE id=?`,
		name, calendarID, time.Now().Format("2006-01-02 15:04:05"), id)
	return err
}

func (s *Store) SetPlanState(id int64, state string) error {
	_, err := s.DB.Exec(`UPDATE plans SET state=?, updated_at=? WHERE id=?`,
		state, time.Now().Format("2006-01-02 15:04:05"), id)
	return err
}

func (s *Store) SetPlanBaseline(id, versionID int64) error {
	_, err := s.DB.Exec(`UPDATE plans SET baseline_version_id=?, updated_at=? WHERE id=?`,
		versionID, time.Now().Format("2006-01-02 15:04:05"), id)
	return err
}

func (s *Store) SetPlanBasedOn(id, versionID int64) error {
	_, err := s.DB.Exec(`UPDATE plans SET based_on_version_id=? WHERE id=?`, versionID, id)
	return err
}

func (s *Store) SetPlanCurrentVersion(id, versionID int64) error {
	_, err := s.DB.Exec(`UPDATE plans SET current_version_id=?, updated_at=? WHERE id=?`,
		versionID, time.Now().Format("2006-01-02 15:04:05"), id)
	return err
}

func (s *Store) NextPlanVersionNo(planID int64) (int, error) {
	var n int
	err := s.DB.Get(&n, `SELECT COALESCE(MAX(version_no),0) FROM plan_versions WHERE plan_id = ?`, planID)
	return n + 1, err
}

func (s *Store) InsertPlanVersion(v *domain.PlanVersion) (int64, error) {
	res, err := s.DB.Exec(`INSERT INTO plan_versions(plan_id, version_no, kind, state, source_std_version_id,
		created_by, created_at, change_reason, change_category)
		VALUES (?,?,?,?,?,?,?,?,?)`,
		v.PlanID, v.VersionNo, v.Kind, v.State, v.SourceStdVersionID, v.CreatedBy,
		time.Now().Format("2006-01-02 15:04:05"), v.ChangeReason, v.ChangeCategory)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (s *Store) PlanVersionByID(id int64) (*domain.PlanVersion, error) {
	var v domain.PlanVersion
	if err := s.DB.Get(&v, `SELECT * FROM plan_versions WHERE id = ?`, id); err != nil {
		return nil, err
	}
	return &v, nil
}

func (s *Store) VersionsByPlan(planID int64) ([]domain.PlanVersion, error) {
	var rows []domain.PlanVersion
	err := s.DB.Select(&rows, `SELECT * FROM plan_versions WHERE plan_id = ? ORDER BY version_no DESC`, planID)
	return rows, err
}

func (s *Store) SetPlanVersionState(vid int64, state, approvedAt string) error {
	_, err := s.DB.Exec(`UPDATE plan_versions SET state=?, approved_at=? WHERE id=?`, state, approvedAt, vid)
	return err
}

func (s *Store) PlanItems(versionID int64) ([]domain.PlanItem, error) {
	var rows []domain.PlanItem
	err := s.DB.Select(&rows, `SELECT * FROM plan_items WHERE version_id = ? ORDER BY sort, id`, versionID)
	return rows, err
}

func (s *Store) PlanDeps(versionID int64) ([]domain.Dep, error) {
	var rows []domain.Dep
	err := s.DB.Select(&rows, `SELECT * FROM plan_deps WHERE version_id = ? ORDER BY id`, versionID)
	return rows, err
}

// ReplacePlanContent 覆盖式写入计划节点与依赖。
func (s *Store) ReplacePlanContent(vid int64, items []domain.PlanItem, deps []domain.Dep) error {
	tx, err := s.DB.Beginx()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.Exec(`DELETE FROM plan_deps WHERE version_id = ?`, vid); err != nil {
		return err
	}
	if _, err := tx.Exec(`DELETE FROM plan_items WHERE version_id = ?`, vid); err != nil {
		return err
	}
	for _, n := range items {
		if _, err := tx.Exec(`INSERT INTO plan_items(version_id, parent_code, code, name, wbs, is_milestone,
			duration_days, start_date, finish_date, constraint_start, actual_start, actual_finish,
			planned_progress, actual_progress, duty_role, owner, source_std_code, sort)
			VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
			vid, n.ParentCode, n.Code, n.Name, n.WBS, n.IsMilestone, n.DurationDays, n.StartDate, n.FinishDate,
			n.ConstraintStart, n.ActualStart, n.ActualFinish, n.PlannedProgress, n.ActualProgress,
			n.DutyRole, n.Owner, n.SourceStdCode, n.Sort); err != nil {
			return err
		}
	}
	for _, d := range deps {
		if _, err := tx.Exec(`INSERT INTO plan_deps(version_id, pred_code, succ_code, dep_type, lag_days, strength)
			VALUES (?,?,?,?,?,?)`, vid, d.PredCode, d.SuccCode, d.DepType, d.LagDays, d.Strength); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// CopyPlanContent 从旧版本派生新版本内容。
func (s *Store) CopyPlanContent(srcVid, dstVid int64) error {
	items, err := s.PlanItems(srcVid)
	if err != nil {
		return err
	}
	deps, err := s.PlanDeps(srcVid)
	if err != nil {
		return err
	}
	return s.ReplacePlanContent(dstVid, items, deps)
}

// UpdatePlanItemActual 更新实际开始/完成/进度。
func (s *Store) UpdatePlanItemActual(versionID int64, code string, actualStart, actualFinish string, actualProgress float64) error {
	_, err := s.DB.Exec(`UPDATE plan_items SET actual_start=?, actual_finish=?, actual_progress=?
		WHERE version_id=? AND code=?`, actualStart, actualFinish, actualProgress, versionID, code)
	return err
}

// UpdatePlanItemField 通用字段更新（编辑节点名称、业主、工期等）。
func (s *Store) UpdatePlanItemField(versionID int64, code, field string, val any) error {
	allowed := map[string]bool{
		"name": true, "duration_days": true, "is_milestone": true, "duty_role": true, "owner": true,
		"planned_progress": true, "actual_start": true, "actual_finish": true, "actual_progress": true,
		"constraint_start": true,
	}
	if !allowed[field] {
		return ErrReferenced
	}
	_, err := s.DB.Exec(`UPDATE plan_items SET `+field+`=? WHERE version_id=? AND code=?`, val, versionID, code)
	return err
}

// LatestApprovedVersion 计划下最新已批准版本。
func (s *Store) LatestApprovedVersion(planID int64) (*domain.PlanVersion, error) {
	var v domain.PlanVersion
	err := s.DB.Get(&v, `SELECT * FROM plan_versions WHERE plan_id = ? AND state = 'approved'
		ORDER BY version_no DESC LIMIT 1`, planID)
	if err != nil {
		return nil, err
	}
	return &v, nil
}

// EffectiveVersion 生效版本：基准 > 最新批准 > 最新。
func (s *Store) EffectiveVersion(planID int64) (*domain.PlanVersion, error) {
	var baseline int64
	if err := s.DB.Get(&baseline, `SELECT COALESCE(baseline_version_id,0) FROM plans WHERE id = ?`, planID); err != nil {
		return nil, err
	}
	if baseline > 0 {
		return s.PlanVersionByID(baseline)
	}
	if v, err := s.LatestApprovedVersion(planID); err == nil {
		return v, nil
	}
	var v domain.PlanVersion
	err := s.DB.Get(&v, `SELECT * FROM plan_versions WHERE plan_id = ? ORDER BY version_no DESC LIMIT 1`, planID)
	if err != nil {
		return nil, err
	}
	return &v, nil
}

// PlanVersionRef 版本 + 计划 + 项目信息（审批与导出用）。
type PlanVersionRef struct {
	domain.PlanVersion
	PlanName    string `db:"plan_name" json:"plan_name"`
	ProjectID   int64  `db:"project_id" json:"project_id"`
	ProjectName string `db:"project_name" json:"project_name"`
	OrgID       int64  `db:"org_id" json:"org_id"`
	OrgName     string `db:"org_name" json:"org_name"`
}

func (s *Store) PlanVersionRef(vid int64) (*PlanVersionRef, error) {
	var r PlanVersionRef
	err := s.DB.Get(&r, `SELECT v.*, pl.name AS plan_name, pj.id AS project_id, pj.name AS project_name,
		pj.org_id AS org_id, COALESCE(o.name,'') AS org_name
		FROM plan_versions v JOIN plans pl ON pl.id = v.plan_id
		JOIN projects pj ON pj.id = pl.project_id LEFT JOIN org_units o ON o.id = pj.org_id
		WHERE v.id = ?`, vid)
	if err != nil {
		return nil, err
	}
	return &r, nil
}

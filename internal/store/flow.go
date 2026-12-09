package store

import (
	"time"

	"planmaster/internal/domain"
)

// FlowRow 审批单 + 业务上下文。
type FlowRow struct {
	domain.Flow
	PlanName    string `db:"plan_name" json:"plan_name"`
	ProjectName string `db:"project_name" json:"project_name"`
	OrgName     string `db:"org_name" json:"org_name"`
	VersionNo   int    `db:"version_no" json:"version_no"`
	StepCount   int    `db:"step_count" json:"step_count"`
}

const flowSelect = `SELECT f.*, pl.name AS plan_name, pj.name AS project_name, COALESCE(o.name,'') AS org_name,
	COALESCE(v.version_no,0) AS version_no,
	COALESCE((SELECT COUNT(1) FROM flow_steps s WHERE s.flow_id = f.id),0) AS step_count
	FROM flows f JOIN plans pl ON pl.id = f.plan_id
	JOIN projects pj ON pj.id = pl.project_id LEFT JOIN org_units o ON o.id = pj.org_id
	LEFT JOIN plan_versions v ON v.id = f.version_id`

// CreateFlow 新建审批流（步骤同事务写入）。
func (s *Store) CreateFlow(f *domain.Flow, steps []domain.FlowStep) (int64, error) {
	tx, err := s.DB.Beginx()
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback() }()
	now := time.Now().Format("2006-01-02 15:04:05")
	res, err := tx.Exec(`INSERT INTO flows(biz_type, plan_id, version_id, state, current_step, reason, created_by, created_at)
		VALUES (?,?,?,?,?,?,?,?)`,
		f.BizType, f.PlanID, f.VersionID, f.State, 1, f.Reason, f.CreatedBy, now)
	if err != nil {
		return 0, err
	}
	flowID, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}
	for i, st := range steps {
		if _, err := tx.Exec(`INSERT INTO flow_steps(flow_id, seq, approver_role, approver_user_id, action)
			VALUES (?,?,?,?, 'pending')`, flowID, i+1, st.ApproverRole, st.ApproverUserID); err != nil {
			return 0, err
		}
	}
	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return flowID, nil
}

func (s *Store) FlowByID(id int64) (*FlowRow, error) {
	var f FlowRow
	if err := s.DB.Get(&f, flowSelect+` WHERE f.id = ?`, id); err != nil {
		return nil, err
	}
	return &f, nil
}

// ActiveFlowByVersion 版本上待处理的审批流。
func (s *Store) ActiveFlowByVersion(vid int64) (*FlowRow, error) {
	var f FlowRow
	err := s.DB.Get(&f, flowSelect+` WHERE f.version_id = ? AND f.state = 'pending'
		ORDER BY f.id DESC LIMIT 1`, vid)
	if err != nil {
		return nil, err
	}
	return &f, nil
}

func (s *Store) StepsByFlow(flowID int64) ([]domain.FlowStep, error) {
	var rows []domain.FlowStep
	err := s.DB.Select(&rows, `SELECT * FROM flow_steps WHERE flow_id = ? ORDER BY seq`, flowID)
	return rows, err
}

// PendingFlows 待我审批：当前步骤角色命中。
func (s *Store) PendingFlows(roles []string) ([]FlowRow, error) {
	if len(roles) == 0 {
		return []FlowRow{}, nil
	}
	q := flowSelect + ` WHERE f.state = 'pending' AND EXISTS (
		SELECT 1 FROM flow_steps s WHERE s.flow_id = f.id AND s.seq = f.current_step
		AND s.approver_role IN (` + In(roles) + `)) ORDER BY f.id DESC`
	args := make([]any, 0, len(roles))
	for _, r := range roles {
		args = append(args, r)
	}
	var rows []FlowRow
	err := s.DB.Select(&rows, q, args...)
	return rows, err
}

// ListFlows 全部审批单（可选状态过滤）。
func (s *Store) ListFlows(state string, limit int) ([]FlowRow, error) {
	if limit <= 0 || limit > 500 {
		limit = 100
	}
	q := flowSelect
	args := []any{}
	if state != "" {
		q += ` WHERE f.state = ?`
		args = append(args, state)
	}
	q += ` ORDER BY f.id DESC LIMIT ?`
	args = append(args, limit)
	var rows []FlowRow
	err := s.DB.Select(&rows, q, args...)
	return rows, err
}

// ActStep 记录审批动作。
func (s *Store) ActStep(stepID, approverUserID int64, action, comment string) error {
	_, err := s.DB.Exec(`UPDATE flow_steps SET action=?, comment=?, approver_user_id=?, acted_at=?
		WHERE id=?`, action, comment, approverUserID, time.Now().Format("2006-01-02 15:04:05"), stepID)
	return err
}

// AdvanceFlow 推进/结束审批流。
func (s *Store) AdvanceFlow(flowID int64, state string, currentStep int) error {
	closed := ""
	if state != "pending" {
		closed = time.Now().Format("2006-01-02 15:04:05")
	}
	_, err := s.DB.Exec(`UPDATE flows SET state=?, current_step=?, closed_at=? WHERE id=?`,
		state, currentStep, closed, flowID)
	return err
}

// NextPendingStep 当前步骤的下一条，返回 nil 表示已是最后一步。
func (s *Store) NextPendingStep(flowID int64, cur int) (*domain.FlowStep, error) {
	var st domain.FlowStep
	err := s.DB.Get(&st, `SELECT * FROM flow_steps WHERE flow_id = ? AND seq = ?`, flowID, cur+1)
	if err != nil {
		return nil, err
	}
	return &st, nil
}

// StepBySeq 指定步骤。
func (s *Store) StepBySeq(flowID int64, seq int) (*domain.FlowStep, error) {
	var st domain.FlowStep
	err := s.DB.Get(&st, `SELECT * FROM flow_steps WHERE flow_id = ? AND seq = ?`, flowID, seq)
	if err != nil {
		return nil, err
	}
	return &st, nil
}

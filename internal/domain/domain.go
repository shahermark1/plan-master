package domain

// Org 组织节点（集团/区域/城市公司）。
type Org struct {
	ID        int64  `db:"id" json:"id"`
	ParentID  int64  `db:"parent_id" json:"parent_id"`
	Level     int    `db:"level" json:"level"`
	Code      string `db:"code" json:"code"`
	Name      string `db:"name" json:"name"`
	Sort      int    `db:"sort" json:"sort"`
	Status    string `db:"status" json:"status"`
	CreatedAt string `db:"created_at" json:"created_at"`
	UpdatedAt string `db:"updated_at" json:"updated_at"`
}

// Project 项目。
type Project struct {
	ID           int64  `db:"id" json:"id"`
	OrgID        int64  `db:"org_id" json:"org_id"`
	Name         string `db:"name" json:"name"`
	Code         string `db:"code" json:"code"`
	BusinessType string `db:"business_type" json:"business_type"`
	Status       string `db:"status" json:"status"`
	PlannedStart string `db:"planned_start" json:"planned_start"`
	PlannedEnd   string `db:"planned_end" json:"planned_end"`
	Address      string `db:"address" json:"address"`
	Note         string `db:"note" json:"note"`
	CreatedAt    string `db:"created_at" json:"created_at"`
	UpdatedAt    string `db:"updated_at" json:"updated_at"`
}

// StdTemplate 标准工期模板（业态基线）。
type StdTemplate struct {
	ID               int64  `db:"id" json:"id"`
	Name             string `db:"name" json:"name"`
	BusinessType     string `db:"business_type" json:"business_type"`
	State            string `db:"state" json:"state"`
	CurrentVersionID int64  `db:"current_version_id" json:"current_version_id"`
	Note             string `db:"note" json:"note"`
	CreatedAt        string `db:"created_at" json:"created_at"`
	UpdatedAt        string `db:"updated_at" json:"updated_at"`
}

// StdVersion 模板版本。
type StdVersion struct {
	ID          int64  `db:"id" json:"id"`
	TemplateID  int64  `db:"template_id" json:"template_id"`
	VersionNo   int    `db:"version_no" json:"version_no"`
	State       string `db:"state" json:"state"`
	PublishedAt string `db:"published_at" json:"published_at"`
	PublishedBy string `db:"published_by" json:"published_by"`
	ChangeNote  string `db:"change_note" json:"change_note"`
	CreatedAt   string `db:"created_at" json:"created_at"`
}

// StdNode 模板节点。
type StdNode struct {
	ID           int64  `db:"id" json:"id"`
	VersionID    int64  `db:"version_id" json:"version_id"`
	ParentCode   string `db:"parent_code" json:"parent_code"`
	Code         string `db:"code" json:"code"`
	Name         string `db:"name" json:"name"`
	WBS          string `db:"wbs" json:"wbs"`
	IsMilestone  int    `db:"is_milestone" json:"is_milestone"`
	DurationDays int    `db:"duration_days" json:"duration_days"`
	DutyRole     string `db:"duty_role" json:"duty_role"`
	Sort         int    `db:"sort" json:"sort"`
}

// Dep 依赖（模板与计划共用结构）。
type Dep struct {
	ID        int64  `db:"id" json:"id"`
	VersionID int64  `db:"version_id" json:"version_id"`
	PredCode  string `db:"pred_code" json:"pred_code"`
	SuccCode  string `db:"succ_code" json:"succ_code"`
	DepType   string `db:"dep_type" json:"dep_type"`
	LagDays   int    `db:"lag_days" json:"lag_days"`
	Strength  string `db:"strength" json:"strength"`
}

// Plan 项目计划。
type Plan struct {
	ID                int64  `db:"id" json:"id"`
	ProjectID         int64  `db:"project_id" json:"project_id"`
	Name              string `db:"name" json:"name"`
	State             string `db:"state" json:"state"`
	CurrentVersionID  int64  `db:"current_version_id" json:"current_version_id"`
	BasedOnVersionID  int64  `db:"based_on_version_id" json:"based_on_version_id"`
	BaselineVersionID int64  `db:"baseline_version_id" json:"baseline_version_id"`
	CalendarID        int64  `db:"calendar_id" json:"calendar_id"`
	CreatedAt         string `db:"created_at" json:"created_at"`
	UpdatedAt         string `db:"updated_at" json:"updated_at"`
}

// PlanVersion 计划版本。
type PlanVersion struct {
	ID                 int64  `db:"id" json:"id"`
	PlanID             int64  `db:"plan_id" json:"plan_id"`
	VersionNo          int    `db:"version_no" json:"version_no"`
	Kind               string `db:"kind" json:"kind"`
	State              string `db:"state" json:"state"`
	SourceStdVersionID int64  `db:"source_std_version_id" json:"source_std_version_id"`
	CreatedBy          string `db:"created_by" json:"created_by"`
	CreatedAt          string `db:"created_at" json:"created_at"`
	ApprovedAt         string `db:"approved_at" json:"approved_at"`
	ChangeReason       string `db:"change_reason" json:"change_reason"`
	ChangeCategory     string `db:"change_category" json:"change_category"`
}

// PlanItem 计划节点。
type PlanItem struct {
	ID              int64   `db:"id" json:"id"`
	VersionID       int64   `db:"version_id" json:"version_id"`
	ParentCode      string  `db:"parent_code" json:"parent_code"`
	Code            string  `db:"code" json:"code"`
	Name            string  `db:"name" json:"name"`
	WBS             string  `db:"wbs" json:"wbs"`
	IsMilestone     int     `db:"is_milestone" json:"is_milestone"`
	DurationDays    int     `db:"duration_days" json:"duration_days"`
	StartDate       string  `db:"start_date" json:"start_date"`
	FinishDate      string  `db:"finish_date" json:"finish_date"`
	ConstraintStart string  `db:"constraint_start" json:"constraint_start"`
	ActualStart     string  `db:"actual_start" json:"actual_start"`
	ActualFinish    string  `db:"actual_finish" json:"actual_finish"`
	PlannedProgress float64 `db:"planned_progress" json:"planned_progress"`
	ActualProgress  float64 `db:"actual_progress" json:"actual_progress"`
	DutyRole        string  `db:"duty_role" json:"duty_role"`
	Owner           string  `db:"owner" json:"owner"`
	SourceStdCode   string  `db:"source_std_code" json:"source_std_code"`
	Sort            int     `db:"sort" json:"sort"`
}

// Flow 审批流。
type Flow struct {
	ID          int64  `db:"id" json:"id"`
	BizType     string `db:"biz_type" json:"biz_type"`
	PlanID      int64  `db:"plan_id" json:"plan_id"`
	VersionID   int64  `db:"version_id" json:"version_id"`
	State       string `db:"state" json:"state"`
	CurrentStep int    `db:"current_step" json:"current_step"`
	Reason      string `db:"reason" json:"reason"`
	CreatedBy   string `db:"created_by" json:"created_by"`
	CreatedAt   string `db:"created_at" json:"created_at"`
	ClosedAt    string `db:"closed_at" json:"closed_at"`
}

// FlowStep 审批步骤。
type FlowStep struct {
	ID             int64  `db:"id" json:"id"`
	FlowID         int64  `db:"flow_id" json:"flow_id"`
	Seq            int    `db:"seq" json:"seq"`
	ApproverRole   string `db:"approver_role" json:"approver_role"`
	ApproverUserID int64  `db:"approver_user_id" json:"approver_user_id"`
	Action         string `db:"action" json:"action"`
	Comment        string `db:"comment" json:"comment"`
	ActedAt        string `db:"acted_at" json:"acted_at"`
}

// User 用户。
type User struct {
	ID            int64  `db:"id" json:"id"`
	Username      string `db:"username" json:"username"`
	PasswordHash  string `db:"password_hash" json:"-"`
	DisplayName   string `db:"display_name" json:"display_name"`
	RoleCode      string `db:"role_code" json:"role_code"`
	OrgID         int64  `db:"org_id" json:"org_id"`
	Status        string `db:"status" json:"status"`
	MustChangePwd int    `db:"must_change_pwd" json:"must_change_pwd"`
	LastLogin     string `db:"last_login" json:"last_login"`
	CreatedAt     string `db:"created_at" json:"created_at"`
	UpdatedAt     string `db:"updated_at" json:"updated_at"`
}

// Calendar 工作日历。
type Calendar struct {
	ID        int64  `db:"id" json:"id"`
	Name      string `db:"name" json:"name"`
	Workdays  string `db:"workdays" json:"workdays"`
	Holidays  string `db:"holidays" json:"holidays"`
	UpdatedAt string `db:"updated_at" json:"updated_at"`
}

package store

import (
	"strings"
	"time"

	"planmaster/internal/domain"
)

// ProjectRow 项目 + 所属组织。
type ProjectRow struct {
	domain.Project
	OrgName  string `db:"org_name" json:"org_name"`
	OrgLevel int    `db:"org_level" json:"org_level"`
}

func (s *Store) ListOrgs() ([]domain.Org, error) {
	var rows []domain.Org
	err := s.DB.Select(&rows, `SELECT * FROM org_units ORDER BY level, sort, id`)
	return rows, err
}

func (s *Store) OrgByID(id int64) (*domain.Org, error) {
	var o domain.Org
	if err := s.DB.Get(&o, `SELECT * FROM org_units WHERE id = ?`, id); err != nil {
		return nil, err
	}
	return &o, nil
}

// OrgSubtreeIDs 返回包含自身的全部下级组织 id。
func (s *Store) OrgSubtreeIDs(orgID int64) ([]int64, error) {
	orgs, err := s.ListOrgs()
	if err != nil {
		return nil, err
	}
	children := map[int64][]int64{}
	for _, o := range orgs {
		children[o.ParentID] = append(children[o.ParentID], o.ID)
	}
	out := []int64{}
	var walk func(int64)
	walk = func(id int64) {
		out = append(out, id)
		for _, c := range children[id] {
			walk(c)
		}
	}
	walk(orgID)
	return out, nil
}

// ListProjects 项目列表；all=false 时按 orgIDs 过滤（空则不可见）。
func (s *Store) ListProjects(orgIDs []int64, all bool) ([]ProjectRow, error) {
	base := `SELECT p.*, COALESCE(o.name,'') AS org_name, COALESCE(o.level,0) AS org_level
		FROM projects p LEFT JOIN org_units o ON o.id = p.org_id`
	var rows []ProjectRow
	if all {
		err := s.DB.Select(&rows, base+` ORDER BY p.org_id, p.id`)
		return rows, err
	}
	if len(orgIDs) == 0 {
		return []ProjectRow{}, nil
	}
	q := base + ` WHERE p.org_id IN (` + In(orgIDs) + `) ORDER BY p.org_id, p.id`
	err := s.DB.Select(&rows, q, Int64Slice(orgIDs)...)
	return rows, err
}

func (s *Store) ProjectByID(id int64) (*ProjectRow, error) {
	var p ProjectRow
	err := s.DB.Get(&p, `SELECT p.*, COALESCE(o.name,'') AS org_name, COALESCE(o.level,0) AS org_level
		FROM projects p LEFT JOIN org_units o ON o.id = p.org_id WHERE p.id = ?`, id)
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func (s *Store) CreateProject(p *domain.Project) (int64, error) {
	res, err := s.DB.Exec(`INSERT INTO projects(org_id, name, code, business_type, status, planned_start, planned_end, address, note, created_at)
		VALUES (?,?,?,?,?,?,?,?,?,?)`,
		p.OrgID, p.Name, p.Code, p.BusinessType, p.Status, p.PlannedStart, p.PlannedEnd, p.Address, p.Note,
		time.Now().Format("2006-01-02 15:04:05"))
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (s *Store) UpdateProject(p *domain.Project) error {
	_, err := s.DB.Exec(`UPDATE projects SET org_id=?, name=?, code=?, business_type=?, status=?,
		planned_start=?, planned_end=?, address=?, note=?, updated_at=? WHERE id=?`,
		p.OrgID, p.Name, p.Code, p.BusinessType, p.Status, p.PlannedStart, p.PlannedEnd, p.Address, p.Note,
		time.Now().Format("2006-01-02 15:04:05"), p.ID)
	return err
}

func (s *Store) DeleteProject(id int64) error {
	var n int
	if err := s.DB.Get(&n, `SELECT COUNT(1) FROM plans WHERE project_id = ?`, id); err != nil {
		return err
	}
	if n > 0 {
		return ErrReferenced
	}
	_, err := s.DB.Exec(`DELETE FROM projects WHERE id = ?`, id)
	return err
}

// ProjectPlanCount 用于列表展示。
func (s *Store) ProjectPlanCount(projectID int64) (int, error) {
	var n int
	err := s.DB.Get(&n, `SELECT COUNT(1) FROM plans WHERE project_id = ?`, projectID)
	return n, err
}

// ---- 工作日历 ----

func (s *Store) UpdateCalendar(c *domain.Calendar) error {
	_, err := s.DB.Exec(`UPDATE calendars SET name=?, workdays=?, holidays=?, updated_at=? WHERE id=?`,
		c.Name, c.Workdays, c.Holidays, time.Now().Format("2006-01-02 15:04:05"), c.ID)
	return err
}

// CreateOrg 新建组织节点。
func (s *Store) CreateOrg(o *domain.Org) (int64, error) {
	now := time.Now().Format("2006-01-02 15:04:05")
	res, err := s.DB.Exec(`INSERT INTO org_units(parent_id, level, code, name, sort, status, created_at, updated_at)
		VALUES (?,?,?,?,?,?,?,?)`, o.ParentID, o.Level, o.Code, o.Name, o.Sort, o.Status, now, now)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (s *Store) UpdateOrg(o *domain.Org) error {
	_, err := s.DB.Exec(`UPDATE org_units SET code=?, name=?, sort=?, status=?, updated_at=? WHERE id=?`,
		o.Code, o.Name, o.Sort, o.Status, time.Now().Format("2006-01-02 15:04:05"), o.ID)
	return err
}

func (s *Store) DeleteOrg(id int64) error {
	var child int
	if err := s.DB.Get(&child, `SELECT COUNT(1) FROM org_units WHERE parent_id = ?`, id); err != nil {
		return err
	}
	if child > 0 {
		return ErrReferenced
	}
	var proj int
	if err := s.DB.Get(&proj, `SELECT COUNT(1) FROM projects WHERE org_id = ?`, id); err != nil {
		return err
	}
	if proj > 0 {
		return ErrReferenced
	}
	_, err := s.DB.Exec(`DELETE FROM org_units WHERE id = ?`, id)
	return err
}

func (s *Store) CalendarByID(id int64) (*domain.Calendar, error) {
	var c domain.Calendar
	if err := s.DB.Get(&c, `SELECT * FROM calendars WHERE id = ?`, id); err != nil {
		return nil, err
	}
	return &c, nil
}

func (s *Store) ListCalendars() ([]domain.Calendar, error) {
	var rows []domain.Calendar
	err := s.DB.Select(&rows, `SELECT * FROM calendars ORDER BY id`)
	return rows, err
}

func (s *Store) InsertCalendar(c *domain.Calendar) (int64, error) {
	res, err := s.DB.Exec(`INSERT INTO calendars(name, workdays, holidays, updated_at) VALUES (?,?,?,?)`,
		c.Name, c.Workdays, c.Holidays, time.Now().Format("2006-01-02 15:04:05"))
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

// ---- 发版记录 ----

// ReleaseRow 发版记录。
type ReleaseRow struct {
	ID        int64  `db:"id" json:"id"`
	Version   string `db:"version" json:"version"`
	Title     string `db:"title" json:"title"`
	Notes     string `db:"notes" json:"notes"`
	CreatedBy string `db:"created_by" json:"created_by"`
	CreatedAt string `db:"created_at" json:"created_at"`
}

func (s *Store) ListReleases(limit int) ([]ReleaseRow, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	var rows []ReleaseRow
	err := s.DB.Select(&rows, `SELECT * FROM releases ORDER BY id DESC LIMIT ?`, limit)
	return rows, err
}

func (s *Store) InsertRelease(version, title, notes, by string) (int64, error) {
	res, err := s.DB.Exec(`INSERT INTO releases(version, title, notes, created_by, created_at) VALUES (?,?,?,?,?)`,
		version, title, notes, by, time.Now().Format("2006-01-02 15:04:05"))
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

// ParseWorkdays 解析 "1,1,1,1,1,1,0" 为 7 天布尔。
// 字符串与界面统一按「周一到周日」排列（第 1 位=周一，第 7 位=周日），
// 返回数组按 Go time.Weekday 排列（0=周日 ... 6=周六），供 CPM 直接按 Weekday 取用。
func ParseWorkdays(s string) [7]bool {
	var out [7]bool
	parts := strings.Split(s, ",")
	for i := 0; i < 7 && i < len(parts); i++ {
		out[(i+1)%7] = strings.TrimSpace(parts[i]) == "1"
	}
	if len(parts) == 0 || len(parts) < 7 {
		// 缺省为标准工作周：周一至周五上班
		out = [7]bool{false, true, true, true, true, true, false}
	}
	return out
}

// ParseHolidays 解析逗号分隔日期集合。
func ParseHolidays(s string) map[string]bool {
	out := map[string]bool{}
	for _, p := range strings.Split(s, ",") {
		p = strings.TrimSpace(p)
		if p != "" {
			out[p] = true
		}
	}
	return out
}

package store

import (
	"time"

	"planmaster/internal/domain"
)

// UserRow 带组织名与项目范围的用户。
type UserRow struct {
	domain.User
	OrgName  string `db:"org_name" json:"org_name"`
	OrgLevel int    `db:"org_level" json:"org_level"`
}

// RoleRow 角色 + 权限码。
type RoleRow struct {
	Code      string   `db:"code" json:"code"`
	Name      string   `db:"name" json:"name"`
	DataScope string   `db:"data_scope" json:"data_scope"`
	Builtin   int      `db:"builtin" json:"builtin"`
	Perms     []string `db:"-" json:"perms"`
}

const userCols = `u.id, u.username, u.password_hash, u.display_name, u.role_code, u.org_id,
	u.status, u.must_change_pwd, u.last_login`

func (s *Store) UserByUsername(username string) (*domain.User, error) {
	var u domain.User
	err := s.DB.Get(&u, `SELECT `+userCols+` FROM users u WHERE u.username = ?`, username)
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func (s *Store) UserByID(id int64) (*domain.User, error) {
	var u domain.User
	err := s.DB.Get(&u, `SELECT `+userCols+` FROM users u WHERE u.id = ?`, id)
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func (s *Store) UpdateLogin(id int64, t string) error {
	_, err := s.DB.Exec(`UPDATE users SET last_login = ? WHERE id = ?`, t, id)
	return err
}

func (s *Store) ListUsers() ([]UserRow, error) {
	var rows []UserRow
	err := s.DB.Select(&rows, `SELECT `+userCols+`, COALESCE(o.name,'') AS org_name, COALESCE(o.level,0) AS org_level
		FROM users u LEFT JOIN org_units o ON o.id = u.org_id ORDER BY u.id`)
	return rows, err
}

// CreateUser 新建用户，返回 id。
func (s *Store) CreateUser(u *domain.User) (int64, error) {
	res, err := s.DB.Exec(`INSERT INTO users(username, password_hash, display_name, role_code, org_id, status, must_change_pwd)
		VALUES (?,?,?,?,?,?,?)`,
		u.Username, u.PasswordHash, u.DisplayName, u.RoleCode, u.OrgID, u.Status, u.MustChangePwd)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (s *Store) UpdateUserProfile(id int64, displayName, roleCode string, orgID int64, status string) error {
	_, err := s.DB.Exec(`UPDATE users SET display_name=?, role_code=?, org_id=?, status=? WHERE id=?`,
		displayName, roleCode, orgID, status, id)
	return err
}

func (s *Store) SetPassword(id int64, hash string, mustChange int) error {
	_, err := s.DB.Exec(`UPDATE users SET password_hash=?, must_change_pwd=? WHERE id=?`, hash, mustChange, id)
	return err
}

// DeleteUser 删除用户及其项目授权与会话。
func (s *Store) DeleteUser(id int64) error {
	tx, err := s.DB.Beginx()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.Exec(`DELETE FROM user_projects WHERE user_id = ?`, id); err != nil {
		return err
	}
	if _, err := tx.Exec(`DELETE FROM sessions WHERE user_id = ?`, id); err != nil {
		return err
	}
	if _, err := tx.Exec(`DELETE FROM users WHERE id = ?`, id); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *Store) CountAdmins() (int, error) {
	var n int
	err := s.DB.Get(&n, `SELECT COUNT(1) FROM users WHERE role_code='admin' AND status='enabled'`)
	return n, err
}

// UserProjectIDs 用户显式授权的项目。
func (s *Store) UserProjectIDs(userID int64) ([]int64, error) {
	var ids []int64
	err := s.DB.Select(&ids, `SELECT project_id FROM user_projects WHERE user_id = ? ORDER BY project_id`, userID)
	return ids, err
}

// SetUserProjects 覆盖式设置用户项目授权。
func (s *Store) SetUserProjects(userID int64, ids []int64) error {
	tx, err := s.DB.Beginx()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.Exec(`DELETE FROM user_projects WHERE user_id = ?`, userID); err != nil {
		return err
	}
	for _, pid := range ids {
		if _, err := tx.Exec(`INSERT INTO user_projects(user_id, project_id) VALUES (?,?)`, userID, pid); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// ---- 角色 ----

func (s *Store) ListRoles() ([]RoleRow, error) {
	var roles []RoleRow
	if err := s.DB.Select(&roles, `SELECT code, name, data_scope, is_system AS builtin FROM roles ORDER BY sort, code`); err != nil {
		return nil, err
	}
	var permRows []struct {
		RoleCode string `db:"role_code"`
		Perm     string `db:"perm"`
	}
	if err := s.DB.Select(&permRows, `SELECT role_code, perm FROM role_perms`); err != nil {
		return nil, err
	}
	byRole := map[string][]string{}
	for _, p := range permRows {
		byRole[p.RoleCode] = append(byRole[p.RoleCode], p.Perm)
	}
	for i := range roles {
		roles[i].Perms = byRole[roles[i].Code]
		if roles[i].Perms == nil {
			roles[i].Perms = []string{}
		}
	}
	return roles, nil
}

// RolePerms 单角色权限码。
func (s *Store) RolePerms(code string) ([]string, error) {
	var perms []string
	err := s.DB.Select(&perms, `SELECT perm FROM role_perms WHERE role_code = ? ORDER BY perm`, code)
	return perms, err
}

func (s *Store) SetRolePerms(code string, perms []string) error {
	tx, err := s.DB.Beginx()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.Exec(`DELETE FROM role_perms WHERE role_code = ?`, code); err != nil {
		return err
	}
	for _, p := range perms {
		if _, err := tx.Exec(`INSERT INTO role_perms(role_code, perm) VALUES (?,?)`, code, p); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// ---- 会话 ----

// CreateSession 落库会话。
func (s *Store) CreateSession(token string, userID int64, ttl time.Duration, ip, ua string) error {
	now := time.Now()
	exp := now.Add(ttl)
	_, err := s.DB.Exec(`INSERT INTO sessions(token, user_id, created_at, expires_at, ip, user_agent)
		VALUES (?,?,?,?,?,?)`,
		token, userID, now.Format(time.RFC3339), exp.Format(time.RFC3339), ip, ua)
	return err
}

// SessionUser 用 token 换取用户，过期返回 sql.ErrNoRows。
func (s *Store) SessionUser(token string) (*domain.User, error) {
	var u domain.User
	err := s.DB.Get(&u, `SELECT `+userCols+` FROM sessions s JOIN users u ON u.id = s.user_id
		WHERE s.token = ? AND s.expires_at > ? AND u.status = 'enabled'`, token, time.Now().Format(time.RFC3339))
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func (s *Store) DeleteSession(token string) error {
	_, err := s.DB.Exec(`DELETE FROM sessions WHERE token = ?`, token)
	return err
}

func (s *Store) DeleteUserSessions(userID int64) error {
	_, err := s.DB.Exec(`DELETE FROM sessions WHERE user_id = ?`, userID)
	return err
}

func (s *Store) CleanSessions() (int64, error) {
	res, err := s.DB.Exec(`DELETE FROM sessions WHERE expires_at <= ?`, time.Now().Format(time.RFC3339))
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}

// ---- 审计 ----

func (s *Store) AddAudit(username, role, action, target, detail, ip string) error {
	_, err := s.DB.Exec(`INSERT INTO audit_log(username, role_code, action, target, detail, ip, created_at)
		VALUES (?,?,?,?,?,?,?)`, username, role, action, target, detail, ip, time.Now().Format("2006-01-02 15:04:05"))
	return err
}

// AuditRow 审计记录。
type AuditRow struct {
	ID        int64  `db:"id" json:"id"`
	Username  string `db:"username" json:"username"`
	RoleCode  string `db:"role_code" json:"role_code"`
	Action    string `db:"action" json:"action"`
	Target    string `db:"target" json:"target"`
	Detail    string `db:"detail" json:"detail"`
	IP        string `db:"ip" json:"ip"`
	CreatedAt string `db:"created_at" json:"created_at"`
}

// ListAudit 审计分页。
func (s *Store) ListAudit(q string, limit, offset int) ([]AuditRow, int, error) {
	where := ""
	args := []any{}
	if q != "" {
		where = ` WHERE username LIKE ? OR action LIKE ? OR target LIKE ? OR detail LIKE ?`
		like := "%" + q + "%"
		args = append(args, like, like, like, like)
	}
	var total int
	if err := s.DB.Get(&total, `SELECT COUNT(1) FROM audit_log`+where, args...); err != nil {
		return nil, 0, err
	}
	var rows []AuditRow
	err := s.DB.Select(&rows, `SELECT * FROM audit_log`+where+` ORDER BY id DESC LIMIT ? OFFSET ?`,
		append(args, limit, offset)...)
	return rows, total, err
}

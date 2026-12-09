package service

import (
	"errors"
	"strings"

	"golang.org/x/crypto/bcrypt"

	"planmaster/internal/authz"
	"planmaster/internal/domain"
	"planmaster/internal/store"
)

// Login 校验账号密码并签发会话。
func (s *Service) Login(username, password, ip, ua string) (*domain.User, string, error) {
	username = strings.TrimSpace(username)
	if username == "" || password == "" {
		return nil, "", Invalid("请输入账号和密码")
	}
	u, err := s.St.UserByUsername(username)
	if err != nil {
		return nil, "", Invalid("账号或密码错误")
	}
	if u.Status != "enabled" {
		return nil, "", Invalid("账号已被停用，请联系管理员")
	}
	if bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(password)) != nil {
		return nil, "", Invalid("账号或密码错误")
	}
	token := RandToken(24)
	if err := s.St.CreateSession(token, u.ID, s.C.SessionTTL, ip, ua); err != nil {
		return nil, "", err
	}
	_ = s.St.UpdateLogin(u.ID, Now())
	_ = s.St.AddAudit(u.Username, u.RoleCode, "登录", "auth", "登录成功", ip)
	return u, token, nil
}

// Logout 注销会话。
func (s *Service) Logout(token string) {
	_ = s.St.DeleteSession(token)
}

// PrincipalByToken 解析会话并计算数据范围。
func (s *Service) PrincipalByToken(token string) (*Principal, error) {
	if token == "" {
		return nil, ErrForbidden
	}
	u, err := s.St.SessionUser(token)
	if err != nil {
		return nil, ErrForbidden
	}
	return s.PrincipalOf(u)
}

// PrincipalOf 根据用户计算权限与数据范围。
func (s *Service) PrincipalOf(u *domain.User) (*Principal, error) {
	perms, err := s.St.RolePerms(u.RoleCode)
	if err != nil {
		return nil, err
	}
	if len(perms) == 0 {
		if r, ok := authz.RoleByCode(u.RoleCode); ok {
			perms = r.Perms
		}
	}
	p := &Principal{User: u, Perms: perms}
	scope := "project"
	if r, ok := authz.RoleByCode(u.RoleCode); ok {
		scope = r.DataScope
	}
	switch scope {
	case "all":
		p.All = true
	case "org":
		if u.OrgID > 0 {
			ids, err := s.St.OrgSubtreeIDs(u.OrgID)
			if err != nil {
				return nil, err
			}
			p.OrgIDs = ids
		}
	default:
		ids, err := s.St.UserProjectIDs(u.ID)
		if err != nil {
			return nil, err
		}
		p.ProjectIDs = ids
	}
	return p, nil
}

// CanSeeProject 行级权限：项目是否在数据范围内。
func (s *Service) CanSeeProject(p *Principal, project *store.ProjectRow) bool {
	if p.All {
		return true
	}
	if len(p.OrgIDs) > 0 {
		for _, id := range p.OrgIDs {
			if project.OrgID == id {
				return true
			}
		}
	}
	for _, id := range p.ProjectIDs {
		if project.ID == id {
			return true
		}
	}
	return false
}

// CanSeeProjectID 轻量判断。
func (s *Service) CanSeeProjectID(p *Principal, projectID int64) bool {
	if p.All {
		return true
	}
	for _, id := range p.ProjectIDs {
		if id == projectID {
			return true
		}
	}
	if len(p.OrgIDs) == 0 {
		return false
	}
	pr, err := s.St.ProjectByID(projectID)
	if err != nil {
		return false
	}
	for _, id := range p.OrgIDs {
		if pr.OrgID == id {
			return true
		}
	}
	return false
}

// VisibleProjects 数据范围内的项目列表。
func (s *Service) VisibleProjects(p *Principal) ([]store.ProjectRow, error) {
	if p.All {
		return s.St.ListProjects(nil, true)
	}
	if len(p.OrgIDs) > 0 {
		return s.St.ListProjects(p.OrgIDs, false)
	}
	all, err := s.St.ListProjects(nil, true)
	if err != nil {
		return nil, err
	}
	out := []store.ProjectRow{}
	for _, pr := range all {
		for _, id := range p.ProjectIDs {
			if pr.ID == id {
				out = append(out, pr)
				break
			}
		}
	}
	return out, nil
}

// ChangePassword 修改密码，成功后强制重新登录。
func (s *Service) ChangePassword(userID int64, oldPwd, newPwd string) error {
	u, err := s.St.UserByID(userID)
	if err != nil {
		return ErrNotFound
	}
	if bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(oldPwd)) != nil {
		return Invalid("原密码不正确")
	}
	if len(newPwd) < 6 {
		return Invalid("新密码至少 6 位")
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(newPwd), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	if err := s.St.SetPassword(userID, string(hash), 0); err != nil {
		return err
	}
	_ = s.St.DeleteUserSessions(userID)
	return nil
}

// HashPassword 供种子与重置使用。
func HashPassword(pwd string) string {
	h, err := bcrypt.GenerateFromPassword([]byte(pwd), bcrypt.DefaultCost)
	if err != nil {
		return ""
	}
	return string(h)
}

// ErrBadCredential 兼容判断。
var ErrBadCredential = errors.New("凭证错误")

// ResetAdminPassword 运维救急：重置 admin 密码并强制下次登录改密。
func (s *Service) ResetAdminPassword(newPwd string) error {
	u, err := s.St.UserByUsername("admin")
	if err != nil {
		return err
	}
	if _, err := bcrypt.GenerateFromPassword([]byte(newPwd), bcrypt.DefaultCost); err != nil {
		return nil
	}
	if err := s.St.SetPassword(u.ID, HashPassword(newPwd), 0); err != nil {
		return err
	}
	return s.St.AddAudit("system", "system", "重置管理员密码", "user", "启动参数 PLAN_ADMIN_PASSWORD 生效", "")
}

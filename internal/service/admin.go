package service

import (
	"strings"

	"planmaster/internal/authz"
	"planmaster/internal/domain"
	"planmaster/internal/store"
)

// Orgs 组织树：管理员看全部，其他角色看自己所在子树。
func (s *Service) Orgs(p *Principal) ([]domain.Org, error) {
	all, err := s.St.ListOrgs()
	if err != nil {
		return nil, err
	}
	if p.All {
		return all, nil
	}
	allow := map[int64]bool{}
	for _, id := range p.OrgIDs {
		allow[id] = true
	}
	if len(allow) == 0 {
		return []domain.Org{}, nil
	}
	out := []domain.Org{}
	for _, o := range all {
		if allow[o.ID] {
			out = append(out, o)
		}
	}
	return out, nil
}

// SaveOrg 新建或更新组织节点。
func (s *Service) SaveOrg(p *Principal, o *domain.Org) (int64, error) {
	if !p.HasPerm(authz.PermAdminOrg) {
		return 0, ErrForbidden
	}
	o.Name = strings.TrimSpace(o.Name)
	if o.Name == "" {
		return 0, Invalid("请填写组织名称")
	}
	o.Code = strings.TrimSpace(o.Code)
	if o.Code == "" {
		return 0, Invalid("请填写组织编码")
	}
	if o.Status == "" {
		o.Status = "active"
	}
	if o.ID == 0 {
		if o.Level == 0 {
			o.Level = 1
		}
		if o.ParentID > 0 {
			if parent, err := s.St.OrgByID(o.ParentID); err == nil {
				o.Level = parent.Level + 1
			}
		}
		return s.St.CreateOrg(o)
	}
	if err := s.St.UpdateOrg(o); err != nil {
		return 0, err
	}
	return o.ID, nil
}

// DeleteOrg 删除组织（被引用时拒绝）。
func (s *Service) DeleteOrg(p *Principal, id int64) error {
	if !p.HasPerm(authz.PermAdminOrg) {
		return ErrForbidden
	}
	if err := s.St.DeleteOrg(id); err != nil {
		if err == store.ErrReferenced {
			return Invalid("该组织下还有子组织或项目，不能删除")
		}
		return err
	}
	return nil
}

// SaveProject 新建或更新项目。
func (s *Service) SaveProject(p *Principal, pr *domain.Project) (int64, error) {
	pr.Name = strings.TrimSpace(pr.Name)
	pr.Code = strings.TrimSpace(pr.Code)
	if pr.Name == "" || pr.Code == "" {
		return 0, Invalid("请填写项目名称与编码")
	}
	if pr.BusinessType == "" {
		pr.BusinessType = "住宅"
	}
	if pr.Status == "" {
		pr.Status = "筹建"
	}
	if pr.ID == 0 {
		if !p.HasPerm(authz.PermProjectWrite) {
			return 0, ErrForbidden
		}
		if pr.OrgID == 0 {
			if len(p.OrgIDs) > 0 {
				pr.OrgID = p.OrgIDs[0]
			} else {
				return 0, Invalid("请选择所属组织")
			}
		}
		return s.St.CreateProject(pr)
	}
	if !p.HasPerm(authz.PermProjectWrite) {
		return 0, ErrForbidden
	}
	if err := s.St.UpdateProject(pr); err != nil {
		return 0, err
	}
	return pr.ID, nil
}

// DeleteProject 删除项目（已有计划时拒绝）。
func (s *Service) DeleteProject(p *Principal, id int64) error {
	if !p.HasPerm(authz.PermProjectWrite) {
		return ErrForbidden
	}
	if err := s.St.DeleteProject(id); err != nil {
		if err == store.ErrReferenced {
			return Invalid("该项目已有计划，不能删除")
		}
		return err
	}
	return nil
}

// Calendars 日历列表。
func (s *Service) Calendars() ([]domain.Calendar, error) { return s.St.ListCalendars() }

// SaveCalendar 保存日历。
func (s *Service) SaveCalendar(p *Principal, c *domain.Calendar) error {
	if !p.HasPerm(authz.PermAdminOrg) && !p.HasPerm(authz.PermPlanWrite) {
		return ErrForbidden
	}
	c.Name = strings.TrimSpace(c.Name)
	if c.Name == "" {
		return Invalid("请填写日历名称")
	}
	if strings.Count(c.Workdays, ",") != 6 {
		return Invalid("工作日必须为 7 个 0/1 值，用英文逗号分隔")
	}
	if c.ID > 0 {
		return s.St.UpdateCalendar(c)
	}
	_, err := s.St.InsertCalendar(c)
	return err
}

// Users 用户列表（含所属组织与项目授权）。
func (s *Service) Users(p *Principal) ([]store.UserRow, map[int64][]int64, error) {
	if !p.HasPerm(authz.PermAdminUser) {
		return nil, nil, ErrForbidden
	}
	rows, err := s.St.ListUsers()
	if err != nil {
		return nil, nil, err
	}
	pm := map[int64][]int64{}
	for _, u := range rows {
		ids, _ := s.St.UserProjectIDs(u.ID)
		pm[u.ID] = ids
	}
	return rows, pm, nil
}

// CreateUser 新建用户。
func (s *Service) CreateUser(p *Principal, username, display, role string, orgID int64, pwd string, projectIDs []int64) (int64, error) {
	if !p.HasPerm(authz.PermAdminUser) {
		return 0, ErrForbidden
	}
	username = strings.TrimSpace(username)
	if username == "" || len(username) > 32 {
		return 0, Invalid("账号长度需在 1-32 之间")
	}
	if len(pwd) < 6 {
		return 0, Invalid("初始密码至少 6 位")
	}
	if _, ok := authz.RoleByCode(role); !ok {
		return 0, Invalid("角色不存在")
	}
	u := &domain.User{Username: username, PasswordHash: HashPassword(pwd), DisplayName: display,
		RoleCode: role, OrgID: orgID, Status: "enabled", MustChangePwd: 1}
	id, err := s.St.CreateUser(u)
	if err != nil {
		return 0, Invalid("账号已存在")
	}
	if len(projectIDs) > 0 {
		_ = s.St.SetUserProjects(id, projectIDs)
	}
	return id, nil
}

// UpdateUser 修改用户资料与项目授权。
func (s *Service) UpdateUser(p *Principal, id int64, display, role string, orgID int64, status string, projectIDs []int64) error {
	if !p.HasPerm(authz.PermAdminUser) {
		return ErrForbidden
	}
	u, err := s.St.UserByID(id)
	if err != nil {
		return ErrNotFound
	}
	if u.RoleCode == "admin" && role != "admin" {
		if n, _ := s.St.CountAdmins(); n <= 1 {
			return Invalid("至少保留一个启用的管理员")
		}
	}
	if _, ok := authz.RoleByCode(role); !ok {
		return Invalid("角色不存在")
	}
	if status == "" {
		status = u.Status
	}
	if err := s.St.UpdateUserProfile(id, display, role, orgID, status); err != nil {
		return err
	}
	return s.St.SetUserProjects(id, projectIDs)
}

// DeleteUser 删除用户。
func (s *Service) DeleteUser(p *Principal, id int64) error {
	if !p.HasPerm(authz.PermAdminUser) {
		return ErrForbidden
	}
	u, err := s.St.UserByID(id)
	if err != nil {
		return ErrNotFound
	}
	if u.Username == "admin" {
		return Invalid("内置管理员不能删除")
	}
	return s.St.DeleteUser(id)
}

// ResetPassword 管理员重置密码。
func (s *Service) ResetPassword(p *Principal, id int64, pwd string) error {
	if !p.HasPerm(authz.PermAdminUser) {
		return ErrForbidden
	}
	if len(pwd) < 6 {
		return Invalid("密码至少 6 位")
	}
	if _, err := s.St.UserByID(id); err != nil {
		return ErrNotFound
	}
	if err := s.St.SetPassword(id, HashPassword(pwd), 1); err != nil {
		return err
	}
	return s.St.DeleteUserSessions(id)
}

// Roles 角色与权限。
func (s *Service) Roles(p *Principal) ([]store.RoleRow, error) {
	if !p.HasPerm(authz.PermAdminRole) {
		return nil, ErrForbidden
	}
	return s.St.ListRoles()
}

// SetRolePerms 保存角色权限。
func (s *Service) SetRolePerms(p *Principal, code string, perms []string) error {
	if !p.HasPerm(authz.PermAdminRole) {
		return ErrForbidden
	}
	if r, ok := authz.RoleByCode(code); ok && r.DataScope == "all" && code == "admin" {
		perms = append(perms, authz.PermAll)
	}
	return s.St.SetRolePerms(code, perms)
}

// Audit 审计日志。
func (s *Service) Audit(p *Principal, q string, page, size int) ([]store.AuditRow, int, error) {
	if !p.HasPerm(authz.PermAdminAudit) {
		return nil, 0, ErrForbidden
	}
	if page < 1 {
		page = 1
	}
	if size <= 0 || size > 200 {
		size = 50
	}
	return s.St.ListAudit(q, size, (page-1)*size)
}

// Releases 发版记录。
func (s *Service) Releases(limit int) ([]store.ReleaseRow, error) { return s.St.ListReleases(limit) }

// AddRelease 新增发版记录。
func (s *Service) AddRelease(p *Principal, version, title, notes string) error {
	if !p.HasPerm(authz.PermAdminOrg) {
		return ErrForbidden
	}
	if strings.TrimSpace(version) == "" || strings.TrimSpace(title) == "" {
		return Invalid("版本号与标题必填")
	}
	_, err := s.St.InsertRelease(version, title, notes, p.User.Username)
	return err
}

// AllPerms 返回可配置权限清单（前端角色配置用）。
func AllPerms() []map[string]string {
	return []map[string]string{
		{"code": authz.PermStdRead, "name": "标准工期查看"},
		{"code": authz.PermStdWrite, "name": "标准工期编辑"},
		{"code": authz.PermStdPublish, "name": "标准工期发布"},
		{"code": authz.PermProjectRead, "name": "项目查看"},
		{"code": authz.PermProjectWrite, "name": "项目维护"},
		{"code": authz.PermPlanRead, "name": "计划查看"},
		{"code": authz.PermPlanWrite, "name": "计划编辑"},
		{"code": authz.PermPlanSubmit, "name": "计划提交"},
		{"code": authz.PermPlanApprove, "name": "计划审批"},
		{"code": authz.PermPlanAdjust, "name": "计划调整"},
		{"code": authz.PermBoardProject, "name": "项目计划看板"},
		{"code": authz.PermBoardStd, "name": "标准工期看板"},
		{"code": authz.PermBoardNode, "name": "节点看板"},
		{"code": authz.PermBoardOrg, "name": "城市公司看板"},
		{"code": authz.PermAdminUser, "name": "用户管理"},
		{"code": authz.PermAdminRole, "name": "角色权限"},
		{"code": authz.PermAdminAudit, "name": "审计日志"},
		{"code": authz.PermAdminOrg, "name": "组织/项目/日历"},
	}
}

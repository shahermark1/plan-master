package authz

// 权限码：菜单、按钮、接口三层共用同一套编码。
const (
	PermStdRead    = "std.read"
	PermStdWrite   = "std.write"
	PermStdPublish = "std.publish"

	PermProjectRead  = "project.read"
	PermProjectWrite = "project.write"

	PermPlanRead    = "plan.read"
	PermPlanWrite   = "plan.write"
	PermPlanSubmit  = "plan.submit"
	PermPlanApprove = "plan.approve"
	PermPlanAdjust  = "plan.adjust"

	PermBoardProject = "board.project"
	PermBoardStd     = "board.std"
	PermBoardNode    = "board.node"
	PermBoardOrg     = "board.org"

	PermAdminUser    = "admin.user"
	PermAdminRole    = "admin.role"
	PermAdminAudit   = "admin.audit"
	PermAdminOrg     = "admin.org"
	PermAdminProject = "admin.project"

	PermAll = "*"
)

// Role 内置角色。
type Role struct {
	Code      string
	Name      string
	DataScope string // all | org | project
	Perms     []string
}

// Roles 内置角色表（首次启动写入 roles / role_perms）。
var Roles = []Role{
	{
		Code: "admin", Name: "系统管理员", DataScope: "all",
		Perms: []string{PermAll},
	},
	{
		Code: "group", Name: "集团计划主管", DataScope: "all",
		Perms: []string{
			PermStdRead, PermStdWrite, PermStdPublish,
			PermProjectRead, PermProjectWrite,
			PermPlanRead, PermPlanWrite, PermPlanSubmit, PermPlanApprove, PermPlanAdjust,
			PermBoardProject, PermBoardStd, PermBoardNode, PermBoardOrg,
			PermAdminOrg, PermAdminProject, PermAdminAudit,
		},
	},
	{
		Code: "region", Name: "区域计划专员", DataScope: "org",
		Perms: []string{
			PermStdRead,
			PermProjectRead, PermProjectWrite,
			PermPlanRead, PermPlanWrite, PermPlanSubmit, PermPlanAdjust,
			PermBoardProject, PermBoardStd, PermBoardNode, PermBoardOrg,
		},
	},
	{
		Code: "city", Name: "城市公司计划专员", DataScope: "org",
		Perms: []string{
			PermStdRead,
			PermProjectRead, PermProjectWrite,
			PermPlanRead, PermPlanWrite, PermPlanSubmit, PermPlanAdjust,
			PermBoardProject, PermBoardNode,
		},
	},
	{
		Code: "pm", Name: "项目总", DataScope: "project",
		Perms: []string{
			PermStdRead, PermProjectRead,
			PermPlanRead, PermPlanWrite, PermPlanSubmit,
			PermBoardProject,
		},
	},
	{
		Code: "viewer", Name: "只读查看", DataScope: "project",
		Perms: []string{
			PermStdRead, PermProjectRead, PermPlanRead, PermBoardProject,
		},
	},
}

// RoleByCode 查内置角色定义。
func RoleByCode(code string) (Role, bool) {
	for _, r := range Roles {
		if r.Code == code {
			return r, true
		}
	}
	return Role{}, false
}

// RoleName 角色中文名，未知则原样返回。
func RoleName(code string) string {
	if r, ok := RoleByCode(code); ok {
		return r.Name
	}
	return code
}

// ApproveChain 提交审批时的串行审批角色链。
// 集团直管项目由集团计划主管终审；城市公司/区域的计划先由项目总复核。
func ApproveChain(roleCode string, bizType string) []string {
	switch bizType {
	case "plan_adjust":
		return []string{"group"}
	default:
		switch roleCode {
		case "admin", "group":
			return []string{"group"}
		case "region", "city":
			return []string{"city", "group"}
		default:
			return []string{"pm", "group"}
		}
	}
}

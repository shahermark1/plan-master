package service

import (
	"strings"
	"time"

	"planmaster/internal/authz"
	"planmaster/internal/domain"
	"planmaster/internal/store"
)

// Seed 首次启动写入演示数据（已有用户则跳过）。
func (s *Service) Seed() error {
	var n int
	if err := s.St.DB.Get(&n, `SELECT COUNT(1) FROM users`); err != nil {
		return err
	}
	if n > 0 {
		return nil
	}
	if err := s.seedRoles(); err != nil {
		return err
	}
	orgIDs, err := s.seedOrgs()
	if err != nil {
		return err
	}
	if err := s.seedCalendar(); err != nil {
		return err
	}
	if err := s.seedUsers(orgIDs); err != nil {
		return err
	}
	projects, err := s.seedProjects(orgIDs)
	if err != nil {
		return err
	}
	if err := s.seedTemplates(); err != nil {
		return err
	}
	if err := s.seedPlans(projects); err != nil {
		return err
	}
	return s.seedReleases()
}

func (s *Service) seedRoles() error {
	tx, err := s.St.DB.Beginx()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	for i, r := range authz.Roles {
		if _, err := tx.Exec(`INSERT OR REPLACE INTO roles(code, name, data_scope, sort, is_system)
			VALUES (?,?,?,?,1)`, r.Code, r.Name, r.DataScope, i+1); err != nil {
			return err
		}
		if _, err := tx.Exec(`DELETE FROM role_perms WHERE role_code = ?`, r.Code); err != nil {
			return err
		}
		for _, p := range r.Perms {
			if _, err := tx.Exec(`INSERT INTO role_perms(role_code, perm) VALUES (?,?)`, r.Code, p); err != nil {
				return err
			}
		}
	}
	return tx.Commit()
}

// seedOrgs 返回 集团/区域/城市 的 id 映射。
func (s *Service) seedOrgs() (map[string]int64, error) {
	now := Now()
	type org struct {
		key, parent, level, code, name string
		sort                           int
	}
	list := []org{
		{"group", "", "1", "G001", "华筑控股集团", 1},
		{"sh", "group", "2", "R-SH", "上海区域公司", 1},
		{"bj", "group", "2", "R-BJ", "北京区域公司", 2},
		{"sh-city", "sh", "3", "C-SH", "上海城市公司", 1},
		{"hz-city", "sh", "3", "C-HZ", "杭州城市公司", 2},
		{"bj-city", "bj", "3", "C-BJ", "北京城市公司", 1},
	}
	ids := map[string]int64{}
	for _, o := range list {
		parent := int64(0)
		if o.parent != "" {
			parent = ids[o.parent]
		}
		lv := int(o.level[0] - '0')
		res, err := s.St.DB.Exec(`INSERT INTO org_units(parent_id, level, code, name, sort, status, created_at, updated_at)
			VALUES (?,?,?,?,?,'active',?,?)`, parent, lv, o.code, o.name, o.sort, now, now)
		if err != nil {
			return nil, err
		}
		id, _ := res.LastInsertId()
		ids[o.key] = id
	}
	return ids, nil
}

func (s *Service) seedCalendar() error {
	holidays := []string{
		// 2026
		"2026-01-01", "2026-01-02", "2026-01-03",
		"2026-02-15", "2026-02-16", "2026-02-17", "2026-02-18", "2026-02-19", "2026-02-20", "2026-02-21",
		"2026-04-04", "2026-04-05", "2026-04-06",
		"2026-05-01", "2026-05-02", "2026-05-03", "2026-05-04", "2026-05-05",
		"2026-06-19", "2026-06-20", "2026-06-21",
		"2026-09-25", "2026-09-26", "2026-09-27",
		"2026-10-01", "2026-10-02", "2026-10-03", "2026-10-04", "2026-10-05", "2026-10-06", "2026-10-07",
		// 2027（按惯例预置，可在后台维护）
		"2027-01-01", "2027-01-02", "2027-01-03",
		"2027-02-05", "2027-02-06", "2027-02-07", "2027-02-08", "2027-02-09",
		"2027-04-04", "2027-04-05",
		"2027-05-01", "2027-05-02", "2027-05-03",
		"2027-10-01", "2027-10-02", "2027-10-03", "2027-10-04", "2027-10-05",
	}
	_, err := s.St.InsertCalendar(&domain.Calendar{
		Name: "标准工作日历", Workdays: "1,1,1,1,1,1,0", Holidays: strings.Join(holidays, ","),
	})
	return err
}

func (s *Service) seedUsers(orgs map[string]int64) error {
	users := []struct {
		username, display, role, orgKey, pwd string
	}{
		{"admin", "系统管理员", "admin", "group", "Admin@123"},
		{"groupplan", "周总（集团计划）", "group", "group", "123456"},
		{"shplan", "陈工（上海区域）", "region", "sh", "123456"},
		{"hzplan", "李工（杭州城市）", "city", "hz-city", "123456"},
		{"pm01", "王强（项目总）", "pm", "sh-city", "123456"},
		{"viewer", "赵敏（只读）", "viewer", "sh", "123456"},
	}
	for _, u := range users {
		_, err := s.St.CreateUser(&domain.User{
			Username: u.username, PasswordHash: HashPassword(u.pwd), DisplayName: u.display,
			RoleCode: u.role, OrgID: orgs[u.orgKey], Status: "enabled",
		})
		if err != nil {
			return err
		}
	}
	// pm01 授权到两个项目（后面 seedProjects 后按 code 绑定）
	return nil
}

// seedProjects 返回项目 code → id。
func (s *Service) seedProjects(orgs map[string]int64) (map[string]int64, error) {
	now := Now()
	list := []domain.Project{
		{OrgID: orgs["sh-city"], Name: "上海静安府", Code: "SH-JAF", BusinessType: "住宅", Status: "在建",
			PlannedStart: "2026-03-02", PlannedEnd: "2028-09-30", Address: "上海市静安区", Note: "集团重点"},
		{OrgID: orgs["sh-city"], Name: "上海滨江壹号", Code: "SH-BJYH", BusinessType: "商业", Status: "在建",
			PlannedStart: "2026-06-01", PlannedEnd: "2029-06-30", Address: "上海市杨浦区", Note: "商业综合体"},
		{OrgID: orgs["hz-city"], Name: "杭州云栖里", Code: "HZ-YQL", BusinessType: "住宅", Status: "筹建",
			PlannedStart: "2026-09-01", PlannedEnd: "2029-03-31", Address: "杭州市西湖区"},
		{OrgID: orgs["hz-city"], Name: "杭州未来社区", Code: "HZ-WLSQ", BusinessType: "住宅", Status: "在建",
			PlannedStart: "2026-01-05", PlannedEnd: "2028-06-30", Address: "杭州市余杭区"},
		{OrgID: orgs["bj-city"], Name: "北京望京中心", Code: "BJ-WJZX", BusinessType: "商业", Status: "售罄",
			PlannedStart: "2025-09-01", PlannedEnd: "2028-03-31", Address: "北京市朝阳区"},
		{OrgID: orgs["bj-city"], Name: "北京亦庄悦府", Code: "BJ-YZYF", BusinessType: "住宅", Status: "交付",
			PlannedStart: "2024-05-06", PlannedEnd: "2026-11-30", Address: "北京市大兴区"},
	}
	out := map[string]int64{}
	for i := range list {
		list[i].CreatedAt = now
		id, err := s.St.CreateProject(&list[i])
		if err != nil {
			return nil, err
		}
		out[list[i].Code] = id
	}
	// 项目总授权
	if pm, err := s.St.UserByUsername("pm01"); err == nil {
		_ = s.St.SetUserProjects(pm.ID, []int64{out["SH-JAF"], out["SH-BJYH"]})
	}
	if hz, err := s.St.UserByUsername("hzplan"); err == nil {
		_ = s.St.SetUserProjects(hz.ID, []int64{out["HZ-YQL"], out["HZ-WLSQ"]})
	}
	return out, nil
}

// stdNodeSeed 种子节点定义。
type stdNodeSeed struct {
	Code, Name, Parent string
	Days               int
	Milestone          int
	Role               string
}

func (s *Service) seedTemplates() error {
	templates := []struct {
		name, businessType string
		nodes              []stdNodeSeed
		deps               [][2]string
	}{
		{
			name: "住宅标准工期（2026版）", businessType: "住宅",
			nodes: []stdNodeSeed{
				{"01", "项目立项", "", 30, 0, "项目总"},
				{"02", "规划方案报批", "01", 45, 0, "设计负责人"},
				{"03", "施工图设计", "02", 60, 0, "设计负责人"},
				{"04", "施工图审查", "03", 20, 0, "设计负责人"},
				{"05", "施工许可证办理", "04", 15, 0, "报建负责人"},
				{"06", "开工", "05", 0, 1, "项目总"},
				{"10", "土方开挖", "06", 25, 0, "工程负责人"},
				{"11", "基础施工", "10", 60, 0, "工程负责人"},
				{"12", "地下室结构", "11", 45, 0, "工程负责人"},
				{"13", "主体结构施工", "12", 180, 0, "工程负责人"},
				{"14", "结构封顶", "13", 0, 1, "项目总"},
				{"15", "二次结构", "14", 60, 0, "工程负责人"},
				{"16", "外立面装饰", "15", 90, 0, "工程负责人"},
				{"17", "室内精装修", "16", 120, 0, "精装负责人"},
				{"18", "机电安装", "16", 100, 0, "机电负责人"},
				{"20", "竣工验收", "18", 30, 0, "工程负责人"},
				{"21", "竣工备案", "20", 15, 0, "报建负责人"},
				{"22", "交付业主", "21", 0, 1, "项目总"},
			},
			deps: [][2]string{{"01", "02"}, {"02", "03"}, {"03", "04"}, {"04", "05"}, {"05", "06"},
				{"06", "10"}, {"10", "11"}, {"11", "12"}, {"12", "13"}, {"13", "14"}, {"14", "15"},
				{"15", "16"}, {"16", "17"}, {"16", "18"}, {"18", "20"}, {"20", "21"}, {"21", "22"}},
		},
		{
			name: "商业标准工期（2026版）", businessType: "商业",
			nodes: []stdNodeSeed{
				{"01", "项目立项", "", 30, 0, "项目总"},
				{"02", "规划方案报批", "01", 60, 0, "设计负责人"},
				{"03", "施工图设计", "02", 75, 0, "设计负责人"},
				{"04", "施工图审查", "03", 25, 0, "设计负责人"},
				{"05", "施工许可证办理", "04", 20, 0, "报建负责人"},
				{"06", "开工", "05", 0, 1, "项目总"},
				{"10", "土方与支护", "06", 45, 0, "工程负责人"},
				{"11", "基础与地下室", "10", 120, 0, "工程负责人"},
				{"12", "主体结构", "11", 210, 0, "工程负责人"},
				{"13", "结构封顶", "12", 0, 1, "项目总"},
				{"14", "幕墙工程", "13", 150, 0, "工程负责人"},
				{"15", "机电安装", "13", 180, 0, "机电负责人"},
				{"16", "精装修", "14", 150, 0, "精装负责人"},
				{"17", "招商准备", "13", 120, 0, "招商负责人"},
				{"18", "竣工验收", "16", 45, 0, "工程负责人"},
				{"19", "开业", "18", 0, 1, "项目总"},
			},
			deps: [][2]string{{"01", "02"}, {"02", "03"}, {"03", "04"}, {"04", "05"}, {"05", "06"},
				{"06", "10"}, {"10", "11"}, {"11", "12"}, {"12", "13"}, {"13", "14"}, {"13", "15"},
				{"14", "16"}, {"13", "17"}, {"16", "18"}, {"18", "19"}},
		},
	}
	now := Now()
	for _, t := range templates {
		tid, err := s.St.CreateTemplate(&domain.StdTemplate{
			Name: t.name, BusinessType: t.businessType, State: "published", Note: "系统预置",
		})
		if err != nil {
			return err
		}
		vid, err := s.St.InsertStdVersion(&domain.StdVersion{
			TemplateID: tid, VersionNo: 1, State: "published", PublishedAt: now, PublishedBy: "admin",
			ChangeNote: "初始发布",
		})
		if err != nil {
			return err
		}
		nodes := make([]domain.StdNode, 0, len(t.nodes))
		for i, n := range t.nodes {
			nodes = append(nodes, domain.StdNode{
				VersionID: vid, ParentCode: n.Parent, Code: n.Code, Name: n.Name, WBS: n.Code,
				IsMilestone: n.Milestone, DurationDays: n.Days, DutyRole: n.Role, Sort: i + 1,
			})
		}
		deps := make([]domain.Dep, 0, len(t.deps))
		for _, d := range t.deps {
			deps = append(deps, domain.Dep{VersionID: vid, PredCode: d[0], SuccCode: d[1],
				DepType: "FS", Strength: "strong"})
		}
		if err := s.St.ReplaceStdContent(vid, nodes, deps); err != nil {
			return err
		}
		if err := s.St.SetTemplateCurrentVersion(tid, vid); err != nil {
			return err
		}
	}
	return nil
}

// seedPlans 为在建项目生成计划，并模拟实际进度。
func (s *Service) seedPlans(projects map[string]int64) error {
	templates, err := s.St.ListTemplates()
	if err != nil {
		return err
	}
	pick := func(businessType string) (store.TemplateRow, bool) {
		for _, t := range templates {
			if t.BusinessType == businessType && t.CurrentVersionID > 0 {
				return t, true
			}
		}
		if len(templates) > 0 {
			return templates[0], true
		}
		return store.TemplateRow{}, false
	}
	type planSeed struct {
		code       string
		business   string
		progresses map[string]float64 // code -> actual progress，模拟在建项目
		finishes   map[string]string
	}
	seeds := []planSeed{
		{"SH-JAF", "住宅", map[string]float64{"01": 100, "02": 100, "03": 100, "04": 100, "05": 100,
			"06": 100, "10": 100, "11": 100, "12": 100, "13": 60, "14": 0, "15": 30, "16": 0},
			map[string]string{"01": "2026-03-30", "02": "2026-05-15", "03": "2026-07-20", "04": "2026-08-10",
				"05": "2026-08-28", "06": "2026-09-01", "10": "2026-09-30", "11": "2026-12-01",
				"12": "2027-01-20"}},
		{"SH-BJYH", "商业", map[string]float64{"01": 100, "02": 100, "03": 100, "04": 80, "06": 0},
			map[string]string{"01": "2026-06-28", "02": "2026-08-30", "03": "2026-11-15"}},
		{"HZ-WLSQ", "住宅", map[string]float64{"01": 100, "02": 100, "03": 100, "04": 100, "05": 100,
			"06": 100, "10": 100, "11": 100, "12": 70},
			map[string]string{"01": "2026-01-30", "02": "2026-03-15", "03": "2026-05-20", "04": "2026-06-10",
				"05": "2026-06-30", "06": "2026-07-05", "10": "2026-08-01", "11": "2026-09-30"}},
		{"BJ-WJZX", "商业", map[string]float64{"01": 100, "02": 100, "03": 100, "04": 100, "05": 100,
			"06": 100, "10": 100, "11": 100, "12": 100, "13": 100, "14": 40},
			map[string]string{"01": "2025-09-30", "02": "2025-11-30", "03": "2026-02-15", "04": "2026-03-10",
				"05": "2026-03-30", "06": "2026-04-05", "10": "2026-05-20", "11": "2026-08-30",
				"12": "2027-01-15", "13": "2027-03-01"}},
	}
	for _, sd := range seeds {
		pid, ok := projects[sd.code]
		if !ok {
			continue
		}
		t, ok := pick(sd.business)
		if !ok || t.CurrentVersionID == 0 {
			continue
		}
		stdVid := t.CurrentVersionID
		planID, err := s.St.CreatePlan(&domain.Plan{ProjectID: pid, Name: "", State: "draft", CalendarID: 1})
		if err != nil {
			return err
		}
		proj, _ := s.St.ProjectByID(pid)
		_ = s.St.UpdatePlanHeader(planID, proj.Name+"-总控计划", 1)
		vid, err := s.St.InsertPlanVersion(&domain.PlanVersion{
			PlanID: planID, VersionNo: 1, Kind: "baseline", State: "approved", SourceStdVersionID: stdVid,
			CreatedBy: "admin", ChangeReason: "演示数据初始化",
		})
		if err != nil {
			return err
		}
		_ = s.St.SetPlanCurrentVersion(planID, vid)
		_ = s.St.SetPlanBaseline(planID, vid)
		_ = s.St.SetPlanState(planID, "baselined")
		_ = s.St.SetPlanVersionState(vid, "approved", Now())
		if err := s.GenerateFromTemplate(planID, vid, stdVid); err != nil {
			return err
		}
		// 模拟实际进度
		for code, p := range sd.progresses {
			as := ""
			if f, ok := sd.finishes[code]; ok {
				as = f
			}
			_ = s.St.UpdatePlanItemActual(vid, code, as, "", p)
		}
	}
	_ = time.Now
	return nil
}

// seedReleases 发版记录。
func (s *Service) seedReleases() error {
	_, err := s.St.InsertRelease("1.0.0", "计划管理 1.0 首次发布",
		"标准工期版本化管理；项目计划引用模板生成、导入导出；强/弱依赖自动推算与关键路径；项目计划看板。", "admin")
	return err
}

package service

import (
	"bytes"
	"errors"
	"fmt"
	"strings"
	"time"

	"planmaster/internal/cpm"
	"planmaster/internal/domain"
	"planmaster/internal/store"
	"planmaster/internal/xlsxio"
)

// ItemView 计划节点 + 推算结果 + 亮灯。
type ItemView struct {
	domain.PlanItem
	ES        string `json:"es"`
	EF        string `json:"ef"`
	LS        string `json:"ls"`
	LF        string `json:"lf"`
	FloatDays int    `json:"float_days"`
	Critical  bool   `json:"critical"`
	Light     string `json:"light"`      // green/yellow/red/gray
	LightText string `json:"light_text"` // 中文
	Overdue   int    `json:"overdue_days"`
}

// DepView 前端甘特用的依赖连线。
type DepView struct {
	PredCode string `json:"pred_code"`
	SuccCode string `json:"succ_code"`
	DepType  string `json:"dep_type"`
	LagDays  int    `json:"lag_days"`
	Strength string `json:"strength"`
}

// PlanDetail 计划详情。
type PlanDetail struct {
	Plan          *store.PlanRow       `json:"plan"`
	Project       *store.ProjectRow    `json:"project"`
	Versions      []domain.PlanVersion `json:"versions"`
	Version       *domain.PlanVersion  `json:"version"`
	Baseline      *domain.PlanVersion  `json:"baseline"`
	Items         []ItemView           `json:"items"`
	Deps          []DepView            `json:"deps"`
	ProjectStart  string               `json:"project_start"`
	ProjectFinish string               `json:"project_finish"`
	Critical      []int64              `json:"critical"`
	Conflicts     []cpm.Conflict       `json:"conflicts"`
	Warnings      []string             `json:"warnings"`
	Editable      bool                 `json:"editable"`
	Flow          *store.FlowRow       `json:"flow,omitempty"`
}

// ListPlans 计划列表（按数据范围）。
func (s *Service) ListPlans(p *Principal, projectID int64) ([]store.PlanRow, error) {
	return s.St.ListPlans(p.All, p.OrgIDs, projectID)
}

// CreatePlan 创建计划并从模板生成首版：plan + version(draft) + items。
func (s *Service) CreatePlan(p *Principal, projectID, stdVersionID, calendarID int64, name, by string) (int64, error) {
	proj, err := s.St.ProjectByID(projectID)
	if err != nil {
		return 0, ErrNotFound
	}
	if !s.CanSeeProject(p, proj) {
		return 0, ErrForbidden
	}
	existing, _ := s.St.PlansByProject(projectID)
	if len(existing) > 0 {
		return 0, Invalid("该项目已有总控计划，请直接编辑或新增版本")
	}
	if calendarID <= 0 {
		calendarID = 1
	}
	if strings.TrimSpace(name) == "" {
		name = proj.Name + "-总控计划"
	}
	planID, err := s.St.CreatePlan(&domain.Plan{
		ProjectID: projectID, Name: name, State: "draft", CalendarID: calendarID,
	})
	if err != nil {
		return 0, err
	}
	vid, err := s.St.InsertPlanVersion(&domain.PlanVersion{
		PlanID: planID, VersionNo: 1, Kind: "draft", State: "draft",
		SourceStdVersionID: stdVersionID, CreatedBy: by, ChangeReason: "创建计划",
	})
	if err != nil {
		return 0, err
	}
	if err := s.St.SetPlanCurrentVersion(planID, vid); err != nil {
		return 0, err
	}
	if err := s.St.SetPlanBasedOn(planID, vid); err != nil {
		return 0, err
	}
	if stdVersionID > 0 {
		if err := s.GenerateFromTemplate(planID, vid, stdVersionID); err != nil {
			return 0, err
		}
	}
	return planID, nil
}

// GenerateFromTemplate 用标准工期模板内容覆盖草稿版本。
func (s *Service) GenerateFromTemplate(planID, vid, stdVersionID int64) error {
	nodes, err := s.St.StdNodesByVersion(stdVersionID)
	if err != nil {
		return err
	}
	if len(nodes) == 0 {
		return Invalid("该模板版本没有节点，无法生成计划")
	}
	deps, err := s.St.StdDepsByVersion(stdVersionID)
	if err != nil {
		return err
	}
	// 先清空，保留负责人/实际进度等已有信息
	old, _ := s.St.PlanItems(vid)
	keep := map[string]domain.PlanItem{}
	for _, it := range old {
		keep[it.Code] = it
	}
	items := make([]domain.PlanItem, 0, len(nodes))
	for i, n := range nodes {
		it := domain.PlanItem{
			VersionID: vid, ParentCode: n.ParentCode, Code: n.Code, Name: n.Name, WBS: n.WBS,
			IsMilestone: n.IsMilestone, DurationDays: n.DurationDays, DutyRole: n.DutyRole,
			SourceStdCode: n.Code, Sort: n.Sort,
		}
		if it.Sort == 0 {
			it.Sort = i + 1
		}
		if prev, ok := keep[n.Code]; ok {
			it.Owner = prev.Owner
			it.ActualStart = prev.ActualStart
			it.ActualFinish = prev.ActualFinish
			it.ActualProgress = prev.ActualProgress
			it.ConstraintStart = prev.ConstraintStart
		}
		items = append(items, it)
	}
	planDeps := make([]domain.Dep, 0, len(deps))
	for _, d := range deps {
		planDeps = append(planDeps, domain.Dep{
			VersionID: vid, PredCode: d.PredCode, SuccCode: d.SuccCode,
			DepType: d.DepType, LagDays: d.LagDays, Strength: d.Strength,
		})
	}
	if _, err := s.computeAndStore(planID, vid, items, planDeps); err != nil {
		return err
	}
	return nil
}

// computeAndStore 调用 CPM 并把结果写成开始/完成日期后落库。
func (s *Service) computeAndStore(planID, vid int64, items []domain.PlanItem, deps []domain.Dep) (cpm.Result, error) {
	plan, err := s.St.PlanByID(planID)
	if err != nil {
		return cpm.Result{}, err
	}
	proj, err := s.St.ProjectByID(plan.ProjectID)
	if err != nil {
		return cpm.Result{}, err
	}
	cal, err := s.loadCalendar(plan.CalendarID)
	if err != nil {
		return cpm.Result{}, err
	}
	start := proj.PlannedStart
	if start == "" {
		start = time.Now().Format(DateLayout)
	}
	cItems := make([]cpm.Item, 0, len(items))
	idOf := make(map[string]int64, len(items))
	for i, it := range items {
		id := int64(i + 1)
		idOf[it.Code] = id
		cItems = append(cItems, cpm.Item{
			ID: id, Code: it.Code, Name: it.Name, DurationDays: it.DurationDays,
			IsMilestone: it.IsMilestone == 1, ConstraintStart: it.ConstraintStart,
		})
	}
	cDeps := make([]cpm.Dep, 0, len(deps))
	for _, d := range deps {
		pred, okP := idOf[d.PredCode]
		succ, okS := idOf[d.SuccCode]
		if !okP || !okS {
			continue
		}
		st := cpm.Strength(d.Strength)
		if st == "" {
			st = cpm.Strong
		}
		cDeps = append(cDeps, cpm.Dep{Pred: pred, Succ: succ, Type: cpm.DepType(d.DepType),
			LagDays: d.LagDays, Strength: st})
	}
	res, err := cpm.Compute(cItems, cDeps, cal, start)
	if err != nil {
		if errors.Is(err, cpm.ErrCycle) {
			return res, Invalid(fmt.Sprintf("依赖存在循环：%v", res.Cycle))
		}
		return res, err
	}
	for i := range items {
		if c, ok := res.Items[int64(i+1)]; ok {
			items[i].StartDate = c.ES
			items[i].FinishDate = c.EF
		}
	}
	if err := s.St.ReplacePlanContent(vid, items, deps); err != nil {
		return res, err
	}
	return res, nil
}

// loadCalendar 读日历并转换。
func (s *Service) loadCalendar(id int64) (cpm.Calendar, error) {
	c, err := s.St.CalendarByID(id)
	if err != nil {
		c = &domain.Calendar{ID: 1, Workdays: "1,1,1,1,1,1,0"}
	}
	return cpm.Calendar{Workdays: store.ParseWorkdays(c.Workdays), Holidays: store.ParseHolidays(c.Holidays)}, nil
}

// PlanDetailOf 读取计划详情；versionID=0 时取生效版本。
func (s *Service) PlanDetailOf(p *Principal, planID, versionID int64) (*PlanDetail, error) {
	plan, err := s.St.PlanByID(planID)
	if err != nil {
		return nil, ErrNotFound
	}
	proj, err := s.St.ProjectByID(plan.ProjectID)
	if err != nil {
		return nil, ErrNotFound
	}
	if !s.CanSeeProject(p, proj) {
		return nil, ErrForbidden
	}
	versions, err := s.St.VersionsByPlan(planID)
	if err != nil {
		return nil, err
	}
	if len(versions) == 0 {
		return &PlanDetail{Plan: plan, Project: proj, Versions: versions,
			Items: []ItemView{}, Deps: []DepView{}}, nil
	}
	use := &versions[0]
	if versionID > 0 {
		for i := range versions {
			if versions[i].ID == versionID {
				use = &versions[i]
				break
			}
		}
	} else {
		if eff, err := s.St.EffectiveVersion(planID); err == nil {
			use = eff
		}
	}
	items, err := s.St.PlanItems(use.ID)
	if err != nil {
		return nil, err
	}
	deps, err := s.St.PlanDeps(use.ID)
	if err != nil {
		return nil, err
	}
	d := &PlanDetail{Plan: plan, Project: proj, Versions: versions, Version: use,
		ProjectStart: proj.PlannedStart, Editable: use.State == "draft"}
	if plan.BaselineVersionID > 0 {
		if bl, err := s.St.PlanVersionByID(plan.BaselineVersionID); err == nil {
			d.Baseline = bl
		}
	}
	for _, dp := range deps {
		st := dp.Strength
		if st == "" {
			st = "strong"
		}
		d.Deps = append(d.Deps, DepView{PredCode: dp.PredCode, SuccCode: dp.SuccCode,
			DepType: dp.DepType, LagDays: dp.LagDays, Strength: st})
	}
	if err := s.fillComputed(d, planID, use.ID, items); err != nil {
		return nil, err
	}
	if fl, err := s.St.ActiveFlowByVersion(use.ID); err == nil {
		d.Flow = fl
	}
	return d, nil
}

// fillComputed 读出后重算一次用于展示（与落库一致）。
func (s *Service) fillComputed(d *PlanDetail, planID, vid int64, items []domain.PlanItem) error {
	cal, err := s.loadCalendar(d.Plan.CalendarID)
	if err != nil {
		return err
	}
	start := d.ProjectStart
	if start == "" && len(items) > 0 && items[0].StartDate != "" {
		start = items[0].StartDate
	}
	if start == "" {
		start = time.Now().Format(DateLayout)
	}
	cItems := make([]cpm.Item, 0, len(items))
	idOf := make(map[string]int64, len(items))
	for i, it := range items {
		id := int64(i + 1)
		idOf[it.Code] = id
		cItems = append(cItems, cpm.Item{ID: id, Code: it.Code, Name: it.Name,
			DurationDays: it.DurationDays, IsMilestone: it.IsMilestone == 1, ConstraintStart: it.ConstraintStart})
	}
	cDeps := make([]cpm.Dep, 0, len(d.Deps))
	for _, dp := range d.Deps {
		pred, okP := idOf[dp.PredCode]
		succ, okS := idOf[dp.SuccCode]
		if !okP || !okS {
			continue
		}
		st := cpm.Strength(dp.Strength)
		if st == "" {
			st = cpm.Strong
		}
		cDeps = append(cDeps, cpm.Dep{Pred: pred, Succ: succ, Type: cpm.DepType(dp.DepType),
			LagDays: dp.LagDays, Strength: st})
	}
	res, err := cpm.Compute(cItems, cDeps, cal, start)
	if err != nil && !errors.Is(err, cpm.ErrCycle) {
		return err
	}
	today := Today()
	for i := range items {
		v := ItemView{PlanItem: items[i]}
		if c, ok := res.Items[int64(i+1)]; ok {
			v.ES, v.EF, v.LS, v.LF = c.ES, c.EF, c.LS, c.LF
			v.FloatDays, v.Critical = c.FloatDays, c.IsCritical
		}
		v.Light, v.LightText, v.Overdue = computeLight(items[i], v.ES, v.EF, today)
		d.Items = append(d.Items, v)
	}
	d.ProjectStart, d.ProjectFinish = res.ProjectStart, res.ProjectFinish
	d.Critical = res.Critical
	d.Conflicts = res.Conflicts
	d.Warnings = res.Warnings
	return nil
}

// computeLight 亮灯规则：已完成为绿；未开工为灰；落后天数决定黄/红。
func computeLight(it domain.PlanItem, es, ef string, today time.Time) (string, string, int) {
	if it.ActualFinish != "" {
		return "green", "已完成", 0
	}
	start, okS := parseDateLoose(es)
	if okS && start.After(today) && it.ActualStart == "" {
		return "gray", "未开工", 0
	}
	// 计划进度（按日期线性推算）
	planned := 0.0
	finish, okF := parseDateLoose(ef)
	if okS && okF && finish.After(start) {
		if today.After(finish) {
			planned = 100
		} else if today.After(start) {
			planned = float64(today.Sub(start).Hours()) / float64(finish.Sub(start).Hours()) * 100
		}
	}
	planned = Clamp(planned, 0, 100)
	behind := planned - it.ActualProgress
	overdue := 0
	if okF && today.After(finish) {
		days := int(today.Sub(finish).Hours()/24) + 1
		if days > 0 {
			overdue = days
		}
	}
	switch {
	case behind > 20 || (overdue > 0 && it.ActualProgress < 100):
		return "red", "预警", overdue
	case behind > 5:
		return "yellow", "关注", overdue
	default:
		return "green", "正常", overdue
	}
}

func parseDateLoose(s string) (time.Time, bool) {
	t, ok, err := ParseDate(s)
	if err != nil {
		return time.Time{}, false
	}
	return t, ok
}

// SavePlanContent 保存草稿节点与依赖并重算日期。
func (s *Service) SavePlanContent(planID, vid int64, items []domain.PlanItem, deps []domain.Dep) error {
	if _, err := s.St.PlanByID(planID); err != nil {
		return ErrNotFound
	}
	v, err := s.St.PlanVersionByID(vid)
	if err != nil || v.PlanID != planID {
		return ErrNotFound
	}
	if v.State != "draft" {
		return Invalid("只有草稿版本可以编辑")
	}
	if len(items) == 0 {
		return Invalid("至少需要一个节点")
	}
	codes := map[string]bool{}
	for i := range items {
		items[i].VersionID = vid
		if strings.TrimSpace(items[i].Code) == "" {
			return Invalid(fmt.Sprintf("第 %d 个节点缺少编码", i+1))
		}
		if strings.TrimSpace(items[i].Name) == "" {
			return Invalid("节点 " + items[i].Code + " 缺少名称")
		}
		if codes[items[i].Code] {
			return Invalid("节点编码重复：" + items[i].Code)
		}
		codes[items[i].Code] = true
		if items[i].Sort == 0 {
			items[i].Sort = i + 1
		}
	}
	for i := range deps {
		deps[i].VersionID = vid
		if !codes[deps[i].PredCode] || !codes[deps[i].SuccCode] {
			return Invalid("依赖引用了不存在的节点")
		}
		if deps[i].Strength == "" {
			deps[i].Strength = "strong"
		}
	}
	_, err = s.computeAndStore(planID, vid, items, deps)
	return err
}

// UpdateItemActual 填报实际开始/完成/进度。
func (s *Service) UpdateItemActual(p *Principal, planID, vid int64, code, actualStart, actualFinish string, progress float64) error {
	plan, err := s.St.PlanByID(planID)
	if err != nil {
		return ErrNotFound
	}
	proj, err := s.St.ProjectByID(plan.ProjectID)
	if err != nil {
		return ErrNotFound
	}
	if !s.CanSeeProject(p, proj) {
		return ErrForbidden
	}
	items, err := s.St.PlanItems(vid)
	if err != nil {
		return err
	}
	found := false
	for _, it := range items {
		if it.Code == code {
			found = true
			break
		}
	}
	if !found {
		return Invalid("节点不存在")
	}
	return s.St.UpdatePlanItemActual(vid, code, actualStart, actualFinish, Clamp(progress, 0, 100))
}

// ExportPlan 导出计划 Excel。
func (s *Service) ExportPlan(vid int64) ([]byte, string, error) {
	v, err := s.St.PlanVersionByID(vid)
	if err != nil {
		return nil, "", ErrNotFound
	}
	items, err := s.St.PlanItems(vid)
	if err != nil {
		return nil, "", err
	}
	deps, err := s.St.PlanDeps(vid)
	if err != nil {
		return nil, "", err
	}
	_ = deps
	buf := &bytes.Buffer{}
	if err := xlsxio.ExportPlan(buf, PlanRowsFromItems(items)); err != nil {
		return nil, "", err
	}
	return buf.Bytes(), fmt.Sprintf("计划_版本%d.xlsx", v.VersionNo), nil
}

// ImportPlanFile 导入计划 Excel 到草稿。
func (s *Service) ImportPlanFile(planID, vid int64, r []byte) ([]xlsxio.RowError, error) {
	v, err := s.St.PlanVersionByID(vid)
	if err != nil || v.PlanID != planID {
		return nil, ErrNotFound
	}
	if v.State != "draft" {
		return nil, Invalid("只有草稿版本可以导入")
	}
	rows, errs, err := xlsxio.ImportPlan(bytes.NewReader(r))
	if err != nil {
		return nil, err
	}
	if len(errs) > 0 {
		return errs, nil
	}
	items := PlanFromRows(rows)
	// 依赖关系不随 Excel 变化：沿用当前草稿的依赖，剔除已不存在的节点。
	oldDeps, _ := s.St.PlanDeps(vid)
	codes := map[string]bool{}
	for _, it := range items {
		codes[it.Code] = true
	}
	deps := make([]domain.Dep, 0, len(oldDeps))
	for _, d := range oldDeps {
		if codes[d.PredCode] && codes[d.SuccCode] {
			d.VersionID = vid
			deps = append(deps, d)
		}
	}
	if err := s.SavePlanContent(planID, vid, items, deps); err != nil {
		return nil, err
	}
	return nil, nil
}

// NewPlanVersion 新增版本：来源可为基准/指定版本，供调整使用。
func (s *Service) NewPlanVersion(planID, fromVersionID int64, kind, reason, category, by string) (int64, error) {
	plan, err := s.St.PlanByID(planID)
	if err != nil {
		return 0, ErrNotFound
	}
	var src *domain.PlanVersion
	if fromVersionID > 0 {
		if v, err := s.St.PlanVersionByID(fromVersionID); err == nil && v.PlanID == planID {
			src = v
		}
	}
	if src == nil {
		if plan.BaselineVersionID > 0 {
			if v, err := s.St.PlanVersionByID(plan.BaselineVersionID); err == nil {
				src = v
			}
		}
	}
	if src == nil {
		if v, err := s.St.EffectiveVersion(planID); err == nil {
			src = v
		}
	}
	no, err := s.St.NextPlanVersionNo(planID)
	if err != nil {
		return 0, err
	}
	if kind == "" {
		kind = "draft"
	}
	pv := &domain.PlanVersion{PlanID: planID, VersionNo: no, Kind: kind, State: "draft",
		CreatedBy: by, ChangeReason: reason, ChangeCategory: category}
	if src != nil {
		pv.SourceStdVersionID = src.SourceStdVersionID
	}
	vid, err := s.St.InsertPlanVersion(pv)
	if err != nil {
		return 0, err
	}
	if src != nil {
		if err := s.St.CopyPlanContent(src.ID, vid); err != nil {
			return 0, err
		}
	}
	if err := s.St.SetPlanCurrentVersion(planID, vid); err != nil {
		return 0, err
	}
	if kind == "adjustment" {
		if err := s.St.SetPlanState(planID, "adjusting"); err != nil {
			return 0, err
		}
	}
	return vid, nil
}

// SetPlanBaseline 审批通过后锁定基准。
func (s *Service) SetPlanBaseline(planID, vid int64) error {
	v, err := s.St.PlanVersionByID(vid)
	if err != nil || v.PlanID != planID {
		return ErrNotFound
	}
	if v.State != "approved" {
		return Invalid("只有已审批通过的版本才能设为基准")
	}
	if err := s.St.SetPlanBaseline(planID, vid); err != nil {
		return err
	}
	return s.St.SetPlanState(planID, "baselined")
}

// CompareRow 版本对比行。
type CompareRow struct {
	Code      string  `json:"code"`
	Name      string  `json:"name"`
	WBS       string  `json:"wbs"`
	State     string  `json:"state"` // same/added/removed/changed
	AStart    string  `json:"a_start"`
	AFinish   string  `json:"a_finish"`
	BStart    string  `json:"b_start"`
	BFinish   string  `json:"b_finish"`
	DeltaDays int     `json:"delta_days"`
	AProgress float64 `json:"a_progress"`
	BProgress float64 `json:"b_progress"`
}

// CompareVersions 两个版本节点对比。
func (s *Service) CompareVersions(planID, a, b int64) ([]CompareRow, error) {
	va, err := s.St.PlanVersionByID(a)
	if err != nil || va.PlanID != planID {
		return nil, ErrNotFound
	}
	vb, err := s.St.PlanVersionByID(b)
	if err != nil || vb.PlanID != planID {
		return nil, ErrNotFound
	}
	itemsA, err := s.St.PlanItems(a)
	if err != nil {
		return nil, err
	}
	itemsB, err := s.St.PlanItems(b)
	if err != nil {
		return nil, err
	}
	mapA, mapB := map[string]domain.PlanItem{}, map[string]domain.PlanItem{}
	order := []string{}
	for _, it := range itemsA {
		mapA[it.Code] = it
		order = append(order, it.Code)
	}
	for _, it := range itemsB {
		mapB[it.Code] = it
		if _, ok := mapA[it.Code]; !ok {
			order = append(order, it.Code)
		}
	}
	rows := make([]CompareRow, 0, len(order))
	for _, code := range order {
		a1, okA := mapA[code]
		b1, okB := mapB[code]
		r := CompareRow{Code: code}
		switch {
		case okA && okB:
			r.State = "same"
			if a1.Name != b1.Name {
				r.State = "changed"
			}
			r.Name, r.WBS = b1.Name, b1.WBS
			r.AStart, r.AFinish, r.AProgress = a1.StartDate, a1.FinishDate, a1.ActualProgress
			r.BStart, r.BFinish, r.BProgress = b1.StartDate, b1.FinishDate, b1.ActualProgress
			if fa, ok1 := parseDateLoose(a1.FinishDate); ok1 {
				if fb, ok2 := parseDateLoose(b1.FinishDate); ok2 {
					r.DeltaDays = int(fb.Sub(fa).Hours() / 24)
				}
			}
			if r.AStart != r.BStart || r.AFinish != r.BFinish {
				r.State = "changed"
			}
		case okA:
			r.State, r.Name, r.WBS = "removed", a1.Name, a1.WBS
			r.AStart, r.AFinish, r.AProgress = a1.StartDate, a1.FinishDate, a1.ActualProgress
		default:
			r.State, r.Name, r.WBS = "added", b1.Name, b1.WBS
			r.BStart, r.BFinish, r.BProgress = b1.StartDate, b1.FinishDate, b1.ActualProgress
		}
		rows = append(rows, r)
	}
	return rows, nil
}

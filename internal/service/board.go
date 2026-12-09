package service

import (
	"sort"

	"planmaster/internal/store"
)

// ProjectStat 项目计划看板行。
type ProjectStat struct {
	PlanID          int64   `json:"plan_id"`
	ProjectID       int64   `json:"project_id"`
	ProjectName     string  `json:"project_name"`
	ProjectCode     string  `json:"project_code"`
	OrgID           int64   `json:"org_id"`
	OrgName         string  `json:"org_name"`
	BusinessType    string  `json:"business_type"`
	PlanState       string  `json:"plan_state"`
	VersionNo       int     `json:"version_no"`
	VersionState    string  `json:"version_state"`
	VersionKind     string  `json:"version_kind"`
	ProjectStart    string  `json:"project_start"`
	ProjectFinish   string  `json:"project_finish"`
	Total           int     `json:"total"`
	Done            int     `json:"done"`
	Milestones      int     `json:"milestones"`
	MilestonesDone  int     `json:"milestones_done"`
	Red             int     `json:"red"`
	Yellow          int     `json:"yellow"`
	Green           int     `json:"green"`
	Gray            int     `json:"gray"`
	PlannedProgress float64 `json:"planned_progress"`
	ActualProgress  float64 `json:"actual_progress"`
	MaxOverdue      int     `json:"max_overdue"`
	Light           string  `json:"light"`
	UpdatedAt       string  `json:"updated_at"`
}

// NodeBoardRow 节点看板（跨项目拉通）。
type NodeBoardRow struct {
	ProjectID       int64   `json:"project_id"`
	ProjectName     string  `json:"project_name"`
	OrgName         string  `json:"org_name"`
	PlanID          int64   `json:"plan_id"`
	Code            string  `json:"code"`
	Name            string  `json:"name"`
	WBS             string  `json:"wbs"`
	IsMilestone     int     `json:"is_milestone"`
	ES              string  `json:"es"`
	EF              string  `json:"ef"`
	ActualStart     string  `json:"actual_start"`
	ActualFinish    string  `json:"actual_finish"`
	PlannedProgress float64 `json:"planned_progress"`
	ActualProgress  float64 `json:"actual_progress"`
	Light           string  `json:"light"`
	LightText       string  `json:"light_text"`
	OverdueDays     int     `json:"overdue_days"`
	DutyRole        string  `json:"duty_role"`
	Owner           string  `json:"owner"`
}

// StdStat 标准工期看板行。
type StdStat struct {
	TemplateID   int64   `json:"template_id"`
	Name         string  `json:"name"`
	BusinessType string  `json:"business_type"`
	State        string  `json:"state"`
	VersionNo    int     `json:"version_no"`
	NodeCount    int     `json:"node_count"`
	Milestones   int     `json:"milestones"`
	TotalDays    int     `json:"total_days"`
	UsedProjects int     `json:"used_projects"`
	AvgDeviation float64 `json:"avg_deviation"`
	PublishedAt  string  `json:"published_at"`
}

// OrgStat 城市公司看板行。
type OrgStat struct {
	OrgID        int64   `json:"org_id"`
	OrgName      string  `json:"org_name"`
	Level        int     `json:"level"`
	Projects     int     `json:"projects"`
	WithPlan     int     `json:"with_plan"`
	Coverage     float64 `json:"coverage"`
	TotalNodes   int     `json:"total_nodes"`
	DoneNodes    int     `json:"done_nodes"`
	AvgActual    float64 `json:"avg_actual"`
	AvgPlanned   float64 `json:"avg_planned"`
	RedNodes     int     `json:"red_nodes"`
	OverdueNodes int     `json:"overdue_nodes"`
	RiskProjects int     `json:"risk_projects"`
}

// boardData 一次取数，供四张看板复用。
type boardData struct {
	projects []store.ProjectRow
	stats    map[int64]*ProjectStat // by plan id
	items    map[int64][]ItemView   // by plan id（生效版本）
	codeName map[string]string
	plans    []store.PlanRow
}

func (s *Service) loadBoardData(p *Principal) (*boardData, error) {
	projects, err := s.VisibleProjects(p)
	if err != nil {
		return nil, err
	}
	plans, err := s.St.ListPlans(p.All, p.OrgIDs, 0)
	if err != nil {
		return nil, err
	}
	if !p.All && len(p.OrgIDs) == 0 && len(p.ProjectIDs) > 0 {
		// 项目视角：按可见项目过滤计划
		allow := map[int64]bool{}
		for _, pr := range projects {
			allow[pr.ID] = true
		}
		filtered := plans[:0]
		for _, pl := range plans {
			if allow[pl.ProjectID] {
				filtered = append(filtered, pl)
			}
		}
		plans = filtered
	}
	d := &boardData{projects: projects, stats: map[int64]*ProjectStat{}, items: map[int64][]ItemView{},
		codeName: map[string]string{}, plans: plans}
	for i := range plans {
		pl := &plans[i]
		if pl.VersionNo == 0 {
			continue
		}
		detail, err := s.PlanDetailOf(p, pl.ID, pl.CurrentVersionID)
		if err != nil {
			continue
		}
		st := &ProjectStat{
			PlanID: pl.ID, ProjectID: pl.ProjectID, ProjectName: pl.ProjectName, ProjectCode: pl.ProjectCode,
			OrgID: pl.OrgID, OrgName: pl.OrgName, PlanState: pl.State, VersionNo: pl.VersionNo,
			VersionState: pl.VersionKind, ProjectStart: detail.ProjectStart, ProjectFinish: detail.ProjectFinish,
			Total: len(detail.Items), UpdatedAt: pl.UpdatedAt,
		}
		if pr, err := s.St.ProjectByID(pl.ProjectID); err == nil {
			st.BusinessType = pr.BusinessType
		}
		if detail.Version != nil {
			st.VersionNo = detail.Version.VersionNo
			st.VersionState = detail.Version.State
			st.VersionKind = detail.Version.Kind
		}
		var plannedSum, actualSum float64
		for _, it := range detail.Items {
			d.codeName[it.Code] = it.Name
			switch it.Light {
			case "red":
				st.Red++
			case "yellow":
				st.Yellow++
			case "green":
				st.Green++
			default:
				st.Gray++
			}
			if it.IsMilestone == 1 {
				st.Milestones++
				if it.ActualFinish != "" || it.ActualProgress >= 100 {
					st.MilestonesDone++
				}
			}
			if it.ActualProgress >= 100 || it.ActualFinish != "" {
				st.Done++
			}
			plannedSum += it.PlannedProgress
			actualSum += it.ActualProgress
			if it.Overdue > st.MaxOverdue {
				st.MaxOverdue = it.Overdue
			}
		}
		if st.Total > 0 {
			st.PlannedProgress = round1(plannedSum / float64(st.Total))
			st.ActualProgress = round1(actualSum / float64(st.Total))
		}
		switch {
		case st.Red > 0:
			st.Light = "red"
		case st.Yellow > 0:
			st.Light = "yellow"
		case st.Total == 0:
			st.Light = "gray"
		default:
			st.Light = "green"
		}
		d.stats[pl.ID] = st
		d.items[pl.ID] = detail.Items
	}
	return d, nil
}

func round1(v float64) float64 { return float64(int(v*10+0.5)) / 10 }

// ProjectBoard 项目计划看板。
func (s *Service) ProjectBoard(p *Principal) ([]ProjectStat, error) {
	d, err := s.loadBoardData(p)
	if err != nil {
		return nil, err
	}
	out := make([]ProjectStat, 0, len(d.stats))
	planByProject := map[int64]*store.PlanRow{}
	for i := range d.plans {
		planByProject[d.plans[i].ProjectID] = &d.plans[i]
	}
	for _, pr := range d.projects {
		if pl, ok := planByProject[pr.ID]; ok {
			if st, ok2 := d.stats[pl.ID]; ok2 {
				out = append(out, *st)
				continue
			}
		}
		out = append(out, ProjectStat{
			ProjectID: pr.ID, ProjectName: pr.Name, ProjectCode: pr.Code, OrgID: pr.OrgID, OrgName: pr.OrgName,
			BusinessType: pr.BusinessType, PlanState: "none", Light: "gray", ProjectStart: pr.PlannedStart,
		})
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Light != out[j].Light {
			return lightOrder(out[i].Light) < lightOrder(out[j].Light)
		}
		return out[i].ProjectID < out[j].ProjectID
	})
	return out, nil
}

func lightOrder(l string) int {
	switch l {
	case "red":
		return 0
	case "yellow":
		return 1
	case "gray":
		return 2
	default:
		return 3
	}
}

// NodeBoard 节点看板：跨项目里程碑与预警节点。
func (s *Service) NodeBoard(p *Principal, onlyMilestone bool, light string) ([]NodeBoardRow, error) {
	d, err := s.loadBoardData(p)
	if err != nil {
		return nil, err
	}
	out := []NodeBoardRow{}
	for _, pl := range d.plans {
		for _, it := range d.items[pl.ID] {
			if onlyMilestone && it.IsMilestone != 1 {
				continue
			}
			if light != "" && it.Light != light {
				continue
			}
			out = append(out, NodeBoardRow{
				ProjectID: pl.ProjectID, ProjectName: pl.ProjectName, OrgName: pl.OrgName, PlanID: pl.ID,
				Code: it.Code, Name: it.Name, WBS: it.WBS, IsMilestone: it.IsMilestone,
				ES: it.ES, EF: it.EF, ActualStart: it.ActualStart, ActualFinish: it.ActualFinish,
				PlannedProgress: it.PlannedProgress, ActualProgress: it.ActualProgress,
				Light: it.Light, LightText: it.LightText, OverdueDays: it.Overdue,
				DutyRole: it.DutyRole, Owner: it.Owner,
			})
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].EF != out[j].EF {
			return out[i].EF < out[j].EF
		}
		return out[i].ProjectID < out[j].ProjectID
	})
	return out, nil
}

// StdBoard 标准工期看板：应用频次 + 偏差率。
func (s *Service) StdBoard(p *Principal) ([]StdStat, error) {
	templates, err := s.St.ListTemplates()
	if err != nil {
		return nil, err
	}
	plans, err := s.St.ListPlans(p.All, p.OrgIDs, 0)
	if err != nil {
		return nil, err
	}
	out := make([]StdStat, 0, len(templates))
	for _, t := range templates {
		st := StdStat{TemplateID: t.ID, Name: t.Name, BusinessType: t.BusinessType, State: t.State,
			VersionNo: t.VersionNo, NodeCount: t.NodeCount, PublishedAt: t.PublishedAt}
		if t.CurrentVersionID > 0 {
			if nodes, err := s.St.StdNodesByVersion(t.CurrentVersionID); err == nil {
				stdSum := 0
				for _, n := range nodes {
					stdSum += n.DurationDays
					if n.IsMilestone == 1 {
						st.Milestones++
					}
				}
				st.TotalDays = stdSum
			}
		}
		projects := map[int64]bool{}
		devSum, devCnt := 0.0, 0
		for _, pl := range plans {
			d, err := s.PlanDetailOf(p, pl.ID, pl.CurrentVersionID)
			if err != nil || d.Version == nil || d.Version.SourceStdVersionID == 0 {
				continue
			}
			src, err := s.St.StdVersionByID(d.Version.SourceStdVersionID)
			if err != nil || src.TemplateID != t.ID {
				continue
			}
			projects[pl.ProjectID] = true
			stdSum := 0
			if nodes, err := s.St.StdNodesByVersion(src.ID); err == nil {
				for _, n := range nodes {
					stdSum += n.DurationDays
				}
			}
			planSum := 0
			for _, it := range d.Items {
				planSum += it.DurationDays
			}
			if stdSum > 0 && planSum > 0 {
				devSum += (float64(planSum) - float64(stdSum)) / float64(stdSum) * 100
				devCnt++
			}
		}
		st.UsedProjects = len(projects)
		if devCnt > 0 {
			st.AvgDeviation = round1(devSum / float64(devCnt))
		}
		out = append(out, st)
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].UsedProjects > out[j].UsedProjects })
	return out, nil
}

// OrgBoard 城市公司看板：达成率 / 延期预警 / 覆盖。
func (s *Service) OrgBoard(p *Principal) ([]OrgStat, error) {
	orgs, err := s.St.ListOrgs()
	if err != nil {
		return nil, err
	}
	d, err := s.loadBoardData(p)
	if err != nil {
		return nil, err
	}
	byOrg := map[int64]*OrgStat{}
	for _, o := range orgs {
		if o.Level < 2 {
			continue
		}
		byOrg[o.ID] = &OrgStat{OrgID: o.ID, OrgName: o.Name, Level: o.Level}
	}
	for _, pr := range d.projects {
		if st, ok := byOrg[pr.OrgID]; ok {
			st.Projects++
		}
	}
	for _, st := range d.stats {
		o, ok := byOrg[st.OrgID]
		if !ok {
			continue
		}
		o.WithPlan++
		o.TotalNodes += st.Total
		o.DoneNodes += st.Done
		o.RedNodes += st.Red
		o.OverdueNodes += st.MaxOverdue
		if st.Light == "red" {
			o.RiskProjects++
		}
		o.AvgActual += st.ActualProgress
		o.AvgPlanned += st.PlannedProgress
	}
	out := make([]OrgStat, 0, len(byOrg))
	for _, o := range byOrg {
		if o.WithPlan > 0 {
			o.AvgActual = round1(o.AvgActual / float64(o.WithPlan))
			o.AvgPlanned = round1(o.AvgPlanned / float64(o.WithPlan))
		}
		if o.Projects > 0 {
			o.Coverage = round1(float64(o.WithPlan) / float64(o.Projects) * 100)
		}
		out = append(out, *o)
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Level != out[j].Level {
			return out[i].Level < out[j].Level
		}
		return out[i].OrgID < out[j].OrgID
	})
	return out, nil
}

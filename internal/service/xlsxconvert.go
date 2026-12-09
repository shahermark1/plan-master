package service

import (
	"sort"

	"planmaster/internal/domain"
	"planmaster/internal/xlsxio"
)

// isMS 把库内 0/1 标记转成 Excel 布尔。
func isMS(v int) bool { return v == 1 }

// msInt 把 Excel 布尔转成库内 0/1 标记。
func msInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

// StdRowsFromNodes 把库内节点+依赖转成 Excel 行模型。
func StdRowsFromNodes(nodes []domain.StdNode, deps []domain.Dep) []xlsxio.StdRow {
	byPred := map[string][]domain.Dep{}
	for _, d := range deps {
		byPred[d.SuccCode] = append(byPred[d.SuccCode], d)
	}
	rows := make([]xlsxio.StdRow, 0, len(nodes))
	for _, n := range nodes {
		r := xlsxio.StdRow{
			Code: n.Code, Name: n.Name, ParentCode: n.ParentCode, WBS: n.WBS,
			IsMilestone: isMS(n.IsMilestone), DurationDays: n.DurationDays, DutyRole: n.DutyRole, Sort: n.Sort,
		}
		if ds := byPred[n.Code]; len(ds) > 0 {
			parts := make([]string, 0, len(ds))
			for _, d := range ds {
				parts = append(parts, d.PredCode)
			}
			r.PredCodes = parts
			r.DepType = ds[0].DepType
			r.LagDays = ds[0].LagDays
			r.Strength = ds[0].Strength
		}
		rows = append(rows, r)
	}
	sort.SliceStable(rows, func(i, j int) bool {
		if rows[i].ParentCode != rows[j].ParentCode {
			return rows[i].ParentCode < rows[j].ParentCode
		}
		if rows[i].Sort != rows[j].Sort {
			return rows[i].Sort < rows[j].Sort
		}
		return rows[i].Code < rows[j].Code
	})
	return rows
}

// StdFromRows 把 Excel 行模型转成库内模型。
func StdFromRows(rows []xlsxio.StdRow) ([]domain.StdNode, []domain.Dep) {
	nodes := make([]domain.StdNode, 0, len(rows))
	deps := make([]domain.Dep, 0)
	seen := map[string]bool{}
	for i, r := range rows {
		sortNo := r.Sort
		if sortNo == 0 {
			sortNo = i + 1
		}
		nodes = append(nodes, domain.StdNode{
			Code: r.Code, Name: r.Name, ParentCode: r.ParentCode, WBS: r.WBS,
			IsMilestone: msInt(r.IsMilestone), DurationDays: r.DurationDays, DutyRole: r.DutyRole, Sort: sortNo,
		})
		for _, pred := range r.PredCodes {
			if pred == "" {
				continue
			}
			key := pred + "|" + r.Code + "|" + r.DepType
			if seen[key] {
				continue
			}
			seen[key] = true
			depType := r.DepType
			if depType == "" {
				depType = "FS"
			}
			strength := r.Strength
			if strength == "" {
				strength = "strong"
			}
			deps = append(deps, domain.Dep{
				PredCode: pred, SuccCode: r.Code, DepType: depType, LagDays: r.LagDays, Strength: strength,
			})
		}
	}
	return nodes, deps
}

// PlanRowsFromItems 计划节点转 Excel 行（依赖关系在系统内维护，不随计划表导出）。
func PlanRowsFromItems(items []domain.PlanItem) []xlsxio.PlanRow {
	rows := make([]xlsxio.PlanRow, 0, len(items))
	for _, n := range items {
		rows = append(rows, xlsxio.PlanRow{
			Code: n.Code, Name: n.Name, WBS: n.WBS, IsMilestone: isMS(n.IsMilestone),
			DurationDays: n.DurationDays, StartDate: n.StartDate, FinishDate: n.FinishDate,
			DutyRole: n.DutyRole, Owner: n.Owner, PlannedPercent: n.PlannedProgress,
			ActualStart: n.ActualStart, ActualFinish: n.ActualFinish, ActualPercent: n.ActualProgress,
		})
	}
	return rows
}

// PlanFromRows 计划 Excel 行转库内模型；依赖由调用方沿用当前版本。
func PlanFromRows(rows []xlsxio.PlanRow) []domain.PlanItem {
	items := make([]domain.PlanItem, 0, len(rows))
	for i, r := range rows {
		items = append(items, domain.PlanItem{
			Code: r.Code, Name: r.Name, WBS: r.WBS, IsMilestone: msInt(r.IsMilestone),
			DurationDays: r.DurationDays, StartDate: r.StartDate, FinishDate: r.FinishDate,
			DutyRole: r.DutyRole, Owner: r.Owner, PlannedProgress: Clamp(r.PlannedPercent, 0, 100),
			ActualStart: r.ActualStart, ActualFinish: r.ActualFinish,
			ActualProgress: Clamp(r.ActualPercent, 0, 100), Sort: i + 1,
		})
	}
	return items
}

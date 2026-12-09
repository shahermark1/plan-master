package service

import (
	"bytes"
	"fmt"
	"time"

	"planmaster/internal/xlsxio"
)

// ExportBoard 按看板类型导出 Excel，返回文件内容与文件名。
func (s *Service) ExportBoard(kind string, p *Principal) ([]byte, string, error) {
	var buf bytes.Buffer
	stamp := time.Now().Format("20060102")
	switch kind {
	case "project":
		rows, err := s.ProjectBoard(p)
		if err != nil {
			return nil, "", err
		}
		headers := []string{"项目编码", "项目名称", "城市公司", "业务类型", "计划状态", "版本号",
			"节点总数", "已完成", "里程碑", "里程碑完成", "红灯", "黄灯", "绿灯", "灰灯",
			"计划进度", "实际进度", "最大逾期天数", "亮灯", "计划开始", "计划完成"}
		data := make([][]string, 0, len(rows))
		for _, r := range rows {
			data = append(data, []string{
				r.ProjectCode, r.ProjectName, r.OrgName, r.BusinessType, r.PlanState, fmt.Sprint(r.VersionNo),
				fmt.Sprint(r.Total), fmt.Sprint(r.Done), fmt.Sprint(r.Milestones), fmt.Sprint(r.MilestonesDone),
				fmt.Sprint(r.Red), fmt.Sprint(r.Yellow), fmt.Sprint(r.Green), fmt.Sprint(r.Gray),
				pct(r.PlannedProgress), pct(r.ActualProgress), fmt.Sprint(r.MaxOverdue),
				lightLabel(r.Light), r.ProjectStart, r.ProjectFinish})
		}
		err = xlsxio.ExportSheet(&buf, "项目计划看板", headers, data)
		return buf.Bytes(), "项目计划看板_" + stamp + ".xlsx", err

	case "node":
		rows, err := s.NodeBoard(p, false, "")
		if err != nil {
			return nil, "", err
		}
		headers := []string{"项目名称", "城市公司", "节点编号", "节点名称", "WBS", "里程碑",
			"计划开始", "计划完成", "实际开始", "实际完成", "计划进度", "实际进度",
			"亮灯", "逾期天数", "责任部门", "负责人"}
		data := make([][]string, 0, len(rows))
		for _, r := range rows {
			data = append(data, []string{
				r.ProjectName, r.OrgName, r.Code, r.Name, r.WBS, msText(r.IsMilestone),
				r.ES, r.EF, r.ActualStart, r.ActualFinish,
				pct(r.PlannedProgress), pct(r.ActualProgress),
				r.LightText, fmt.Sprint(r.OverdueDays), r.DutyRole, r.Owner,
			})
		}
		err = xlsxio.ExportSheet(&buf, "节点看板", headers, data)
		return buf.Bytes(), "节点看板_" + stamp + ".xlsx", err

	case "std":
		rows, err := s.StdBoard(p)
		if err != nil {
			return nil, "", err
		}
		headers := []string{"标准名称", "业务类型", "状态", "版本号", "节点数", "里程碑数",
			"总工期(工作日)", "引用项目数", "平均偏差(天)", "发布时间"}
		data := make([][]string, 0, len(rows))
		for _, r := range rows {
			data = append(data, []string{
				r.Name, r.BusinessType, r.State, fmt.Sprint(r.VersionNo), fmt.Sprint(r.NodeCount),
				fmt.Sprint(r.Milestones), fmt.Sprint(r.TotalDays), fmt.Sprint(r.UsedProjects),
				fmt.Sprintf("%.1f", r.AvgDeviation), r.PublishedAt,
			})
		}
		err = xlsxio.ExportSheet(&buf, "标准工期看板", headers, data)
		return buf.Bytes(), "标准工期看板_" + stamp + ".xlsx", err

	case "org":
		rows, err := s.OrgBoard(p)
		if err != nil {
			return nil, "", err
		}
		headers := []string{"组织", "层级", "项目数", "有计划的", "计划覆盖率", "节点总数",
			"已完成节点", "实际进度", "计划进度", "红灯节点", "逾期节点", "风险项目"}
		data := make([][]string, 0, len(rows))
		for _, r := range rows {
			data = append(data, []string{
				r.OrgName, fmt.Sprint(r.Level), fmt.Sprint(r.Projects), fmt.Sprint(r.WithPlan),
				pct(r.Coverage), fmt.Sprint(r.TotalNodes), fmt.Sprint(r.DoneNodes),
				pct(r.AvgActual), pct(r.AvgPlanned), fmt.Sprint(r.RedNodes),
				fmt.Sprint(r.OverdueNodes), fmt.Sprint(r.RiskProjects),
			})
		}
		err = xlsxio.ExportSheet(&buf, "城市公司看板", headers, data)
		return buf.Bytes(), "城市公司看板_" + stamp + ".xlsx", err
	}
	return nil, "", Invalid("未知看板类型")
}

func pct(v float64) string { return fmt.Sprintf("%.0f%%", v) }

// lightLabel 亮灯英文码转中文。
func lightLabel(code string) string {
	switch code {
	case "green":
		return "绿灯"
	case "yellow":
		return "黄灯"
	case "red":
		return "红灯"
	case "gray":
		return "灰灯"
	}
	return ""
}

func msText(v int) string {
	if v == 1 {
		return "是"
	}
	return ""
}

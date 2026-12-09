// Package xlsxio 提供标准工期表、项目计划表的 Excel 导入/导出，以及通用的
// “表头 + 二维字符串” 单表写出能力（供看板、差异导出等复用）。
//
// 表格约定：第 1 行为中文表头，数据自第 2 行起；导入逐行报告问题（RowError），
// 不会因为个别行有问题而中断整张表，只有文件无法读取或表头不匹配时才返回整表 error。
//
// 导入时，rows 始终包含全部非空数据行的尽力解析结果（非法数字按 0 处理、非法枚举
// 保留空值、里程碑判断失败按否处理），errs 非空时由调用方决定是拒绝写入还是逐行提示。
package xlsxio

import "fmt"

const (
	// maxImportRows 是单次导入允许的最大数据行数（不含表头）。
	maxImportRows = 5000
	// minColWidth、maxColWidth 是导出时列宽自适应的下限与上限。
	minColWidth = 10
	maxColWidth = 40
)

// 表头列名统一在此定义，导出与导入共用，避免两边写字面量导致不一致。
const (
	colCode           = "节点编码"
	colName           = "节点名称"
	colParentCode     = "上级编码"
	colWBS            = "WBS"
	colMilestone      = "是否里程碑"
	colStdDuration    = "标准工期(工作日)"
	colDutyRole       = "责任角色"
	colSort           = "排序"
	colPredCodes      = "前置节点编码"
	colDepType        = "依赖类型"
	colLagDays        = "滞后天数"
	colStrength       = "依赖强度"
	colPlanDuration   = "工期(工作日)"
	colStartDate      = "开始日期"
	colFinishDate     = "完成日期"
	colOwner          = "负责人"
	colPlannedPercent = "计划进度%"
	colActualStart    = "实际开始"
	colActualFinish   = "实际完成"
	colActualPercent  = "实际进度%"
)

// 标准工期表的列序号，与 stdHeader 一一对应。
const (
	stdColCode = iota
	stdColName
	stdColParent
	stdColWBS
	stdColMilestone
	stdColDuration
	stdColDuty
	stdColSort
	stdColPreds
	stdColDepType
	stdColLag
	stdColStrength
)

// 项目计划表的列序号，与 planHeader 一一对应。
const (
	planColCode = iota
	planColName
	planColWBS
	planColMilestone
	planColDuration
	planColStart
	planColFinish
	planColDuty
	planColOwner
	planColPlanPct
	planColActualStart
	planColActualFinish
	planColActualPct
)

// stdHeader、planHeader 是两类模板的固定表头，顺序即列顺序。
var (
	stdHeader = []string{
		colCode, colName, colParentCode, colWBS, colMilestone, colStdDuration,
		colDutyRole, colSort, colPredCodes, colDepType, colLagDays, colStrength,
	}
	planHeader = []string{
		colCode, colName, colWBS, colMilestone, colPlanDuration,
		colStartDate, colFinishDate, colDutyRole, colOwner,
		colPlannedPercent, colActualStart, colActualFinish, colActualPercent,
	}
)

const (
	stdSheetName  = "标准工期"
	planSheetName = "项目计划"
)

// RowError 描述导入时的一条逐行问题。
type RowError struct {
	// Row 是从 1 开始的行号，包含表头行，因此第一条数据行的行号为 2。
	Row int
	// Column 是出错列的中文表头名。
	Column string
	// Msg 是面向用户的错误说明。
	Msg string
}

func (e RowError) Error() string {
	if e.Column == "" {
		return fmt.Sprintf("第 %d 行：%s", e.Row, e.Msg)
	}
	return fmt.Sprintf("第 %d 行 %s：%s", e.Row, e.Column, e.Msg)
}

// StdRow 是标准工期模板的一行。
type StdRow struct {
	Code         string
	Name         string
	ParentCode   string
	WBS          string
	IsMilestone  bool
	DurationDays int
	DutyRole     string
	Sort         int
	PredCodes    []string // 多个前置用逗号/顿号分隔
	DepType      string   // FS/SS/FF/SF，缺省 FS
	LagDays      int
	Strength     string // strong/weak，缺省 strong
}

// PlanRow 是项目计划模板的一行。日期字段统一为 "2006-01-02" 文本，空串表示未填写。
type PlanRow struct {
	Code           string
	Name           string
	WBS            string
	IsMilestone    bool
	DurationDays   int
	StartDate      string // "2006-01-02"，可空
	FinishDate     string // 可空
	DutyRole       string
	Owner          string
	PlannedPercent float64
	ActualStart    string
	ActualFinish   string
	ActualPercent  float64
}

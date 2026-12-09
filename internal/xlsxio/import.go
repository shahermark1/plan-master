package xlsxio

import (
	"fmt"
	"io"
	"sort"
	"strings"

	"github.com/xuri/excelize/v2"
)

const msgRequired = "不能为空"

// rowIssue 是解析过程中的中间错误，col 为列序号，用于保证同一行内按列顺序输出。
type rowIssue struct {
	row  int
	col  int
	name string
	msg  string
}

// ImportStd 读取标准工期表。errs 按行号升序、同行按列顺序返回；rows 包含全部非空数据行。
func ImportStd(r io.Reader) (rows []StdRow, errs []RowError, err error) {
	grid, err := openGrid(r, stdHeader)
	if err != nil {
		return nil, nil, err
	}
	data := dataRows(grid)
	if n := countNonEmpty(data); n > maxImportRows {
		return nil, nil, fmt.Errorf("单次导入不能超过 %d 行（实际 %d 行）", maxImportRows, n)
	}

	type parsedRow struct {
		line int
		row  StdRow
	}
	var (
		issues []rowIssue
		items  []parsedRow
		seen   = make(map[string]int, len(data))
	)

	for i, cells := range data {
		line := i + 2
		if allEmpty(cells) {
			continue
		}

		var row StdRow

		row.Code = cellAt(cells, stdColCode)
		switch first, dup := seen[row.Code]; {
		case row.Code == "":
			issues = append(issues, rowIssue{line, stdColCode, colCode, msgRequired})
		case dup:
			issues = append(issues, rowIssue{line, stdColCode, colCode,
				fmt.Sprintf("节点编码 %q 重复（第 %d 行已出现）", row.Code, first)})
		default:
			seen[row.Code] = line
		}

		row.Name = cellAt(cells, stdColName)
		if row.Name == "" {
			issues = append(issues, rowIssue{line, stdColName, colName, msgRequired})
		}
		row.ParentCode = cellAt(cells, stdColParent)
		row.WBS = cellAt(cells, stdColWBS)

		if raw := cellAt(cells, stdColMilestone); raw != "" {
			if v, ok := parseBoolValue(raw); ok {
				row.IsMilestone = v
			} else {
				issues = append(issues, rowIssue{line, stdColMilestone, colMilestone,
					fmt.Sprintf("无法识别的是否值 %q（可用 是/否/Y/N/TRUE/FALSE/1/0）", raw)})
			}
		}

		durationOK := false
		if raw := cellAt(cells, stdColDuration); raw == "" {
			issues = append(issues, rowIssue{line, stdColDuration, colStdDuration, msgRequired})
		} else if v, ok := parseIntValue(raw); ok {
			row.DurationDays, durationOK = v, true
		} else {
			issues = append(issues, rowIssue{line, stdColDuration, colStdDuration,
				fmt.Sprintf("必须是整数，实际为 %q", raw)})
		}

		row.DutyRole = cellAt(cells, stdColDuty)

		if raw := cellAt(cells, stdColSort); raw != "" {
			if v, ok := parseIntValue(raw); ok {
				row.Sort = v
			} else {
				issues = append(issues, rowIssue{line, stdColSort, colSort,
					fmt.Sprintf("必须是整数，实际为 %q", raw)})
			}
		}

		row.PredCodes = splitPredCodes(cellAt(cells, stdColPreds))

		if raw := cellAt(cells, stdColDepType); raw != "" {
			if v, ok := parseDepType(raw); ok {
				row.DepType = v
			} else {
				issues = append(issues, rowIssue{line, stdColDepType, colDepType,
					fmt.Sprintf("只能是 FS/SS/FF/SF，实际为 %q", raw)})
			}
		} else {
			row.DepType = "FS"
		}

		if raw := cellAt(cells, stdColLag); raw != "" {
			if v, ok := parseIntValue(raw); ok {
				row.LagDays = v
			} else {
				issues = append(issues, rowIssue{line, stdColLag, colLagDays,
					fmt.Sprintf("必须是整数，实际为 %q", raw)})
			}
		}

		if raw := cellAt(cells, stdColStrength); raw != "" {
			if v, ok := parseStrength(raw); ok {
				row.Strength = v
			} else {
				issues = append(issues, rowIssue{line, stdColStrength, colStrength,
					fmt.Sprintf("只能是 strong/weak，实际为 %q", raw)})
			}
		} else {
			row.Strength = "strong"
		}

		if row.IsMilestone && durationOK && row.DurationDays > 0 {
			issues = append(issues, rowIssue{line, stdColDuration, colStdDuration, "里程碑工期必须为 0"})
		}

		items = append(items, parsedRow{line: line, row: row})
	}

	// 前置节点必须引用表中存在的节点；放在第二遍是因为要先收齐所有编码。
	for _, item := range items {
		for _, pred := range item.row.PredCodes {
			if _, ok := seen[pred]; !ok {
				issues = append(issues, rowIssue{item.line, stdColPreds, colPredCodes,
					fmt.Sprintf("前置节点编码 %q 在表中不存在", pred)})
			}
		}
	}

	for _, item := range items {
		rows = append(rows, item.row)
	}
	return rows, finishIssues(issues), nil
}

// ImportPlan 读取项目计划表。errs 按行号升序、同行按列顺序返回；rows 包含全部非空数据行。
func ImportPlan(r io.Reader) (rows []PlanRow, errs []RowError, err error) {
	grid, err := openGrid(r, planHeader)
	if err != nil {
		return nil, nil, err
	}
	data := dataRows(grid)
	if n := countNonEmpty(data); n > maxImportRows {
		return nil, nil, fmt.Errorf("单次导入不能超过 %d 行（实际 %d 行）", maxImportRows, n)
	}

	var (
		issues []rowIssue
		seen   = make(map[string]int, len(data))
	)

	for i, cells := range data {
		line := i + 2
		if allEmpty(cells) {
			continue
		}

		var row PlanRow

		row.Code = cellAt(cells, planColCode)
		switch first, dup := seen[row.Code]; {
		case row.Code == "":
			issues = append(issues, rowIssue{line, planColCode, colCode, msgRequired})
		case dup:
			issues = append(issues, rowIssue{line, planColCode, colCode,
				fmt.Sprintf("节点编码 %q 重复（第 %d 行已出现）", row.Code, first)})
		default:
			seen[row.Code] = line
		}

		row.Name = cellAt(cells, planColName)
		if row.Name == "" {
			issues = append(issues, rowIssue{line, planColName, colName, msgRequired})
		}
		row.WBS = cellAt(cells, planColWBS)

		if raw := cellAt(cells, planColMilestone); raw != "" {
			if v, ok := parseBoolValue(raw); ok {
				row.IsMilestone = v
			} else {
				issues = append(issues, rowIssue{line, planColMilestone, colMilestone,
					fmt.Sprintf("无法识别的是否值 %q（可用 是/否/Y/N/TRUE/FALSE/1/0）", raw)})
			}
		}

		durationOK := false
		if raw := cellAt(cells, planColDuration); raw == "" {
			issues = append(issues, rowIssue{line, planColDuration, colPlanDuration, msgRequired})
		} else if v, ok := parseIntValue(raw); ok {
			row.DurationDays, durationOK = v, true
		} else {
			issues = append(issues, rowIssue{line, planColDuration, colPlanDuration,
				fmt.Sprintf("必须是整数，实际为 %q", raw)})
		}

		parseDate := func(col int, name string) (string, bool) {
			raw := cellAt(cells, col)
			if raw == "" {
				return "", true
			}
			if v, ok := parseDateValue(raw); ok {
				return v, true
			}
			issues = append(issues, rowIssue{line, col, name,
				fmt.Sprintf("日期格式非法 %q（应为 2006-01-02 或 Excel 日期序列号）", raw)})
			return "", false
		}

		var startOK, finishOK bool
		row.StartDate, startOK = parseDate(planColStart, colStartDate)
		row.FinishDate, finishOK = parseDate(planColFinish, colFinishDate)
		if startOK && finishOK && row.StartDate != "" && row.FinishDate != "" && row.FinishDate < row.StartDate {
			issues = append(issues, rowIssue{line, planColFinish, colFinishDate,
				fmt.Sprintf("完成日期 %s 不能早于开始日期 %s", row.FinishDate, row.StartDate)})
		}

		row.DutyRole = cellAt(cells, planColDuty)
		row.Owner = cellAt(cells, planColOwner)

		parsePct := func(col int, name string) float64 {
			raw := cellAt(cells, col)
			if raw == "" {
				return 0
			}
			v, ok := parsePercent(raw)
			if !ok {
				issues = append(issues, rowIssue{line, col, name, fmt.Sprintf("进度格式非法 %q", raw)})
				return 0
			}
			return clampPercent(v)
		}

		row.PlannedPercent = parsePct(planColPlanPct, colPlannedPercent)
		row.ActualStart, _ = parseDate(planColActualStart, colActualStart)
		row.ActualFinish, _ = parseDate(planColActualFinish, colActualFinish)
		row.ActualPercent = parsePct(planColActualPct, colActualPercent)

		if row.IsMilestone && durationOK && row.DurationDays > 0 {
			issues = append(issues, rowIssue{line, planColDuration, colPlanDuration, "里程碑工期必须为 0"})
		}

		rows = append(rows, row)
	}

	return rows, finishIssues(issues), nil
}

// openGrid 打开工作簿、读取第一个工作表并校验表头。文件损坏与表头不匹配在这两层直接返回 error。
func openGrid(r io.Reader, expected []string) ([][]string, error) {
	f, err := excelize.OpenReader(r)
	if err != nil {
		return nil, fmt.Errorf("读取 xlsx 失败：%w", err)
	}
	defer func() { _ = f.Close() }()

	sheets := f.GetSheetList()
	if len(sheets) == 0 {
		return nil, fmt.Errorf("工作簿中没有工作表")
	}
	grid, err := f.GetRows(sheets[0], excelize.Options{RawCellValue: true})
	if err != nil {
		return nil, fmt.Errorf("读取工作表失败：%w", err)
	}
	if err := checkHeader(grid, expected); err != nil {
		return nil, err
	}
	return grid, nil
}

// checkHeader 校验表头，报出第一处不同的列；尾部多出的空列会被忽略。
func checkHeader(grid [][]string, expected []string) error {
	var actual []string
	if len(grid) > 0 {
		actual = normalizeHeader(grid[0])
	}
	for len(actual) > len(expected) && actual[len(actual)-1] == "" {
		actual = actual[:len(actual)-1]
	}

	total := len(expected)
	if len(actual) > total {
		total = len(actual)
	}
	for i := 0; i < total; i++ {
		var want, got string
		if i < len(expected) {
			want = expected[i]
		}
		if i < len(actual) {
			got = actual[i]
		}
		if want != got {
			return fmt.Errorf("表头不匹配：期望第 %d 列为 %q，实际为 %q（期望表头：%s）",
				i+1, want, got, strings.Join(expected, " | "))
		}
	}
	return nil
}

func dataRows(grid [][]string) [][]string {
	if len(grid) <= 1 {
		return nil
	}
	return grid[1:]
}

// finishIssues 按行号升序、同行按列序号稳定排序，转成对外的 RowError。
func finishIssues(issues []rowIssue) []RowError {
	if len(issues) == 0 {
		return nil
	}
	sort.SliceStable(issues, func(i, j int) bool {
		if issues[i].row != issues[j].row {
			return issues[i].row < issues[j].row
		}
		return issues[i].col < issues[j].col
	})
	out := make([]RowError, len(issues))
	for i, it := range issues {
		out[i] = RowError{Row: it.row, Column: it.name, Msg: it.msg}
	}
	return out
}

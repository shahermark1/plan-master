package xlsxio

import (
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/xuri/excelize/v2"
)

// cellKind 决定导出单元格写数字还是文本，用于让 Excel 里的工期/进度保持可计算。
type cellKind uint8

const (
	cellText cellKind = iota
	cellNumber
)

// ExportStd 把标准工期行写成单表 xlsx：冻结首行、表头加粗浅灰底、列宽自适应。
func ExportStd(w io.Writer, rows []StdRow) error {
	data := make([][]string, 0, len(rows))
	for _, r := range rows {
		data = append(data, []string{
			r.Code,
			r.Name,
			r.ParentCode,
			r.WBS,
			formatBool(r.IsMilestone),
			strconv.Itoa(r.DurationDays),
			r.DutyRole,
			strconv.Itoa(r.Sort),
			strings.Join(r.PredCodes, ","),
			normDepType(r.DepType),
			strconv.Itoa(r.LagDays),
			normStrength(r.Strength),
		})
	}
	kinds := []cellKind{
		cellText, cellText, cellText, cellText, cellText, cellNumber,
		cellText, cellNumber, cellText, cellText, cellNumber, cellText,
	}
	return writeTable(w, stdSheetName, stdHeader, data, kinds)
}

// ExportPlan 把项目计划行写成单表 xlsx。日期列按 "2006-01-02" 文本写出，保证能被 ImportPlan 原样读回。
func ExportPlan(w io.Writer, rows []PlanRow) error {
	data := make([][]string, 0, len(rows))
	for _, r := range rows {
		data = append(data, []string{
			r.Code,
			r.Name,
			r.WBS,
			formatBool(r.IsMilestone),
			strconv.Itoa(r.DurationDays),
			r.StartDate,
			r.FinishDate,
			r.DutyRole,
			r.Owner,
			formatFloat(r.PlannedPercent),
			r.ActualStart,
			r.ActualFinish,
			formatFloat(r.ActualPercent),
		})
	}
	kinds := []cellKind{
		cellText, cellText, cellText, cellText, cellNumber,
		cellText, cellText, cellText, cellText,
		cellNumber, cellText, cellText, cellNumber,
	}
	return writeTable(w, planSheetName, planHeader, data, kinds)
}

// ExportSheet 把任意表头与二维字符串写成单表 xlsx，工作表名里的非法字符会被替换成下划线。
func ExportSheet(w io.Writer, sheet string, headers []string, data [][]string) error {
	return writeTable(w, sheet, headers, data, nil)
}

func formatFloat(v float64) string {
	return strconv.FormatFloat(v, 'f', -1, 64)
}

// writeTable 是所有导出入口的公共实现：kinds 为 nil 时全部按文本写出。
func writeTable(w io.Writer, sheet string, headers []string, data [][]string, kinds []cellKind) error {
	f := excelize.NewFile()
	defer func() { _ = f.Close() }()

	name := sanitizeSheetName(sheet)
	if current := f.GetSheetName(0); current != name {
		if err := f.SetSheetName(current, name); err != nil {
			return fmt.Errorf("设置工作表名失败：%w", err)
		}
	}

	headerStyle, err := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true},
		Fill:      excelize.Fill{Type: "pattern", Pattern: 1, Color: []string{"F2F2F2"}},
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center"},
	})
	if err != nil {
		return fmt.Errorf("创建表头样式失败：%w", err)
	}

	for c, h := range headers {
		cell, err := excelize.CoordinatesToCellName(c+1, 1)
		if err != nil {
			return err
		}
		if err := f.SetCellStr(name, cell, h); err != nil {
			return err
		}
	}

	if len(headers) > 0 {
		lastCol, err := excelize.ColumnNumberToName(len(headers))
		if err != nil {
			return err
		}
		if err := f.SetCellStyle(name, "A1", lastCol+"1", headerStyle); err != nil {
			return err
		}
		if err := f.SetRowHeight(name, 1, 22); err != nil {
			return err
		}
		if err := f.SetPanes(name, &excelize.Panes{
			Freeze:      true,
			YSplit:      1,
			TopLeftCell: "A2",
			ActivePane:  "bottomLeft",
		}); err != nil {
			return err
		}
	}

	for r, row := range data {
		for c, v := range row {
			cell, err := excelize.CoordinatesToCellName(c+1, r+2)
			if err != nil {
				return err
			}
			kind := cellText
			if c < len(kinds) {
				kind = kinds[c]
			}
			if kind == cellNumber {
				if raw := strings.TrimSpace(v); raw != "" {
					if num, err := strconv.ParseFloat(raw, 64); err == nil {
						if err := f.SetCellValue(name, cell, num); err != nil {
							return err
						}
						continue
					}
				}
			}
			if err := f.SetCellStr(name, cell, v); err != nil {
				return err
			}
		}
	}

	for c, h := range headers {
		width := displayWidth(h)
		for _, row := range data {
			if c >= len(row) {
				continue
			}
			if w := displayWidth(row[c]); w > width {
				width = w
			}
		}
		width += 2
		switch {
		case width < minColWidth:
			width = minColWidth
		case width > maxColWidth:
			width = maxColWidth
		}
		col, err := excelize.ColumnNumberToName(c + 1)
		if err != nil {
			return err
		}
		if err := f.SetColWidth(name, col, col, float64(width)); err != nil {
			return err
		}
	}

	return f.Write(w)
}

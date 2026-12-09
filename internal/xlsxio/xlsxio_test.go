package xlsxio

import (
	"bytes"
	"fmt"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/xuri/excelize/v2"
)

func exportStd(t *testing.T, rows []StdRow) []byte {
	t.Helper()
	var buf bytes.Buffer
	if err := ExportStd(&buf, rows); err != nil {
		t.Fatalf("ExportStd 失败：%v", err)
	}
	return buf.Bytes()
}

func exportPlan(t *testing.T, rows []PlanRow) []byte {
	t.Helper()
	var buf bytes.Buffer
	if err := ExportPlan(&buf, rows); err != nil {
		t.Fatalf("ExportPlan 失败：%v", err)
	}
	return buf.Bytes()
}

func importStd(t *testing.T, data []byte) ([]StdRow, []RowError) {
	t.Helper()
	rows, errs, err := ImportStd(bytes.NewReader(data))
	if err != nil {
		t.Fatalf("ImportStd 返回整表错误：%v", err)
	}
	return rows, errs
}

func importPlan(t *testing.T, data []byte) ([]PlanRow, []RowError) {
	t.Helper()
	rows, errs, err := ImportPlan(bytes.NewReader(data))
	if err != nil {
		t.Fatalf("ImportPlan 返回整表错误：%v", err)
	}
	return rows, errs
}

func issueKeys(errs []RowError) []string {
	out := make([]string, len(errs))
	for i, e := range errs {
		out[i] = fmt.Sprintf("%d:%s", e.Row, e.Column)
	}
	return out
}

func TestStdRoundTrip(t *testing.T) {
	rows := []StdRow{
		{
			Code: "N01", Name: "项目启动", WBS: "1", IsMilestone: true, DurationDays: 0,
			DutyRole: "项目经理", Sort: 1, DepType: "FS", Strength: "strong",
		},
		{
			Code: "N02", Name: "需求设计", ParentCode: "N01", WBS: "1.1", DurationDays: 15,
			DutyRole: "产品经理", Sort: 2, PredCodes: []string{"N01"},
			DepType: "FS", LagDays: 0, Strength: "strong",
		},
		{
			Code: "N03", Name: "方案评审", ParentCode: "N01", WBS: "1.2", DurationDays: 5,
			DutyRole: "技术负责人", Sort: 3, PredCodes: []string{"N01", "N02"},
			DepType: "SS", LagDays: -3, Strength: "weak",
		},
	}

	got, errs := importStd(t, exportStd(t, rows))
	if len(errs) != 0 {
		t.Fatalf("不应有逐行错误，实际：%v", errs)
	}
	if !reflect.DeepEqual(rows, got) {
		t.Fatalf("往返不一致：\n期望 %+v\n实际 %+v", rows, got)
	}
}

func TestPlanRoundTrip(t *testing.T) {
	rows := []PlanRow{
		{
			Code: "P01", Name: "方案设计", WBS: "1.1", DurationDays: 10,
			StartDate: "2026-03-02", FinishDate: "2026-03-13",
			DutyRole: "设计负责人", Owner: "张三", PlannedPercent: 62.5,
			ActualStart: "2026-03-02", ActualFinish: "", ActualPercent: 40,
		},
		{
			Code: "P02", Name: "设计评审", WBS: "1.2", IsMilestone: true, DurationDays: 0,
			StartDate: "2026-03-16", FinishDate: "", DutyRole: "评审人", Owner: "李四",
			PlannedPercent: 0, ActualPercent: 0,
		},
		{
			Code: "P03", Name: "施工准备", WBS: "1.3", DurationDays: 3,
			StartDate: "2026-12-08", FinishDate: "2026-12-10",
			DutyRole: "施工员", Owner: "王五", PlannedPercent: 100,
			ActualStart: "2026-12-08", ActualFinish: "2026-12-10", ActualPercent: 100,
		},
	}

	got, errs := importPlan(t, exportPlan(t, rows))
	if len(errs) != 0 {
		t.Fatalf("不应有逐行错误，实际：%v", errs)
	}
	if !reflect.DeepEqual(rows, got) {
		t.Fatalf("往返不一致：\n期望 %+v\n实际 %+v", rows, got)
	}
}

func TestStdImportRowErrors(t *testing.T) {
	data := [][]string{
		{"A", "任务一", "", "1", "否", "5", "", "1", "", "FS", "0", "strong"},
		{"A", "重复任务", "", "1.1", "否", "3", "", "2", "", "FS", "0", "strong"},
		{"B", "坏工期", "", "1.2", "否", "abc", "", "3", "", "FS", "0", "strong"},
		{"C", "坏里程碑", "", "1.3", "是", "4", "", "4", "", "FS", "0", "strong"},
		{"D", "坏依赖", "", "1.4", "否", "2", "", "5", "", "XX", "1", "STRONG"},
		{"E", "坏前置", "", "1.5", "否", "2", "", "6", "Z、Q", "FS", "0", "weak"},
		{"F", "坏布尔", "", "1.6", "也许", "2", "", "x", "", "FS", "0", "strong"},
		{"", "", "", "", "", "", "", "", "", "", "", ""},
		{"G", "缺工期", "", "1.8", "否", "", "", "9", "", "FS", "0", "strong"},
	}

	var buf bytes.Buffer
	if err := ExportSheet(&buf, "标准工期", stdHeader, data); err != nil {
		t.Fatalf("ExportSheet 失败：%v", err)
	}
	rows, errs := importStd(t, buf.Bytes())

	want := []string{
		"3:节点编码",       // 编码重复
		"4:标准工期(工作日)",  // 工期不是整数
		"5:标准工期(工作日)",  // 里程碑但工期 > 0
		"6:依赖类型",       // 非法依赖类型
		"7:前置节点编码",     // 未知前置 Z
		"7:前置节点编码",     // 未知前置 Q
		"8:是否里程碑",      // 布尔值无法识别
		"8:排序",         // 排序不是整数
		"10:标准工期(工作日)", // 必填缺失
	}
	if got := issueKeys(errs); !reflect.DeepEqual(want, got) {
		t.Fatalf("错误顺序/内容不符：\n期望 %v\n实际 %v", want, got)
	}
	// 9 行数据里有 1 行整行为空被跳过，其余 8 行即使有错误也要返回。
	if len(rows) != 8 {
		t.Fatalf("errs 非空时仍应返回全部非空数据行，实际得到 %d 行", len(rows))
	}
	if !strings.Contains(errs[4].Msg, "Z") || !strings.Contains(errs[4].Msg, "不存在") {
		t.Fatalf("未知前置的错误信息未指明编码：%q", errs[4].Msg)
	}
	if errs[2].Msg != "里程碑工期必须为 0" {
		t.Fatalf("里程碑错误信息不符：%q", errs[2].Msg)
	}
	if errs[0].Msg == "" || !strings.Contains(errs[0].Msg, "重复") {
		t.Fatalf("重复编码的错误信息不符：%q", errs[0].Msg)
	}
}

func TestPlanImportRowErrors(t *testing.T) {
	data := [][]string{
		{"P1", "计划一", "1.1", "否", "5", "2026-03-01", "2026-03-05", "项目经理", "张三", "50", "", "", "0"},
		{"P2", "坏开始", "1.2", "否", "3", "2026-13-40", "2026-03-01", "", "", "50%", "", "", ""},
		{"P3", "倒序", "1.3", "否", "3", "2026-03-10", "2026-03-01", "", "", "50", "", "", ""},
		{"P4", "坏进度", "1.4", "否", "3", "", "", "", "", "abc", "", "", ""},
		{"", "", "", "", "", "", "", "", "", "", "", "", ""},
		{"P5", "缺工期", "1.5", "否", "", "", "", "", "", "", "", "", ""},
		{"P1", "重复", "1.6", "否", "2", "", "", "", "", "", "", "", ""},
	}

	var buf bytes.Buffer
	if err := ExportSheet(&buf, "项目计划", planHeader, data); err != nil {
		t.Fatalf("ExportSheet 失败：%v", err)
	}
	rows, errs := importPlan(t, buf.Bytes())

	want := []string{
		"3:开始日期",
		"4:完成日期",
		"5:计划进度%",
		"7:工期(工作日)",
		"8:节点编码",
	}
	if got := issueKeys(errs); !reflect.DeepEqual(want, got) {
		t.Fatalf("错误顺序/内容不符：\n期望 %v\n实际 %v", want, got)
	}
	if len(rows) != 6 {
		t.Fatalf("应返回 6 行非空数据，实际 %d 行", len(rows))
	}
	if !strings.Contains(errs[1].Msg, "不能早于") {
		t.Fatalf("日期倒序错误信息不符：%q", errs[1].Msg)
	}
}

func TestPercentClamp(t *testing.T) {
	rows := []PlanRow{
		{Code: "P1", Name: "超额", WBS: "1", DurationDays: 2, PlannedPercent: 150, ActualPercent: -20},
	}
	got, errs := importPlan(t, exportPlan(t, rows))
	if len(errs) != 0 {
		t.Fatalf("不应有逐行错误，实际：%v", errs)
	}
	if len(got) != 1 {
		t.Fatalf("期望 1 行，实际 %d 行", len(got))
	}
	if got[0].PlannedPercent != 100 || got[0].ActualPercent != 0 {
		t.Fatalf("进度未 clamp 到 0..100：%+v", got[0])
	}
}

func TestImportExcelSerialDate(t *testing.T) {
	want := time.Date(2026, 12, 8, 0, 0, 0, 0, time.UTC)
	base := time.Date(1899, 12, 30, 0, 0, 0, 0, time.UTC)
	days := int(want.Sub(base).Hours() / 24)

	data := [][]string{
		{"S1", "整数序列号", "1", "否", "2", strconv.Itoa(days), "", "", "", "", "", "", ""},
		{"S2", "带时间序列号", "2", "否", "2", strconv.FormatFloat(float64(days)+0.75, 'f', 2, 64), "", "", "", "", "", "", ""},
	}

	var buf bytes.Buffer
	if err := ExportSheet(&buf, "项目计划", planHeader, data); err != nil {
		t.Fatalf("ExportSheet 失败：%v", err)
	}
	rows, errs := importPlan(t, buf.Bytes())
	if len(errs) != 0 {
		t.Fatalf("序列号日期不应报错：%v", errs)
	}
	if len(rows) != 2 {
		t.Fatalf("期望 2 行，实际 %d 行", len(rows))
	}
	for i, row := range rows {
		if row.StartDate != "2026-12-08" {
			t.Fatalf("第 %d 行序列号解析错误：%q", i+1, row.StartDate)
		}
	}
}

func TestHeaderMismatch(t *testing.T) {
	var buf bytes.Buffer
	if err := ExportSheet(&buf, "Sheet1", []string{"节点编码", "节点名"}, nil); err != nil {
		t.Fatalf("ExportSheet 失败：%v", err)
	}
	_, _, err := ImportStd(bytes.NewReader(buf.Bytes()))
	if err == nil {
		t.Fatal("表头不匹配时应返回 error")
	}
	if !strings.Contains(err.Error(), "表头不匹配") || !strings.Contains(err.Error(), "节点名称") {
		t.Fatalf("错误信息未指出第一处不同的列：%v", err)
	}
}

func TestHeaderTolerance(t *testing.T) {
	header := make([]string, len(stdHeader))
	copy(header, stdHeader)
	header[5] = " 标准工期（工作日） "
	header[0] = "节点编码 "

	data := [][]string{
		{"A", "任务", "", "1", "否", "5", "", "1", "", "fs", "0", "Strong"},
	}

	var buf bytes.Buffer
	if err := ExportSheet(&buf, "标准工期", header, data); err != nil {
		t.Fatalf("ExportSheet 失败：%v", err)
	}
	rows, errs := importStd(t, buf.Bytes())
	if len(errs) != 0 {
		t.Fatalf("全角括号与首尾空格应被容错：%v", errs)
	}
	if len(rows) != 1 || rows[0].DepType != "FS" || rows[0].Strength != "strong" {
		t.Fatalf("枚举值未规范化：%+v", rows)
	}
}

func TestEmptyInput(t *testing.T) {
	if _, _, err := ImportStd(bytes.NewReader(nil)); err == nil {
		t.Fatal("空字节流应返回 error")
	}
	if _, _, err := ImportPlan(bytes.NewReader(nil)); err == nil {
		t.Fatal("空字节流应返回 error")
	}

	rows, errs := importStd(t, exportStd(t, nil))
	if len(rows) != 0 || len(errs) != 0 {
		t.Fatalf("只有表头的文件应得到 0 行 0 错，实际 %d 行 %d 错", len(rows), len(errs))
	}

	planRows, planErrs := importPlan(t, exportPlan(t, nil))
	if len(planRows) != 0 || len(planErrs) != 0 {
		t.Fatalf("只有表头的计划文件应得到 0 行 0 错，实际 %d 行 %d 错", len(planRows), len(planErrs))
	}
}

func TestTooManyRows(t *testing.T) {
	rows := make([]StdRow, 0, maxImportRows+1)
	for i := 0; i <= maxImportRows; i++ {
		rows = append(rows, StdRow{
			Code: fmt.Sprintf("N%05d", i), Name: "任务", DurationDays: 1, Sort: i,
			DepType: "FS", Strength: "strong",
		})
	}

	_, errs, err := ImportStd(bytes.NewReader(exportStd(t, rows)))
	if err == nil {
		t.Fatalf("超过 %d 行应返回 error，实际 errs=%d", maxImportRows, len(errs))
	}
	if !strings.Contains(err.Error(), "单次导入不能超过 5000 行") {
		t.Fatalf("错误信息不符：%v", err)
	}
}

func TestExportSheet(t *testing.T) {
	var buf bytes.Buffer
	if err := ExportSheet(&buf, "a/b:c*?", []string{"列一", "列二"}, [][]string{{"1", "2"}}); err != nil {
		t.Fatalf("ExportSheet 失败：%v", err)
	}

	f, err := excelize.OpenReader(bytes.NewReader(buf.Bytes()))
	if err != nil {
		t.Fatalf("打开导出的 xlsx 失败：%v", err)
	}
	defer func() { _ = f.Close() }()

	sheets := f.GetSheetList()
	if len(sheets) != 1 {
		t.Fatalf("应只有 1 个工作表，实际 %v", sheets)
	}
	if sheets[0] != "a_b_c__" {
		t.Fatalf("工作表名中的非法字符未替换：%q", sheets[0])
	}
	if v, err := f.GetCellValue(sheets[0], "A2"); err != nil || v != "1" {
		t.Fatalf("数据单元格不符：%q %v", v, err)
	}
	if v, err := f.GetCellValue(sheets[0], "A1"); err != nil || v != "列一" {
		t.Fatalf("表头单元格不符：%q %v", v, err)
	}
}

func TestExportLayout(t *testing.T) {
	rows := []StdRow{{
		Code: "N01", Name: strings.Repeat("很长的节点名称", 10), WBS: "1", DurationDays: 5,
		Sort: 1, DepType: "FS", Strength: "strong",
	}}

	f, err := excelize.OpenReader(bytes.NewReader(exportStd(t, rows)))
	if err != nil {
		t.Fatalf("打开导出的 xlsx 失败：%v", err)
	}
	defer func() { _ = f.Close() }()

	panes, err := f.GetPanes(stdSheetName)
	if err != nil {
		t.Fatalf("读取冻结窗格失败：%v", err)
	}
	if !panes.Freeze || panes.YSplit != 1 || panes.TopLeftCell != "A2" {
		t.Fatalf("首行未冻结：%+v", panes)
	}

	styleID, err := f.GetCellStyle(stdSheetName, "A1")
	if err != nil {
		t.Fatalf("读取表头样式失败：%v", err)
	}
	style, err := f.GetStyle(styleID)
	if err != nil {
		t.Fatalf("解析表头样式失败：%v", err)
	}
	if style.Font == nil || !style.Font.Bold {
		t.Fatalf("表头未加粗：%+v", style.Font)
	}
	if len(style.Fill.Color) != 1 || !strings.EqualFold(style.Fill.Color[0], "F2F2F2") {
		t.Fatalf("表头填充色不符：%+v", style.Fill)
	}

	nameWidth, err := f.GetColWidth(stdSheetName, "B")
	if err != nil {
		t.Fatalf("读取列宽失败：%v", err)
	}
	if nameWidth != maxColWidth {
		t.Fatalf("超长内容列宽应被限制为 %d，实际 %.0f", maxColWidth, nameWidth)
	}
	codeWidth, err := f.GetColWidth(stdSheetName, "A")
	if err != nil {
		t.Fatalf("读取列宽失败：%v", err)
	}
	if codeWidth < minColWidth {
		t.Fatalf("列宽低于下限：%.0f", codeWidth)
	}
}

func TestRowErrorString(t *testing.T) {
	got := RowError{Row: 3, Column: "节点编码", Msg: "不能为空"}.Error()
	if got != "第 3 行 节点编码：不能为空" {
		t.Fatalf("RowError.Error() 不符：%q", got)
	}
	if v := (RowError{Row: 7, Msg: "文件级问题"}).Error(); !strings.Contains(v, "第 7 行") {
		t.Fatalf("无列名的 RowError.Error() 不符：%q", v)
	}
}

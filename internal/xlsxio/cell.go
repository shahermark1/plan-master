package xlsxio

import (
	"math"
	"strconv"
	"strings"
	"time"
	"unicode"
)

const dateLayout = "2006-01-02"

// dateLayouts 是导入日期列时依次尝试的文本格式；全部失败后再按 Excel 日期序列号解析。
var dateLayouts = []string{
	"2006-01-02",
	"2006/01/02",
	"2006.01.02",
	"2006-1-2",
	"2006/1/2",
	"2006.1.2",
	"2006-01-02 15:04:05",
	"2006/01/02 15:04:05",
	"2006-1-2 15:04:05",
	"2006/1/2 15:04:05",
	"2006-01-02 15:04",
	"2006/01/02 15:04",
	"2006-01-02T15:04:05",
	"2006-01-02T15:04:05Z07:00",
}

// cellAt 返回第 idx 列的去除首尾空白的值，列不存在时返回空串。
func cellAt(cells []string, idx int) string {
	if idx < 0 || idx >= len(cells) {
		return ""
	}
	return strings.TrimSpace(cells[idx])
}

func allEmpty(cells []string) bool {
	for _, c := range cells {
		if strings.TrimSpace(c) != "" {
			return false
		}
	}
	return true
}

func countNonEmpty(rows [][]string) int {
	n := 0
	for _, cells := range rows {
		if !allEmpty(cells) {
			n++
		}
	}
	return n
}

// normalizeHeader 做表头容错：去掉 BOM 与首尾空白，并把全角括号统一成半角。
func normalizeHeader(cells []string) []string {
	out := make([]string, len(cells))
	for i, c := range cells {
		c = strings.TrimPrefix(c, "\ufeff")
		c = strings.NewReplacer("（", "(", "）", ")").Replace(c)
		out[i] = strings.TrimSpace(c)
	}
	return out
}

// sanitizeSheetName 把非法字符替换成下划线，并满足 Excel 对工作表名的长度限制。
func sanitizeSheetName(name string) string {
	var b strings.Builder
	for _, r := range strings.TrimSpace(name) {
		switch r {
		case '[', ']', ':', '*', '?', '/', '\\':
			b.WriteRune('_')
		default:
			b.WriteRune(r)
		}
	}
	out := strings.Trim(strings.TrimSpace(b.String()), "'")
	if out == "" {
		return "Sheet1"
	}
	if runes := []rune(out); len(runes) > 31 {
		out = string(runes[:31])
	}
	return out
}

// displayWidth 按等宽字符（CJK、全角标点等占两格）估算列宽。
func displayWidth(s string) int {
	w := 0
	for _, r := range s {
		if unicode.IsControl(r) {
			continue
		}
		if isWideRune(r) {
			w += 2
		} else {
			w++
		}
	}
	return w
}

func isWideRune(r rune) bool {
	switch {
	case r >= 0x1100 && r <= 0x115F: // 谚文字母
		return true
	case r >= 0x2E80 && r <= 0xA4CF: // CJK 部首、假名、汉字
		return true
	case r >= 0xAC00 && r <= 0xD7A3: // 谚文音节
		return true
	case r >= 0xF900 && r <= 0xFAFF: // CJK 兼容汉字
		return true
	case r >= 0xFE30 && r <= 0xFE6F: // CJK 兼容形式与竖排标点
		return true
	case r >= 0xFF00 && r <= 0xFF60: // 全角 ASCII
		return true
	case r >= 0xFFE0 && r <= 0xFFE6: // 全角符号
		return true
	}
	return false
}

func formatBool(b bool) string {
	if b {
		return "是"
	}
	return "否"
}

func parseBoolValue(s string) (bool, bool) {
	switch strings.ToUpper(strings.TrimSpace(s)) {
	case "", "否", "N", "FALSE", "0":
		return false, true
	case "是", "Y", "TRUE", "1":
		return true, true
	}
	return false, false
}

func parseDepType(s string) (string, bool) {
	s = strings.ToUpper(strings.TrimSpace(s))
	switch s {
	case "":
		return "FS", true
	case "FS", "SS", "FF", "SF":
		return s, true
	}
	return "", false
}

// normDepType 用于导出：空值补默认值，非法值原样保留，便于回读时再次报错。
func normDepType(s string) string {
	if v, ok := parseDepType(s); ok {
		return v
	}
	return strings.ToUpper(strings.TrimSpace(s))
}

func parseStrength(s string) (string, bool) {
	s = strings.ToLower(strings.TrimSpace(s))
	switch s {
	case "":
		return "strong", true
	case "strong", "weak":
		return s, true
	}
	return "", false
}

func normStrength(s string) string {
	if v, ok := parseStrength(s); ok {
		return v
	}
	return strings.ToLower(strings.TrimSpace(s))
}

// parseIntValue 接受整数文本，也接受 3.0 这类恰好为整数的浮点文本。
func parseIntValue(s string) (int, bool) {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, false
	}
	if n, err := strconv.Atoi(s); err == nil {
		return n, true
	}
	f, err := strconv.ParseFloat(s, 64)
	if err != nil || math.IsNaN(f) || math.IsInf(f, 0) || f != math.Trunc(f) {
		return 0, false
	}
	if f < math.MinInt32 || f > math.MaxInt32 {
		return 0, false
	}
	return int(f), true
}

// parsePercent 接受 0-100 的数字或以 % 结尾的文本（含全角 ％）。
func parsePercent(s string) (float64, bool) {
	s = strings.TrimSpace(strings.ReplaceAll(s, "％", "%"))
	s = strings.TrimSpace(strings.TrimSuffix(s, "%"))
	if s == "" {
		return 0, false
	}
	f, err := strconv.ParseFloat(s, 64)
	if err != nil || math.IsNaN(f) || math.IsInf(f, 0) {
		return 0, false
	}
	return f, true
}

func clampPercent(v float64) float64 {
	switch {
	case v < 0:
		return 0
	case v > 100:
		return 100
	default:
		return v
	}
}

// splitPredCodes 按逗号、顿号、分号或空白切分前置节点编码，去重并保持出现顺序。
func splitPredCodes(s string) []string {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil
	}
	fields := strings.FieldsFunc(s, func(r rune) bool {
		switch r {
		case ',', '，', '、', ';', '；', ' ', '\t', '\n', '\r':
			return true
		}
		return false
	})
	if len(fields) == 0 {
		return nil
	}
	out := make([]string, 0, len(fields))
	seen := make(map[string]bool, len(fields))
	for _, f := range fields {
		f = strings.TrimSpace(f)
		if f == "" || seen[f] {
			continue
		}
		seen[f] = true
		out = append(out, f)
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

// parseDateValue 把日期单元格转成 "2006-01-02" 文本，支持常见文本格式与 Excel 序列号。
func parseDateValue(s string) (string, bool) {
	s = strings.TrimSpace(s)
	if s == "" {
		return "", false
	}
	for _, layout := range dateLayouts {
		if t, err := time.Parse(layout, s); err == nil {
			return t.Format(dateLayout), true
		}
	}
	if f, err := strconv.ParseFloat(s, 64); err == nil {
		if t, ok := fromExcelSerial(f); ok {
			return t.Format(dateLayout), true
		}
	}
	return "", false
}

// fromExcelSerial 把 Excel 日期序列号转成日期。1900 年被 Excel 当作闰年，序列号小于 60
// 时需要把基准日前移一天，才能与 Excel 显示值一致。
func fromExcelSerial(v float64) (time.Time, bool) {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return time.Time{}, false
	}
	days := math.Floor(v)
	if days < 1 || days > 2958465 { // 2958465 = 9999-12-31
		return time.Time{}, false
	}
	base := time.Date(1899, 12, 30, 0, 0, 0, 0, time.UTC)
	if days < 60 {
		base = time.Date(1899, 12, 31, 0, 0, 0, 0, time.UTC)
	}
	return base.AddDate(0, 0, int(days)), true
}

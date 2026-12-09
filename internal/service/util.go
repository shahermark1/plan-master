package service

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"strconv"
	"strings"
	"time"
)

// 业务错误：统一被 httpapi 转成 {code, msg}。
var (
	ErrNotFound   = errors.New("对象不存在")
	ErrForbidden  = errors.New("没有权限")
	ErrConflict   = errors.New("已被引用，不能删除")
	ErrValidation = errors.New("参数不合法")
)

// Invalid 构造带字段说明的校验错误。
func Invalid(msg string) error { return errors.New(msg) }

// DateLayout 全系统日期格式。
const DateLayout = "2006-01-02"

// TimeLayout 全系统时间格式。
const TimeLayout = "2006-01-02 15:04:05"

// Today 今天。
func Today() time.Time {
	n := time.Now()
	return time.Date(n.Year(), n.Month(), n.Day(), 0, 0, 0, 0, time.UTC)
}

// ParseDate 解析 "2006-01-02"，空串返回零值。
func ParseDate(s string) (time.Time, bool, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return time.Time{}, false, nil
	}
	t, err := time.Parse(DateLayout, s)
	if err != nil {
		return time.Time{}, false, err
	}
	return t, true, nil
}

// FormatDate 格式化日期，零值返回空串。
func FormatDate(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.Format(DateLayout)
}

// Now 当前时间字符串。
func Now() string { return time.Now().Format(TimeLayout) }

// RandToken 生成会话/临时 token。
func RandToken(n int) string {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return strconv.FormatInt(time.Now().UnixNano(), 36)
	}
	return hex.EncodeToString(b)
}

// Digits 生成 n 位数字串（门户用）。
func Digits(n int) string {
	b := make([]byte, n)
	_, _ = rand.Read(b)
	out := make([]byte, n)
	for i := 0; i < n; i++ {
		out[i] = '0' + b[i]%10
	}
	return string(out)
}

// Clamp 限制区间。
func Clamp(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

// Contains 判断字符串集合包含。
func Contains(list []string, s string) bool {
	for _, v := range list {
		if v == s {
			return true
		}
	}
	return false
}

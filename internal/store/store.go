package store

import (
	"errors"

	"github.com/jmoiron/sqlx"
)

// ErrReferenced 删除被引用对象。
var ErrReferenced = errors.New("对象已被引用")

// Store 数据访问层，所有 SQL 都集中在这里，service 只做业务判断。
type Store struct {
	DB *sqlx.DB
}

// New 构造。
func New(db *sqlx.DB) *Store { return &Store{DB: db} }

// In 生成 IN (?,?,?) 占位符，空集合调用方需自行短路。
func In[T any](vals []T) string {
	s := ""
	for i := range vals {
		if i > 0 {
			s += ","
		}
		s += "?"
	}
	if s == "" {
		return "NULL"
	}
	return s
}

// Int64Slice 把 []int64 转 []any 供 sqlx.In 使用。
func Int64Slice(v []int64) []any {
	out := make([]any, len(v))
	for i := range v {
		out[i] = v[i]
	}
	return out
}

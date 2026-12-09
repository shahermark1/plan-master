package service

import (
	"planmaster/internal/config"
	"planmaster/internal/domain"
	"planmaster/internal/store"
)

// Service 业务层。
type Service struct {
	St *store.Store
	C  config.Config
}

// New 构造。
func New(st *store.Store, c config.Config) *Service {
	return &Service{St: st, C: c}
}

// Principal 当前登录主体（含数据范围）。
type Principal struct {
	User       *domain.User `json:"user"`
	Perms      []string     `json:"perms"`
	All        bool         `json:"all"`
	OrgIDs     []int64      `json:"org_ids"`
	ProjectIDs []int64      `json:"project_ids"`
}

// HasPerm 权限判断，admin 拥有通配权限。
func (p *Principal) HasPerm(code string) bool {
	for _, v := range p.Perms {
		if v == "*" || v == code {
			return true
		}
	}
	return false
}

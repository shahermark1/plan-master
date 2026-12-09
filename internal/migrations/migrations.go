package migrations

import "embed"

// FS 内嵌全部迁移脚本，按文件名顺序执行。
//
//go:embed *.sql
var FS embed.FS

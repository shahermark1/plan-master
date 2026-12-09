// plan-master 服务入口。
package main

import (
	"flag"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"planmaster/internal/config"
	"planmaster/internal/db"
	"planmaster/internal/httpapi"
	"planmaster/internal/service"
	"planmaster/internal/store"
)

func main() {
	log.SetFlags(log.LstdFlags)
	flag.String("config", "", "保留参数（当前仅使用环境变量配置）")
	spaDir := flag.String("spa", filepath.Join("web", "dist"), "前端静态资源目录")
	flag.Parse()

	cfg := config.Load()
	if cfg.DataDir != "" {
		if err := os.MkdirAll(cfg.DataDir, 0o755); err != nil {
			log.Fatalf("创建数据目录失败: %v", err)
		}
	}
	// 所有 DSN 统一在 db.Open 内拼接，这里只需传空串或外部完整 DSN
	dsn := cfg.DBDSN
	conn, err := db.Open(dsn, cfg.DataDir)
	if err != nil {
		log.Fatalf("打开数据库失败: %v", err)
	}
	defer func() { _ = conn.Close() }()

	if err := db.Migrate(conn); err != nil {
		log.Fatalf("数据库迁移失败: %v", err)
	}
	svc := service.New(store.New(conn), cfg)
	if cfg.SeedDemo {
		if err := svc.Seed(); err != nil {
			log.Fatalf("初始化演示数据失败: %v", err)
		}
	}
	if cfg.AdminPassword != "" {
		if err := svc.ResetAdminPassword(cfg.AdminPassword); err != nil {
			log.Printf("重置 admin 密码失败: %v", err)
		} else {
			log.Printf("已按 PLAN_ADMIN_PASSWORD 重置 admin 密码")
		}
	}

	handler := httpapi.New(svc, *spaDir).Handler()
	srv := &http.Server{
		Addr:              cfg.Addr,
		Handler:           handler,
		ReadHeaderTimeout: 10 * time.Second,
	}
	log.Printf("plan-master 服务已启动: %s (静态目录 %s)", cfg.Addr, *spaDir)
	if err := srv.ListenAndServe(); err != nil {
		log.Fatalf("服务退出: %v", err)
	}
}

package main

import (
	"flag"
	"log"

	"github.com/openchat-org/oc-server/internal/tenant/config"
	"github.com/openchat-org/oc-server/internal/tenant/middleware"
	"github.com/openchat-org/oc-server/internal/tenant/route"
	"github.com/openchat-org/oc-server/internal/tenant/server"
	pkgconfig "github.com/openchat-org/oc-server/pkg/config"
)

var (
	path string
)

func init() {
	flag.StringVar(&path, "config", "", "config file")
}

func main() {
	flag.Parse()

	// 加载配置
	cfg, err := pkgconfig.Load[config.Config](path)
	if err != nil {
		log.Fatalf("Load failed: %v", err)
	}

	s := server.NewServer(cfg)

	// 注册中间件
	middleware.RegisterMiddlewares(s)
	// 注册路由
	route.RegisterRoutes(s)

	// 服务启动
	if err := s.Run(); err != nil {
		log.Fatalf("Server error: %v", err)
	}
	log.Println("Server exiting")
}

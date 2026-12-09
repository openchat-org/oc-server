package main

import (
	"flag"
	"log"

	"github.com/openchat-org/oc-server/internal/config"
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

	cfg, err := pkgconfig.Load[config.Config](path)
	if err != nil {
		log.Fatalf("Load failed: %v", err)
	}

	log.Printf("cfg: %+v", cfg)
}

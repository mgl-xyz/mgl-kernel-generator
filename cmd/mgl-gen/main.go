package main

import (
	"flag"
	"log"
	"os"

	"github.com/mgl-ee/mgl-kernel-generator/internal/ai"
	_ "github.com/mgl-ee/mgl-kernel-generator/internal/ai/backends"
	"github.com/mgl-ee/mgl-kernel-generator/internal/api"
	"github.com/mgl-ee/mgl-kernel-generator/internal/config"
	"github.com/mgl-ee/mgl-kernel-generator/internal/service"
	"github.com/mgl-ee/mgl-kernel-generator/internal/store"
)

func main() {
	cfgPath := flag.String("config", "", "配置文件路径（默认 ~/.config/mgl-kernel-generator/config.yaml）")
	flag.Parse()

	cfg, err := config.Load(*cfgPath)
	if err != nil {
		log.Fatal(err)
	}
	cfg.ApplyGenDefaults()

	st, err := store.Open(cfg)
	if err != nil {
		log.Fatal(err)
	}
	defer st.Close()

	genSvc, err := service.NewGenService(st)
	if err != nil {
		log.Fatal(err)
	}
	dsSvc := service.NewDataSourceService(st)

	aiSvc, err := ai.NewService(ai.ConfigFromYAMLFields(
		cfg.AI.Enabled, cfg.AI.Impl, cfg.AI.Client, cfg.AI.Backend, cfg.AI.TimeoutSec,
	), st)
	if err != nil {
		log.Fatal(err)
	}
	defer aiSvc.Close()
	if aiSvc.Enabled() {
		log.Printf("AI enabled: impl=%s (model protocol in SQLite)", aiSvc.Impl())
	}

	aiModelSvc := service.NewAIModelService(st)
	tplSvc := service.NewTemplateService(st)
	srv := api.NewServer(cfg, genSvc, dsSvc, aiSvc, aiModelSvc, tplSvc)
	addr := cfg.Server.Addr
	log.Printf("mgl-kernel-generator listening on %s (SQLite: %s)", addr, cfg.Store.SQLitePath)
	if err := srv.Router().Run(addr); err != nil {
		log.Fatal(err)
		os.Exit(1)
	}
}

package main

import (
	"log"
	"os"
	"path/filepath"

	"clashgo/internal/application"
	"clashgo/internal/bundled"
	"clashgo/internal/core"
	"clashgo/internal/desktop"
	"clashgo/internal/systemproxy"
)

func main() {
	root, err := os.UserConfigDir()
	if err != nil {
		log.Fatal(err)
	}
	dir := filepath.Join(root, "ClashGo")
	service, err := application.New(dir, core.New(dir), systemproxy.New(filepath.Join(dir, "proxy-backup.json")))
	if err != nil {
		log.Fatal(err)
	}
	if err = desktop.Run(service, desktop.Info{DataDir: dir, CoreVersion: bundled.Version, Settings: service.Settings(), Recovery: service.RecoveryPending()}); err != nil {
		log.Print(err)
	}
}

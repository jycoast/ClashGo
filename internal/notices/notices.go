// Package notices ships the pinned Mihomo license and corresponding source.
package notices

import (
	"bytes"
	"embed"
	"os"
	"path/filepath"

	"clashgo/internal/storage"
)

//go:embed assets/*
var assets embed.FS

func Write(root string) error {
	dir := filepath.Join(root, "licenses", "mihomo-v1.19.34")
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	entries, err := assets.ReadDir("assets")
	if err != nil {
		return err
	}
	for _, entry := range entries {
		data, err := assets.ReadFile("assets/" + entry.Name())
		if err != nil {
			return err
		}
		path := filepath.Join(dir, entry.Name())
		old, _ := os.ReadFile(path)
		if bytes.Equal(old, data) {
			continue
		}
		if err = storage.WriteFile(path, data); err != nil {
			return err
		}
	}
	return nil
}

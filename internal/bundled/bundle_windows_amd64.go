package bundled

import (
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"

	"clashgo/internal/storage"
)

// All assets, including upstream source and notices, travel with the executable.
//
//go:embed resources/windows-amd64/mihomo.exe resources/windows-amd64/mihomo-source.tar.gz resources/windows-amd64/mihomo-LICENSE.txt resources/windows-amd64/mihomo-NOTICE.txt
var bundledAssets embed.FS

func Path(root string) (string, error) {
	dir := filepath.Join(root, "core", Version+"-"+bundledCoreSHA[:12])
	if err := os.MkdirAll(dir, 0700); err != nil {
		return "", err
	}
	for _, name := range []string{"mihomo.exe", "mihomo-source.tar.gz", "mihomo-LICENSE.txt", "mihomo-NOTICE.txt"} {
		data, err := bundledAssets.ReadFile("resources/windows-amd64/" + name)
		if err != nil {
			return "", err
		}
		expected := sha256.Sum256(data)
		if name == "mihomo.exe" && hex.EncodeToString(expected[:]) != bundledCoreSHA {
			return "", fmt.Errorf("内置 Mihomo 完整性校验失败")
		}
		path := filepath.Join(dir, name)
		current, err := os.ReadFile(path)
		if err == nil && sha256.Sum256(current) == expected {
			continue
		}
		if err != nil && !os.IsNotExist(err) {
			return "", err
		}
		if err = storage.WriteFile(path, data); err != nil {
			return "", fmt.Errorf("释放内置内核文件失败：%w", err)
		}
	}
	return filepath.Join(dir, "mihomo.exe"), nil
}

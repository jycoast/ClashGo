package bundled

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"testing"
)

func TestBundledCoreIntegrityAndRepair(t *testing.T) {
	root := t.TempDir()
	path, err := Path(root)
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"mihomo-source.tar.gz", "mihomo-LICENSE.txt", "mihomo-NOTICE.txt"} {
		if _, err = os.Stat(filepath.Join(filepath.Dir(path), name)); err != nil {
			t.Fatal(err)
		}
	}
	if err = os.WriteFile(path, []byte("damaged"), 0600); err != nil {
		t.Fatal(err)
	}
	repaired, err := Path(root)
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(repaired)
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(data)
	if hex.EncodeToString(sum[:]) != bundledCoreSHA {
		t.Fatal("core not repaired")
	}
}

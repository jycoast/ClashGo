package desktop

import (
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/ui"

	"clashgo/internal/model"
)

func TestNavigationAndConfiguration(t *testing.T) {
	a := &app{port: "7890", status: "准备就绪"}
	tt := ui.NewTester(a.view, 980, 720)
	if !tt.HasText("内核：已停止") {
		t.Fatal(tt.Texts())
	}
	if err := tt.Click("配置"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("订阅来源"); err != nil {
		t.Fatal(err)
	}
	tt.Type("https://example.com/profile")
	if a.source != "https://example.com/profile" {
		t.Fatalf("source = %q", a.source)
	}
	if err := tt.Click("日志"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("配置"); err != nil {
		t.Fatal(err)
	}
	if a.source != "https://example.com/profile" {
		t.Fatal("configuration lost across rebuild")
	}
}

func TestSidebarModeSelection(t *testing.T) {
	a := &app{page: "配置", port: "7890"}
	tt := ui.NewTester(a.view, 980, 720)
	for _, index := range []int{1, 2, 2, 0} {
		label := []string{"规则", "全局", "直连"}[index]
		if err := tt.Click(label); err != nil {
			t.Fatal(err)
		}
		if a.selectedMode != index {
			t.Fatalf("selectedMode = %d, want %d", a.selectedMode, index)
		}
	}
	if err := tt.Click("全局"); err != nil {
		t.Fatal(err)
	}
	for _, page := range []string{"日志", "配置"} {
		if err := tt.Click(page); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
	}
	if a.selectedMode != 1 {
		t.Fatal("selection lost across navigation")
	}
}

func TestRenderPages(t *testing.T) {
	a := &app{port: "7890", status: "准备就绪", state: model.Snapshot{Running: true, Mode: "rule", Version: "test", Groups: []model.ProxyGroup{{Name: "手动选择", Type: "Selector", Now: "DIRECT", All: []string{"DIRECT", "香港 01", "日本 01"}}}}}
	for _, page := range []string{"概览", "配置", "代理", "连接", "日志"} {
		a.page = page
		tt := ui.NewTester(a.view, 980, 720)
		tt.Frame()
		if dir := os.Getenv("CLASHGO_PREVIEW_DIR"); dir != "" {
			if err := os.MkdirAll(dir, 0700); err != nil {
				t.Fatal(err)
			}
			f, err := os.Create(filepath.Join(dir, page+".png"))
			if err != nil {
				t.Fatal(err)
			}
			err = png.Encode(f, tt.Image())
			_ = f.Close()
			if err != nil {
				t.Fatal(err)
			}
		}
	}
}

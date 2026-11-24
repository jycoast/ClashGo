package core

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"clashgo/internal/bundled"
)

// Engine owns one Mihomo process. Its owner (application.Service) must serialize
// calls. Process completion and log ingestion synchronize internally.
type Engine struct {
	dir     string
	process *coreProcess
	api     *Client
	logs    logBuffer
}

func New(dir string) *Engine { return &Engine{dir: dir} }

func (s *Engine) Logs() string { return s.logs.text() }

type coreProcess struct {
	cmd  *exec.Cmd
	done chan struct{}
	err  error
}

func (s *Engine) Running() bool {
	if s.process == nil {
		return false
	}
	select {
	case <-s.process.done:
		return false
	default:
		return true
	}
}

func (s *Engine) Resolve(value string) (string, error) {
	value = strings.TrimSpace(value)
	if value == "" || strings.EqualFold(value, "mihomo.exe") {
		return bundled.Path(s.dir)
	}
	if p, err := exec.LookPath(value); err == nil {
		return filepath.Abs(p)
	}
	if exe, err := os.Executable(); err == nil {
		p := filepath.Join(filepath.Dir(exe), value)
		if info, e := os.Stat(p); e == nil && !info.IsDir() {
			return p, nil
		}
	}
	return "", errors.New("找不到 Mihomo，请填写可执行文件的完整路径")
}

func (s *Engine) Validate(ctx context.Context, core, path string) error {
	cmd := exec.CommandContext(ctx, core, "-t", "-d", s.dir, "-f", path)
	prepareCommand(cmd)
	cmd.Stdout = &s.logs
	cmd.Stderr = &s.logs
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("内核配置校验失败，请查看日志：%w", err)
	}
	return nil
}

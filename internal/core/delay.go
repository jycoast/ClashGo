package core

import (
	"context"
	"fmt"
	"time"

	"github.com/metacubex/mihomo/tunnel"
)

// TestNode pins this runtime until the request ends. Stop cancels these requests
// before closing adapters; network I/O never holds runtimeState's mutex.
func (e *Engine) TestNode(ctx context.Context, name, url string) (uint16, error) {
	runtimeState.Lock()
	if err := e.check(ctx); err != nil {
		runtimeState.Unlock()
		return 0, err
	}
	proxy := tunnel.Proxies()[name]
	if proxy == nil {
		runtimeState.Unlock()
		return 0, fmt.Errorf("节点不存在：%s", name)
	}
	testCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	stop := context.AfterFunc(e.testContext, cancel)
	e.tests.Add(1)
	runtimeState.Unlock()
	defer e.tests.Done()
	defer cancel()
	defer stop()
	return proxy.URLTest(testCtx, url, nil)
}

package application

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/url"
	"sync"
	"time"

	"clashgo/internal/model"
)

// cancelTests is called with mu held, before changing the runtime.
func (s *Service) cancelTests() {
	if s.testCancel != nil {
		s.testCancel()
		s.testCancel = nil
	}
}

// TestGroup publishes results serially on the caller's background goroutine.
// The slot limit is shared across groups; commands and polling remain usable.
func (s *Service) TestGroup(ctx context.Context, name string, publish func(model.DelayResult)) error {
	s.mu.Lock()
	if !s.core.Running() {
		s.mu.Unlock()
		return errors.New("请先启动内核")
	}
	state, err := s.core.Snapshot(ctx)
	if err != nil {
		s.mu.Unlock()
		return err
	}
	var nodes []string
	found := false
	for _, group := range state.Groups {
		if group.Name == name {
			nodes = append(nodes, group.All...)
			found = true
			break
		}
	}
	if !found {
		s.mu.Unlock()
		return fmt.Errorf("策略组不存在：%s", name)
	}
	testURL := s.config.TestURL
	if testURL == "" {
		testURL = model.DefaultTestURL
	}
	u, err := url.Parse(testURL)
	if err != nil || u.Host == "" || (u.Scheme != "https" && u.Scheme != "http") {
		s.mu.Unlock()
		return errors.New("测速地址必须是 HTTP 或 HTTPS URL")
	}
	if s.testCancel == nil {
		s.testContext, s.testCancel = context.WithCancel(context.Background())
	}
	if s.testSlots == nil {
		s.testSlots = make(chan struct{}, 4)
	}
	session, slots := s.testContext, s.testSlots
	s.mu.Unlock()
	ctx, cancel := context.WithCancel(ctx)
	stop := context.AfterFunc(session, cancel)
	defer cancel()
	defer stop()
	if session.Err() != nil {
		return context.Canceled
	}
	jobs := make(chan string, len(nodes))
	seen := make(map[string]bool)
	for _, node := range nodes {
		if !seen[node] {
			seen[node] = true
			jobs <- node
		}
	}
	close(jobs)
	results := make(chan model.DelayResult)
	var workers sync.WaitGroup
	for i := 0; i < 4; i++ {
		workers.Add(1)
		go func() {
			defer workers.Done()
			for node := range jobs {
				if ctx.Err() != nil {
					return
				}
				result := model.DelayResult{Node: node, Status: "skipped"}
				if node != "REJECT" && node != "REJECT-DROP" && node != "PASS" {
					select {
					case slots <- struct{}{}:
					case <-ctx.Done():
						return
					}
					nodeCtx, done := context.WithTimeout(ctx, 5*time.Second)
					delay, testErr := s.core.TestNode(nodeCtx, node, testURL)
					result.Milliseconds = delay
					result.Status = "success"
					if testErr != nil {
						result.Status = "failed"
						var timeout net.Error
						if errors.Is(testErr, context.DeadlineExceeded) || errors.Is(nodeCtx.Err(), context.DeadlineExceeded) || (errors.As(testErr, &timeout) && timeout.Timeout()) {
							result.Status = "timeout"
						}
					}
					done()
					<-slots
				}
				select {
				case results <- result:
				case <-ctx.Done():
					return
				}
			}
		}()
	}
	go func() { workers.Wait(); close(results) }()
	for result := range results {
		if ctx.Err() == nil {
			publish(result)
		}
	}
	return ctx.Err()
}

package desktop

import (
	"context"
	"fmt"

	"clashgo/internal/model"
)

type delayJob struct {
	cancel  context.CancelFunc
	running bool
	results map[string]model.DelayResult
}

func (a *app) testGroup(group model.ProxyGroup) {
	if a.busy || a.quitting || !a.state.Running {
		return
	}
	if a.delayJobs == nil {
		a.delayJobs = make(map[string]*delayJob)
	}
	if old := a.delayJobs[group.Name]; old != nil && old.running {
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	job := &delayJob{cancel: cancel, running: true, results: make(map[string]model.DelayResult)}
	for _, node := range group.All {
		job.results[node] = model.DelayResult{Node: node, Status: "testing"}
	}
	a.delayJobs[group.Name] = job
	backend, update := a.backend, a.update
	go func() {
		defer cancel()
		err := backend.TestGroup(ctx, group.Name, func(result model.DelayResult) {
			update(func() {
				if a.delayJobs[group.Name] == job && job.running {
					job.results[result.Node] = result
				}
			})
		})
		update(func() {
			if a.delayJobs[group.Name] != job || !job.running {
				return
			}
			job.running = false
			for node, result := range job.results {
				if result.Status == "testing" {
					result.Status = "failed"
					job.results[node] = result
				}
			}
			if err != nil {
				a.status = "测速结束：" + err.Error()
			}
		})
	}()
}

func (a *app) cancelDelayTests() {
	for _, job := range a.delayJobs {
		job.running = false
		job.cancel()
	}
	a.delayJobs = nil
}

func (a *app) delayLabel(group, node string) string {
	job := a.delayJobs[group]
	if job == nil {
		return ""
	}
	result, ok := job.results[node]
	if !ok {
		return ""
	}
	switch result.Status {
	case "testing":
		return " · 测速中"
	case "success":
		return fmt.Sprintf(" · %d ms", result.Milliseconds)
	case "timeout":
		return " · 超时"
	case "skipped":
		return " · 跳过"
	default:
		return " · 失败"
	}
}

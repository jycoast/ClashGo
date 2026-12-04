package desktop

import (
	"context"
	"time"

	"github.com/egoist/mygo"
)

func (a *app) pollLoop(ctx context.Context, cancel context.CancelFunc, service Backend, show func()) {

	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			a.window.Update(func() {
				if a.quitting && !a.busy {
					if a.state.Running || a.state.Recovery {
						a.quitting = false
						show()
						return
					}
					cancel()
					mygo.App.Quit()
					return
				}
				if a.busy || a.quitting || a.polling {
					return
				}
				a.polling = true
				generation := a.generation
				go func() {
					pollCtx, done := context.WithTimeout(ctx, 12*time.Second)
					state, err := service.Poll(pollCtx)
					done()
					a.window.Update(func() {
						a.polling = false
						if generation != a.generation || a.quitting {
							return
						}
						a.state = state
						if !state.Running {
							a.cancelDelayTests()
						}
						if err != nil {
							a.status = err.Error()
						}
					})
				}()
			})
		}
	}
}

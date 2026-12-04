package desktop

import (
	"context"

	"github.com/egoist/mygo"

	"clashgo/internal/model"
)

type app struct {
	backend                            Backend
	window                             *mygo.Window
	update                             func(func())
	page, source, port, search, status string
	testURL                            string
	override                           string
	busy, quitting                     bool
	advanced, verbose, experimental    bool
	groupExpanded                      map[string]*bool
	delayJobs                          map[string]*delayJob
	selectedMode                       int // 0=rule, 1=global, 2=direct
	polling                            bool
	generation                         uint64
	state                              model.Snapshot
	info                               Info
}

// Backend is the UI's application contract. Implementations own all I/O and
// business decisions; the desktop owns input, rendering and async dispatch.
type Backend interface {
	ImportConfig(context.Context, model.Settings) error
	Start(context.Context, model.Settings) error
	Stop() error
	SetProxy(bool) error
	Poll(context.Context) (model.Snapshot, error)
	SelectNode(context.Context, string, string) error
	SetMode(context.Context, string) error
	CloseConnection(context.Context, string) error
	TestGroup(context.Context, string, func(model.DelayResult)) error
	SaveOverride(context.Context, string) error
}
type Info struct {
	DataDir, CoreVersion string
	Settings             model.Settings
	Recovery             bool
}

package core

import (
	"context"
	"encoding/json"
	"sort"

	"github.com/metacubex/mihomo/tunnel"
	"github.com/metacubex/mihomo/tunnel/statistic"

	"clashgo/internal/model"
)

func (e *Engine) Snapshot(ctx context.Context) (model.Snapshot, error) {
	runtimeState.Lock()
	defer runtimeState.Unlock()
	state := model.Snapshot{Running: runtimeState.owner == e, Logs: e.logs.text()}
	if err := ctx.Err(); err != nil {
		return state, err
	}
	if !state.Running {
		return state, nil
	}
	state.Version = Version
	state.Mode = tunnel.Mode().String()
	for name, proxy := range tunnel.Proxies() {
		data, err := json.Marshal(proxy)
		if err != nil {
			return state, err
		}
		var group model.ProxyGroup
		if err = json.Unmarshal(data, &group); err != nil {
			return state, err
		}
		if len(group.All) > 0 {
			group.Name = name
			state.Groups = append(state.Groups, group)
		}
	}
	sort.Slice(state.Groups, func(i, j int) bool { return state.Groups[i].Name < state.Groups[j].Name })
	for _, info := range statistic.DefaultManager.Snapshot().Connections {
		data, err := json.Marshal(info)
		if err != nil {
			return state, err
		}
		var conn model.Connection
		if err = json.Unmarshal(data, &conn); err != nil {
			return state, err
		}
		state.Connections = append(state.Connections, conn)
	}
	state.Up, state.Down = statistic.DefaultManager.Now()
	return state, nil
}

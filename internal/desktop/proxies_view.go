package desktop

import (
	"context"
	"strings"

	"github.com/egoist/mygo/ui"
)

func (a *app) proxyView(c *ui.Context) {
	ui.TextInput(c.Key("search"), &a.search).Placeholder("搜索节点或策略组").Label("搜索").FillWidth()
	if !a.state.Running {
		ui.Text(c, "请先启动内核")
		return
	}
	ui.Scroll(c).Fill().Children(func() {
		if len(a.state.Groups) == 0 {
			ui.Text(c, "当前配置没有策略组")
		}
		if a.groupExpanded == nil {
			a.groupExpanded = make(map[string]*bool)
		}
		for _, group := range a.state.Groups {
			open := a.groupExpanded[group.Name]
			if open == nil {
				open = new(bool)
				a.groupExpanded[group.Name] = open
			}
			ui.Column(c.Key("group-" + group.Name)).FillWidth().Gap(8).Children(func() {
				var parts ui.CollapsibleParts
				ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(8).Children(func() {
					parts = ui.CollapsibleBase(c.Key("disclosure"), open)
					parts.Trigger.Label(group.Name).Grow(1).MinWidth(0).Padding(4, 0).Gap(6).Children(func() {
						ui.Text(c, "›").Rotate(90 * parts.Progress())
						ui.Text(c, group.Name).SingleLine()
					})
					label := "测速"
					testing := a.delayJobs[group.Name] != nil && a.delayJobs[group.Name].running
					if testing {
						label = "测速中…"
					}
					ui.Button(c.Key("group-action"), label).Label(group.Name + "测速").Disabled(a.busy || a.quitting || testing).OnClick(func() {
						a.testGroup(group)
					})
				})
				parts.Panel(func() {
					ui.Grid(c).Columns(2).Gap(8).FillWidth().Children(func() {
						for _, node := range group.All {
							if a.search != "" && !strings.Contains(strings.ToLower(group.Name+" "+node), strings.ToLower(a.search)) {
								continue
							}
							label := node
							if node == group.Now {
								label = "✓ " + node
							}
							label += a.delayLabel(group.Name, node)
							ui.Button(c.Key("node-"+node), label).FillWidth().Disabled(a.busy || !strings.EqualFold(group.Type, "Selector")).OnClick(func() {
								a.run("切换节点", func(ctx context.Context) error { return a.backend.SelectNode(ctx, group.Name, node) })
							})
						}
					})
				}).FillWidth()
			})
		}
	})
}

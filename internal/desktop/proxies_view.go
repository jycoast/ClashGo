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
			ui.Collapsible(c.Key("group-"+group.Name), group.Name, open, func() {
				ui.Grid(c).Columns(2).Gap(8).FillWidth().Children(func() {
					for _, node := range group.All {
						if a.search != "" && !strings.Contains(strings.ToLower(group.Name+" "+node), strings.ToLower(a.search)) {
							continue
						}
						label := node
						if node == group.Now {
							label = "✓ " + node
						}
						ui.Button(c.Key("node-"+node), label).FillWidth().Disabled(a.busy || !strings.EqualFold(group.Type, "Selector")).OnClick(func() {
							a.run("切换节点", func(ctx context.Context) error { return a.backend.SelectNode(ctx, group.Name, node) })
						})
					}
				})
			})
		}
	})
}

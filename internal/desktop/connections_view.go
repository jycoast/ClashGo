package desktop

import (
	"context"
	"fmt"

	"github.com/egoist/mygo/ui"
)

func (a *app) connectionsView(c *ui.Context) {
	ui.Text(c, fmt.Sprintf("当前连接：%d · 每两秒刷新", len(a.state.Connections)))
	ui.Scroll(c).Fill().Children(func() {
		ui.Column(c).FillWidth().Gap(8).Children(func() {
			for _, conn := range a.state.Connections {
				ui.Row(c.Key(conn.ID)).FillWidth().Gap(12).Children(func() {
					host := conn.Metadata.Host
					if host == "" {
						host = conn.Metadata.DestinationIP
					}
					ui.Text(c, host+":"+conn.Metadata.DestinationPort+" · "+conn.Metadata.Network).Grow(1)
					ui.Button(c.Key("close"), "关闭连接").Disabled(a.busy || !a.state.Running).OnClick(func() {
						a.run("关闭连接", func(ctx context.Context) error { return a.backend.CloseConnection(ctx, conn.ID) })
					})
				})
			}
		})
	})
}

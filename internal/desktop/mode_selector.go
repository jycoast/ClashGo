package desktop

import "github.com/egoist/mygo/ui"

func (a *app) modeSelector(c *ui.Context) {
	theme := c.Theme()
	labels := []string{"规则", "全局", "直连"}
	parts := ui.SegmentedBase(c.Key("sidebar-mode"), &a.selectedMode, len(labels))
	parts.Track.Label("运行模式").Padding(2).Gap(2).
		Radius(theme.Radius).Background(theme.Surface).Border(1, theme.Border).
		Children(func() {
			for i, label := range labels {
				segment := parts.Segment(i).Label(label).Padding(4, 2).
					Radius(theme.Radius).TextColor(theme.Text)
				if a.selectedMode == i {
					segment.Background(theme.Background)
				}
				segment.Children(func() { ui.Text(c, label).SingleLine() })
			}
		})
	parts.Track.FillEqually().Width(112)
}

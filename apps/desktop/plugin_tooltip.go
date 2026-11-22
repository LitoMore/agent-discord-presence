package main

import "github.com/egoist/mygo/ui"

type tooltipPoint struct{ x, y float32 }

type pluginTooltips struct {
	previous, hovered map[uint64]tooltipPoint
}

func (tips *pluginTooltips) show(c *ui.Context, anchor ui.Element, text string) {
	if text == "" {
		return
	}
	anchor.Description(text)
	target := anchor
	at, self := ui.AnchorTop, ui.AnchorBottom
	var offset float32
	if anchor.Hovered() {
		id := anchor.ID()
		point, ok := tips.previous[id]
		if !ok {
			x, y, over := anchor.PointerPosition()
			if over {
				point.x, point.y = anchor.LocalToWindow(x, y)
				ok = true
			}
		}
		if ok {
			if tips.hovered == nil {
				tips.hovered = make(map[uint64]tooltipPoint)
			}
			tips.hovered[id] = point
			if !anchor.FocusVisible() {
				ui.Overlay(c, func() {
					target = ui.Box(c.Key(id)).Absolute().Left(point.x).Top(point.y).Size(0, 0).Invisible()
				})
				at, self, offset = ui.AnchorTopLeft, ui.AnchorBottomLeft, 10
			}
		}
	}

	theme := c.Theme()
	fill, foreground := theme.Inverse, theme.InverseText
	if fill == ui.Transparent {
		fill = theme.Text
	}
	if foreground == ui.Transparent {
		foreground = theme.Background
	}
	width, height := c.Size()
	const edge, gap = 8, 10
	ui.TooltipBase(c, anchor, func(tip ui.Element) {
		tip.AttachTo(target, at, self).AttachEdgeMargin(edge).Margin(0, 0, gap, offset).
			MaxWidth(min(theme.Space(80), width-2*edge)).MaxHeight(height/2-gap-edge).Clip().
			Padding(theme.Space(1.25), theme.Space(2)).Radius(theme.Space(1.25)).
			Background(fill).TextColor(foreground).FontSize(theme.FontSize-1).
			Shadow(0, 2, 8, 0, ui.RGBA(0, 0, 0, 0.2))
		tip.Children(func() { ui.Text(c, text).MaxLines(12) })
	})
}

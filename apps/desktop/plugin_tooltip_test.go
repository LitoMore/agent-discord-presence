package main

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestPluginTooltipUsesEntryPositionAndStaysInsideWindow(t *testing.T) {
	const width, height = 320, 200
	const text = "Installed from a local folder"
	var previous map[uint64]tooltipPoint
	tt := ui.NewTester(func(c *ui.Context) {
		tips := pluginTooltips{previous: previous}
		button := ui.Button(c, "Plugin").Absolute().Left(0).Top(0).Size(width, 44)
		tips.show(c, button, text)
		previous = tips.hovered
	}, width, height)
	shown := func() ui.Rect {
		t.Helper()
		tt.Advance(time.Second)
		r, ok := tt.Find(text)
		if !ok {
			t.Fatalf("tooltip is missing: %q", tt.Texts())
		}
		return r
	}

	tt.Move(20, 8)
	tt.Move(130, 30)
	first := shown()
	if first.X < 20 || first.X > 50 || first.Y <= 8 {
		t.Fatalf("tooltip missed the entry point near the top edge: %+v", first)
	}
	tt.Move(200, 10)
	if moved := shown(); moved != first {
		t.Fatalf("tooltip followed the mouse inside the target: %+v moved to %+v", first, moved)
	}

	tt.Move(20, 100)
	tt.Advance(time.Second)
	if tt.HasText(text) {
		t.Fatal("tooltip stayed visible after the pointer left")
	}
	tt.Move(width-3, 8)
	right := shown()
	if right.X <= first.X || right.X+right.W >= width || right.Y+right.H >= height {
		t.Fatalf("tooltip missed the new entry or was clipped: %+v", right)
	}

	tt.Move(20, 100)
	tt.Key(0, ui.KeyTab)
	keyboard := shown()
	if center := keyboard.X + keyboard.W/2; center < width/2-1 || center > width/2+1 {
		t.Fatalf("keyboard tooltip is not centered on its control: %+v", keyboard)
	}
}

func TestAgentsSourceTooltipTakesPriorityOverPluginDescription(t *testing.T) {
	a := fixtureApp()
	a.page = "Agents"
	plugin := agentDescriptor{
		ID: "dimagent", Name: "DimAgent", Installed: true, Enabled: true, Plugin: true,
		Version: "0.2.0", Description: "Dima presence integration",
	}
	plugin.Source.Type, plugin.Source.Spec = "npm-global", "npm:adp-plugin-dima"
	a.data.Agents = append(a.agents(), plugin)
	tt := ui.NewTester(a.view, 760, 820)
	name, ok := tt.Find("DimAgent")
	if !ok {
		t.Fatal("plugin row is missing")
	}
	tt.Move(name.X+4, name.Y+name.H/2)
	tt.Advance(time.Second)
	if !tt.HasText(plugin.Description) {
		t.Fatal("plugin description tooltip is missing")
	}
	badge, ok := tt.Find("npm")
	if !ok {
		t.Fatal("npm source badge is missing")
	}
	tt.Move(badge.X+badge.W/2, badge.Y+badge.H/2)
	tt.Advance(time.Second)
	if !tt.HasText(plugin.Source.Spec) || tt.HasText(plugin.Description) {
		t.Fatalf("source tooltip did not replace the description: %q", tt.Texts())
	}
	saveTestImage(t, tt, "agents-source-pointer-tooltip.png")
}

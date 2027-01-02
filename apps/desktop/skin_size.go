package main

import (
	"github.com/egoist/mygo"
)

// Compact windows, the Default settings window and the device editors
// remember separate bounds. Neither editor key is a valid skin name.
const (
	expandedMode      = ""
	defaultEditorMode = "\x00default-editor"
)

type skinSize struct {
	width, height, minWidth, minHeight int
}

// AppKit buttons sit in the card header. Keep a separate title row
// for the Windows caption and Linux desktop-specific button layouts.
func cardCaptionHeight() int {
	if windowChrome.defaultCaption {
		return 44
	}
	if !windowChrome.skinControls {
		return 52
	}
	return 0
}

func windowSizeFor(name string) skinSize {
	var size skinSize
	switch name {
	case defaultEditorMode:
		caption := cardCaptionHeight()
		return skinSize{660, 680 + caption, 612, 600 + caption}
	case defaultSkin:
		height := 228 + cardCaptionHeight()
		return skinSize{444, height, 408, height}
	case pagerSkin:
		size = skinSize{460, 316, 436, 300}
	case laserSkin:
		size = skinSize{584, 396, 540, 368}
	case orbitSkin:
		size = skinSize{596, 404, 552, 376}
	case canopySkin:
		size = skinSize{524, 520, 492, 488}
	case signalSkin:
		size = skinSize{780, 500, 760, 480}
	case litoSkin:
		size = skinSize{760, 504, 760, 504}
	default:
		return skinSize{1120, 820, 760, 620}
	}
	if !windowChrome.skinControls {
		size.height += 42
		size.minHeight += 42
	}
	return size
}

func (a *nativeApp) windowMode() string {
	if a.page == "Overview" {
		return a.validSkin(a.prefs.Skin)
	}
	if a.validSkin(a.prefs.Skin) == defaultSkin {
		return defaultEditorMode
	}
	return expandedMode
}

// Keep the center on the current monitor, including when opening settings
// from a small device parked near an edge.
func (s skinSize) centered(old, work mygo.Rectangle) mygo.Rectangle {
	if work.Width > 0 && work.Height > 0 {
		s.width = max(s.minWidth, min(s.width, work.Width))
		s.height = max(s.minHeight, min(s.height, work.Height))
	}
	x, y := old.X+(old.Width-s.width)/2, old.Y+(old.Height-s.height)/2
	if work.Width > 0 && work.Height > 0 {
		x = max(work.X, min(x, work.X+work.Width-s.width))
		y = max(work.Y, min(y, work.Y+work.Height-s.height))
	}
	return mygo.Rectangle{X: x, Y: y, Width: s.width, Height: s.height}
}

// Run after the current UI event. Changing the native frame can cause a
// synchronous layout. Keep manual sizes across switches during this run.
func (a *nativeApp) resizeForSkin() {
	w := a.bridge.main
	if w == nil || a.sizedFor == a.windowMode() {
		return
	}
	w.Update(func() {
		next := a.windowMode()
		if next == a.sizedFor || w.IsFullScreen() || a.closed.Load() {
			return
		}
		old := w.Bounds()
		if !w.IsMaximized() {
			if a.windowSizes == nil {
				a.windowSizes = make(map[string]skinSize)
			}
			prev := windowSizeFor(a.sizedFor)
			prev.width, prev.height = old.Width, old.Height
			a.windowSizes[a.sizedFor] = prev
		}
		size, ok := a.windowSizes[next]
		if !ok {
			size = windowSizeFor(next)
		}
		a.sizedFor = next
		// If settings hit a screen edge, preserve the original device location.
		// A manual move or resize establishes a new anchor.
		if old != a.autoFrame {
			a.windowAnchor = old
		}
		bounds := size.centered(a.windowAnchor, mygo.Screen.DisplayMatching(old).WorkArea)
		a.autoFrame = bounds
		w.SetMinimumSize(size.minWidth, size.minHeight)
		w.SetBounds(bounds)
	})
}

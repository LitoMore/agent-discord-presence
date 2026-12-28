//go:build windows

package main

import (
	"log"
	"syscall"
	"unsafe"

	"github.com/egoist/mygo"
)

var windowChrome = skinChromeCapabilities{
	transparent: true, inputRegions: true, skinControls: true,
	hideNativeButtons: true, classicCaption: true,
}

// Windows' left, right and bottom sizing frame is outside the client area.
// Its hidden title bar also has a thin resize strip at the client top.
// Preserve the artwork's transparent corners and interior holes.
func nativeFrameFor(outer, client mygo.Rectangle) nativeFrame {
	if client.Width <= 0 || client.Height <= 0 {
		return nativeFrame{}
	}
	left := max(0, client.X-outer.X)
	right := max(0, outer.X+outer.Width-client.X-client.Width)
	bottom := max(0, outer.Y+outer.Height-client.Y-client.Height)
	w, h := client.Width, client.Height
	f := nativeFrame{
		{X: -left, Y: 0, Width: left, Height: h + bottom},
		{X: w, Y: 0, Width: right, Height: h + bottom},
		{X: 0, Y: h, Width: w, Height: bottom},
	}
	if w > 32 && bottom > 0 {
		f[3] = mygo.Rectangle{X: 16, Y: 0, Width: w - 32, Height: bottom}
	}
	return f
}

// Bounds and ContentBounds both enumerate displays in MyGo. Cache only
// their sizing frame, independently of the artwork and its applied region.
type nativeFrameKey struct {
	window *mygo.Window
	w, h   float32
	dpi    uintptr
}

type nativeFrameCache struct {
	key   nativeFrameKey
	frame nativeFrame
	valid bool
}

func (c *nativeFrameCache) invalidate() { c.valid = false }

func (c *nativeFrameCache) get(key nativeFrameKey, sizing bool, read func() nativeFrame) nativeFrame {
	if !sizing {
		c.invalidate()
		return nativeFrame{}
	}
	// If the per-window DPI API is unavailable or fails, retain the old
	// uncached behavior rather than assume a monitor's DPI cannot change.
	if !c.valid || key.dpi == 0 || c.key != key {
		c.key, c.frame = key, read()
		c.valid = key.dpi != 0
	}
	return c.frame
}

func (c *nativeFrameCache) frameFor(w *mygo.Window, shape shapeKey) nativeFrame {
	sizing := w.IsResizable() && !w.IsMaximized() && !w.IsFullScreen() && !w.IsMinimized()
	key := nativeFrameKey{window: w, w: shape.w, h: shape.h}
	if sizing && procGetDpiForWindow.Find() == nil {
		// WM_DPICHANGED can leave the DIP dimensions unchanged and MyGo
		// exposes no per-window DPI event. This is a cheap HWND query.
		key.dpi, _, _ = procGetDpiForWindow.Call(w.NativeHandle())
	}
	return c.get(key, sizing, func() nativeFrame {
		return nativeFrameFor(w.Bounds(), w.ContentBounds())
	})
}

// Move events also matter on a single display: rounding from screen pixels
// to DIPs can change an edge by one DIP. Resize and state changes can alter
// the native frame without changing the artwork.
func observeNativeInputFrame(w *mygo.Window, in *skinInput) {
	dirty := func() {
		in.native.invalidate()
		w.Invalidate()
	}
	w.OnMove(dirty)
	w.OnResize(dirty)
	w.OnMaximize(dirty)
	w.OnUnmaximize(dirty)
	w.OnEnterFullScreen(dirty)
	w.OnLeaveFullScreen(dirty)
	w.OnMinimize(dirty)
	w.OnRestore(dirty)
	w.OnShow(dirty)
	off := mygo.Screen.OnDisplaysChanged(dirty)
	w.OnClosed(off)
}

// Match MyGo v0.9's hidden-titlebar topEdge height at the current window
// DPI. It owns an actual child HWND above the UI; drawing over it does
// not make the caption buttons clickable. Allow a pixel beyond the edge,
// rounding up into DIPs so native hit-test and UI never overlap.
func classicCaptionTopInset(w *mygo.Window) float32 {
	if w != nil && (!w.IsResizable() || w.IsMaximized() || w.IsFullScreen()) {
		return 0
	}
	dpi := 96
	if w != nil && procGetDpiForWindow.Find() == nil {
		if d, _, _ := procGetDpiForWindow.Call(w.NativeHandle()); d != 0 {
			dpi = int(d)
		} else {
			dpi = systemDPI()
		}
	} else if w != nil {
		dpi = systemDPI()
	}
	border := (8*dpi + 48) / 96 // MyGo's fallback, in physical pixels.
	if w != nil && procGetSystemMetricsForDpi.Find() == nil {
		frame, _, _ := procGetSystemMetricsForDpi.Call(33, uintptr(dpi))   // SM_CYSIZEFRAME
		padding, _, _ := procGetSystemMetricsForDpi.Call(92, uintptr(dpi)) // SM_CXPADDEDBORDER
		if frame+padding > 0 {
			border = int(frame + padding)
		}
	}
	return captionInsetDIP(border, dpi)
}

func systemDPI() int {
	if procGetDpiForSystem.Find() == nil {
		if d, _, _ := procGetDpiForSystem.Call(); d != 0 {
			return int(d)
		}
	}
	return 96
}

func captionInsetDIP(border, dpi int) float32 {
	if border <= 0 || dpi <= 0 {
		return 0
	}
	return float32(((border+1)*96 + dpi - 1) / dpi)
}

var (
	procGetDpiForWindow        = syscall.NewLazyDLL("user32.dll").NewProc("GetDpiForWindow")
	procGetDpiForSystem        = syscall.NewLazyDLL("user32.dll").NewProc("GetDpiForSystem")
	procGetSystemMetricsForDpi = syscall.NewLazyDLL("user32.dll").NewProc("GetSystemMetricsForDpi")
)

var (
	procDwmSetWindowAttribute = syscall.NewLazyDLL("dwmapi.dll").NewProc("DwmSetWindowAttribute")
)

const (
	dwmwaNCRenderingPolicy      = 2
	dwmwaWindowCornerPreference = 33
	dwmwaBorderColor            = 34

	dwmNCRPUseWindowStyle = 0
	dwmNCRPDisabled       = 1

	dwmWCPDefault    = 0
	dwmWCPDoNotRound = 1

	dwmColorDefault = uint32(0xFFFFFFFF)
	dwmColorNone    = uint32(0xFFFFFFFE)
)

// setNativeButtonsHidden is unnecessary on Windows: HideWindowButtons already
// keeps MyGo's caption buttons off the window from creation.
func setNativeButtonsHidden(*mygo.Window, bool) {}

func syncSkinWindowAppearance(w *mygo.Window, shaped bool) {
	material := mygo.VibrancySidebar
	if shaped {
		material = mygo.VibrancyNone
	}
	w.SetVibrancy(material)
	syncShapedWindowFrame(w, shaped)
}

// Remove the DWM decorations around shaped skin windows. Classic keeps
// the native frame; optional attributes have a best-effort fallback.
func syncShapedWindowFrame(w *mygo.Window, shaped bool) {
	hwnd := w.NativeHandle()
	if hwnd == 0 || procDwmSetWindowAttribute.Find() != nil {
		return
	}
	policy := uint32(dwmNCRPUseWindowStyle)
	border := dwmColorDefault
	corner := uint32(dwmWCPDefault)
	if shaped {
		policy = dwmNCRPDisabled
		border = dwmColorNone
		corner = dwmWCPDoNotRound
	}
	setDwmAttribute(hwnd, dwmwaNCRenderingPolicy, &policy, false)
	setDwmAttribute(hwnd, dwmwaBorderColor, &border, true)
	setDwmAttribute(hwnd, dwmwaWindowCornerPreference, &corner, true)
}

// Keep the pointer typed until the syscall expression, so the compiler
// preserves its lifetime across the native call. DWM returns an HRESULT,
// not GetLastError. Border and corner preferences are optional (Windows 11).
func setDwmAttribute(hwnd uintptr, attr uint32, value *uint32, optional bool) {
	hr, _, _ := procDwmSetWindowAttribute.Call(hwnd, uintptr(attr), uintptr(unsafe.Pointer(value)), unsafe.Sizeof(*value))
	if reportDwmFailure(uint32(hr), optional) {
		log.Printf("DwmSetWindowAttribute(%d) failed: HRESULT 0x%08x", attr, uint32(hr))
	}
}

func reportDwmFailure(hr uint32, optional bool) bool {
	// E_INVALIDARG/E_NOTIMPL: older Windows leaves optional attributes unchanged.
	return int32(hr) < 0 && !(optional && (hr == 0x80070057 || hr == 0x80004001))
}

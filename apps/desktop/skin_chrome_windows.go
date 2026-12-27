//go:build windows

package main

import (
	"syscall"
	"unsafe"

	"github.com/egoist/mygo"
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

// syncShapedWindowFrame removes the DWM border, rounded corners and drop shadow
// around a shaped skin window, so only the transparent skin silhouette shows.
// Classic keeps the native window frame.
func syncShapedWindowFrame(w *mygo.Window, shaped bool) {
	hwnd := w.NativeHandle()
	if hwnd == 0 || procDwmSetWindowAttribute.Find() != nil {
		return
	}
	policy := int32(dwmNCRPUseWindowStyle)
	border := dwmColorDefault
	corner := int32(dwmWCPDefault)
	if shaped {
		policy = dwmNCRPDisabled
		border = dwmColorNone
		corner = dwmWCPDoNotRound
	}
	setDwmAttribute(hwnd, dwmwaNCRenderingPolicy, uintptr(unsafe.Pointer(&policy)))
	setDwmAttribute(hwnd, dwmwaBorderColor, uintptr(unsafe.Pointer(&border)))
	setDwmAttribute(hwnd, dwmwaWindowCornerPreference, uintptr(unsafe.Pointer(&corner)))
}

func setDwmAttribute(hwnd uintptr, attr uint32, value uintptr) {
	procDwmSetWindowAttribute.Call(hwnd, uintptr(attr), value, 4)
}

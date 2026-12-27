package main

import (
	"github.com/ebitengine/purego/objc"
	"github.com/egoist/mygo"
)

// MyGo's HideWindowButtons option only applies at creation. Keep AppKit's
// actual controls only on Classic.
func setNativeButtonsHidden(w *mygo.Window, hidden bool) {
	ns := objc.ID(w.NativeHandle())
	if ns == 0 {
		return
	}
	for i := 0; i < 3; i++ {
		button := ns.Send(objc.RegisterName("standardWindowButton:"), i)
		if button != 0 {
			button.Send(objc.RegisterName("setHidden:"), hidden)
		}
	}
}

func syncShapedWindowFrame(*mygo.Window, bool) {}

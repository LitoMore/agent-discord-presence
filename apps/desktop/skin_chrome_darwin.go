package main

import (
	"github.com/ebitengine/purego/objc"
	"github.com/egoist/mygo"
)

var windowChrome = skinChromeCapabilities{
	transparent: true, inputRegions: true, skinControls: true,
	switchNativeButtons: true,
}

type nativeFrameCache struct{}

func (*nativeFrameCache) frameFor(*mygo.Window, shapeKey) nativeFrame { return nativeFrame{} }
func observeNativeInputFrame(*mygo.Window, *skinInput)                {}

func syncSkinWindowAppearance(w *mygo.Window, shaped bool) {
	material := mygo.VibrancySidebar
	if shaped {
		material = mygo.VibrancyNone
	}
	w.SetVibrancy(material)
}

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

func classicCaptionTopInset(*mygo.Window) float32 { return 0 }

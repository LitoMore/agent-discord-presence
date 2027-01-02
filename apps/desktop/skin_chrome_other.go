//go:build !darwin && !windows

package main

import "github.com/egoist/mygo"

// Other platforms retain the existing opaque/native-titlebar fallback until
// their transparent window and input behavior are validated.
var windowChrome = skinChromeCapabilities{}

func setNativeButtonsHidden(*mygo.Window, bool)   {}
func syncSkinWindowAppearance(*mygo.Window, bool) {}

type nativeFrameCache struct{}

func (*nativeFrameCache) frameFor(*mygo.Window, shapeKey) nativeFrame { return nativeFrame{} }
func observeNativeInputFrame(*mygo.Window, *skinInput)                {}

func defaultCaptionTopInset(*mygo.Window) float32 { return 0 }

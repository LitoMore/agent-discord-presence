//go:build !darwin && !windows

package main

import "github.com/egoist/mygo"

func setNativeButtonsHidden(*mygo.Window, bool) {}

func syncShapedWindowFrame(*mygo.Window, bool) {}

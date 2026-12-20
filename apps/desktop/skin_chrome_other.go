//go:build !darwin

package main

import "github.com/egoist/mygo"

func setNativeButtonsHidden(*mygo.Window, bool) {}

package main

import (
	"embed"
	"fmt"

	"github.com/egoist/mygo/ui"
)

//go:embed assets/agents/* assets/brand/* assets/skins/*.webp assets/skins/thumbs/*.webp assets/skins/icons/*
var iconAssets embed.FS

type agentArtwork struct{ Light, Dark ui.ImageSource }

func mustIconData(path string) []byte {
	data, err := iconAssets.ReadFile("assets/" + path)
	if err != nil {
		panic(err)
	}
	return data
}

func mustBitmap(path string) *ui.Bitmap {
	data := mustIconData(path)
	bitmap, err := ui.DecodeBitmap(data)
	if err != nil {
		panic(fmt.Sprintf("icon %s: %v", path, err))
	}
	return bitmap
}
func mustVector(path string) *ui.SVG {
	return ui.MustParseSVG(mustIconData(path))
}

var presenceLogo = mustBitmap("brand/logo.webp")
var brandArt = map[string]agentArtwork{
	"codex":            {mustBitmap("agents/codex-color.png"), mustBitmap("agents/codex-color.png")},
	"claude-code":      {mustBitmap("agents/claude-code.png"), mustBitmap("agents/claude-code.png")},
	"opencode":         {mustVector("agents/opencode-light.svg"), mustVector("agents/opencode-dark.svg")},
	"pi":               {mustVector("agents/pi.svg"), mustVector("agents/pi.svg")},
	"antigravity":      {mustBitmap("agents/antigravity-color.png"), mustBitmap("agents/antigravity-color.png")},
	"deepseek-harness": {mustBitmap("agents/deepseek-color.png"), mustBitmap("agents/deepseek-color.png")},
}

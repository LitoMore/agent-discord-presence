package main

import "github.com/egoist/mygo/ui"

// Use filled paths at small sizes: the symbols should read as clearly on
// the two ink colors of a pager as they do over the wood or metal finishes.
func symbol(path string) *ui.SVG {
	return ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24"><path fill="currentColor" fill-rule="evenodd" d="` + path + `"/></svg>`))
}

var windowSymbols = []*ui.SVG{
	symbol("M5 2L12 9L19 2L22 5L15 12L22 19L19 22L12 15L5 22L2 19L9 12L2 5Z"),
	symbol("M2 10H22V14H2Z"),
	symbol("M2 2H11V5H5V11H2ZM22 22H13V19H19V13H22ZM13 2H22V11H19V5H13ZM2 13H5V19H11V22H2Z"),
}
var skinSymbols = map[string]*ui.SVG{
	"bell":   symbol("M10 3Q12 0 14 3Q19 4 19 11Q19 15 22 17V19H2V17Q5 15 5 11Q5 4 10 3ZM9 20H15Q12 26 9 20M8 13H10V9Q10 7 12 6Q8 6 8 10Z"),
	"heart":  symbol("M2 5H5V2H10V5H14V2H19V5H22V12H19V15H16V18H14V21H10V18H8V15H5V12H2ZM5 6V9H8V6Z"),
	"flash":  symbol("M9 1H20L13 10H21L5 24L10 14H3Z"),
	"star":   symbol("M12 0Q13 10 23 12Q13 13 12 24Q11 13 1 12Q11 10 12 0Z"),
	"meters": symbol("M2 8H5V16H2ZM7 3H10V21H7ZM12 6H15V18H12ZM17 1H20V23H17Z"),
	"leaf":   symbol("M3 17Q-1 5 12 4L22 1Q24 21 7 20L4 23L2 21L16 8Z"),
	"play":   symbol("M4 3L21 12L4 21Z"),
	"stop":   symbol("M4 4H20V20H4Z"),
	"next":   symbol("M5 3H10V6H13V9H17V15H13V18H10V21H5V16H8V13H11V11H8V8H5Z"),
	"paw":    symbol("M5 18Q12 4 19 18Q22 24 12 21Q2 24 5 18ZM3 7A2.5 3 0 1 1 3 13A2.5 3 0 1 1 3 7ZM9 2A2.4 3 0 1 1 9 8A2.4 3 0 1 1 9 2ZM15 2A2.4 3 0 1 1 15 8A2.4 3 0 1 1 15 2ZM21 7A2.5 3 0 1 1 21 13A2.5 3 0 1 1 21 7Z"),
}

var skinSymbolNames = map[string][3]string{
	signalSkin:   {"meters", "adjust", "play"},
	litoSkin:     {"radio", "refresh", "heart"},
	modMotif:     {"flash", "meters", "next"},
	bowMotif:     {"bell", "paw", "heart"},
	fireflyMotif: {"star", "leaf", "star"},
	canopySkin:   {"bell", "leaf", "leaf"},
	laserSkin:    {"stop", "meters", "play"},
	orbitSkin:    {"radio", "star", "star"},
}

func (a *nativeApp) skinSymbol(action string) *ui.SVG {
	if set, ok := skinSymbolNames[a.skinMotif()]; ok {
		index := 0
		switch action {
		case "refresh":
			index = 1
		case "pin":
			index = 2
		case "radio":
			if a.skinMotif() == laserSkin && !a.running() {
				return skinSymbols["play"]
			}
		default:
			return icons[action]
		}
		if art := skinSymbols[set[index]]; art != nil {
			return art
		}
		return icons[set[index]]
	}
	return icons[action]
}

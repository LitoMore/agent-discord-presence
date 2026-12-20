package main

import (
	"bytes"
	"fmt"
	"image"
	"image/draw"
	"image/png"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	xdraw "golang.org/x/image/draw"
)

// A sibling <stem>.agents directory works with or without <stem>.json.
// Keep disk names separate from built-in IDs, translated labels and agent IDs.
func packKey(stem string) string { return "file:" + stem }

type agentPack map[string]map[string]*ui.Bitmap

var markFile = regexp.MustCompile(`^([a-z][a-z0-9-]{0,63})((?:\.(?:selected|inactive))?(?:\.(?:light|dark))?)\.png$`)

func (p agentPack) icon(id string, selected, dark bool) *ui.Bitmap {
	state, theme := ".inactive", ".light"
	if selected {
		state = ".selected"
	}
	if dark {
		theme = ".dark"
	}
	for _, variant := range []string{state + theme, state, theme, ""} {
		if img := p[id][variant]; img != nil {
			return img
		}
	}
	return nil
}

// Only read regular files directly under the selected directory. During
// import, stage those same validated bytes, ignoring unrelated files.
func readAgentPack(dir, stage string) (agentPack, error) {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, err
	}
	defer root.Close()
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	pack := agentPack{}
	count := 0
	for _, entry := range entries {
		name := entry.Name()
		parts := markFile.FindStringSubmatch(name)
		if parts == nil {
			continue
		}
		count++
		if count > 64 {
			return nil, fmt.Errorf("maximum 64 icons per pack")
		}
		data, err := readSkinFile(root, name, 1<<20)
		if err != nil {
			return nil, err
		}
		cfg, err := png.DecodeConfig(bytes.NewReader(data))
		if err != nil || cfg.Width != cfg.Height || cfg.Width > 1024 {
			return nil, fmt.Errorf("%s: expected a square PNG up to 1024 px", name)
		}
		img, err := png.Decode(bytes.NewReader(data))
		if err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		if cfg.Width > 96 {
			thumb := image.NewRGBA(image.Rect(0, 0, 96, 96))
			xdraw.ApproxBiLinear.Scale(thumb, thumb.Bounds(), img, img.Bounds(), draw.Src, nil)
			img = thumb
		}
		id := parts[1]
		if pack[id] == nil {
			pack[id] = map[string]*ui.Bitmap{}
		}
		pack[id][parts[2]] = ui.NewBitmap(img)
		if stage != "" {
			if err := os.WriteFile(filepath.Join(stage, name), data, 0600); err != nil {
				return nil, err
			}
		}
	}
	if count == 0 {
		return nil, fmt.Errorf("no agent PNGs found")
	}
	return pack, nil
}

func (a *nativeApp) importAgentPack(path, id string) (string, error) {
	dest := a.skinDir()
	stem := strings.TrimSuffix(filepath.Base(path), ".agents")
	if id != "" {
		if !markFile.MatchString(id+".png") || strings.Contains(id, ".") {
			return "", fmt.Errorf("invalid agent ID")
		}
		stem = strings.TrimSuffix(filepath.Base(path), filepath.Ext(path)) + " (" + id + ")"
	}
	if dest == "" || stem == "" || !filepath.IsLocal(stem) || stem == "." {
		return "", fmt.Errorf("invalid pack directory")
	}
	if err := os.MkdirAll(dest, 0700); err != nil {
		return "", err
	}
	target := filepath.Join(dest, stem+".agents")
	if _, err := os.Lstat(target); !os.IsNotExist(err) {
		return "", fmt.Errorf("%s.agents already exists", stem)
	}
	stage, err := os.MkdirTemp(dest, ".import-")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(stage)
	source, copyTo := path, stage
	if id != "" {
		// Normalize a single file to the chosen agent's name. Validate the
		// staged pack with the same loader as a manually installed folder.
		root, err := os.OpenRoot(filepath.Dir(path))
		if err != nil {
			return "", err
		}
		defer root.Close()
		data, err := readSkinFile(root, filepath.Base(path), 1<<20)
		if err != nil {
			return "", err
		}
		if err = os.WriteFile(filepath.Join(stage, id+".png"), data, 0600); err != nil {
			return "", err
		}
		source, copyTo = stage, ""
	}
	pack, err := readAgentPack(source, copyTo)
	if err != nil {
		return "", err
	}
	if err = os.Rename(stage, target); err != nil {
		return "", err
	}
	if a.agentPacks == nil {
		a.agentPacks = map[string]agentPack{}
	}
	key := packKey(stem)
	a.agentPacks[key] = pack
	return key, nil
}

func (a *nativeApp) importAgentIcons() {
	if a.bridge.main == nil {
		return
	}
	id := a.markTarget
	opts := mygo.OpenDialogOptions{Parent: a.bridge.main, Title: a.t("Import icon folder"), Directory: id == ""}
	if id != "" {
		opts.Title = a.t("Import PNG")
		opts.Filters = []mygo.FileFilter{{Name: "PNG", Extensions: []string{"png"}}}
	}
	paths, err := mygo.Dialog.Open(opts)
	if err == nil && len(paths) == 1 {
		var key string
		key, err = a.importAgentPack(paths[0], id)
		if err == nil {
			a.chooseAgentPack(id, key)
		}
	}
	if err != nil {
		a.markError = err.Error()
	}
}

func (a *nativeApp) validateAgentIcons() {
	valid := func(key, id string) bool {
		if slices.Contains(skins, key) {
			return true
		}
		pack := a.agentPacks[key]
		return pack != nil && (id == "" || pack[id] != nil)
	}
	if !valid(a.prefs.AgentIconPack, "") {
		a.prefs.AgentIconPack = ""
	}
	for id, key := range a.prefs.AgentIcons {
		if !valid(key, id) {
			delete(a.prefs.AgentIcons, id)
		}
	}
}

func (a *nativeApp) chooseAgentPack(id, key string) {
	if id == "" {
		a.prefs.AgentIconPack = key
	} else if key == "" {
		delete(a.prefs.AgentIcons, id)
	} else {
		if a.prefs.AgentIcons == nil {
			a.prefs.AgentIcons = map[string]string{}
		}
		a.prefs.AgentIcons[id] = key
	}
	a.markRevision++
	a.markError = ""
	a.savePreferences()
}

func (a *nativeApp) markChoice(id string) string {
	if key := a.prefs.AgentIcons[id]; key != "" {
		return key
	}
	return a.prefs.AgentIconPack
}

// Missing variants fall back through the active skin, then its standard
// treatment. A partial imported set can override just one agent.
func (a *nativeApp) resolveMark(key, id string, selected, dark bool) (string, *ui.Bitmap) {
	if key != "" {
		if img := a.agentPacks[key].icon(id, selected, dark); img != nil {
			return key, img
		}
		if slices.Contains(skins, key) {
			return key, nil
		}
	}
	name := a.validSkin(a.prefs.Skin)
	if p := a.userSkins[name]; p != nil {
		if img := a.agentPacks[p.agentPack].icon(id, selected, dark); img != nil {
			return p.agentPack, img
		}
		return "", nil
	}
	return name, nil
}

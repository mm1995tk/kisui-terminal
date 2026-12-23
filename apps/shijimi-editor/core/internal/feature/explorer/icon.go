package explorer

import (
	"path/filepath"
	"strings"
)

// Icon is a Nerd Font glyph and its color. kind names the icon so a theme
// can override it (IconOverride).
type Icon struct {
	kind  string
	Glyph string
	Color string
}

var (
	iconFolder     = Icon{kind: "folder", Glyph: "", Color: "#7aa2c8"}
	iconFolderOpen = Icon{kind: "folder-open", Glyph: "", Color: "#7aa2c8"}
	iconDefault    = Icon{kind: "default", Glyph: "", Color: "#a0a0a0"}
)

var (
	icoGo       = Icon{kind: "go", Glyph: "", Color: "#00add8"}
	icoNix      = Icon{kind: "nix", Glyph: "", Color: "#7ebae4"}
	icoMarkdown = Icon{kind: "markdown", Glyph: "", Color: "#519aba"}
	icoImage    = Icon{kind: "image", Glyph: "", Color: "#a074c4"}
	icoJSON     = Icon{kind: "json", Glyph: "", Color: "#cbcb41"}
	icoConfig   = Icon{kind: "config", Glyph: "", Color: "#9aa5b1"}
	icoShell    = Icon{kind: "shell", Glyph: "", Color: "#89e051"}
	icoLock     = Icon{kind: "lock", Glyph: "", Color: "#9aa5b1"}
	icoGit      = Icon{kind: "git", Glyph: "", Color: "#f1502f"}
	icoJS       = Icon{kind: "js", Glyph: "", Color: "#cbcb41"}
	icoTS       = Icon{kind: "ts", Glyph: "", Color: "#519aba"}
	icoPython   = Icon{kind: "python", Glyph: "", Color: "#ffbc03"}
	icoRust     = Icon{kind: "rust", Glyph: "", Color: "#dea584"}
	icoHTML     = Icon{kind: "html", Glyph: "", Color: "#e44d26"}
	icoCSS      = Icon{kind: "css", Glyph: "", Color: "#42a5f5"}
	icoText     = Icon{kind: "text", Glyph: "", Color: "#a0a0a0"}
	icoPDF      = Icon{kind: "pdf", Glyph: "", Color: "#e45649"}
	icoArchive  = Icon{kind: "archive", Glyph: "", Color: "#c9a26d"}
	icoLicense  = Icon{kind: "license", Glyph: "", Color: "#d0bf41"}
)

// iconByName matches whole file names (lower-case) and wins over extensions.
var iconByName = map[string]Icon{
	"go.mod":         icoGo,
	"go.sum":         icoGo,
	"flake.lock":     icoNix,
	"license":        icoLicense,
	"makefile":       icoConfig,
	"dockerfile":     icoConfig,
	".gitignore":     icoGit,
	".gitattributes": icoGit,
	".gitmodules":    icoGit,
}

// iconByExt is keyed by lower-case extension without the dot.
var iconByExt = map[string]Icon{
	"go": icoGo, "nix": icoNix, "md": icoMarkdown, "markdown": icoMarkdown,
	"png": icoImage, "jpg": icoImage, "jpeg": icoImage, "gif": icoImage,
	"webp": icoImage, "bmp": icoImage, "svg": icoImage, "ico": icoImage,
	"json": icoJSON, "toml": icoConfig, "yaml": icoConfig, "yml": icoConfig,
	"sh": icoShell, "bash": icoShell, "zsh": icoShell,
	"lock": icoLock, "js": icoJS, "mjs": icoJS, "ts": icoTS, "tsx": icoTS,
	"py": icoPython, "rs": icoRust, "html": icoHTML, "css": icoCSS,
	"txt": icoText, "pdf": icoPDF,
	"zip": icoArchive, "tar": icoArchive, "gz": icoArchive,
}

// IconOverride replaces parts of an icon in a theme. Empty fields keep the
// default.
type IconOverride struct {
	Glyph, Color string
}

// IconFor picks the icon for a tree node, with the override a theme has for
// its kind applied.
func IconFor(n *Node, overrides map[string]IconOverride) Icon {
	ic := baseIconFor(n)
	o, ok := overrides[ic.kind]
	if !ok {
		return ic
	}
	if o.Glyph != "" {
		ic.Glyph = o.Glyph
	}
	if o.Color != "" {
		ic.Color = o.Color
	}
	return ic
}

// IconKinds are the kinds of icon a theme can override.
func IconKinds() map[string]bool {
	kinds := map[string]bool{iconFolder.kind: true, iconFolderOpen.kind: true, iconDefault.kind: true}
	for _, ic := range iconByName {
		kinds[ic.kind] = true
	}
	for _, ic := range iconByExt {
		kinds[ic.kind] = true
	}
	return kinds
}

// baseIconFor picks the theme-independent icon for a tree node.
func baseIconFor(n *Node) Icon {
	if n.isDir {
		if n.expanded {
			return iconFolderOpen
		}
		return iconFolder
	}
	name := strings.ToLower(n.Name)
	if ic, ok := iconByName[name]; ok {
		return ic
	}
	if ic, ok := iconByExt[strings.TrimPrefix(filepath.Ext(name), ".")]; ok {
		return ic
	}
	return iconDefault
}

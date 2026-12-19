package core

import (
	"path/filepath"
	"strings"
)

// fileIcon is a Nerd Font glyph and its color. kind names the icon so a theme
// can override it (see Theme.Icons).
type fileIcon struct {
	kind  string
	Glyph string
	Color string
}

var (
	iconFolder     = fileIcon{kind: "folder", Glyph: "", Color: "#7aa2c8"}
	iconFolderOpen = fileIcon{kind: "folder-open", Glyph: "", Color: "#7aa2c8"}
	iconDefault    = fileIcon{kind: "default", Glyph: "", Color: "#a0a0a0"}
)

var (
	IcoGo       = fileIcon{kind: "go", Glyph: "", Color: "#00add8"}
	icoNix      = fileIcon{kind: "nix", Glyph: "", Color: "#7ebae4"}
	icoMarkdown = fileIcon{kind: "markdown", Glyph: "", Color: "#519aba"}
	icoImage    = fileIcon{kind: "image", Glyph: "", Color: "#a074c4"}
	icoJSON     = fileIcon{kind: "json", Glyph: "", Color: "#cbcb41"}
	icoConfig   = fileIcon{kind: "config", Glyph: "", Color: "#9aa5b1"}
	icoShell    = fileIcon{kind: "shell", Glyph: "", Color: "#89e051"}
	icoLock     = fileIcon{kind: "lock", Glyph: "", Color: "#9aa5b1"}
	icoGit      = fileIcon{kind: "git", Glyph: "", Color: "#f1502f"}
	icoJS       = fileIcon{kind: "js", Glyph: "", Color: "#cbcb41"}
	icoTS       = fileIcon{kind: "ts", Glyph: "", Color: "#519aba"}
	icoPython   = fileIcon{kind: "python", Glyph: "", Color: "#ffbc03"}
	icoRust     = fileIcon{kind: "rust", Glyph: "", Color: "#dea584"}
	icoHTML     = fileIcon{kind: "html", Glyph: "", Color: "#e44d26"}
	icoCSS      = fileIcon{kind: "css", Glyph: "", Color: "#42a5f5"}
	icoText     = fileIcon{kind: "text", Glyph: "", Color: "#a0a0a0"}
	icoPDF      = fileIcon{kind: "pdf", Glyph: "", Color: "#e45649"}
	icoArchive  = fileIcon{kind: "archive", Glyph: "", Color: "#c9a26d"}
	icoLicense  = fileIcon{kind: "license", Glyph: "", Color: "#d0bf41"}
)

// iconByName matches whole file names (lower-case) and wins over extensions.
var iconByName = map[string]fileIcon{
	"go.mod":         IcoGo,
	"go.sum":         IcoGo,
	"flake.lock":     icoNix,
	"license":        icoLicense,
	"makefile":       icoConfig,
	"dockerfile":     icoConfig,
	".gitignore":     icoGit,
	".gitattributes": icoGit,
	".gitmodules":    icoGit,
}

// iconByExt is keyed by lower-case extension without the dot.
var iconByExt = map[string]fileIcon{
	"go": IcoGo, "nix": icoNix, "md": icoMarkdown, "markdown": icoMarkdown,
	"png": icoImage, "jpg": icoImage, "jpeg": icoImage, "gif": icoImage,
	"webp": icoImage, "bmp": icoImage, "svg": icoImage, "ico": icoImage,
	"json": icoJSON, "toml": icoConfig, "yaml": icoConfig, "yml": icoConfig,
	"sh": icoShell, "bash": icoShell, "zsh": icoShell,
	"lock": icoLock, "js": icoJS, "mjs": icoJS, "ts": icoTS, "tsx": icoTS,
	"py": icoPython, "rs": icoRust, "html": icoHTML, "css": icoCSS,
	"txt": icoText, "pdf": icoPDF,
	"zip": icoArchive, "tar": icoArchive, "gz": icoArchive,
}

// IconFor picks the icon for a tree node, with the active theme's override
// applied.
func IconFor(n *Node) fileIcon {
	return themedIcon(baseIconFor(n))
}

// themedIcon applies the active theme's override for ic, if it has one.
func themedIcon(ic fileIcon) fileIcon {
	o, ok := CurTheme.Icons[ic.kind]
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

// baseIconFor picks the theme-independent icon for a tree node.
func baseIconFor(n *Node) fileIcon {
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

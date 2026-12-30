package theme

// The built-in themes.

// DarkPlus is the Dark+ theme of VS Code.
var DarkPlus = Theme{
	Name:     "dark-plus",
	EditorBg: "#1e1e1e", EditorFg: "#d4d4d4", SideBg: "#252526", SideFg: "#cccccc",
	TabBarBg: "#252526", TabInact: "#2d2d2d", TabInactFg: "#969696",
	Accent: "#007acc", LineNo: "#858585", LineNoCur: "#c6c6c6", CurLine: "#2a2d2e", IndentGuide: "#404040", IndentGuideCur: "#707070",
	Selection: "#264f78", Match: "#613214", MatchNow: "#9e6a03", Border: "#3c3c3c",
	PaletteBg: "#252526", ListSel: "#04395e", ListSelUnf: "#37373d",
	Dirty: "#e2c08d", Error: "#f48771",
	Strong: "#ffffff", SubSel: "#bbbbbb", SideTitle: "#bbbbbb", Dim: "#6e6e6e",
	Heading: "#9cdcfe", PanelTitle: "#e7e7e7", PanelCmd: "#4ec9b0", PaletteHi: "#2aaaff",
	AccentFg: "#ffffff", StatusErrBg: "#c72e0f", Cursor: "#aeafad", CursorFg: "#1e1e1e",
	ModeNormal: "#569cd6", ModeInsert: "#73c991", ModeSelect: "#e2c08d",
	GitAdded: "#73c991", GitDeleted: "#c74e39", Renamed: "#d2a8ff",
	DiagError: "#f14c4c", DiagWarn: "#cca700", DiagInfo: "#3794ff",
	HoverCodeBg: "#151515", HoverInline: "#ce9178", HoverHead: "#569cd6", HoverRule: "#5a5a5a",
	AddBg: "#203a27", DelBg: "#3d2125", AddSign: "#3fb950", DelSign: "#f85149",
	HunkFg: "#79c0ff", HunkBg: "#1d2733", NoteBg: "#2b2b31",
	AddWordBg: "#2f6b3c", DelWordBg: "#7a2e35", ModSign: "#3794ff", BarView: "#45494e",
	Point: "#e2b93d", PointBg: "#4a3d12",
	Mark: "#c586ff", MarkBg: "#2f2442",
	Syntax: SyntaxColors{
		Text: "#d4d4d4", Comment: "#6a9955", Preproc: "#c586c0", Keyword: "#569cd6",
		Namespace: "#c586c0", Type: "#4ec9b0", Name: "#9cdcfe", Function: "#dcdcaa",
		Const: "#4fc1ff", String: "#ce9178", Escape: "#d7ba7d", Number: "#b5cea8", Control: "#c586c0",
	},
	Icons: nil,
}

// GithubDark is the dark theme of GitHub.
var GithubDark = Theme{
	Name:     "github-dark",
	EditorBg: "#0d1117", EditorFg: "#c9d1d9", SideBg: "#010409", SideFg: "#c9d1d9",
	TabBarBg: "#010409", TabInact: "#161b22", TabInactFg: "#8b949e",
	Accent: "#1f6feb", LineNo: "#6e7681", LineNoCur: "#c9d1d9", CurLine: "#161b22", IndentGuide: "#30363d", IndentGuideCur: "#6e7681",
	Selection: "#264466", Match: "#5a4a10", MatchNow: "#9e6a03", Border: "#30363d",
	PaletteBg: "#161b22", ListSel: "#1f3a5f", ListSelUnf: "#21262d",
	Dirty: "#e3b341", Error: "#ff7b72",
	Strong: "#f0f6fc", SubSel: "#b1bac4", SideTitle: "#8b949e", Dim: "#6e7681",
	Heading: "#79c0ff", PanelTitle: "#f0f6fc", PanelCmd: "#7ee787", PaletteHi: "#58a6ff",
	AccentFg: "#ffffff", StatusErrBg: "#da3633", Cursor: "#58a6ff", CursorFg: "#0d1117",
	ModeNormal: "#58a6ff", ModeInsert: "#3fb950", ModeSelect: "#e3b341",
	GitAdded: "#3fb950", GitDeleted: "#f85149", Renamed: "#d2a8ff",
	DiagError: "#f85149", DiagWarn: "#d29922", DiagInfo: "#58a6ff",
	HoverCodeBg: "#010409", HoverInline: "#a5d6ff", HoverHead: "#79c0ff", HoverRule: "#484f58",
	AddBg: "#1a3b2a", DelBg: "#2d1214", AddSign: "#3fb950", DelSign: "#f85149",
	HunkFg: "#79c0ff", HunkBg: "#121d2f", NoteBg: "#161b22",
	AddWordBg: "#287140", DelWordBg: "#6e2027", ModSign: "#58a6ff", BarView: "#30363d",
	Point: "#d29922", PointBg: "#3f3210",
	Mark: "#bc8cff", MarkBg: "#271d3d",
	Syntax: SyntaxColors{
		Text: "#c9d1d9", Comment: "#8b949e", Preproc: "#ff7b72", Keyword: "#ff7b72",
		Namespace: "#ff7b72", Type: "#ffa657", Name: "#c9d1d9", Function: "#d2a8ff",
		Const: "#79c0ff", String: "#a5d6ff", Escape: "#79c0ff", Number: "#79c0ff",
		Control: "",
	},
	Icons: nil,
}

// LightPlus is the Light+ theme of VS Code.
var LightPlus = Theme{
	Name:     "light-plus",
	EditorBg: "#ffffff", EditorFg: "#000000", SideBg: "#f3f3f3", SideFg: "#616161",
	TabBarBg: "#f3f3f3", TabInact: "#ececec", TabInactFg: "#8e8e90",
	Accent: "#007acc", LineNo: "#237893", LineNoCur: "#0b216f", CurLine: "#f2f2f2", IndentGuide: "#d3d3d3", IndentGuideCur: "#939393",
	Selection: "#add6ff", Match: "#f8c9ab", MatchNow: "#a8ac94", Border: "#e5e5e5",
	PaletteBg: "#f3f3f3", ListSel: "#0060c0", ListSelUnf: "#e4e6f1",
	Dirty: "#bf8803", Error: "#e51400",
	Strong: "#000000", SubSel: "#e0e0e0", SideTitle: "#616161", Dim: "#a0a0a0",
	Heading: "#0451a5", PanelTitle: "#424242", PanelCmd: "#267f99", PaletteHi: "#0066bf",
	AccentFg: "#ffffff", StatusErrBg: "#c72e0f", Cursor: "#000000", CursorFg: "#ffffff",
	ModeNormal: "#0451a5", ModeInsert: "#2e8b57", ModeSelect: "#bf8803",
	GitAdded: "#2e8b57", GitDeleted: "#ad0707", Renamed: "#6f42c1",
	DiagError: "#e51400", DiagWarn: "#bf8803", DiagInfo: "#1a85ff",
	HoverCodeBg: "#ececec", HoverInline: "#a31515", HoverHead: "#0000ff", HoverRule: "#b0b0b0",
	AddBg: "#dafbe1", DelBg: "#ffebe9", AddSign: "#1a7f37", DelSign: "#cf222e",
	HunkFg: "#0550ae", HunkBg: "#ddf4ff", NoteBg: "#fff8c5",
	AddWordBg: "#aceebb", DelWordBg: "#ffcecb", ModSign: "#0969da", BarView: "#d0d7de",
	Point: "#bf8803", PointBg: "#fff1b0",
	Mark: "#8250df", MarkBg: "#f1e8ff",
	Syntax: SyntaxColors{
		Text: "#000000", Comment: "#008000", Preproc: "#af00db", Keyword: "#0000ff",
		Namespace: "#af00db", Type: "#267f99", Name: "#001080", Function: "#795e26",
		Const: "#0070c1", String: "#a31515", Escape: "#ee0000", Number: "#098658", Control: "#af00db",
	},
	// The default icon colors are tuned for dark backgrounds; darken the ones
	// that wash out on white.
	Icons: map[string]IconOverride{
		"folder":      {Color: "#3b7bb5", Glyph: ""},
		"folder-open": {Color: "#3b7bb5", Glyph: ""},
		"default":     {Color: "#6e6e6e", Glyph: ""},
		"text":        {Color: "#6e6e6e", Glyph: ""},
		"json":        {Color: "#9a8a00", Glyph: ""},
		"js":          {Color: "#9a8a00", Glyph: ""},
		"license":     {Color: "#9a8a00", Glyph: ""},
		"shell":       {Color: "#3f8f1f", Glyph: ""},
		"python":      {Color: "#c88a00", Glyph: ""},
		"config":      {Color: "#6b7785", Glyph: ""},
		"lock":        {Color: "#6b7785", Glyph: ""},
		"rust":        {Color: "#b5694a", Glyph: ""},
		"archive":     {Color: "#a07a40", Glyph: ""},
		"nix":         {Color: "#4f8fc4", Glyph: ""},
	},
}

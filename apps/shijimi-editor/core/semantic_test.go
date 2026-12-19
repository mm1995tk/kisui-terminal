package core

import (
	"testing"

	"github.com/mm1995tk/shijimi-editor/core/input"
	"github.com/mm1995tk/shijimi-editor/core/internal/buffer"
	"github.com/mm1995tk/shijimi-editor/core/internal/gitdiff"
	"github.com/mm1995tk/shijimi-editor/core/internal/ide"
	"github.com/mm1995tk/shijimi-editor/core/internal/lsp"
	"github.com/mm1995tk/shijimi-editor/core/internal/prhost"
	"github.com/mm1995tk/shijimi-editor/core/internal/widget"
	"github.com/mm1995tk/shijimi-editor/core/msg"
)

// Token positions are UTF-16; the roles are per rune.
func TestSemanticRolesSurrogatePair(t *testing.T) {
	// UTF-16: a=0, 😀=1-2, b=3, c=4
	got := SemanticRoles([]string{"a😀bc"}, []lsp.SemanticToken{
		{
			Line:      0,
			StartChar: 3,
			Length:    2,
			Type:      "function",
			Modifiers: nil,
		},
	})
	want := []string{"", "", "Function", "Function"}
	for i, w := range want {
		if got[0][i] != w {
			t.Fatalf("roles %q, want %q", got[0], want)
		}
	}
}

func TestSemanticRolesJapanese(t *testing.T) {
	got := SemanticRoles([]string{"あいう := 1"}, []lsp.SemanticToken{
		{
			Line:      0,
			StartChar: 0,
			Length:    3,
			Type:      "variable",
			Modifiers: nil,
		},
	})
	if got[0][0] != "Name" || got[0][2] != "Name" || got[0][3] != "" {
		t.Fatalf("%q", got[0])
	}
}

func TestSemanticRole(t *testing.T) {
	cases := []struct {
		tok  lsp.SemanticToken
		text string
		want string
	}{
		{tok: lsp.SemanticToken{
			Type:      "struct",
			Line:      0,
			StartChar: 0,
			Length:    0,
			Modifiers: nil,
		}, text: "S", want: "Type"},
		{tok: lsp.SemanticToken{
			Type:      "keyword",
			Line:      0,
			StartChar: 0,
			Length:    0,
			Modifiers: nil,
		}, text: "return", want: "Control"},
		{tok: lsp.SemanticToken{
			Type:      "keyword",
			Line:      0,
			StartChar: 0,
			Length:    0,
			Modifiers: nil,
		}, text: "func", want: "Keyword"},
		{tok: lsp.SemanticToken{
			Type:      "variable",
			Modifiers: []string{"readonly"},
			Line:      0,
			StartChar: 0,
			Length:    0,
		}, text: "x", want: "Const"},
		{tok: lsp.SemanticToken{
			Type:      "variable",
			Modifiers: []string{"readonly", "defaultLibrary"},
			Line:      0,
			StartChar: 0,
			Length:    0,
		}, text: "nil", want: ""},
		{tok: lsp.SemanticToken{
			Type:      "string",
			Line:      0,
			StartChar: 0,
			Length:    0,
			Modifiers: nil,
		}, text: "x", want: ""},
		{tok: lsp.SemanticToken{
			Type:      "method",
			Line:      0,
			StartChar: 0,
			Length:    0,
			Modifiers: nil,
		}, text: "M", want: "Function"},
	}
	for _, c := range cases {
		if got := semanticRole(c.tok, c.text); got != c.want {
			t.Errorf("%v %q = %q, want %q", c.tok, c.text, got, c.want)
		}
	}
}

// The semantic colors go over chroma's, follow the theme, and the lines edited
// since keep chroma's colors only.
func TestSemanticOverlay(t *testing.T) {
	ActivateTheme(ThemeOrDefault("dark-plus"))
	b := buffer.New()
	b.Lines = [][]rune{[]rune("type S int"), []rune("var x int")}
	lines := []string{"type S int", "var x int"}
	h := NewHighlighter("a.go")
	h.Apply(HighlightMsg{H: h, Version: b.Version, Gen: ThemeGen, Lines: lines,
		Colors: LexColors(h.Lexer, ChromaStyle, lines)})
	h.Sem.Apply(SemanticMsg{Ok: true, Lines: lines, Roles: SemanticRoles(lines, []lsp.SemanticToken{
		{
			Line:      0,
			StartChar: 5,
			Length:    1,
			Type:      "struct",
			Modifiers: nil,
		},
		{
			Line:      1,
			StartChar: 4,
			Length:    1,
			Type:      "variable",
			Modifiers: nil,
		},
	}),
		h:       nil,
		version: 0,
	})
	c := h.Colors(b)
	if c[0][5] != "#4ec9b0" || c[1][4] != "#9cdcfe" {
		t.Fatalf("semantic colors missing: %q %q", c[0], c[1])
	}
	if c[0][0] == "" || c[0][0] != LexColors(h.Lexer, ChromaStyle, lines)[0][0] {
		t.Fatalf("chroma color lost: %q", c[0])
	}
	ActivateTheme(ThemeOrDefault("light-plus"))
	if c := h.Colors(b); c[0][5] != "#267f99" {
		t.Fatalf("theme switch not followed: %q", c[0][5])
	}
	ActivateTheme(ThemeOrDefault("dark-plus"))
	b.Version++
	b.Lines[1] = []rune("var y int")
	c = h.Colors(b)
	if c[0][5] != "#4ec9b0" {
		t.Fatalf("unchanged line lost its color: %q", c[0])
	}
	if c[1] != nil && c[1][4] != "" {
		t.Fatalf("edited line kept an old color: %q", c[1])
	}
}

// An image tab has no highlighter; asking for semantic tokens must skip it.
func TestSemanticTabsSkipsImageTab(t *testing.T) {
	core := Core{
		Tabs: []*Tab{{
			Kind:         TabImage,
			Img:          NewImageView("x.png"),
			Buf:          nil,
			Hl:           nil,
			Lang:         nil,
			AutoVer:      0,
			conflict:     false,
			lspOn:        tabLSP{version: 0, servers: nil},
			Transient:    false,
			transientVer: 0,
			Dv:           nil,
			head:         headView{tab: nil, rev: ""},
			leftOf:       nil,
			Md: MdPreview{
				Mode:        0,
				cache:       nil,
				W:           0,
				ver:         0,
				gen:         0,
				Top:         0,
				cur:         buffer.Pos{Row: 0, Col: 0},
				detailsOpen: nil,
				scanned:     false,
				scanVer:     0,
				scanBlocks:  nil,
				scanImages:  nil,
			},
		}},
		sizes: input.Sizes{
			ScreenW:      0,
			ScreenH:      0,
			EditRows:     0,
			EditorCols:   0,
			TextCols:     0,
			DiffBaseCols: 0,
		},
		layout: input.Layout{
			SideShown:     false,
			TermShown:     false,
			ExplorerShare: 0,
			ResizeMode:    false,
			TermInPane:    false,
		},
		GUI: GUIFront{
			treeHidden:    false,
			changes:       false,
			changesPR:     false,
			focusExplorer: nil,
			focusChanges:  nil,
			changesSpace:  false,
		},
		keyHelp:        0,
		Root:           "",
		GitTop:         "",
		Cfg:            nil,
		port:           nil,
		releases:       false,
		copyOnOpenFail: "",
		Lsp:            nil,
		Focus:          0,
		Explorer:       nil,
		treeTicks:      0,
		shared:         nil,
		Pal:            nil,
		wsPick:         symbolPicker{rows: nil, client: nil},
		Search:         nil,
		jumps:          jumpList{list: nil, idx: 0},
		Active:         0,
		Branch:         "",
		Gd: gitDiff{State: gitdiff.State{
			On:       false,
			Base:     "",
			Right:    "",
			Head:     "",
			Rev:      "",
			Pr:       nil,
			Split:    false,
			Left:     false,
			Files:    nil,
			Rows:     nil,
			ByAbs:    nil,
			Sel:      0,
			SelDir:   "",
			Closed:   nil,
			Scroll:   0,
			Loading:  false,
			Err:      msg.Msg{Key: "", Args: nil},
			Gen:      0,
			Ticks:    0,
			PrSeq:    0,
			Stale:    nil,
			StaleAll: false,
			Drift: HeadDrift{Ref: "", PR: false, Sync: prhost.Sync{
				Known:      false,
				Ahead:      0,
				Behind:     0,
				NotFetched: false,
			}},
			Rv: gitdiff.Review{
				Num:     0,
				Threads: nil,
				Pending: nil,
				Viewed:  nil,
				Sync: prhost.Sync{
					Known:      false,
					Ahead:      0,
					Behind:     0,
					NotFetched: false,
				},
				Seq: 0,
			},
		}},
		onLeft:   false,
		Confirm:  nil,
		Trust:    trustState{Restricted: false, Ask: nil, prFetchDeclined: false},
		Card:     nil,
		Composer: nil,
		Helix: HelixState{
			keymap:         helixKeymap{normal: nil, sel: nil, insert: nil},
			Mode:           0,
			Pending:        "",
			count:          0,
			lastSearch:     "",
			searchBackward: false,
			dot:            dotRepeat{last: nil, rec: nil, replaying: false},
		},
		Cmd: CmdLine{
			Open:  false,
			kind:  "",
			input: widget.InputField{Width: 0, Placeholder: msg.Msg{Key: "", Args: nil}, Pos: 0},
			from:  buffer.Pos{Row: 0, Col: 0},
		},
		Find: FindBar{Open: false, Input: widget.InputField{Width: 0, Placeholder: msg.Msg{Key: "", Args: nil}, Pos: 0}, origin: buffer.Pos{Row: 0, Col: 0}},
		Comp: nil,
		Sig:  SigHelp{popup: nil, seq: 0},
		snip: nil,
		Hover: HoverPopup{
			Text:   "",
			Scroll: 0,
			sec: hoverState{
				diags:     nil,
				focus:     0,
				pref:      0,
				prefSet:   false,
				copied:    0,
				copiedSeq: 0,
				zoom:      false,
				follow:    false,
			},
			At:    nil,
			Word:  WordSpan{Row: 0, Start: 0, End: 0},
			Cell:  ScreenPt{X: 0, Y: 0},
			pos:   buffer.Pos{Row: 0, Col: 0},
			posOK: false,
			Seq:   0,
		},
		Ctx:     nil,
		Point:   Pointing{cur: nil, seq: 0},
		copied:  titleCopied{path: "", seq: 0},
		marks:   agentMarks{state: nil, gen: 0},
		noteFit: noteFit{tab: nil, marks: 0, shown: false},
		Tour:    nil,
		IDE: IDELink{
			server: nil,
			props:  ide.Proposals{},
			shown:  nil,
			sel:    ide.SelectionTracker{},
		},
		PrevSel: PreviewSel{
			On:       false,
			Dragging: false,
			A:        TextPos{Row: 0, Col: 0},
			B:        TextPos{Row: 0, Col: 0},
			tab:      nil,
			w:        0,
			ver:      0,
			gen:      0,
			details:  0,
		},
		Clipboard: "",
		Status:    StatusMsg{Msg: msg.Msg{Key: "", Args: nil}, Err: false},
		closing:   closeAsk{quit: false, tab: false, asked: false},
		Follow:    false,
		dragging:  false,
		Hold: holdScroll{
			Buf:  nil,
			dir:  0,
			ext:  false,
			code: 0,
			Keep: false,
		},
		HoldSeq:  0,
		LineFlip: false,
		single:   false,
		Panes: PaneSplit{
			Split:     false,
			Pane:      0,
			Other:     nil,
			Prev:      nil,
			otherPrev: nil,
		},
		seenTab:  nil,
		Commands: nil,
		Previews: previewJobs{Mermaid: nil, Images: nil, Gen: 0},
	}
	a := &core
	if got := a.SemanticTabs(); got != nil {
		t.Errorf("SemanticTabs() = %v, want nil", got)
	}
}

package core

import (
	"bytes"
	"encoding/binary"
	"hash/crc32"
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"

	"github.com/mm1995tk/shijimi-editor/core/input"
	"github.com/mm1995tk/shijimi-editor/core/internal/buffer"
	"github.com/mm1995tk/shijimi-editor/core/internal/gitdiff"
	"github.com/mm1995tk/shijimi-editor/core/internal/ide"
	"github.com/mm1995tk/shijimi-editor/core/internal/prhost"
	"github.com/mm1995tk/shijimi-editor/core/internal/regular"
	"github.com/mm1995tk/shijimi-editor/core/internal/widget"
	"github.com/mm1995tk/shijimi-editor/core/msg"
)

// An image whose header claims more pixels than the limit is not decoded.
func TestDecodeImageChecksTheSize(t *testing.T) {
	pngOf := func(w, h uint32) []byte {
		var b bytes.Buffer
		b.Write([]byte("\x89PNG\r\n\x1a\n"))
		ihdr := make([]byte, 13)
		binary.BigEndian.PutUint32(ihdr[0:], w)
		binary.BigEndian.PutUint32(ihdr[4:], h)
		ihdr[8], ihdr[9] = 8, 6 // 8 bits, RGBA
		binary.Write(&b, binary.BigEndian, uint32(len(ihdr)))
		chunk := append([]byte("IHDR"), ihdr...)
		b.Write(chunk)
		binary.Write(&b, binary.BigEndian, crc32.ChecksumIEEE(chunk))
		return b.Bytes()
	}
	v := NewImageViewFromData("big.png", pngOf(100000, 100000))
	if v.Img != nil || v.Err == nil {
		t.Fatalf("a huge image was decoded: %v", v.Err)
	}
}

// The other readers of files refuse a device or a FIFO too, and the diff of an
// untracked symlink is the path it points to, not what is there.
func TestOtherReadersReadOnlyRegularFiles(t *testing.T) {
	dir := t.TempDir()
	zero := filepath.Join(dir, "zero")
	if err := os.Symlink("/dev/zero", zero); err != nil {
		t.Fatal(err)
	}
	if _, err := regular.ReadFile(zero); err == nil {
		t.Error("regular.ReadFile read /dev/zero")
	}
	core := Core{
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
		Tabs:           nil,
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
	if got := lineAt(&core, zero, 0); got != "" {
		t.Errorf("lineAt read /dev/zero: %q", got)
	}
	f := gitdiff.UntrackedFile(zero, "zero")
	if f == nil || f.Status != "added" || len(f.Hunks) != 1 || len(f.Hunks[0].Lines) != 1 || f.Hunks[0].Lines[0].Text != "/dev/zero" {
		t.Errorf("untracked symlink: %+v", f)
	}
	fifo := filepath.Join(dir, "fifo")
	if err := syscall.Mkfifo(fifo, 0o600); err == nil {
		if f := gitdiff.UntrackedFile(fifo, "fifo"); f != nil {
			t.Errorf("untracked FIFO: %+v", f)
		}
		done := make(chan error)
		go func() {
			_, err := regular.ReadFile(fifo)
			done <- err
		}()
		select {
		case err := <-done:
			if err == nil {
				t.Error("a FIFO was read")
			}
		case <-time.After(5 * time.Second):
			t.Fatal("waited on a FIFO")
		}
	}
}

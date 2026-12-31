// Package schema is the messages of a session of the GUI, as they are on the wire:
// what the back end (ui/gui/backend) and the window (ui/gui/frontend) say to each
// other. wire.go is the types in Go and wire.ts the same ones in TypeScript, both
// written by hand: a change to one goes in the other too.
//
// docs/design/gui-screen.md (of apps/editor) says what each message means and in
// which order they come.
package schema

import "github.com/mm1995tk/kisui-terminal/apps/editor/internal/core"

// Every place is in cells and display rows, never in runes of a line: the
// window knows neither the tabs nor the widths of the characters. Every word
// is translated, and its control characters are signs.

// Version is the version of the messages. The window refuses a session of
// another one.
const Version = 1

// ---- to the window ----

// HelloMsg is the first message, and the first after every attach.
type HelloMsg struct {
	T string `json:"t"` // hello
	V int    `json:"v"`
}

// ColorsMsg is the colors of the theme by the names that the other messages use.
type ColorsMsg struct {
	T      string                `json:"t"` // colors
	Colors map[core.Style]string `json:"colors"`
}

// BarsMsg is the rows above (head) or below (foot) everything else.
type BarsMsg struct {
	T    string `json:"t"` // head, foot
	Bars []Bar  `json:"bars"`
}

// FootMsg is what is below everything: Bars, and the same in parts, which a window
// that has something of its own for each of them shows in place of the bars.
type FootMsg struct {
	T      string `json:"t"` // foot
	Bars   []Bar  `json:"bars"`
	Keys   []Hint `json:"keys,omitempty"` // the row of keys (diff mode)
	Status Status `json:"status"`
}

// Status is the status line. A question asked there is the popup confirm.
type Status struct {
	Mode     string     `json:"mode,omitempty"`
	Color    core.Style `json:"color,omitempty"`   // of the mode
	Pending  string     `json:"pending,omitempty"` // the keys typed so far
	Tour     string     `json:"tour,omitempty"`
	Marks    []string   `json:"marks,omitempty"` // what is so of the folder and the pane
	Branch   string     `json:"branch,omitempty"`
	Errors   int        `json:"errors,omitempty"`
	Warnings int        `json:"warnings,omitempty"`
	Msg      string     `json:"msg,omitempty"`
	Err      bool       `json:"err,omitempty"`   // Msg is an error
	Keys     []Hint     `json:"keys,omitempty"`  // in place of Msg
	Facts    []string   `json:"facts,omitempty"` // at the right end
}

// Hint is a key and the name of what it does.
type Hint struct {
	Key  string `json:"key,omitempty"`
	Name string `json:"name"`
}

// ViewMsg is the side bar (side; null when it is not shown) or the panes (main).
type ViewMsg struct {
	T    string `json:"t"` // side, main
	View any    `json:"view"`
}

// PopupsMsg is what is over the panes, from the bottom to the top.
type PopupsMsg struct {
	T      string  `json:"t"` // popups
	Popups []Popup `json:"popups"`
}

// LinesMsg is the lines the window holds of the text Key from now on: Parts, one
// after another, are the rows from From on. Total is all the rows of the text,
// and Wide the cells of the widest line seen so far.
type LinesMsg struct {
	T     string     `json:"t"` // lines
	Key   string     `json:"key"`
	ID    string     `json:"id"`
	Total int        `json:"total"`
	Wide  int        `json:"wide"`
	From  int        `json:"from"`
	Parts []LinePart `json:"parts"`
}

// LinePart is new lines, or N of the rows the window holds already, from the
// row that was Row: they are the same but for their number, which is Shift more.
type LinePart struct {
	Lines []Line `json:"lines,omitempty"`
	Row   int    `json:"row,omitempty"`
	N     int    `json:"n,omitempty"`
	Shift int    `json:"shift,omitempty"`
}

// NodesMsg is the nodes of the tree Key from now on, all of them, as LinesMsg
// has the lines of a text.
type NodesMsg struct {
	T     string     `json:"t"` // nodes
	Key   string     `json:"key"`
	Parts []NodePart `json:"parts"`
}

type NodePart struct {
	Nodes []TreeNode `json:"nodes,omitempty"`
	Row   int        `json:"row,omitempty"`
	N     int        `json:"n,omitempty"`
}

// ScrollMsg asks the window to scroll the text Key to the row Top and the column Left.
// N counts these messages of the session, from 1; the window gives it back in
// view (Request.N).
type ScrollMsg struct {
	T    string `json:"t"` // scroll
	Key  string `json:"key"`
	Top  int    `json:"top"`
	Left int    `json:"left"`
	N    int    `json:"n"`
}

// BordersMsg asks the window to move the borders to these shares of their first
// parts (0: where the window puts it by itself): the person moves them with the
// keys. The window answers with a size.
type BordersMsg struct {
	T       string                  `json:"t"` // borders
	Borders map[core.Border]float64 `json:"borders"`
}

// ShowSideMsg says that the person moved the keys into the side bar: a window
// that has it out of sight shows it.
type ShowSideMsg struct {
	T string `json:"t"` // showSide
}

// CopiedMsg says that text selected with the pointer was copied, for a notice.
type CopiedMsg struct {
	T string `json:"t"` // copied
}

// FieldTextMsg is the text of a field (internal/core/internal/state/field.go), each time it changes. N is
// that of the last fieldSet or fieldStart the text has: one with an older N is
// from before it.
type FieldTextMsg struct {
	T    string `json:"t"` // fieldText
	N    int    `json:"n"`
	Text string `json:"text"`
}

// FieldCompleteMsg asks what can be typed at the offset At of Text; fieldOffer
// answers with the same N. Offsets are UTF-16 units. Explicit is set when the
// person asked for it.
type FieldCompleteMsg struct {
	T        string `json:"t"` // fieldComplete
	N        int    `json:"n"`
	Text     string `json:"text"`
	At       int    `json:"at"`
	Explicit bool   `json:"explicit,omitempty"`
}

// FieldPickedMsg answers a fieldPick with the same N: Text, and the part of it the
// person picked, or the place of the cursor twice when there is none.
type FieldPickedMsg struct {
	T    string `json:"t"` // fieldPicked
	N    int    `json:"n"`
	Text string `json:"text"`
	From int    `json:"from"`
	To   int    `json:"to"`
}

// FieldEscapedMsg says that Esc was pressed with nothing left to close or leave.
type FieldEscapedMsg struct {
	T string `json:"t"` // fieldEscaped
}

// AskingMsg answers every close that does not end the editor at once: the person
// is being asked. A window that hears nothing takes the editor for one that hangs.
type AskingMsg struct {
	T string `json:"t"` // asking
}

// TextMsg is text for something outside the screen: for the clipboard (copy),
// or an address to open in a browser (openUrl).
type TextMsg struct {
	T    string `json:"t"` // copy, openUrl
	Text string `json:"text"`
}

// ReadClipboardMsg asks for the text on the clipboard of the computer the window is on;
// clipboard answers with the same N.
type ReadClipboardMsg struct {
	T string `json:"t"` // readClipboard
	N int    `json:"n"`
}

// TitleMsg is what the pane is called: the file being edited, and the folder.
type TitleMsg struct {
	T      string `json:"t"` // title
	Path   string `json:"path"`
	Dirty  bool   `json:"dirty"`
	Folder string `json:"folder"` // the name of the folder of the file tree
}

// ImageMsg answers a blobMsg: the image as a PNG in base64, "" when there is none.
type ImageMsg struct {
	T    string `json:"t"` // image
	Blob string `json:"blob"`
	Data string `json:"data"`
}

// TerminalMsg is something to do with the terminal beside the editor: show it
// or hide it (toggle), type Text there and run it (run) or only type it (paste),
// or take its shell to the folder Text (cd), which the window refuses with
// terminalFailed while another program runs there.
// Env ("NAME=value") is for a terminal that is made for this.
type TerminalMsg struct {
	T    string   `json:"t"`  // terminal
	Do   string   `json:"do"` // toggle, show, hide, run, paste, cd
	Text string   `json:"text,omitempty"`
	Env  []string `json:"env,omitempty"`
}

// ---- the shapes ----

// Span is text in one look. Colors are names of the theme, or "#rrggbb".
type Span struct {
	Text      string     `json:"s"`
	W         int        `json:"w,omitempty"` // the cells of Text, when they are not what the window counts (widths.json)
	Fg        core.Style `json:"fg,omitempty"`
	Bg        core.Style `json:"bg,omitempty"`
	Bold      bool       `json:"b,omitempty"`
	Italic    bool       `json:"i,omitempty"`
	Underline bool       `json:"u,omitempty"`
	Strike    bool       `json:"x,omitempty"`
	Link      string     `json:"url,omitempty"` // an address
	Do        string     `json:"do,omitempty"`  // what a press does (an actionMsg)
}

// Bar is a row with something at each end. It gives way as core.Bar says.
type Bar struct {
	Left   []Span     `json:"left"`
	Short  []Span     `json:"short,omitempty"`
	Tail   []Span     `json:"tail,omitempty"`
	Right  []Span     `json:"right,omitempty"`
	Bg     core.Style `json:"bg"`
	Shrink int        `json:"shrink"`
	Give   core.Give  `json:"give,omitempty"`
	Keys   []Hint     `json:"keys,omitempty"`   // the same as Right, when that is keys
	Choice *Choice    `json:"choice,omitempty"` // the same as Right, when that is a button that switches
}

// Choice is names of which one, On, is chosen. A press is Do, whichever name it is on.
type Choice struct {
	Names []string `json:"names"`
	On    int      `json:"on"`
	Do    string   `json:"do"`
}

// TextView is a text. In the panes its lines come apart (LinesMsg, by Key), and
// in a popup, which has no Key, they are here: Total of them, those from Top on.
type TextView struct {
	Kind   string        `json:"kind"` // text
	Key    string        `json:"key,omitempty"`
	ID     string        `json:"id"`
	Head   *Bar          `json:"head,omitempty"`
	Edit   *Edit         `json:"edit,omitempty"`
	Side   core.DiffSide `json:"side,omitempty"`
	Dim    bool          `json:"dim,omitempty"`
	Bar    *Scroll       `json:"bar,omitempty"`
	Top    int           `json:"top,omitempty"`
	Total  int           `json:"total,omitempty"`
	Cols   int           `json:"cols,omitempty"` // the cells it is laid out for (in a popup)
	Lines  []Line        `json:"lines,omitempty"`
	Images []Image       `json:"images,omitempty"`
	Start  *Start        `json:"start,omitempty"` // the same as the lines, on the screen before a file is open
}

// Start is the screen before a file is open: a name, and the keys to begin with.
type Start struct {
	Title string `json:"title"`
	Keys  []Hint `json:"keys"`
}

// Edit is what a text with line numbers and cursors has besides its lines.
type Edit struct {
	Row      int        `json:"row"`     // the row of the cursor's line; -1 when it has none
	No       int        `json:"no"`      // the number of that line, from which relative numbers count
	Lit      bool       `json:"lit"`     // the row is lighter
	Focused  bool       `json:"focused"` // the cursors are drawn
	Relative bool       `json:"relative,omitempty"`
	Numbers  int        `json:"numbers"` // the greatest number, which decides the width of the numbers
	Color    core.Style `json:"color"`   // of the cursors
	Cursors  []Cell     `json:"cursors"` // the main one first
	Selected []Area     `json:"selected,omitempty"`
}

// Cell is a character: its row, its first column and its width.
type Cell struct {
	Row int `json:"row"`
	Col int `json:"col"`
	W   int `json:"w"`
}

// Area is a run of text, from a cell up to another that is not in it.
type Area struct {
	From Point `json:"from"`
	To   Point `json:"to"`
}

// Point is a cell of a text.
type Point struct {
	Row int `json:"row"`
	Col int `json:"col"`
}

// Scroll is the marks on the scroll bar of a text.
type Scroll struct {
	Marks []Stripe `json:"marks,omitempty"`
	Dim   bool     `json:"dim,omitempty"`
}

type Stripe struct {
	From int           `json:"from"`
	To   int           `json:"to"`
	Kind core.MarkKind `json:"kind"`
}

// Image is a picture over the rows of a text. W and H are its pixels.
type Image struct {
	Row  int    `json:"row"`
	Rows int    `json:"rows"`
	Col  int    `json:"col"`
	Blob string `json:"blob"`
	W    int    `json:"w"`
	H    int    `json:"h"`
}

// Line is a row of a text. Ranges are pairs of columns, the second not in it.
type Line struct {
	No     int        `json:"no"`          // the number of the line, from 0; -1 on a row with none
	W      int        `json:"w"`           // cells of the text
	Spans  []Span     `json:"t,omitempty"` // the text
	Bg     core.Style `json:"bg,omitempty"`
	Sign   *Sign      `json:"sign,omitempty"` // left of the number
	Guides []int      `json:"g,omitempty"`    // the columns with an indent guide
	Bright []int      `json:"gb,omitempty"`   // those of the block of the cursor
	Marked []Mark     `json:"m,omitempty"`    // backgrounds of parts of the text, from the bottom to the top
	Under  []Mark     `json:"ul,omitempty"`   // underlines
	After  *Span      `json:"after,omitempty"`
	Right  []Span     `json:"right,omitempty"` // at the right end
	Rule   bool       `json:"rule,omitempty"`  // a line across the width
	Note   string     `json:"note,omitempty"`  // the row is a note on the line above it
	Cut    bool       `json:"cut,omitempty"`   // the end of the line is left out
	Fixed  bool       `json:"fixed,omitempty"` // the number is No + 1 also among relative ones
}

type Sign struct {
	Text  string     `json:"s"`
	Color core.Style `json:"fg"`
}

type Mark struct {
	From  int        `json:"from"`
	To    int        `json:"to"`
	Color core.Style `json:"c"`
}

// TreeView is nested items. The items come apart (NodesMsg, by Key).
type TreeView struct {
	Kind    string    `json:"kind"` // tree
	Key     string    `json:"key"`
	Head    *Bar      `json:"head,omitempty"`
	Focused bool      `json:"focused"`
	Guides  bool      `json:"guides,omitempty"`
	Glyphs  bool      `json:"glyphs,omitempty"`
	Give    core.Give `json:"give,omitempty"`
	Empty   string    `json:"empty,omitempty"`
	Menu    bool      `json:"menu,omitempty"` // its nodes are files and folders, which nodeDo is for
}

type TreeNode struct {
	Depth    int       `json:"depth"`
	Fold     core.Fold `json:"fold,omitempty"`
	Mark     *Span     `json:"mark,omitempty"`
	Icon     *Span     `json:"icon,omitempty"`
	Label    Span      `json:"label"`
	Right    []Span    `json:"right,omitempty"`
	Selected bool      `json:"selected,omitempty"`
	Current  bool      `json:"current,omitempty"`
	ID       string    `json:"id,omitempty"` // which node it is, for nodeDo
}

// SplitView is a place in two. The window keeps where the border is, by its name.
type SplitView struct {
	Kind   string      `json:"kind"` // split
	Head   *Bar        `json:"head,omitempty"`
	Border core.Border `json:"border"`
	Down   bool        `json:"down,omitempty"` // one above the other
	First  any         `json:"first"`
	Second any         `json:"second"`
	Active int         `json:"active"`
}

// ListView is items to pick from, or to read.
type ListView struct {
	Kind   string     `json:"kind"` // list
	Items  []ListItem `json:"items"`
	Active int        `json:"active"`
	Top    int        `json:"top"`
	Total  int        `json:"total"`
	Flow   core.Flow  `json:"flow,omitempty"`
	Empty  string     `json:"empty,omitempty"`
}

type ListItem struct {
	Key    string      `json:"key,omitempty"`
	Mark   string      `json:"mark,omitempty"`
	Label  []Span      `json:"label"`
	Detail []Span      `json:"detail,omitempty"`
	Kind   string      `json:"kind,omitempty"`
	Group  bool        `json:"group,omitempty"`
	Toggle core.Toggle `json:"toggle,omitempty"`
	About  *About      `json:"about,omitempty"`
}

// About is what an item is about, of which its Label and its Detail are one line of words.
type About struct {
	Path  string     `json:"path,omitempty"`  // a file
	Line  int        `json:"line,omitempty"`  // of it, from 1
	Kind  string     `json:"kind,omitempty"`  // of a symbol, as ListItem.Kind of a completion
	Grave core.Grave `json:"grave,omitempty"` // of a diagnostic
	Lead  int        `json:"lead,omitempty"`  // the characters (runes) at the start of Label that say where it is
	In    string     `json:"in,omitempty"`    // what goes beside the name: the folder, the type around it, the line
	Keys  bool       `json:"keys,omitempty"`  // Detail is its keys
	Code  bool       `json:"code,omitempty"`  // Label is code that was yanked, from Path and Line
	When  string     `json:"when,omitempty"`  // how long ago it was
}

// Popup is something over the panes.
type Popup struct {
	Name     core.PopupName `json:"name"`
	At       any            `json:"at"`
	Title    string         `json:"title,omitempty"`
	More     string         `json:"more,omitempty"` // after Title
	Fields   []Field        `json:"fields,omitempty"`
	Body     []any          `json:"body,omitempty"`
	Hint     string         `json:"hint,omitempty"`
	Keys     []Hint         `json:"keys,omitempty"` // the keys that work; the same as Hint, when that is keys
	From     *Hint          `json:"from,omitempty"` // the keys typed before those of the list, and what they opened
	Sections []Section      `json:"sections,omitempty"`
}

// Section is a part of the hover popup: the same as its text, not wrapped.
type Section struct {
	Title   string  `json:"title"`
	Tag     *Span   `json:"tag,omitempty"`     // beside the title: how grave a diagnostic is
	Current bool    `json:"current,omitempty"` // the keys are for it
	Copied  bool    `json:"copied,omitempty"`  // just now
	Focus   string  `json:"focus"`             // the do that makes it the current one
	Copy    string  `json:"copy"`              // the do that copies it
	Blocks  []Block `json:"blocks"`
}

// Block is lines of code, or a paragraph.
type Block struct {
	Code  bool     `json:"code,omitempty"`
	Lines [][]Span `json:"lines"`
}

// AtText is a place in the text Key: Rows rows from Row on, at the column Col.
type AtText struct {
	Kind  string `json:"kind"` // text
	Key   string `json:"key"`
	Row   int    `json:"row"`
	Rows  int    `json:"rows"`
	Col   int    `json:"col"`
	Above bool   `json:"above,omitempty"`
}

// AtPlace is a place of the screen.
type AtPlace struct {
	Kind  string     `json:"kind"` // place
	Place core.Place `json:"place"`
}

// Field is an input. Cursor counts the characters before it (runes of Text).
type Field struct {
	Label       string `json:"label,omitempty"`
	Text        string `json:"text"`
	Cursor      int    `json:"cursor"`
	Placeholder string `json:"placeholder,omitempty"`
	Focused     bool   `json:"focused,omitempty"`
	Rows        int    `json:"rows"`
	Cols        int    `json:"cols,omitempty"` // where the text wraps; absent = as wide as there is room
}

// ---- from the window ----

// Request is a message from the window; T says which of the fields it has.
type Request struct {
	T string `json:"t"`

	// attach: a window shows the session from now on, and has nothing of it.

	// size: the cells the window has. Cols and Rows are the whole pane, Main the
	// text area under the title of the panes, and Side the side bar. Borders is
	// the share of the first part of each split, by core.Border.
	Cols    int                     `json:"cols"`
	Rows    int                     `json:"rows"`
	Main    Extent                  `json:"main"`
	Side    Extent                  `json:"side"`
	Borders map[core.Border]float64 `json:"borders"`
	// The pixels of a cell, which the rows of an image follow from. 0: not told.
	CellW float64 `json:"cellW"`
	CellH float64 `json:"cellH"`

	// hold: the window wants to hold the rows [From, To) of the text Key.
	// view: the text Key is scrolled to the row Top and the column Left, after the
	// scroll N (0: not told). One from before the last scroll is dropped.
	Key  string `json:"key"`
	From int    `json:"from"`
	To   int    `json:"to"`
	Top  int    `json:"top"`
	Left int    `json:"left"`
	N    int    `json:"n"`

	// key, keyup: a key. text: typed text (an IME's too). paste: pasted text.
	Press KeyPress `json:"press"`
	Text  string   `json:"text"`

	// press, drag, release, rest: the pointer on the text Key, at Row and Col
	// (both may be outside it in a drag). rest is the pointer that moves with no
	// button, and leave that it is on no text any more. With Name and no Key,
	// press, drag and release are on the text of the popup Name. Right, of a press:
	// it is on the right half of the cell.
	// node: a press on the node Row of the tree Key, or beside its nodes (no such Row).
	// nodeDo: Do, a core.NodeAct, with the node ID of the tree Key (the menu of a
	// node), which was at Row when the menu opened.
	// item: a press on the item Row (counted from the first of all) of the list
	// List (counted from 0) of the popup Name.
	// dismiss: a press outside the popup Name that closes it.
	// popupScroll: the wheel over the popup Name, By rows.
	Row    int            `json:"row"`
	ID     string         `json:"id"`
	Col    int            `json:"col"`
	Right  bool           `json:"right"`
	Clicks int            `json:"clicks"`
	List   int            `json:"list"`
	Name   core.PopupName `json:"name"`
	By     int            `json:"by"`

	// do: a press on a span with Do. nodeDo: what to do.
	Do string `json:"do"`

	// blob: the image Blob is wanted.
	Blob string `json:"blob"`

	// focus: the pane has the keys, or not.
	// sideOpen: the window shows the side, or has it out of sight.
	// ctrlHeld: Ctrl has been held for a while with no other key, or was let go.
	// discardAsked: the window asks, by itself, whether to discard the changes, or no longer.
	On bool `json:"on"`

	// opened: how an openUrl went; Error is empty when it worked.
	// clipboard: the answer to the readClipboard N: Text, or in Error why the window does
	// not give it.
	// terminalFailed: why the window did not do what a terminal message asked.
	Error string `json:"error"`

	// close: the person closes the pane, outside of the editor.

	// The messages for a field, which only a field heeds.
	// fieldStart: begin again with Text, as the N-th text of the window.
	// fieldSet: Text takes the place of the text, as a step that can be undone.
	// fieldPick: what is picked is wanted (fieldPicked, with N).
	// fieldOffer: Items are what can be typed for the text from the offset From up
	// to the cursor, the answer to the fieldComplete N.
	Items []FieldItem `json:"items"`
}

// FieldItem is a candidate of a field: what is shown, and what is typed when it
// is accepted ("" = Label).
type FieldItem struct {
	Label  string `json:"label"`
	Detail string `json:"detail"`
	Insert string `json:"insert"`
}

type Extent struct {
	Cols int `json:"cols"`
	Rows int `json:"rows"`
}

// KeyPress is a key as core.Key has it: Code is a character, or the name of a
// named key (core.KeyName's), and Mods are "shift", "alt", "ctrl", "meta", "super".
type KeyPress struct {
	Code    string   `json:"code"`
	Shifted string   `json:"shifted"`
	Base    string   `json:"base"`
	Text    string   `json:"text"`
	Mods    []string `json:"mods"`
	Repeat  bool     `json:"repeat"`
}

package backend

import "github.com/mm1995tk/kisui-terminal/apps/editor/internal/core"

// The messages of a session, as they are on the wire. docs/design/gui-screen.md (of apps/editor)
// says what each one means and in which order they come; the window has the
// same types in ui/gui/frontend/features/wire.ts.
//
// Every place is in cells and display rows, never in runes of a line: the
// window knows neither the tabs nor the widths of the characters. Every word
// is translated, and its control characters are signs.

// Version is the version of the messages. The window refuses a session of
// another one.
const Version = 1

// ---- to the window ----

// helloMsg is the first message, and the first after every attach.
type helloMsg struct {
	T string `json:"t"` // hello
	V int    `json:"v"`
}

// colorsMsg is the colors of the theme by the names that the other messages use.
type colorsMsg struct {
	T      string                `json:"t"` // colors
	Colors map[core.Style]string `json:"colors"`
}

// barsMsg is the rows above (head) or below (foot) everything else.
type barsMsg struct {
	T    string `json:"t"` // head, foot
	Bars []bar  `json:"bars"`
}

// footMsg is what is below everything: Bars, and the same in parts, which a window
// that has something of its own for each of them shows in place of the bars.
type footMsg struct {
	T      string `json:"t"` // foot
	Bars   []bar  `json:"bars"`
	Keys   []hint `json:"keys,omitempty"` // the row of keys (diff mode)
	Status status `json:"status"`
}

// status is the status line. A question asked there is the popup confirm.
type status struct {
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
	Keys     []hint     `json:"keys,omitempty"`  // in place of Msg
	Facts    []string   `json:"facts,omitempty"` // at the right end
}

// hint is a key and the name of what it does.
type hint struct {
	Key  string `json:"key,omitempty"`
	Name string `json:"name"`
}

// viewMsg is the side bar (side; null when it is not shown) or the panes (main).
type viewMsg struct {
	T    string `json:"t"` // side, main
	View any    `json:"view"`
}

// popupsMsg is what is over the panes, from the bottom to the top.
type popupsMsg struct {
	T      string  `json:"t"` // popups
	Popups []popup `json:"popups"`
}

// linesMsg is the lines the window holds of the text Key from now on: Parts, one
// after another, are the rows from From on. Total is all the rows of the text,
// and Wide the cells of the widest line seen so far.
type linesMsg struct {
	T     string     `json:"t"` // lines
	Key   string     `json:"key"`
	ID    string     `json:"id"`
	Total int        `json:"total"`
	Wide  int        `json:"wide"`
	From  int        `json:"from"`
	Parts []linePart `json:"parts"`
}

// linePart is new lines, or N of the rows the window holds already, from the
// row that was Row: they are the same but for their number, which is Shift more.
type linePart struct {
	Lines []line `json:"lines,omitempty"`
	Row   int    `json:"row,omitempty"`
	N     int    `json:"n,omitempty"`
	Shift int    `json:"shift,omitempty"`
}

// nodesMsg is the nodes of the tree Key from now on, all of them, as linesMsg
// has the lines of a text.
type nodesMsg struct {
	T     string     `json:"t"` // nodes
	Key   string     `json:"key"`
	Parts []nodePart `json:"parts"`
}

type nodePart struct {
	Nodes []treeNode `json:"nodes,omitempty"`
	Row   int        `json:"row,omitempty"`
	N     int        `json:"n,omitempty"`
}

// scrollMsg asks the window to scroll the text Key to the row Top and the column Left.
// N counts these messages of the session, from 1; the window gives it back in
// view (request.N).
type scrollMsg struct {
	T    string `json:"t"` // scroll
	Key  string `json:"key"`
	Top  int    `json:"top"`
	Left int    `json:"left"`
	N    int    `json:"n"`
}

// bordersMsg asks the window to move the borders to these shares of their first
// parts (0: where the window puts it by itself): the person moves them with the
// keys. The window answers with a size.
type bordersMsg struct {
	T       string                  `json:"t"` // borders
	Borders map[core.Border]float64 `json:"borders"`
}

// showSideMsg says that the person moved the keys into the side bar: a window
// that has it out of sight shows it.
type showSideMsg struct {
	T string `json:"t"` // showSide
}

// copiedMsg says that text selected with the pointer was copied, for a notice.
type copiedMsg struct {
	T string `json:"t"` // copied
}

// fieldTextMsg is the text of a field (internal/core/field.go), each time it changes. N is
// that of the last fieldSet or fieldStart the text has: one with an older N is
// from before it.
type fieldTextMsg struct {
	T    string `json:"t"` // fieldText
	N    int    `json:"n"`
	Text string `json:"text"`
}

// fieldCompleteMsg asks what can be typed at the offset At of Text; fieldOffer
// answers with the same N. Offsets are UTF-16 units. Explicit is set when the
// person asked for it.
type fieldCompleteMsg struct {
	T        string `json:"t"` // fieldComplete
	N        int    `json:"n"`
	Text     string `json:"text"`
	At       int    `json:"at"`
	Explicit bool   `json:"explicit,omitempty"`
}

// fieldPickedMsg answers a fieldPick with the same N: Text, and the part of it the
// person picked, or the place of the cursor twice when there is none.
type fieldPickedMsg struct {
	T    string `json:"t"` // fieldPicked
	N    int    `json:"n"`
	Text string `json:"text"`
	From int    `json:"from"`
	To   int    `json:"to"`
}

// fieldEscapedMsg says that Esc was pressed with nothing left to close or leave.
type fieldEscapedMsg struct {
	T string `json:"t"` // fieldEscaped
}

// askingMsg answers every close that does not end the editor at once: the person
// is being asked. A window that hears nothing takes the editor for one that hangs.
type askingMsg struct {
	T string `json:"t"` // asking
}

// textMsg is text for something outside the screen: for the clipboard (copy),
// or an address to open in a browser (openUrl).
type textMsg struct {
	T    string `json:"t"` // copy, openUrl
	Text string `json:"text"`
}

// titleMsg is what the pane is called: the file being edited, and the folder.
type titleMsg struct {
	T      string `json:"t"` // title
	Path   string `json:"path"`
	Dirty  bool   `json:"dirty"`
	Folder string `json:"folder"` // the name of the folder of the file tree
}

// imageMsg answers a blobMsg: the image as a PNG in base64, "" when there is none.
type imageMsg struct {
	T    string `json:"t"` // image
	Blob string `json:"blob"`
	Data string `json:"data"`
}

// terminalMsg is something to do with the terminal beside the editor: show it
// or hide it (toggle), type Text there and run it (run) or only type it (paste),
// or take its shell to the folder Text (cd), which the window refuses with
// terminalFailed while another program runs there.
// Env ("NAME=value") is for a terminal that is made for this.
type terminalMsg struct {
	T    string   `json:"t"`  // terminal
	Do   string   `json:"do"` // toggle, show, hide, run, paste, cd
	Text string   `json:"text,omitempty"`
	Env  []string `json:"env,omitempty"`
}

// ---- the shapes ----

// span is text in one look. Colors are names of the theme, or "#rrggbb".
type span struct {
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

// bar is a row with something at each end. It gives way as core.Bar says.
type bar struct {
	Left   []span     `json:"left"`
	Short  []span     `json:"short,omitempty"`
	Tail   []span     `json:"tail,omitempty"`
	Right  []span     `json:"right,omitempty"`
	Bg     core.Style `json:"bg"`
	Shrink int        `json:"shrink"`
	Give   core.Give  `json:"give,omitempty"`
	Keys   []hint     `json:"keys,omitempty"`   // the same as Right, when that is keys
	Choice *choice    `json:"choice,omitempty"` // the same as Right, when that is a button that switches
}

// choice is names of which one, On, is chosen. A press is Do, whichever name it is on.
type choice struct {
	Names []string `json:"names"`
	On    int      `json:"on"`
	Do    string   `json:"do"`
}

// textView is a text. In the panes its lines come apart (linesMsg, by Key), and
// in a popup, which has no Key, they are here: Total of them, those from Top on.
type textView struct {
	Kind   string        `json:"kind"` // text
	Key    string        `json:"key,omitempty"`
	ID     string        `json:"id"`
	Head   *bar          `json:"head,omitempty"`
	Edit   *edit         `json:"edit,omitempty"`
	Side   core.DiffSide `json:"side,omitempty"`
	Dim    bool          `json:"dim,omitempty"`
	Bar    *scroll       `json:"bar,omitempty"`
	Top    int           `json:"top,omitempty"`
	Total  int           `json:"total,omitempty"`
	Cols   int           `json:"cols,omitempty"` // the cells it is laid out for (in a popup)
	Lines  []line        `json:"lines,omitempty"`
	Images []image       `json:"images,omitempty"`
	Start  *start        `json:"start,omitempty"` // the same as the lines, on the screen before a file is open
}

// start is the screen before a file is open: a name, and the keys to begin with.
type start struct {
	Title string `json:"title"`
	Keys  []hint `json:"keys"`
}

// edit is what a text with line numbers and cursors has besides its lines.
type edit struct {
	Row      int        `json:"row"`     // the row of the cursor's line; -1 when it has none
	No       int        `json:"no"`      // the number of that line, from which relative numbers count
	Lit      bool       `json:"lit"`     // the row is lighter
	Focused  bool       `json:"focused"` // the cursors are drawn
	Relative bool       `json:"relative,omitempty"`
	Numbers  int        `json:"numbers"` // the greatest number, which decides the width of the numbers
	Color    core.Style `json:"color"`   // of the cursors
	Cursors  []cell     `json:"cursors"` // the main one first
	Selected []area     `json:"selected,omitempty"`
}

// cell is a character: its row, its first column and its width.
type cell struct {
	Row int `json:"row"`
	Col int `json:"col"`
	W   int `json:"w"`
}

// area is a run of text, from a cell up to another that is not in it.
type area struct {
	From point `json:"from"`
	To   point `json:"to"`
}

// point is a cell of a text.
type point struct {
	Row int `json:"row"`
	Col int `json:"col"`
}

// scroll is the marks on the scroll bar of a text.
type scroll struct {
	Marks []stripe `json:"marks,omitempty"`
	Dim   bool     `json:"dim,omitempty"`
}

type stripe struct {
	From int           `json:"from"`
	To   int           `json:"to"`
	Kind core.MarkKind `json:"kind"`
}

// image is a picture over the rows of a text. W and H are its pixels.
type image struct {
	Row  int    `json:"row"`
	Rows int    `json:"rows"`
	Col  int    `json:"col"`
	Blob string `json:"blob"`
	W    int    `json:"w"`
	H    int    `json:"h"`
}

// line is a row of a text. Ranges are pairs of columns, the second not in it.
type line struct {
	No     int        `json:"no"`          // the number of the line, from 0; -1 on a row with none
	W      int        `json:"w"`           // cells of the text
	Spans  []span     `json:"t,omitempty"` // the text
	Bg     core.Style `json:"bg,omitempty"`
	Sign   *sign      `json:"sign,omitempty"` // left of the number
	Guides []int      `json:"g,omitempty"`    // the columns with an indent guide
	Bright []int      `json:"gb,omitempty"`   // those of the block of the cursor
	Marked []mark     `json:"m,omitempty"`    // backgrounds of parts of the text, from the bottom to the top
	Under  []mark     `json:"ul,omitempty"`   // underlines
	After  *span      `json:"after,omitempty"`
	Right  []span     `json:"right,omitempty"` // at the right end
	Rule   bool       `json:"rule,omitempty"`  // a line across the width
	Note   string     `json:"note,omitempty"`  // the row is a note on the line above it
	Cut    bool       `json:"cut,omitempty"`   // the end of the line is left out
	Fixed  bool       `json:"fixed,omitempty"` // the number is No + 1 also among relative ones
}

type sign struct {
	Text  string     `json:"s"`
	Color core.Style `json:"fg"`
}

type mark struct {
	From  int        `json:"from"`
	To    int        `json:"to"`
	Color core.Style `json:"c"`
}

// treeView is nested items. The items come apart (nodesMsg, by Key).
type treeView struct {
	Kind    string    `json:"kind"` // tree
	Key     string    `json:"key"`
	Head    *bar      `json:"head,omitempty"`
	Focused bool      `json:"focused"`
	Guides  bool      `json:"guides,omitempty"`
	Glyphs  bool      `json:"glyphs,omitempty"`
	Give    core.Give `json:"give,omitempty"`
	Empty   string    `json:"empty,omitempty"`
	Menu    bool      `json:"menu,omitempty"` // its nodes are files and folders, which nodeDo is for
}

type treeNode struct {
	Depth    int       `json:"depth"`
	Fold     core.Fold `json:"fold,omitempty"`
	Mark     *span     `json:"mark,omitempty"`
	Icon     *span     `json:"icon,omitempty"`
	Label    span      `json:"label"`
	Right    []span    `json:"right,omitempty"`
	Selected bool      `json:"selected,omitempty"`
	Current  bool      `json:"current,omitempty"`
	ID       string    `json:"id,omitempty"` // which node it is, for nodeDo
}

// splitView is a place in two. The window keeps where the border is, by its name.
type splitView struct {
	Kind   string      `json:"kind"` // split
	Head   *bar        `json:"head,omitempty"`
	Border core.Border `json:"border"`
	Down   bool        `json:"down,omitempty"` // one above the other
	First  any         `json:"first"`
	Second any         `json:"second"`
	Active int         `json:"active"`
}

// listView is items to pick from, or to read.
type listView struct {
	Kind   string     `json:"kind"` // list
	Items  []listItem `json:"items"`
	Active int        `json:"active"`
	Top    int        `json:"top"`
	Total  int        `json:"total"`
	Flow   core.Flow  `json:"flow,omitempty"`
	Empty  string     `json:"empty,omitempty"`
}

type listItem struct {
	Key    string      `json:"key,omitempty"`
	Mark   string      `json:"mark,omitempty"`
	Label  []span      `json:"label"`
	Detail []span      `json:"detail,omitempty"`
	Kind   string      `json:"kind,omitempty"`
	Group  bool        `json:"group,omitempty"`
	Toggle core.Toggle `json:"toggle,omitempty"`
	About  *about      `json:"about,omitempty"`
}

// about is what an item is about, of which its Label and its Detail are one line of words.
type about struct {
	Path  string     `json:"path,omitempty"`  // a file
	Line  int        `json:"line,omitempty"`  // of it, from 1
	Kind  string     `json:"kind,omitempty"`  // of a symbol, as listItem.Kind of a completion
	Grave core.Grave `json:"grave,omitempty"` // of a diagnostic
	Lead  int        `json:"lead,omitempty"`  // the characters (runes) at the start of Label that say where it is
	In    string     `json:"in,omitempty"`    // what goes beside the name: the folder, the type around it, the line
	Keys  bool       `json:"keys,omitempty"`  // Detail is its keys
	Code  bool       `json:"code,omitempty"`  // Label is code that was yanked, from Path and Line
	When  string     `json:"when,omitempty"`  // how long ago it was
}

// popup is something over the panes.
type popup struct {
	Name     core.PopupName `json:"name"`
	At       any            `json:"at"`
	Title    string         `json:"title,omitempty"`
	More     string         `json:"more,omitempty"` // after Title
	Fields   []field        `json:"fields,omitempty"`
	Body     []any          `json:"body,omitempty"`
	Hint     string         `json:"hint,omitempty"`
	Keys     []hint         `json:"keys,omitempty"` // the keys that work; the same as Hint, when that is keys
	From     *hint          `json:"from,omitempty"` // the keys typed before those of the list, and what they opened
	Sections []section      `json:"sections,omitempty"`
}

// section is a part of the hover popup: the same as its text, not wrapped.
type section struct {
	Title   string  `json:"title"`
	Tag     *span   `json:"tag,omitempty"`     // beside the title: how grave a diagnostic is
	Current bool    `json:"current,omitempty"` // the keys are for it
	Copied  bool    `json:"copied,omitempty"`  // just now
	Focus   string  `json:"focus"`             // the do that makes it the current one
	Copy    string  `json:"copy"`              // the do that copies it
	Blocks  []block `json:"blocks"`
}

// block is lines of code, or a paragraph.
type block struct {
	Code  bool     `json:"code,omitempty"`
	Lines [][]span `json:"lines"`
}

// atText is a place in the text Key: Rows rows from Row on, at the column Col.
type atText struct {
	Kind  string `json:"kind"` // text
	Key   string `json:"key"`
	Row   int    `json:"row"`
	Rows  int    `json:"rows"`
	Col   int    `json:"col"`
	Above bool   `json:"above,omitempty"`
}

// atPlace is a place of the screen.
type atPlace struct {
	Kind  string     `json:"kind"` // place
	Place core.Place `json:"place"`
}

// field is an input. Cursor counts the characters before it (runes of Text).
type field struct {
	Label       string `json:"label,omitempty"`
	Text        string `json:"text"`
	Cursor      int    `json:"cursor"`
	Placeholder string `json:"placeholder,omitempty"`
	Focused     bool   `json:"focused,omitempty"`
	Rows        int    `json:"rows"`
	Cols        int    `json:"cols,omitempty"` // where the text wraps; absent = as wide as there is room
}

// ---- from the window ----

// request is a message from the window; T says which of the fields it has.
type request struct {
	T string `json:"t"`

	// attach: a window shows the session from now on, and has nothing of it.

	// size: the cells the window has. Cols and Rows are the whole pane, Main the
	// text area under the title of the panes, and Side the side bar. Borders is
	// the share of the first part of each split, by core.Border.
	Cols    int                     `json:"cols"`
	Rows    int                     `json:"rows"`
	Main    extent                  `json:"main"`
	Side    extent                  `json:"side"`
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
	Press keyPress `json:"press"`
	Text  string   `json:"text"`

	// press, drag, release, rest: the pointer on the text Key, at Row and Col
	// (both may be outside it in a drag). rest is the pointer that moves with no
	// button, and leave that it is on no text any more. With Name and no Key,
	// press, drag and release are on the text of the popup Name.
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
	// discardAsked: the window asks, by itself, whether to discard the changes, or no longer.
	On bool `json:"on"`

	// opened: how an openUrl went; Error is empty when it worked.
	// terminalFailed: why the window did not do what a terminal message asked.
	Error string `json:"error"`

	// close: the person closes the pane, outside of the editor.

	// The messages for a field, which only a field heeds.
	// fieldStart: begin again with Text, as the N-th text of the window.
	// fieldSet: Text takes the place of the text, as a step that can be undone.
	// fieldPick: what is picked is wanted (fieldPicked, with N).
	// fieldOffer: Items are what can be typed for the text from the offset From up
	// to the cursor, the answer to the fieldComplete N.
	Items []fieldItem `json:"items"`
}

// fieldItem is a candidate of a field: what is shown, and what is typed when it
// is accepted ("" = Label).
type fieldItem struct {
	Label  string `json:"label"`
	Detail string `json:"detail"`
	Insert string `json:"insert"`
}

type extent struct {
	Cols int `json:"cols"`
	Rows int `json:"rows"`
}

// keyPress is a key as core.Key has it: Code is a character, or the name of a
// named key (core.KeyName's), and Mods are "shift", "alt", "ctrl", "meta", "super".
type keyPress struct {
	Code    string   `json:"code"`
	Shifted string   `json:"shifted"`
	Base    string   `json:"base"`
	Text    string   `json:"text"`
	Mods    []string `json:"mods"`
	Repeat  bool     `json:"repeat"`
}

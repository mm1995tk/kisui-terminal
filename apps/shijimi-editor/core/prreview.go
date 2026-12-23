package core

import (
	"errors"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/mm1995tk/shijimi-editor/core/internal/base/buffer"
	"github.com/mm1995tk/shijimi-editor/core/internal/base/keys"
	"github.com/mm1995tk/shijimi-editor/core/internal/base/msg"
	"github.com/mm1995tk/shijimi-editor/core/internal/base/popup"
	"github.com/mm1995tk/shijimi-editor/core/internal/base/prdata"
	"github.com/mm1995tk/shijimi-editor/core/internal/base/prline"
	"github.com/mm1995tk/shijimi-editor/core/internal/base/style"
	"github.com/mm1995tk/shijimi-editor/core/internal/base/widget"
	"github.com/mm1995tk/shijimi-editor/core/internal/feature/markdown"
	"github.com/mm1995tk/shijimi-editor/core/internal/port/prhost"
)

// Reviewing a pull request inside diff mode (base PR): comments on lines,
// ranges and files, replies, resolving, suggestions, viewed marks and
// sending the review. The keys sit under Space v, since the right side is
// an editor.
//
// GitHub numbers comment lines in the pull request's head commit. Instead of
// mapping them onto edited files, a file takes comments only while its
// working tree equals that commit: the numbers then agree.

// YesNo is a question answered with y or n on the status line.
type YesNo struct {
	Prompt  msg.Msg
	yes, no func() []Effect
}

func (a *Core) handleConfirmKey(key string) []Effect {
	c := a.Confirm
	switch key {
	case "y", "Y":
		a.Confirm = nil
		return c.yes()
	case "n", "N", "esc", "ctrl+c":
		a.Confirm = nil
		return c.no()
	}
	return nil // any other key leaves the question open
}

// ---- loading ----

// prReviewMsg carries the review of a pull request and how HEAD stands
// against its head commit.
type prReviewMsg struct {
	seq  int
	num  int
	sync prdata.Sync
	data prdata.Review
	err  error
}

// loadReview fetches the pull request's head commit, compares it with HEAD
// and reads its comments and viewed files. In a folder that is not trusted it
// fetches nothing and says so: the comparison uses what the repository has.
func (a *Core) loadReview() []Effect {
	pr := a.Gd.Pr
	if pr == nil {
		return nil
	}
	a.Gd.Rv.Seq++
	root, seq, fetch := a.Root, a.Gd.Rv.Seq, !a.gitRestricted()
	return async(func() Event {
		if fetch {
			prhost.Fetch(root, pr)
		}
		sync := prdata.SyncWith(root, pr.HeadRefOid)
		sync.NotFetched = !fetch
		data, err := prdata.Review{Threads: nil, Viewed: nil}, error(nil)
		if pr.ID != "" {
			data, err = prhost.LoadReview(root, pr)
		}
		return prReviewMsg{
			seq:  seq,
			num:  pr.Number,
			sync: sync,
			data: data,
			err:  err,
		}
	})
}

func (a *Core) handlePRReview(m prReviewMsg) []Effect {
	rv := &a.Gd.Rv
	if m.seq != rv.Seq || !a.Gd.PrShown() || a.Gd.Pr.Number != m.num {
		return nil
	}
	rv.Sync = m.sync
	if m.err != nil {
		a.Status.Fail(m.err)
	} else {
		rv.Threads, rv.Viewed = m.data.Threads, m.data.Viewed
		if c := a.Card; c != nil && !c.Thread.Pending {
			a.Card = nil
			for _, t := range rv.Threads {
				if t.ID == c.Thread.ID {
					prCard := PrCard{
						Thread:    t,
						Path:      c.Path,
						scroll:    0,
						ByPointer: false,
						At:        nil,
					}
					a.Card = &prCard
				}
			}
		}
	}
	return a.ReloadChanges() // the head commit may have just arrived
}

// ---- files ----

// RepoPath is abs relative to the repository top, as GitHub names files.
func (a *Core) RepoPath(abs string) string {
	if r, err := filepath.Rel(a.GitTopDir(), abs); err == nil {
		return filepath.ToSlash(r)
	}
	return abs
}

// ---- the Space v menu (its rows are in spaceTree) ----

// ReviewCommand runs Space v <key> from the command palette.
func (a *Core) ReviewCommand(key string) []Effect {
	if !a.Gd.PrShown() {
		a.Status.InfoText(msg.T("rv.needpr")) // says where reviewing works
		return nil
	}
	return a.ReviewKey(key)
}

// ReviewKey runs Space v <key>.
func (a *Core) ReviewKey(key string) []Effect {
	a.Helix.Pending = spaceGroupPending("v")
	return a.spaceKey(key)
}

// reviewTarget is the file a review command acts on: the selected one in
// CHANGES, otherwise the current tab's.
func (a *Core) reviewTarget() (string, *Tab) {
	if a.Focus == FocusChanges {
		if f := a.Gd.File(); f != nil {
			abs := filepath.Join(a.GitTopDir(), f.Path())
			for _, t := range a.Tabs {
				if t.Path() == abs {
					return f.Path(), t
				}
			}
			return f.Path(), nil
		}
		return "", nil
	}
	if t := a.CurText(); t != nil && t.Buf.Path != "" {
		return a.RepoPath(t.Buf.Path), t
	}
	return "", nil
}

// checkCommentable reports why file p of tab t cannot take comments, or nil.
func (a *Core) checkCommentable(p string, t *Tab) error {
	if p == "" || a.Gd.ByAbs[filepath.Join(a.GitTopDir(), p)] == nil {
		return msg.Err("rv.needchanged")
	}
	if a.Gd.IsStale(p) {
		return msg.Err("rv.localchanged")
	}
	if t != nil && t.dirty() {
		return msg.Err("rv.unsaved")
	}
	return nil
}

// commentLines starts a comment on the cursor line or the selected lines,
// of the side of the diff the cursor is on: with the cursor on the left side
// the comment goes on lines of the base.
func (a *Core) commentLines() []Effect {
	p, t := a.reviewTarget()
	if a.Focus == FocusChanges || t == nil {
		a.Status.Fail(msg.Err("rv.selectline"))
		return nil
	}
	if err := a.checkCommentable(p, t); err != nil {
		a.Status.Fail(err)
		return nil
	}
	at := a.cursorLines(t)
	if dv := a.DiffFor(t); dv == nil || !dv.InHunk(at) {
		if a.Gd.Pr.Host != "" {
			// not GitHub: the limit is the editor's own
			a.Status.Fail(msg.Err("rv.outofdiff.near"))
		} else {
			a.Status.Fail(msg.Err("rv.outofdiff"))
		}
		return nil
	}
	if a.Gd.Pr.Host == prdata.Forgejo && !at.Single() {
		a.Status.Fail(msg.Err("fj.norange"))
		return nil
	}
	thread := prdata.Thread{
		Path:     p,
		Lines:    at,
		Pending:  true,
		ID:       "",
		File:     false,
		Resolved: false,
		Outdated: false,
		Comments: nil,
	}
	th := &thread
	return a.Compose(msg.T("rv.commentlabel").Add(linesOf(p, at)), "", a.suggestFrom(p, th), func(body string) []Effect {
		th.Comments = []prdata.Comment{{Author: a.text(msg.T("rv.you")), Body: body, Created: time.Now()}}
		a.Gd.Rv.Pending = append(a.Gd.Rv.Pending, th)
		a.Status.InfoText(msg.T("rv.commentadded"))
		return nil
	})
}

// linesOf names lines at of file p for the label of a comment: "a.go, line
// 3", and "a.go (Left), line 3" for lines of the base.
func linesOf(p string, at prline.Range) msg.Msg {
	side := at.Side()
	file := msg.S(p)
	if side == prline.Base {
		file = msg.Cat(p, " (", msg.T("rv.left"), ")")
	}
	first, last, _ := at.On(side)
	if at.Single() {
		return msg.T("rv.lineof", file, last)
	}
	return msg.T("rv.rangeof", file, first, last)
}

// commentFile starts a comment on the whole current file.
func (a *Core) commentFile() []Effect {
	p, t := a.reviewTarget()
	if err := a.checkCommentable(p, t); err != nil {
		a.Status.Fail(err)
		return nil
	}
	if a.Gd.Pr != nil && a.Gd.Pr.Host == prdata.Forgejo {
		a.Status.Fail(msg.Err("fj.nofile"))
		return nil
	}
	return a.Compose(msg.T("rv.filecommentlabel").Add(p), "", nil, func(body string) []Effect {
		thread := prdata.Thread{Path: p, Lines: prline.None(prline.Head), File: true, Pending: true,
			Comments: []prdata.Comment{{Author: a.text(msg.T("rv.you")), Body: body, Created: time.Now()}},
			ID:       "",
			Resolved: false,
			Outdated: false,
		}
		a.Gd.Rv.Pending = append(a.Gd.Rv.Pending, &thread)
		a.Status.InfoText(msg.T("rv.filecommentadded"))
		return nil
	})
}

// openThread opens the thread on the cursor line as a card (a thread whose
// mark is on the row of the cursor, in the pane the cursor is in), or lets
// the user pick one of the file's threads.
func (a *Core) openThread() []Effect {
	p, t := a.reviewTarget()
	if p == "" {
		a.Status.Fail(msg.Err("rv.openfile"))
		return nil
	}
	if t != nil && a.Focus != FocusChanges && !a.Gd.IsStale(p) {
		if ts := a.Gd.Rv.MarkedAt(p, a.cursorRowLines(t)...); len(ts) == 1 {
			prCard := PrCard{
				Thread:    ts[0],
				Path:      p,
				scroll:    0,
				ByPointer: false,
				At:        nil,
			}
			a.Card = &prCard
			return nil
		}
	}
	all := a.Gd.Rv.ThreadsIn(p)
	if len(all) == 0 {
		a.Status.InfoText(msg.T("rv.nocomments"))
		return nil
	}
	if len(all) == 1 {
		prCard2 := PrCard{
			Thread:    all[0],
			Path:      p,
			scroll:    0,
			ByPointer: false,
			At:        nil,
		}
		a.Card = &prCard2
		return nil
	}
	items := make([]PaletteItem, len(all))
	for i, th := range all {
		items[i] = PaletteItem{
			Label:   threadWhere(th).Add("  ", FirstLine(th.Comments[0].Body)),
			Detail:  msg.Cat("@", th.Comments[0].Author, threadState(th)),
			matched: nil,
			index:   0,
		}
	}
	return a.Pal.Pick(msg.T("rv.commentlabel").Add(p), items, func(i int) []Effect {
		prCard := PrCard{
			Thread:    all[i],
			Path:      p,
			scroll:    0,
			ByPointer: false,
			At:        nil,
		}
		a.Card = &prCard
		return nil
	})
}

// threadWhere names what a thread is about: "右 99 行目", "ファイル", ….
func threadWhere(t *prdata.Thread) msg.Msg {
	side := msg.T("rv.right")
	if t.Lines.Side() == prline.Base {
		side = msg.T("rv.left")
	}
	first, last, _ := t.Lines.On(t.Lines.Side())
	switch {
	case t.File:
		return msg.T("sym.file")
	case t.Outdated:
		return msg.T("rv.outdated")
	case !t.Lines.Single():
		return msg.T("rv.range", side, first, last)
	}
	return msg.T("rv.line", side, last)
}

func threadState(t *prdata.Thread) msg.Msg {
	switch {
	case t.Pending:
		return msg.T("rv.unsent")
	case t.Resolved:
		return msg.T("rv.resolvedtag")
	}
	return msg.Msg{Key: "", Args: nil}
}

// viewedMsg reports the end of marking a file viewed or not.
type viewedMsg struct {
	num    int
	path   string
	viewed bool
	err    error
}

func (a *Core) toggleViewed() []Effect {
	p, _ := a.reviewTarget()
	if p == "" {
		a.Status.Fail(msg.Err("rv.openfile"))
		return nil
	}
	if a.Gd.Pr.ID == "" {
		return nil
	}
	v := !a.Gd.Rv.Viewed[p]
	root, pr := a.Root, a.Gd.Pr
	return async(func() Event {
		return viewedMsg{num: pr.Number, path: p, viewed: v, err: prhost.SetViewed(root, pr, p, v)}
	})
}

func (a *Core) handleViewed(m viewedMsg) {
	if !a.Gd.PrShown() || a.Gd.Pr.Number != m.num {
		return // another pull request is shown now
	}
	if m.err != nil {
		a.Status.Fail(m.err)
		return
	}
	if a.Gd.Rv.Viewed == nil {
		a.Gd.Rv.Viewed = map[string]bool{}
	}
	a.Gd.Rv.Viewed[m.path] = m.viewed
	switch {
	case m.viewed && a.Gd.Pr.Host == prdata.GitLab:
		// the mark is the editor's own there
		a.Status.Info("rv.viewedon.local", m.path)
	case m.viewed && a.Gd.Pr.Host == prdata.Forgejo:
		a.Status.Info("rv.viewedon.local.fj", m.path)
	case m.viewed:
		a.Status.Info("rv.viewedon", m.path)
	default:
		a.Status.Info("rv.viewedoff", m.path)
	}
}

// ---- sending ----

// reviewSentMsg reports the end of sending something to GitHub; the review
// is reloaded after it.
type reviewSentMsg struct {
	num  int     // the pull request it was sent to
	done msg.Msg // message on success
	sent []*prdata.Thread
	err  error
}

func eventNames() map[string]msg.Msg {
	return map[string]msg.Msg{"APPROVE": msg.T("rv.event.approve"), "REQUEST_CHANGES": msg.T("rv.event.request"), "COMMENT": msg.T("rv.event.comment")}
}

func (a *Core) startSubmit(event string) []Effect {
	if a.Gd.Pr.ID == "" {
		return nil
	}
	n := len(a.Gd.Rv.Pending)
	title := msg.T("rv.submitprompt", eventNames()[event], n)
	cmd := a.Compose(title, "", nil, func(body string) []Effect {
		if event != "APPROVE" && body == "" && n == 0 {
			a.Status.Fail(msg.Err("rv.needbody"))
			return nil
		}
		a.Status.InfoText(msg.T("rv.submitting"))
		root, pr, threads := a.Root, a.Gd.Pr, append([]*prdata.Thread(nil), a.Gd.Rv.Pending...)
		return async(func() Event { return sendReview(root, pr, event, body, threads) })
	})
	a.Composer.empty = true
	return cmd
}

// sendReview sends the review and gives the message of its end. A review
// that went out, but not as event asked (reviewSentBut), is a sent one: the
// host's words are shown in place of the usual ones.
func sendReview(root string, pr *prdata.Info, event, body string, threads []*prdata.Thread) reviewSentMsg {
	done := msg.T("rv.submitted", eventNames()[event])
	err := prhost.Submit(root, pr, event, body, threads)
	if but, ok := errors.AsType[*prhost.SentBut](err); ok {
		done, err = but.Msg, nil
	}
	return reviewSentMsg{
		num:  pr.Number,
		done: done,
		sent: threads,
		err:  err,
	}
}

func (a *Core) handleReviewSent(m reviewSentMsg) []Effect {
	if m.err != nil {
		a.Status.Fail(m.err)
		return nil
	}
	if m.num == a.Gd.Rv.Num && len(m.sent) > 0 {
		var keep []*prdata.Thread
		for _, t := range a.Gd.Rv.Pending {
			sent := false
			for _, s := range m.sent {
				sent = sent || s == t
			}
			if !sent {
				keep = append(keep, t)
			}
		}
		a.Gd.Rv.Pending = keep
	}
	a.Status.InfoText(m.done)
	if a.Card != nil && a.Card.Thread.Pending {
		a.Card = nil
	}
	if !a.Gd.PrShown() || a.Gd.Pr.Number != m.num {
		return nil
	}
	return a.loadReview()
}

// ---- the comment card ----

// PrCard is a thread shown like a hover popup. It takes the keys while open.
type PrCard struct {
	Thread    *prdata.Thread
	Path      string
	scroll    int
	ByPointer bool      // opened by resting the pointer: it takes no keys, like a hover
	At        *ScreenPt // the marker it hangs from when the mouse opened it
}

// cardDoc lays the thread out as markdown at width w (content only): for
// each comment a header line, then its body, with a rule between comments.
func (a *Core) cardDoc(c *PrCard, w int) markdown.Doc {
	t := c.Thread
	var lines []style.Line
	var images []markdown.PreviewImage
	for i, cm := range t.Comments {
		if i > 0 {
			lines = append(lines, markdown.Row(style.Span{
				Text:      strings.Repeat("─", w),
				Style:     style.StyleDim,
				Bg:        "",
				Bold:      false,
				Italic:    false,
				Underline: false,
				Strike:    false,
				Link:      "",
			}))
		}
		head := []style.Span{
			{
				Text:      "@" + cm.Author,
				Style:     style.StyleStrong,
				Bold:      true,
				Bg:        "",
				Italic:    false,
				Underline: false,
				Strike:    false,
				Link:      "",
			},
			{
				Text:      "  " + a.text(relTime(cm.Created)),
				Style:     style.StyleDim,
				Bg:        "",
				Bold:      false,
				Italic:    false,
				Underline: false,
				Strike:    false,
				Link:      "",
			},
		}
		if i == 0 {
			head = append(head, style.Span{
				Text:      " · " + a.text(threadWhere(t)) + a.text(threadState(t)),
				Style:     style.StyleDim,
				Bg:        "",
				Bold:      false,
				Italic:    false,
				Underline: false,
				Strike:    false,
				Link:      "",
			})
		}
		lines = append(lines, markdown.Row(markdown.Graphemes(head).Prefix(w).Spans()...))
		body := markdown.Render(cm.Body, w, markdown.Opts{
			Mermaid:     a.MermaidLines,
			DetailsName: a.text(msg.T("preview.details.name")),
			Image:       nil,
			Wrapped:     nil,
			Exact:       nil,
			FrontMatter: false,
			DetailsOpen: nil,
			DetailsHint: nil,
		})
		for _, im := range body.Images {
			im.Row += len(lines)
			images = append(images, im)
		}
		lines = append(lines, body.Lines...)
	}
	return markdown.Doc{Lines: lines, Images: images, Copy: nil, Details: nil}
}

// CardSize is the open card's content width and most rows in an area areaW x
// areaH (the TUI's editor area, the GUI's overlay region); ok is false when
// the area is too narrow to show it.
func CardSize(areaW, areaH int) (cols, maxH int, ok bool) {
	w := min(84, areaW-2)
	return w - 4, max(3, areaH*2/3-2), w >= 20
}

// FitCard keeps the open card's scroll inside its rows when it shows cols
// wide and at most maxH rows high (see CardSize): the keys scroll it without
// an upper bound. The front end calls it before drawing.
func (a *Core) FitCard(cols, maxH int) {
	c := a.Card
	if c == nil {
		return
	}
	n := len(a.cardDoc(c, cols).Lines)
	c.scroll = Clamp(c.scroll, 0, max(0, n-min(n, maxH)))
}

// CardOverlay is the open review card: the rows in view as an Overlay, and the
// images among them. An image's Row counts the rows of the whole card, as the
// No of a line does; only those in view are here.
type CardOverlay struct {
	popup.Overlay
	Images []markdown.PreviewImage
}

// ComposerOverlay is the open comment editor: the rendered preview of the text as
// an Overlay, whose View.Rows is the height of the preview with its label
// (Lines are at most Rows-1) and whose View.Total is not used, the images of
// the preview, and the text.
type ComposerOverlay struct {
	popup.Overlay
	Images  []markdown.PreviewImage
	Compose Compose
}

// Compose はコメントの編集（返信・コメント・レビューの本文）の入力欄。ComposerOverlay の Lines は、その本文を
// Markdown として描いたもの（プレビュー）になる。
type Compose struct {
	Text         string
	Cursor       buffer.Pos // 入力欄の中の行と桁（rune）
	PreviewLabel msg.Msg    // プレビューの見出し。置き場所が無いときは空
}

// CardOverlay is the open card c as it is drawn: the rows in view when
// scrolled by c.scroll (the rest stays in core), at most maxH of them, w cells
// wide, with View telling where they are among all of them. It hangs on the
// line of the thread in the pane of its file (if that is the current one).
// Lines hold the card's content, header lines included. It changes nothing:
// FitCard keeps c.scroll in range before the frame (here it is clamped for
// this call alone). Drawing it is drawCard's work.
func (a *Core) CardOverlay(c *PrCard, w, maxH int) CardOverlay {
	doc := a.cardDoc(c, w)
	h := min(len(doc.Lines), maxH)
	top := Clamp(c.scroll, 0, max(0, len(doc.Lines)-h))
	end := min(len(doc.Lines), top+h)
	viewport := style.Viewport{
		Top:   top,
		Rows:  h,
		Cols:  w,
		Total: len(doc.Lines),
		Left:  0,
	}
	var pane string
	var at *buffer.Pos
	if t := a.CurText().fileTab(); t != nil && t.Buf.Path != "" && a.RepoPath(t.Buf.Path) == c.Path {
		pane, at = a.markPlace(t, c.Thread)
	}
	var lines []style.Line
	for i, l := range doc.Lines[top:end] {
		l.No = top + i
		lines = append(lines, l)
	}
	var images []markdown.PreviewImage
	for _, im := range doc.Images {
		if im.Row < end && im.Row+im.Rows > top {
			images = append(images, im)
		}
	}
	return CardOverlay{
		Kind:   popup.OverlayReviewCard,
		View:   &viewport,
		Hint:   c.hint(),
		Pane:   pane,
		At:     at,
		Title:  msg.Msg{Key: "", Args: nil},
		Lines:  lines,
		Items:  nil,
		Active: 0,
		Field:  nil,
		Images: images,
	}
}

func relTime(t time.Time) msg.Msg {
	d := time.Since(t)
	switch {
	case t.IsZero():
		return msg.Msg{Key: "", Args: nil}
	case d < time.Minute:
		return msg.T("rv.justnow")
	case d < time.Hour:
		return msg.T("rv.minago", int(d.Minutes()))
	case d < 24*time.Hour:
		return msg.T("rv.hourago", int(d.Hours()))
	case d < 30*24*time.Hour:
		return msg.T("rv.dayago", int(d.Hours()/24))
	}
	return msg.S(t.Local().Format("2006-01-02"))
}

// hint lists the card's keys.
func (c *PrCard) hint() msg.Msg {
	t := c.Thread
	if t.Pending {
		return msg.T("rv.hint.own")
	}
	resolve := msg.T("rv.resolve")
	if t.Resolved {
		resolve = msg.T("rv.unresolve")
	}
	var s msg.Msg
	if suggestion(t) != nil {
		s = msg.T("rv.applysuggestion")
	}
	return msg.Cat(msg.T("rv.hint.reply1"), resolve, s, msg.T("rv.hint.reply2"))
}

// handleCardKey handles a key while a card is open: a key of its table
// (AreaCard), or another key, which closes the card and goes on to whatever
// has the focus (handled is false).
func (a *Core) handleCardKey(in keys.Key) ([]Effect, bool) {
	if effs, handled := a.areaKey(AreaCard, in.String()); handled {
		return effs, true
	}
	a.Card = nil
	return nil, false
}

// cardEdit is r on the card of an unsent comment: edit it.
func (a *Core) cardEdit() []Effect {
	c := a.Card
	t := c.Thread
	return a.Compose(msg.T("rv.editlabel").Add(threadWhere(t)), t.Comments[0].Body, a.suggestFrom(c.Path, t), func(body string) []Effect {
		t.Comments[0].Body = body
		return nil
	})
}

// cardReply is r on the card of a thread on GitHub: reply to it.
func (a *Core) cardReply() []Effect {
	t := a.Card.Thread
	return a.Compose(msg.T("rv.replylabel").Add(threadWhere(t)), "", nil, func(body string) []Effect {
		a.Status.InfoText(msg.T("rv.replying"))
		root, pr, id := a.Root, a.Gd.Pr, t.ID
		return async(func() Event {
			return reviewSentMsg{
				num:  pr.Number,
				done: msg.T("rv.replied"),
				err:  prhost.Reply(root, pr, id, body),
				sent: nil,
			}
		})
	})
}

// cardDelete is x on the card of an unsent comment: delete it.
func (a *Core) cardDelete() []Effect {
	t := a.Card.Thread
	for i, p := range a.Gd.Rv.Pending {
		if p == t {
			a.Gd.Rv.Pending = append(a.Gd.Rv.Pending[:i], a.Gd.Rv.Pending[i+1:]...)
			break
		}
	}
	a.Card = nil
	a.Status.InfoText(msg.T("rv.deletedunsent"))
	return nil
}

// cardResolve is x on the card of a thread on GitHub: resolve it, or reopen it.
func (a *Core) cardResolve() []Effect {
	t := a.Card.Thread
	root, id, resolve := a.Root, t.ID, !t.Resolved
	done := msg.T("rv.resolved")
	if !resolve {
		done = msg.T("rv.reopened")
	}
	pr := a.Gd.Pr
	return async(func() Event {
		return reviewSentMsg{
			num:  pr.Number,
			done: done,
			err:  prhost.Resolve(root, pr, id, resolve),
			sent: nil,
		}
	})
}

// gotoThread opens the thread's file with the cursor on its line.
func (a *Core) gotoThread(c *PrCard) []Effect {
	abs := filepath.Join(a.GitTopDir(), c.Path)
	if !a.OpenFile(abs) {
		return nil
	}
	// base side and outdated lines count in another version of the file
	if t := a.CurText(); t != nil && !c.Thread.File && !c.Thread.Outdated {
		if _, last, ok := c.Thread.Lines.On(prline.Head); ok {
			t.Buf.Anchor = nil
			t.Buf.Cur = t.Buf.ClampPos(buffer.Pos{Row: last - 1, Col: 0})
			a.Follow = true
		}
	}
	return a.SetFocus(FocusEditor)
}

// suggestFrom returns the lines of file p that a suggestion in a comment of
// thread t starts from (Ctrl+S in the comment editor), from what is shown for
// the open buffer (HEAD's lines while the right side is HEAD, which the
// working tree may differ from): the lines t is on. nil is none: a suggestion
// replaces lines of the head commit, so a thread on the base, on a file or on
// no line takes none.
func (a *Core) suggestFrom(p string, t *prdata.Thread) []string {
	first, last, ok := t.Lines.On(prline.Head)
	if t.File || !ok {
		return nil
	}
	abs := filepath.Join(a.GitTopDir(), p)
	for _, tb := range a.Tabs {
		if tb.Path() == abs && tb.Kind() == TabText && tb.leftOf == nil {
			lines := a.Gd.shownTab(tb).Buf.Lines
			var out []string
			for r := first - 1; r < last && r < len(lines); r++ {
				out = append(out, string(lines[r]))
			}
			return out
		}
	}
	return nil
}

// suggestion returns the lines of the last ```suggestion block in the
// thread, or nil.
func suggestion(t *prdata.Thread) []string {
	// a suggestion replaces lines of the head commit
	if _, _, ok := t.Lines.On(prline.Head); t.File || t.Outdated || !ok {
		return nil
	}
	for _, v := range slices.Backward(t.Comments) {
		var block []string
		in, found := false, false
		for l := range strings.SplitSeq(strings.ReplaceAll(v.Body, "\r\n", "\n"), "\n") {
			trim := strings.TrimSpace(l)
			switch {
			case !in && strings.HasPrefix(trim, "```suggestion"):
				in, block = true, []string{}
			case in && strings.HasPrefix(trim, "```"):
				in, found = false, true
				if block == nil {
					block = []string{}
				}
			case in:
				block = append(block, l)
			}
		}
		if found {
			if len(block) == 0 {
				return []string{} // deletes the lines
			}
			return block
		}
	}
	return nil
}

// applySuggestion replaces the thread's lines with its suggestion and saves.
func (a *Core) applySuggestion(c *PrCard) []Effect {
	if err := a.checkCommentable(c.Path, nil); err != nil {
		a.Status.Fail(msg.Err("rv.sugglocal"))
		return nil
	}
	lines := suggestion(c.Thread)
	if !a.OpenFile(filepath.Join(a.GitTopDir(), c.Path)) {
		return nil
	}
	t := a.CurText()
	b := t.Buf
	if t.dirty() {
		a.Status.Fail(msg.Err("rv.suggunsaved"))
		return nil
	}
	first, last, ok := c.Thread.Lines.On(prline.Head)
	first, last = first-1, last-1
	if !ok || first < 0 || last >= len(b.Lines) {
		a.Status.Fail(msg.Err("rv.nolinefile"))
		return nil
	}
	start, end := buffer.Pos{Row: first, Col: 0}, buffer.Pos{Row: last, Col: len(b.Lines[last])}
	text := strings.Join(lines, "\n")
	if len(lines) == 0 {
		// remove the lines with their line break
		if last+1 < len(b.Lines) {
			end = buffer.Pos{Row: last + 1, Col: 0}
		} else if first > 0 {
			start = buffer.Pos{Row: first - 1, Col: len(b.Lines[first-1])}
		}
	}
	b.ApplyEdits([]buffer.Edit{{Start: start, End: end, Text: text}})
	b.Anchor = nil
	b.Cur = b.ClampPos(buffer.Pos{Row: first, Col: 0})
	a.Card = nil
	a.Follow = true
	cmd := a.saveTab(t)
	if !a.Status.Err {
		a.Status.Info("rv.suggapplied", c.Path)
	}
	return Batch(cmd, a.SetFocus(FocusEditor))
}

// ---- the comment editor ----

// composer is the input for a comment, a reply or a review body, with a
// rendered preview under it.
type composer struct {
	Title    msg.Msg
	Ta       *widget.TextArea
	orig     []string // lines a suggestion starts from (Ctrl+S); nil = none
	empty    bool     // an empty text may be sent
	onSubmit func(string) []Effect
}

// Compose opens the comment editor. orig is what Ctrl+S puts in a
// suggestion block.
func (a *Core) Compose(title msg.Msg, initial string, orig []string, onSubmit func(string) []Effect) []Effect {
	ta := widget.NewTextArea(initial)
	a.LspUI.Comp, a.LspUI.Hover.Text = nil, ""
	composer2 := composer{
		Title:    title,
		Ta:       ta,
		orig:     orig,
		onSubmit: onSubmit,
		empty:    false,
	}
	a.Composer = &composer2
	return nil
}

// HandleComposerKey handles a key press in the review comment editor.
func (a *Core) HandleComposerKey(in keys.Key) []Effect {
	c := a.Composer
	switch in.String() {
	case "esc":
		a.Composer = nil
		a.Status.InfoText(msg.T("rv.inputcancelled"))
		return nil
	case "ctrl+enter", "alt+enter":
		// Alt+Enter is for the terminals that send Ctrl+Enter as a plain Enter.
		body := strings.TrimSpace(c.Ta.Value())
		if body == "" && !c.empty {
			return nil
		}
		a.Composer = nil
		return c.onSubmit(body)
	case "enter", "shift+enter", "ctrl+j":
		c.Ta.InsertString("\n")
		return nil
	case "ctrl+s":
		if c.orig == nil {
			a.Status.InfoText(msg.T("rv.suggestonline"))
			return nil
		}
		block := "```suggestion\n" + strings.Join(c.orig, "\n") + "\n```\n"
		if c.Ta.Column() > 0 {
			block = "\n" + block // a fence must start a line
		}
		c.Ta.InsertString(block)
		return nil
	}
	c.Ta.Update(in)
	return nil
}

// ComposerOverlay is the open comment editor as it is drawn, iw cells
// wide inside its border: Title, Hint, the text and cursor in Compose, and
// in Lines the rendered preview of the text (the first previewRows-1 rows; the
// label takes the first row). Compose.PreviewLabel is empty when previewRows
// is 0, as there is no room. It changes nothing. Drawing it is drawComposer's
// work.
func (a *Core) ComposerOverlay(iw, previewRows int) ComposerOverlay {
	c := a.Composer
	viewport := style.Viewport{
		Rows:  max(0, previewRows),
		Cols:  iw,
		Top:   0,
		Left:  0,
		Total: 0,
	}
	hint := msg.T("rv.hint.input")
	if c.orig != nil {
		hint = msg.T("rv.hint.inputsugg")
	}
	text := c.Ta.Value()
	label := msg.Msg{Key: "", Args: nil}
	var lines []style.Line
	var images []markdown.PreviewImage
	if previewRows > 0 {
		label = msg.T("rv.preview")
		lines, images = a.composerPreview(text, iw, previewRows-1)
	}
	compose := Compose{Text: text, Cursor: buffer.Pos{Row: c.Ta.Line(), Col: c.Ta.Column()}, PreviewLabel: label}
	return ComposerOverlay{
		Kind:    popup.OverlayReviewCard,
		Title:   c.Title,
		Hint:    hint,
		View:    &viewport,
		Pane:    "",
		At:      nil,
		Lines:   lines,
		Items:   nil,
		Active:  0,
		Field:   nil,
		Images:  images,
		Compose: compose,
	}
}

// composerPreview is the first rows lines of text rendered as markdown at
// width w, and the images on them; nothing when text is blank.
func (a *Core) composerPreview(text string, w, rows int) ([]style.Line, []markdown.PreviewImage) {
	if strings.TrimSpace(text) == "" {
		return nil, nil
	}
	doc := markdown.Render(text, w, markdown.Opts{
		Mermaid:     a.MermaidLines,
		DetailsName: a.text(msg.T("preview.details.name")),
		Image:       nil,
		Wrapped:     nil,
		Exact:       nil,
		FrontMatter: false,
		DetailsOpen: nil,
		DetailsHint: nil,
	})
	n := min(len(doc.Lines), rows)
	var lines []style.Line
	for i, l := range doc.Lines[:n] {
		l.No = i
		lines = append(lines, l)
	}
	var images []markdown.PreviewImage
	for _, im := range doc.Images {
		if im.Row < n {
			images = append(images, im)
		}
	}
	return lines, images
}

// reviewMermaid returns the mermaid blocks of the open card and editor.
func (a *Core) reviewMermaid() []string {
	var out []string
	if c := a.Card; c != nil {
		for _, cm := range c.Thread.Comments {
			out = append(out, markdown.DiagramsIn(cm.Body)...)
		}
	}
	if c := a.Composer; c != nil {
		out = append(out, markdown.DiagramsIn(c.Ta.Value())...)
	}
	return out
}

// ---- the mouse ----

// reviewNote is what the file name line of a diff says about the review of
// t's file: whether it differs from the pull request, and its comments
// that have no line to sit on.
func (a *Core) reviewNote(t *Tab) msg.Msg {
	if !a.Gd.PrShown() {
		return msg.Msg{Key: "", Args: nil}
	}
	p := a.RepoPath(t.Buf.Path)
	if a.Gd.IsStale(p) {
		s := msg.T("rv.localdiff")
		if n := len(a.Gd.Rv.ThreadsIn(p)); n > 0 {
			s = s.Add(msg.T("rv.threadcount", n))
		}
		return s
	}
	if n := len(a.Gd.Rv.FileThreads(p)); n > 0 {
		return msg.T("rv.filethreadcount", n)
	}
	return msg.Msg{Key: "", Args: nil}
}

package server

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/mm1995tk/kisui-terminal/core/ctl"
	"github.com/mm1995tk/kisui-terminal/core/internal/rpc"
	"github.com/mm1995tk/kisui-terminal/core/panecmd"
)

// fakeShj は shj の制御用ソケットのふり。dir の中の name で待ち受け、受けた頼みを返す。
func fakeShj(t *testing.T, dir, name string) (sock string, asked chan ctl.Request) {
	t.Helper()
	sock = filepath.Join(dir, name)
	ln, err := net.Listen("unix", sock)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ln.Close() })
	asked = make(chan ctl.Request, 8)
	go func() {
		for {
			cn, err := ln.Accept()
			if err != nil {
				return
			}
			var r ctl.Request
			json.NewDecoder(cn).Decode(&r)
			asked <- r
			json.NewEncoder(cn).Encode(ctl.Response{OK: true, Error: "", Message: ""})
			cn.Close()
		}
	}()
	return sock, asked
}

func sendFile(t *testing.T, conn net.Conn, f ctl.PrimaryFile) {
	t.Helper()
	b, _ := json.Marshal(f)
	if _, err := conn.Write(append(b, '\n')); err != nil {
		t.Fatal(err)
	}
}

func noneAsked(t *testing.T, what string, ch chan ctl.Request) {
	t.Helper()
	select {
	case got := <-ch:
		t.Errorf("%s was asked: %+v", what, got)
	default:
	}
}

// どのペインの shj でも名乗れ、1 つのワークスペースで 2 つの shj が同時に連携する（#551）。
// サイドバーが相手にする shj（Workspace の primaryShj）は、フォーカスしているペインの shj で、フォーカスを移すと切り替わる。
// shj のいないペインにフォーカスしている間は、最後に相手にした shj のまま（終わっていれば、ほかの shj。#578）。
// ツリーから開くファイル（shj.open）と CHANGES の操作（shj.diff・shj.changesKey）も、その shj に行く。
func TestShjOfEveryPaneFollowsFocus(t *testing.T) {
	needCwd(t)
	t.Setenv("HOME", normalizePath(t.TempDir()))
	srv, sock := startFast(t)
	c, nt := termClient(t, sock)
	ctx := context.Background()
	id, first := createWS(t, c)
	second := createTerm(t, c, map[string]any{"workspaceId": id})
	plain := createTerm(t, c, map[string]any{"workspaceId": id})
	repo, _ := project(t)
	repo2, _ := project(t)
	write(t, filepath.Join(repo, "a.go"), "x\n")
	write(t, filepath.Join(repo2, "b.go"), "x\n")
	cd(t, c, first, repo)
	cd(t, c, second, repo2)
	cd(t, c, plain, repo2)
	waitCwd(t, srv, first, repo)
	waitCwd(t, srv, second, repo2)
	waitCwd(t, srv, plain, repo2)

	dir := filepath.Dir(sock)
	sockA, askedA := fakeShj(t, dir, "11.sock")
	sockB, askedB := fakeShj(t, dir, "22.sock")
	link := ctl.GUILinkPath(dir, id)
	linkTo := func() string { to, _ := os.Readlink(link); return to }

	// 分割したペインの shj が、先に名乗る。フォーカスは、まだ知らされていない（配置の最初のペイン = first）
	rB, connB := announceShj(t, sock, ctl.PrimaryHello{
		TermID:   second,
		Socket:   sockB,
		PID:      22,
		Protocol: 0,
		Root:     "",
	})
	if !rB.OK {
		t.Fatalf("a shj in a split pane must be able to announce: %+v", rB)
	}
	// フォーカスしているペインには shj がいないので、サイドバーはその shj を相手にする（フォルダもその shj のペインから）
	if x := listWS(t, c).find(id); x.Shj == nil || x.Shj.PID != 22 || x.Folder == nil || *x.Folder != repo2 {
		t.Fatalf("the only shj while the focused pane has none: shj %+v folder %v", x.Shj, x.Folder)
	}
	// リンクは、フォーカスしているペインに shj がいなければ、連携している shj に向く
	if to := linkTo(); to != sockB {
		t.Fatalf("link with one shj: %q", to)
	}
	rA, connA := announceShj(t, sock, ctl.PrimaryHello{
		TermID:   first,
		Socket:   sockA,
		PID:      11,
		Protocol: 0,
		Root:     "",
	})
	if !rA.OK {
		t.Fatalf("a second shj in another pane of the workspace must be able to announce: %+v", rA)
	}
	defer connA.Close()
	if p := primaryShjOf(t, c, id); p == nil || p.PID != 11 || p.Pane != first {
		t.Fatalf("the shj of the focused pane: %+v", p)
	}
	if to := linkTo(); to != sockA {
		t.Fatalf("link follows the shj of the focused pane: %q", to)
	}
	// ペインの中のエディタ（App）がリンクを取っても、shj のペインにフォーカスがあれば、向け直す
	if err := errors.Join(os.Remove(link), os.Symlink(filepath.Join(dir, "33.sock"), link)); err != nil {
		t.Fatal(err)
	}
	focusPane(t, c, id, first)
	srv.ws.recompute()
	if to := linkTo(); to != sockA {
		t.Fatalf("the link taken by an app: %q", to)
	}
	// 同じペインの 2 つ目は断る
	if r, _ := announceShj(t, sock, ctl.PrimaryHello{
		TermID:   second,
		Socket:   "/run/c.sock",
		PID:      33,
		Protocol: 0,
		Root:     "",
	}); r.OK {
		t.Fatal("a second shj in the same pane must be refused")
	}

	fileA, fileB := filepath.Join(repo, "a.go"), filepath.Join(repo2, "b.go")
	sendFile(t, connA, ctl.PrimaryFile{
		File:       fileA,
		Diff:       nil,
		Restricted: false,
		Git:        nil,
	})
	gitB := &ctl.PrimaryGit{Status: map[string]string{fileB: " M"}, Ignored: nil}
	sendFile(t, connB, ctl.PrimaryFile{
		File: fileB,
		Diff: &ctl.PrimaryDiff{
			Files: []ctl.DiffFile{{
				Path:    fileB,
				Status:  "modified",
				Added:   0,
				Deleted: 0,
				Viewed:  false,
				Marks:   0,
			}},
			Selected: "",
			Base:     "",
			Right:    "",
		},
		Git:        gitB,
		Restricted: false,
	})
	waitFor(t, "file of the focused shj", func() bool { p := primaryShjOf(t, c, id); return p != nil && p.File == fileA })
	waitFor(t, "state of the other shj", func() bool {
		srv.ws.mu.Lock()
		defer srv.ws.mu.Unlock()
		x := srv.ws.reg[id].shjIn(second)
		return x != nil && x.File == fileB && x.Diff != nil && x.Git != nil
	})
	// 引き継ぎ（serve の入れ替え）のあとも、shj が知らせた git status（ファイルツリーの印）は残る
	var st handoverState
	srv.collectWorkspaces(&st)
	data, err := json.Marshal(&st)
	if err != nil {
		t.Fatal(err)
	}
	var st2 handoverState
	if err := json.Unmarshal(data, &st2); err != nil {
		t.Fatal(err)
	}
	next := &Server{
		opts: Options{
			SocketPath:    "",
			Shj:           Shj{Version: "", Commit: "", Channel: ""},
			Logger:        nil,
			IdleStop:      0,
			IdleCheck:     0,
			StartDir:      "",
			Shell:         "",
			ReadDefaults:  nil,
			PaneReachAll:  nil,
			Apps:          nil,
			StatePath:     "",
			CwdInterval:   0,
			TreeInterval:  0,
			GitInterval:   0,
			Now:           nil,
			DBConnections: nil,
			DBPasswords:   nil,
			DBHistoryDir:  "",
			ProxyCADir:    "",
			ProxyRootCAs:  nil,
		},
		defaults: defaults{
			mu:       sync.Mutex{},
			read:     false,
			startDir: "",
			shell:    "",
			warned:   "",
		},
		log:        nil,
		ln:         nil,
		serverID:   "",
		startedAt:  time.Time{},
		mu:         sync.Mutex{},
		sessions:   nil,
		closed:     false,
		lastClient: time.Time{},
		owner:      nil,
		wg:         sync.WaitGroup{},
		terms:      nil,
		ws:         nil,
		apps:       nil,
		tree:       nil,
		rev:        0,
		stopping:   false,
		primary:    nil,
		updates: windowWaits[panecmd.UpdateResult]{
			prefix: "",
			mu:     sync.Mutex{},
			next:   0,
			wait:   nil,
		},
		opens: windowWaits[paneOpenResult]{
			prefix: "",
			mu:     sync.Mutex{},
			next:   0,
			wait:   nil,
		},
		relays: windowWaits[paneRelayResult]{
			prefix: "",
			mu:     sync.Mutex{},
			next:   0,
			wait:   nil,
		},
		proposes: windowWaits[dbProposeResult]{
			prefix: "",
			mu:     sync.Mutex{},
			next:   0,
			wait:   nil,
		},
		windowRuns: windowWaits[windowRunResult]{
			prefix: "",
			mu:     sync.Mutex{},
			next:   0,
			wait:   nil,
		},
		mics:       micTable{mu: sync.Mutex{}, next: 0, m: nil},
		db:         nil,
		proxy:      nil,
		opMu:       sync.RWMutex{},
		ho:         nil,
		handedOver: false,
		adopted:    nil,
		leaveOnce:  sync.Once{},
	}
	next.ws = newWSManager(next)
	next.adoptWorkspaces(&st2)
	if x := next.ws.reg[id].shjIn(second); x == nil || !reflect.DeepEqual(x.Git, gitB) {
		t.Fatalf("git status after the handover: %+v", x)
	}

	open := func(path string) error {
		return c.Call(ctx, "shj.open", map[string]any{"workspaceId": id, "path": path}, nil)
	}
	if err := open("a.go"); err != nil {
		t.Fatal(err)
	}
	if got := <-askedA; got.Cmd != "open" || got.Path != fileA {
		t.Errorf("asked: %+v", got)
	}
	// フォーカスしていないペインの shj の一覧にあるファイルは、頼めない
	if err := c.Call(ctx, "shj.diff", map[string]any{"workspaceId": id, "path": fileB}, nil); rpcCode(err) != rpc.CodeNotFound {
		t.Errorf("shj.diff of a file of the other shj: %v", err)
	}
	noneAsked(t, "the shj without the focus", askedB)

	// フォーカスを移すと、返事の前に切り替わる（フォルダと一緒に）
	focusPane(t, c, id, second)
	x := listWS(t, c).find(id)
	if x.Shj == nil || x.Shj.PID != 22 || x.Shj.Pane != second || x.Shj.File != fileB || x.Shj.Diff == nil || x.Folder == nil || *x.Folder != repo2 {
		t.Fatalf("after focusing the second pane: shj %+v folder %v", x.Shj, x.Folder)
	}
	var told bool
	for _, raw := range nt.all("workspace.changed") {
		var m struct{ Updated []wsInfo }
		json.Unmarshal(*raw, &m)
		for _, u := range m.Updated {
			told = told || (u.ID == id && u.Shj != nil && u.Shj.PID == 22 && u.Folder != nil && *u.Folder == repo2)
		}
	}
	if !told {
		t.Error("no workspace.changed with the shj and the folder of the focused pane")
	}
	if to := linkTo(); to != sockB {
		t.Fatalf("link after moving the focus: %q", to)
	}
	if err := open("b.go"); err != nil {
		t.Fatal(err)
	}
	if got := <-askedB; got.Cmd != "open" || got.Path != fileB {
		t.Errorf("asked: %+v", got)
	}
	if err := c.Call(ctx, "shj.diff", map[string]any{"workspaceId": id, "path": fileB}, nil); err != nil {
		t.Fatal(err)
	}
	if got := <-askedB; got.Cmd != "diff" || got.Path != fileB {
		t.Errorf("asked: %+v", got)
	}
	if err := c.Call(ctx, "shj.changesKey", map[string]any{"workspaceId": id, "key": "s"}, nil); err != nil {
		t.Fatal(err)
	}
	if got := <-askedB; got.Cmd != "changes-key" || got.Line != "s" {
		t.Errorf("asked: %+v", got)
	}
	noneAsked(t, "the shj without the focus", askedA)

	// フォーカスしていないペインの shj の変化は、知らせない（サイドバーに出ているものではない）
	before := len(nt.all("workspace.changed"))
	sendFile(t, connA, ctl.PrimaryFile{
		File:       "",
		Diff:       nil,
		Restricted: false,
		Git:        nil,
	})
	waitFor(t, "state of the shj without the focus", func() bool {
		srv.ws.mu.Lock()
		defer srv.ws.mu.Unlock()
		return srv.ws.reg[id].shjIn(first).File == ""
	})
	if n := len(nt.all("workspace.changed")); n != before {
		t.Errorf("workspace.changed for a shj without the focus: %d -> %d", before, n)
	}

	// shj のいないペインにフォーカスしても、サイドバーの相手は最後にフォーカスしていた shj のまま（ツリーを出したまま）。
	// リンクも同じ
	focusPane(t, c, id, plain)
	if x := listWS(t, c).find(id); x.Shj == nil || x.Shj.PID != 22 || x.Folder == nil || *x.Folder != repo2 {
		t.Fatalf("a pane without a shj: shj %+v folder %v", x.Shj, x.Folder)
	}
	if to := linkTo(); to != sockB {
		t.Fatalf("link while a pane without a shj has the focus: %q", to)
	}
	// ただし、フォーカスしているペインの shj ではないので、キーの行き先を変える頼みは通さない
	// （上でサイドバーから頼んだ shj.open などの直後の扱いは、忘れさせておく）
	srv.ws.mu.Lock()
	srv.ws.reg[id].shjIn(second).askedAt = time.Time{}
	srv.ws.mu.Unlock()
	explorers := len(nt.all("explorer.focus"))
	if r := paneDo(t, sock, ctl.PaneRequest{
		Op:     "explorer",
		TermID: second,
		PID:    22,
		ID:     "",
		Cwd:    "",
		Kind:   "",
		Path:   "",
		URL:    "",
		Env:    nil,
		Text:   "",
		Enter:  false,
		N:      0,
	}); !r.OK {
		t.Fatalf("explorer: %+v", r)
	}
	if n := len(nt.all("explorer.focus")); n != explorers {
		t.Errorf("the shj of the sidebar moved the keys while another pane has the focus: %d -> %d", explorers, n)
	}
	// サイドバーから頼んだ直後は、その続き（ツリーで押した動画のペインを出すなど）として通す
	if err := open("b.go"); err != nil {
		t.Fatal(err)
	}
	if got := <-askedB; got.Cmd != "open" || got.Path != fileB {
		t.Errorf("asked: %+v", got)
	}
	if r := paneDo(t, sock, ctl.PaneRequest{
		Op:     "explorer",
		TermID: second,
		PID:    22,
		ID:     "",
		Cwd:    "",
		Kind:   "",
		Path:   "",
		URL:    "",
		Env:    nil,
		Text:   "",
		Enter:  false,
		N:      0,
	}); !r.OK {
		t.Fatalf("explorer: %+v", r)
	}
	waitFor(t, "a request of the shj right after the sidebar asked it", func() bool { return len(nt.all("explorer.focus")) == explorers+1 })
	// フォーカスしていないペインの、サイドバーの shj でもない shj は、通さない
	if r := paneDo(t, sock, ctl.PaneRequest{
		Op:     "explorer",
		TermID: first,
		PID:    11,
		ID:     "",
		Cwd:    "",
		Kind:   "",
		Path:   "",
		URL:    "",
		Env:    nil,
		Text:   "",
		Enter:  false,
		N:      0,
	}); !r.OK {
		t.Fatalf("explorer: %+v", r)
	}
	if n := len(nt.all("explorer.focus")); n != explorers+1 {
		t.Errorf("a shj neither focused nor of the sidebar moved the keys: %d -> %d", explorers+1, n)
	}

	// 相手にしていた shj が終わると、サイドバーとリンクは残った shj（そのペインのフォルダ）に替わる。全部終わると消える
	connB.Close()
	waitFor(t, "link to the remaining shj", func() bool { return linkTo() == sockA })
	waitFor(t, "the sidebar turns to the remaining shj", func() bool {
		x := listWS(t, c).find(id)
		return x.Shj != nil && x.Shj.PID == 11 && x.Folder != nil && *x.Folder == repo
	})
	focusPane(t, c, id, second)
	if p := primaryShjOf(t, c, id); p == nil || p.PID != 11 {
		t.Fatalf("the shj of the second pane has ended: %+v", p)
	}
	connA.Close()
	waitFor(t, "no shj for the sidebar", func() bool { return primaryShjOf(t, c, id) == nil })
	waitFor(t, "link removed", func() bool { _, err := os.Lstat(link); return err != nil })
}

// shj が開いたペインは、開いた shj の連携に属する：そこにフォーカスしている間、サイドバーの相手はその shj。
// ペインは、その shj が動いているペインが作ったものとして数え、その shj と一緒に閉じる。
// ファイルツリー・CHANGES へのフォーカスの頼みは、フォーカスしているペインの shj のものだけ通す。
func TestPanesOpenedByShjOfSplitPane(t *testing.T) {
	t.Setenv("HOME", normalizePath(t.TempDir()))
	srv, sock := startFast(t)
	c, nt := termClient(t, sock)
	id, first := createWS(t, c)
	second := createTerm(t, c, map[string]any{"workspaceId": id})
	_, connA := announceShj(t, sock, ctl.PrimaryHello{
		TermID:   first,
		Socket:   "/run/a.sock",
		PID:      11,
		Protocol: 0,
		Root:     "",
	})
	defer connA.Close()
	rB, connB := announceShj(t, sock, ctl.PrimaryHello{
		TermID:   second,
		Socket:   "/run/b.sock",
		PID:      22,
		Protocol: 0,
		Root:     "",
	})
	if !rB.OK {
		t.Fatalf("reply: %+v", rB)
	}
	focusPane(t, c, id, second)

	// ほかのペインの shj の名前では頼めない
	if r := paneDo(t, sock, ctl.PaneRequest{
		Op:     "split",
		TermID: second,
		PID:    11,
		ID:     "",
		Cwd:    "",
		Kind:   "",
		Path:   "",
		URL:    "",
		Env:    nil,
		Text:   "",
		Enter:  false,
		N:      0,
	}); r.OK {
		t.Fatal("the pid of the shj of another pane must be refused")
	}
	r := paneDo(t, sock, ctl.PaneRequest{
		Op:     "split",
		TermID: second,
		PID:    22,
		ID:     "",
		Cwd:    "",
		Kind:   "",
		Path:   "",
		URL:    "",
		Env:    nil,
		Text:   "",
		Enter:  false,
		N:      0,
	})
	if !r.OK || r.ID == "" {
		t.Fatalf("split: %+v", r)
	}
	pane := r.ID
	pt, err := srv.terms.get(pane)
	if err != nil {
		t.Fatal(err)
	}
	if len(pt.ancestors) != 1 || pt.ancestors[0] != (paneOrigin{Pane: second, Server: ""}) {
		t.Errorf("the pane counts as opened by the pane of its shj: %+v", pt.ancestors)
	}
	// ほかの shj からは、そのペインに届かない
	if r := paneDo(t, sock, ctl.PaneRequest{
		Op:     "send",
		TermID: first,
		PID:    11,
		ID:     pane,
		Text:   "x",
		Cwd:    "",
		Kind:   "",
		Path:   "",
		URL:    "",
		Env:    nil,
		Enter:  false,
		N:      0,
	}); r.OK {
		t.Fatal("a pane of another shj must not be reached")
	}

	focusPane(t, c, id, pane)
	if p := primaryShjOf(t, c, id); p == nil || p.PID != 22 || p.Pane != second {
		t.Fatalf("the shj of a pane opened by a shj: %+v", p)
	}

	// shj が開かせた、ターミナルでないペインも同じ：ほかのペインから移っても、開いた shj が相手になる
	png := filepath.Join(t.TempDir(), "a.png")
	write(t, png, "\x89PNG\r\n\x1a\n")
	rx := paneDo(t, sock, ctl.PaneRequest{
		Op:     "open",
		Kind:   "image",
		Path:   png,
		TermID: second,
		PID:    22,
		ID:     "",
		Cwd:    "",
		URL:    "",
		Env:    nil,
		Text:   "",
		Enter:  false,
		N:      0,
	})
	if !rx.OK || rx.ID == "" {
		t.Fatalf("open: %+v", rx)
	}
	focusPane(t, c, id, first)
	if p := primaryShjOf(t, c, id); p == nil || p.PID != 11 {
		t.Fatalf("the shj of the first pane: %+v", p)
	}
	focusPane(t, c, id, rx.ID)
	if p := primaryShjOf(t, c, id); p == nil || p.PID != 22 {
		t.Fatalf("the shj of an image pane opened by a shj: %+v", p)
	}

	count := func(method string) int { return len(nt.all(method)) }
	// フォーカスしているペインの shj ではない shj の頼みは、キーを奪わない（ペインは作るが、出す・隠す知らせは送らない）
	e, ch, sh, hi := count("explorer.focus"), count("changes.focus"), count("pane.show"), count("pane.hide")
	quiet := paneDo(t, sock, ctl.PaneRequest{
		Op:     "split",
		TermID: first,
		PID:    11,
		ID:     "",
		Cwd:    "",
		Kind:   "",
		Path:   "",
		URL:    "",
		Env:    nil,
		Text:   "",
		Enter:  false,
		N:      0,
	})
	if !quiet.OK || quiet.ID == "" {
		t.Fatalf("split by the shj without the focus: %+v", quiet)
	}
	for _, op := range []string{"show", "hide"} {
		if r := paneDo(t, sock, ctl.PaneRequest{
			Op:     op,
			TermID: first,
			PID:    11,
			ID:     quiet.ID,
			Cwd:    "",
			Kind:   "",
			Path:   "",
			URL:    "",
			Env:    nil,
			Text:   "",
			Enter:  false,
			N:      0,
		}); !r.OK {
			t.Fatalf("%s: %+v", op, r)
		}
	}
	for _, op := range []string{"explorer", "changes"} {
		if r := paneDo(t, sock, ctl.PaneRequest{
			Op:     op,
			TermID: first,
			PID:    11,
			ID:     "",
			Cwd:    "",
			Kind:   "",
			Path:   "",
			URL:    "",
			Env:    nil,
			Text:   "",
			Enter:  false,
			N:      0,
		}); !r.OK {
			t.Fatalf("%s: %+v", op, r)
		}
		if r := paneDo(t, sock, ctl.PaneRequest{
			Op:     op,
			TermID: second,
			PID:    22,
			ID:     "",
			Cwd:    "",
			Kind:   "",
			Path:   "",
			URL:    "",
			Env:    nil,
			Text:   "",
			Enter:  false,
			N:      0,
		}); !r.OK {
			t.Fatalf("%s: %+v", op, r)
		}
	}
	waitFor(t, "focus requests of the shj with the focus", func() bool {
		return count("explorer.focus") == e+1 && count("changes.focus") == ch+1
	})
	if count("pane.show") != sh || count("pane.hide") != hi {
		t.Errorf("a shj without the focus moved the keys: pane.show %d -> %d, pane.hide %d -> %d", sh, count("pane.show"), hi, count("pane.hide"))
	}
	// 隠す頼みは、頼んだ shj のペインを知らせる
	if r := paneDo(t, sock, ctl.PaneRequest{
		Op:     "hide",
		TermID: second,
		PID:    22,
		ID:     "",
		Cwd:    "",
		Kind:   "",
		Path:   "",
		URL:    "",
		Env:    nil,
		Text:   "",
		Enter:  false,
		N:      0,
	}); !r.OK {
		t.Fatalf("hide: %+v", r)
	}
	waitFor(t, "pane.hide with the pane of the shj", func() bool {
		for _, m := range nt.all("pane.hide") {
			if strings.Contains(string(*m), `"termId":"`+second+`"`) {
				return true
			}
		}
		return false
	})

	connB.Close()
	waitFor(t, "the pane closes with its shj", func() bool { _, err := srv.terms.get(pane); return err != nil })
	if _, err := srv.terms.get(second); err != nil {
		t.Errorf("the pane of the shj stays: %v", err)
	}
	if got := paneDo(t, sock, ctl.PaneRequest{
		Op:     "split",
		TermID: first,
		PID:    11,
		ID:     "",
		Cwd:    "",
		Kind:   "",
		Path:   "",
		URL:    "",
		Env:    nil,
		Text:   "",
		Enter:  false,
		N:      0,
	}); !got.OK {
		t.Errorf("the other shj still works: %+v", got)
	}
}

// 引き継ぎ（serve の入れ替え）のあとも、ペインごとの連携が残る。
func TestHandoverKeepsShjOfEveryPane(t *testing.T) {
	t.Setenv("HOME", normalizePath(t.TempDir()))
	_, sock := startFast(t)
	c, _ := termClient(t, sock)
	wsID, first := createWS(t, c)
	second := createTerm(t, c, map[string]any{"workspaceId": wsID})
	dir := filepath.Dir(sock)
	sockA, sockB := filepath.Join(dir, "11.sock"), filepath.Join(dir, "22.sock")
	rB, connB := announceShj(t, sock, ctl.PrimaryHello{
		TermID:   second,
		Socket:   sockB,
		PID:      22,
		Protocol: 0,
		Root:     "",
	})
	rA, connA := announceShj(t, sock, ctl.PrimaryHello{
		TermID:   first,
		Socket:   sockA,
		PID:      11,
		Protocol: 0,
		Root:     "",
	})
	if !rA.OK || !rB.OK {
		t.Fatalf("replies: %+v %+v", rA, rB)
	}
	sendFile(t, connA, ctl.PrimaryFile{
		File:       "/x/a.txt",
		Diff:       nil,
		Restricted: false,
		Git:        nil,
	})
	sendFile(t, connB, ctl.PrimaryFile{
		File:       "/x/b.txt",
		Diff:       nil,
		Restricted: false,
		Git:        nil,
	})
	waitFor(t, "file a", func() bool { p := primaryShjOf(t, c, wsID); return p != nil && p.File == "/x/a.txt" })
	focusPane(t, c, wsID, second)
	waitFor(t, "file b", func() bool { p := primaryShjOf(t, c, wsID); return p != nil && p.File == "/x/b.txt" })
	link := ctl.GUILinkPath(dir, wsID)
	if to, _ := os.Readlink(link); to != sockB {
		t.Fatalf("link before the handover: %q", to)
	}

	handOver(t, c, sock)
	c2, _ := termClient(t, sock)
	if p := primaryShjOf(t, c2, wsID); p == nil || p.PID != 22 || p.Pane != second || p.File != "/x/b.txt" {
		t.Fatalf("the shj of the focused pane after the handover: %+v", p)
	}
	if to, _ := os.Readlink(link); to != sockB {
		t.Fatalf("link after the handover: %q", to)
	}
	// どちらの接続も、新しい serve が読む
	sendFile(t, connB, ctl.PrimaryFile{
		File:       "/x/b2.txt",
		Diff:       nil,
		Restricted: false,
		Git:        nil,
	})
	waitFor(t, "file b2 through the new serve", func() bool { p := primaryShjOf(t, c2, wsID); return p != nil && p.File == "/x/b2.txt" })
	sendFile(t, connA, ctl.PrimaryFile{
		File:       "/x/a2.txt",
		Diff:       nil,
		Restricted: false,
		Git:        nil,
	})
	focusPane(t, c2, wsID, first)
	waitFor(t, "file a2 through the new serve", func() bool {
		p := primaryShjOf(t, c2, wsID)
		return p != nil && p.PID == 11 && p.Pane == first && p.File == "/x/a2.txt"
	})
	// ペインごとに 1 つだけのまま
	if r, _ := announceShj(t, sock, ctl.PrimaryHello{
		TermID:   second,
		Socket:   "/run/c.sock",
		PID:      33,
		Protocol: 0,
		Root:     "",
	}); r.OK {
		t.Fatal("a second shj in the same pane must be refused")
	}
	connA.Close()
	waitFor(t, "the sidebar turns to the shj of the second pane", func() bool { p := primaryShjOf(t, c2, wsID); return p != nil && p.PID == 22 })
	focusPane(t, c2, wsID, second)
	if p := primaryShjOf(t, c2, wsID); p == nil || p.PID != 22 {
		t.Fatalf("the shj of the second pane stays: %+v", p)
	}
	connB.Close()
	waitFor(t, "the shj of the second pane gone", func() bool { return primaryShjOf(t, c2, wsID) == nil })
}

// 引き継ぎのあとも、shj のいないペインにフォーカスしている間のサイドバーの相手は、最後に相手にした shj のまま（#578）。
// いちばん前に名乗った shj に戻らない。
func TestHandoverKeepsShjOfSidebar(t *testing.T) {
	t.Setenv("HOME", normalizePath(t.TempDir()))
	_, sock := startFast(t)
	c, _ := termClient(t, sock)
	wsID, first := createWS(t, c)
	second := createTerm(t, c, map[string]any{"workspaceId": wsID})
	plain := createTerm(t, c, map[string]any{"workspaceId": wsID})
	dir := filepath.Dir(sock)
	_, connA := announceShj(t, sock, ctl.PrimaryHello{
		TermID:   first,
		Socket:   filepath.Join(dir, "11.sock"),
		PID:      11,
		Protocol: 0,
		Root:     "",
	})
	defer connA.Close()
	_, connB := announceShj(t, sock, ctl.PrimaryHello{
		TermID:   second,
		Socket:   filepath.Join(dir, "22.sock"),
		PID:      22,
		Protocol: 0,
		Root:     "",
	})
	defer connB.Close()
	focusPane(t, c, wsID, second)
	focusPane(t, c, wsID, plain)
	if p := primaryShjOf(t, c, wsID); p == nil || p.PID != 22 {
		t.Fatalf("before the handover: %+v", p)
	}
	handOver(t, c, sock)
	c2, _ := termClient(t, sock)
	if p := primaryShjOf(t, c2, wsID); p == nil || p.PID != 22 || p.Pane != second {
		t.Fatalf("after the handover: %+v", p)
	}
}

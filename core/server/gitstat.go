package server

// git の印（git.status / git.changed）と、tree.list の git / gitChildren / "!"。
// 印は、サイドバーが相手にしている shj が知らせる git status（ctl.PrimaryFile.Git。shj の core/explorer.go の
// loadGitStatus）から作る。kisui は自分では git を動かさない（フォルダの設定のコマンドを、shj の信頼の確かめの外で動かさないため）。
// 印の文字は設計書の表に合わせる：M 変更、A 追加、D 削除、R 名前変更、? 追跡していない、U 衝突、! .gitignore で無視。

import (
	"maps"
	"path"
	"path/filepath"
	"strings"
	"sync"

	"github.com/mm1995tk/kisui-terminal/core/ctl"
)

// gitState は、shj が知らせた git status から作ったワークスペースの印（gitFromShj）。作ったあとは書き換えない。
type gitState struct {
	// root は、この結果を取ったフォルダ。フォルダはフォーカスしているペインで替わる（#550）ので、替わっていたら取り直す
	root    string
	branch  string
	marks   map[string]string // ルートからの相対パス -> 文字（無視されたものは入れない）
	dirs    map[string]bool   // 印のあるものの親フォルダ（ルートは除く）
	ignored map[string]bool   // 無視されたパス。フォルダは中身ぜんぶを表す
	rev     int64
}

// isIgnored は p か、その親のどれかが無視されているか。ignored["."] は、ワークスペースのフォルダそのもの（か、その親）が
// 無視されていること。
func (g *gitState) isIgnored(p string) bool {
	for ; p != "." && p != ""; p = path.Dir(p) {
		if g.ignored[p] {
			return true
		}
	}
	return g.ignored["."]
}

type gitCache struct {
	m  *treeManager
	mu sync.Mutex
	// run は 1 つのワークスペースの更新を 1 つずつにする（通知の順を保つ）。
	run sync.Mutex
	by  map[string]*gitState
}

func newGitCache(m *treeManager) *gitCache {
	return &gitCache{
		m:   m,
		by:  map[string]*gitState{},
		mu:  sync.Mutex{},
		run: sync.Mutex{},
	}
}

// state は id の最新の印。まだ無ければ作る。git の印を取らないワークスペース（tracksGit）なら nil。
func (c *gitCache) state(id, root string) *gitState {
	c.mu.Lock()
	g := c.by[id]
	c.mu.Unlock()
	if g != nil && g.root == root {
		return g
	}
	return c.refresh(id, root)
}

// refresh は、shj が知らせた git status から印を作り直し、前回との差を git.changed で送る。
func (c *gitCache) refresh(id, root string) *gitState {
	c.run.Lock()
	defer c.run.Unlock()
	// git の印を取らないのは kind が "cwd" のワークスペース（~ や / のフォルダ）。
	if !c.m.srv.ws.tracksGit(id) {
		c.mu.Lock()
		delete(c.by, id)
		c.mu.Unlock()
		return nil
	}
	next := gitFromShj(root, c.m.srv.ws.facingGit(id))
	c.mu.Lock()
	prev := c.by[id]
	if prev != nil && prev.root != root {
		// フォルダが替わった。前のフォルダの印との差は知らせない（Window は workspace.changed でフォルダが替わったのを知り、
		// git.status で取り直す）
		prev = nil
		delete(c.by, id)
	}
	c.mu.Unlock()
	next.root = root
	if prev != nil && sameGit(prev, next) {
		return prev
	}
	next.rev = c.m.gitRev.Add(1)
	c.mu.Lock()
	c.by[id] = next
	c.mu.Unlock()
	if prev == nil {
		return next
	}
	p := map[string]any{"workspaceId": id, "rev": next.rev}
	if prev.branch != next.branch {
		p["branch"] = next.branch
	}
	if d := marksDiff(prev.marks, next.marks); len(d) > 0 {
		p["marks"] = d
	}
	c.m.srv.notifyOwner("git.changed", p)
	// 無視の変化は tree.list の "!" に出る。見ているフォルダを取り直させる。
	if !maps.Equal(prev.ignored, next.ignored) {
		c.m.w.invalidate(id)
	}
	return next
}

func (c *gitCache) refreshAsync(id, root string) {
	c.m.srv.wg.Go(func() { c.refresh(id, root) })
}

func sameGit(a, b *gitState) bool {
	return a.branch == b.branch && maps.Equal(a.marks, b.marks) && maps.Equal(a.ignored, b.ignored)
}

// marksDiff は変わった分。消えた印は nil。
func marksDiff(prev, next map[string]string) map[string]any {
	d := map[string]any{}
	for k, v := range next {
		if prev[k] != v {
			d[k] = v
		}
	}
	for k := range prev {
		if _, ok := next[k]; !ok {
			d[k] = nil
		}
	}
	return d
}

// scan は取ったことのあるワークスペースの git の印を取り直す。消えたワークスペースは捨てる。
func (c *gitCache) scan() {
	c.mu.Lock()
	ids := make([]string, 0, len(c.by))
	for id := range c.by {
		ids = append(ids, id)
	}
	c.mu.Unlock()
	for _, id := range ids {
		root, ok := c.m.srv.ws.rootOf(id)
		if !ok {
			c.mu.Lock()
			delete(c.by, id)
			c.mu.Unlock()
			continue
		}
		c.refresh(id, root)
	}
}

func (c *gitCache) status(id, root string) (any, error) {
	g := c.refresh(id, root)
	out := map[string]any{"branch": "", "marks": map[string]string{}, "rev": c.m.gitRev.Load()}
	if g == nil {
		return out, nil
	}
	out["branch"], out["marks"], out["rev"] = g.branch, g.marks, g.rev
	return out, nil
}

// gitFromShj は、shj が知らせた git status（絶対パス）を root からの印にする。root の外のパスは捨てる。shj がいない・
// まだ知らせていない・git のリポジトリの外なら、印の無い状態（nil にはしない。あとで届いた印や、印が消えたことを、
// 前との差として git.changed で送るため）。
func gitFromShj(root string, pg *ctl.PrimaryGit) *gitState {
	if pg == nil {
		pg = &ctl.PrimaryGit{Status: nil, Ignored: nil}
	}
	roots := []string{root}
	if r, err := filepath.EvalSymlinks(root); err == nil && r != root {
		roots = append(roots, r)
	}
	g := &gitState{
		marks:   map[string]string{},
		dirs:    map[string]bool{},
		ignored: map[string]bool{},
		branch:  gitBranch(root),
		root:    "",
		rev:     0,
	}
	under := func(p string) (string, bool) {
		for _, top := range roots {
			r, err := filepath.Rel(top, p)
			if err == nil && r != "." && r != ".." && !strings.HasPrefix(r, ".."+string(filepath.Separator)) {
				return filepath.ToSlash(r), true
			}
		}
		return "", false
	}
	// shj は開いたフォルダの書き方のままのパスを送る。ルートと書き方が違う（シンボリックリンクを通る）ときは、
	// 親のフォルダの実体で比べ直す（フォルダごとに 1 回）
	resolved := map[string]string{}
	rel := func(p string) (string, bool) {
		if !filepath.IsAbs(p) {
			return "", false
		}
		p = filepath.Clean(p)
		if r, ok := under(p); ok {
			return r, true
		}
		dir := filepath.Dir(p)
		d, ok := resolved[dir]
		if !ok {
			d = realDir(dir)
			resolved[dir] = d
		}
		if d == "" {
			return "", false
		}
		return under(filepath.Join(d, filepath.Base(p)))
	}
	for p, xy := range pg.Status {
		r, ok := rel(p)
		if !ok || len(xy) != 2 {
			continue
		}
		g.marks[r] = gitLetter(xy)
		for d := path.Dir(r); d != "." && d != "/"; d = path.Dir(d) {
			g.dirs[d] = true
		}
	}
	// ルートそのもの、またはその親が無視されている（無視されたフォルダの中をワークスペースにした）なら、中は全部無視
	covers := func(p string) bool {
		for _, top := range roots {
			if top == p || strings.HasPrefix(top, p+string(filepath.Separator)) {
				return true
			}
		}
		return false
	}
	for _, p := range pg.Ignored {
		if r, ok := rel(p); ok {
			g.ignored[r] = true
		} else if filepath.IsAbs(p) {
			p = filepath.Clean(p)
			if covers(p) || covers(filepath.Join(realDir(filepath.Dir(p)), filepath.Base(p))) {
				g.ignored["."] = true
			}
		}
	}
	return g
}

// realDir は dir の実体。消えたフォルダ（中のファイルを消した）は、残っているいちばん近い親の実体に、残りをつなげる。
// どの親も読めなければ ""。
func realDir(dir string) string {
	rest := ""
	for d := dir; ; d = filepath.Dir(d) {
		if r, err := filepath.EvalSymlinks(d); err == nil {
			return filepath.Join(r, rest)
		}
		if filepath.Dir(d) == d {
			return ""
		}
		rest = filepath.Join(filepath.Base(d), rest)
	}
}

// gitLetter は git status --porcelain の 2 文字から印を決める。
func gitLetter(xy string) string {
	switch {
	case xy == "??":
		return "?"
	case xy[0] == 'U' || xy[1] == 'U' || xy == "AA" || xy == "DD":
		return "U"
	case xy[0] == 'A':
		return "A"
	case xy[0] == 'D' || xy[1] == 'D':
		return "D"
	case xy[0] == 'R' || xy[0] == 'C':
		return "R"
	}
	return "M"
}

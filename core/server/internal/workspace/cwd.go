package workspace

// ワークスペースのルート探しと、シェルの cwd の取得。設計は docs/design/gui-protocol.md の「ワークスペース」。

import (
	"bufio"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

// findRoot は cwd から親へたどってワークスペースのルートを決める。
// `.git`（フォルダでもファイルでもよい）か `.shijimi-editor/` がある最初のフォルダがルート。
// 無ければ cwd そのもの（kind "cwd"）。cwd が home か / そのものなら、目印は探さず cwd そのもの（kind "cwd"）。
// たどる途中で home や / に着いても、そこはルートにしない（home に .git があっても、~/memo のルートは ~ にならない）。
// ok == false になるのは、cwd が絶対パスでないときだけ。
func findRoot(cwd, home string) (root, kind string, ok bool) {
	cwd = filepath.Clean(cwd)
	if !filepath.IsAbs(cwd) {
		return "", "", false
	}
	if isHomeOrSlash(cwd, home) {
		return cwd, "cwd", true
	}
	for d := cwd; !isHomeOrSlash(d, home); d = filepath.Dir(d) {
		if _, err := os.Lstat(filepath.Join(d, ".git")); err == nil {
			return d, "git", true
		}
		if fi, err := os.Stat(filepath.Join(d, ".shijimi-editor")); err == nil && fi.IsDir() {
			return d, "shijimi", true
		}
	}
	return cwd, "cwd", true
}

func isHomeOrSlash(p, home string) bool {
	return p == "/" || (home != "" && p == home)
}

// NormalizePath はシンボリックリンクをたどった絶対パスにする。できなければ Clean しただけ。
func NormalizePath(p string) string {
	p = filepath.Clean(p)
	if r, err := filepath.EvalSymlinks(p); err == nil {
		return r
	}
	return p
}

// shortSHALen は帯に出す short sha の長さ。
const shortSHALen = 7

// gitHead は root の .git から、今のブランチ名と HEAD のコミット（先頭 shortSHALen 文字）を読む（git は呼ばない）。
// detached HEAD なら branch は ""。コミットがまだ無いブランチなど、sha が分からないときは ""。
// ok は .git が読めたか。
func gitHead(root string) (branch, sha string, ok bool) {
	dot := filepath.Join(root, ".git")
	gitDir := dot
	if fi, err := os.Stat(dot); err != nil {
		return "", "", false
	} else if !fi.IsDir() {
		// git worktree / submodule: "gitdir: <path>"
		s, ok := readGitFile(dot)
		if !ok {
			return "", "", false
		}
		rest, found := strings.CutPrefix(s, "gitdir:")
		if !found {
			return "", "", false
		}
		gitDir = strings.TrimSpace(rest)
		if !filepath.IsAbs(gitDir) {
			gitDir = filepath.Join(root, gitDir)
		}
	}
	s, ok := readGitFile(filepath.Join(gitDir, "HEAD"))
	if !ok {
		return "", "", false
	}
	ref, symbolic := strings.CutPrefix(s, "ref:")
	if !symbolic {
		return "", shortSHA(s), true
	}
	ref = strings.TrimSpace(ref)
	if !validRef(ref) {
		return "", "", false
	}
	branch = strings.TrimPrefix(ref, "refs/heads/")
	return branch, shortSHA(readRef(gitDir, ref)), true
}

// gitFileMax は、.git の中の 1 行だけのファイル（HEAD・commondir・ref）と、ファイルの .git の大きさの上限。
// 中身はパスか ref の名前かコミットなので、パスの長さの上限（4096）が入ればよい。
const gitFileMax = 8 << 10

// readGitFile は、.git の中の 1 行だけのファイルを、前後の空白を除いて返す。普通のファイルでないか、gitFileMax を超えれば ok は false。
func readGitFile(p string) (s string, ok bool) {
	f, err := openRegular(p, gitFileMax)
	if err != nil {
		return "", false
	}
	defer f.Close()
	// 読む間に大きくなっても、上限を超えては読まない
	b, err := io.ReadAll(io.LimitReader(f, gitFileMax+1))
	if err != nil || len(b) > gitFileMax {
		return "", false
	}
	return strings.TrimSpace(string(b)), true
}

// validRef は、HEAD に書かれた ref を、.git の中のファイルの名前として使ってよいか。
// git の ref は refs/ で始まり、".." と制御文字を含まない（git check-ref-format）。
func validRef(ref string) bool {
	return strings.HasPrefix(ref, "refs/") && !strings.Contains(ref, "..") &&
		!strings.ContainsFunc(ref, func(r rune) bool { return r < 0x20 || r == 0x7f })
}

// readRef は ref（refs/heads/main など）が指すコミットを読む。ref のファイル、無ければ packed-refs。
// worktree では ref と packed-refs は gitDir ではなく共通の .git（commondir）にある。分からなければ ""。
func readRef(gitDir, ref string) string {
	dirs := []string{gitDir}
	if c, ok := readGitFile(filepath.Join(gitDir, "commondir")); ok {
		if !filepath.IsAbs(c) {
			c = filepath.Join(gitDir, c)
		}
		dirs = append(dirs, c)
	}
	for _, d := range dirs {
		if s, ok := readGitFile(filepath.Join(d, filepath.FromSlash(ref))); ok && s != "" {
			return s
		}
	}
	for _, d := range dirs {
		if sha := packedRef(filepath.Join(d, "packed-refs"), ref); sha != "" {
			return sha
		}
	}
	return ""
}

// packedRefsMax は packedRefsCache に取っておく結果の数の上限。
const packedRefsMax = 64

// packedRefsFileMax は、読む packed-refs の大きさの上限。1 行は 60 バイトほどなので、100 万個ほどの ref が入る。
const packedRefsFileMax = 64 << 20

// packedRefsCache は packed-refs から ref を探した結果を、ファイルの mtime・大きさ・ファイル（inode）が変わるまで取っておく。git は packed-refs を lock ファイルからの rename で書き換えるので、inode も見れば、mtime が粗いファイルシステムで同じ時刻に 2 回書き換えられても読み直せる。
// 閉じたワークスペースの分が溜まり続けないよう、packedRefsMax 件を超えたら捨てて読み直す。
// buildWorkspaces は 1 秒ごとに呼ばれ、packed-refs は大きいことがあるため。
var packedRefsCache struct {
	sync.Mutex
	by map[packedKey]packedSHA
}

type packedKey struct{ file, ref string }

type packedSHA struct {
	info os.FileInfo
	sha  string // 無ければ ""
}

// packedRef は packed-refs の file から ref のコミットを探す。無ければ ""。
func packedRef(file, ref string) string {
	fi, err := os.Stat(file)
	if err != nil {
		return ""
	}
	packedRefsCache.Lock()
	defer packedRefsCache.Unlock()
	key := packedKey{file, ref}
	if c, ok := packedRefsCache.by[key]; ok && os.SameFile(c.info, fi) && c.info.ModTime().Equal(fi.ModTime()) && c.info.Size() == fi.Size() {
		return c.sha
	}
	sha, err := scanPackedRefs(file, ref)
	// 長すぎる行は packed-refs の形ではない。読み直しても同じなので、「無い」として取っておく
	if err != nil && !errors.Is(err, bufio.ErrTooLong) {
		return ""
	}
	if packedRefsCache.by == nil || len(packedRefsCache.by) >= packedRefsMax {
		packedRefsCache.by = map[packedKey]packedSHA{}
	}
	packedRefsCache.by[key] = packedSHA{fi, sha}
	return sha
}

// scanPackedRefs は packed-refs の file を 1 行ずつ読み、ref のコミットを探す。無ければ ""。
func scanPackedRefs(file, ref string) (string, error) {
	f, err := openRegular(file, packedRefsFileMax)
	if err != nil {
		return "", err
	}
	defer f.Close()
	sc := bufio.NewScanner(io.LimitReader(f, packedRefsFileMax))
	for sc.Scan() {
		// "<sha> <ref>"。"#" 始まり（ヘッダ）と "^" 始まり（タグの指す先）は読まない。
		sha, name, ok := strings.Cut(strings.TrimSpace(sc.Text()), " ")
		if ok && name == ref && !strings.HasPrefix(sha, "#") && !strings.HasPrefix(sha, "^") {
			return sha, nil
		}
	}
	return "", sc.Err()
}

func shortSHA(s string) string {
	if len(s) > shortSHALen {
		return s[:shortSHALen]
	}
	return s
}

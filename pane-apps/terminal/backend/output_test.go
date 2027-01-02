package backend_test

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/mm1995tk/kisui-terminal/app/core/apphost"
	"github.com/mm1995tk/kisui-terminal/pane-apps/terminal/backend/emulator"
)

// 流量の決まり（docs/design/gui-protocol.md の「ターミナル」）。
const (
	ackWindow = 256 << 10 // ack 済みの seq から先へ送る量
	chunkSize = 32 << 10  // term.output 1 通の最大
)

// 本物のシェルを PTY で動かし、入力・出力・流量・term.attach を確かめる。Window とペインの表の役は host_test.go。

func TestInputOutputExitTitle(t *testing.T) {
	h := newHost(t)
	h.start(t, "t1")
	h.typeIn(t, "t1", "printf 'hi-%s\\033]0;mytitle\\007' there; exit 3\n")
	waitFor(t, "exit", func() bool { return h.exited("t1") })
	if out := h.output("t1"); !strings.Contains(out, "hi-there") {
		t.Errorf("output: %q", out)
	}
	h.mu.Lock()
	code, title := h.exits["t1"]["code"], h.title["t1"]
	h.mu.Unlock()
	if code != 3 {
		t.Errorf("exit code %v", code)
	}
	if title != "mytitle" {
		t.Errorf("title %q", title)
	}
	if _, err := h.request("term.input", map[string]any{"termId": "t1", "data": "eA=="}); !isCode(err, apphost.CodeNotFound) {
		t.Errorf("input after exit: %v", err)
	}
}

func TestResize(t *testing.T) {
	h := newHost(t)
	h.start(t, "t1")
	if _, err := h.request("term.resize", map[string]any{"termId": "t1", "cols": 100, "rows": 30}); err != nil {
		t.Fatal(err)
	}
	h.typeIn(t, "t1", "stty size; exit\n")
	waitFor(t, "exit", func() bool { return h.exited("t1") })
	if out := h.output("t1"); !strings.Contains(out, "30 100") {
		t.Errorf("stty: %q", out)
	}
}

// ペインを閉じると、シェルに SIGHUP が届いて終わる。
func TestDiscardHangsUpShell(t *testing.T) {
	h := newHost(t)
	tm := h.start(t, "t1")
	pid := tm.State().PID
	tm.Discard()
	waitFor(t, "shell gone", func() bool { return syscall.Kill(pid, 0) != nil })
	if tm.State().Alive {
		t.Error("the closed terminal is alive")
	}
}

// ack が無いと 256 KiB で送るのが止まり、その間も溜まる。attach は、溜まった出力ではなく画面の状態の書き出しを返す。
func TestFlowControlAndAttach(t *testing.T) {
	h := newHost(t)
	h.start(t, "t1")
	// 600 KiB 出して止まる（リングには収まる量）。
	h.typeIn(t, "t1", "head -c 614400 /dev/zero | tr '\\0' 'a'; printf END\n")
	waitFor(t, "first window", func() bool { _, last := h.sent("t1"); return last > ackWindow-chunkSize })
	time.Sleep(300 * time.Millisecond)
	if _, last := h.sent("t1"); last > ackWindow {
		t.Fatalf("sent %d before ack, want at most %d", last, ackWindow)
	}

	// attach は、溜めた出力の長さによらず、画面の状態（見えている画面 + scrollback）の書き出しを返す。
	var a snapshot
	waitFor(t, "buffer full", func() bool {
		a = h.attach(t, "t1")
		return a.seq >= 614400 && bytes.Contains(a.screen, []byte("END"))
	})
	if !bytes.HasPrefix(a.screen, []byte("\x1bc")) {
		t.Errorf("snapshot does not start from a reset: %d bytes", len(a.screen))
	}
	if len(a.screen) >= 614400 { // scrollback 5000 行 × 80 桁までに収まる
		t.Errorf("snapshot is %d bytes; it should be the screen and 5000 lines of scrollback, not the output", len(a.screen))
	}
	if a.cols != 80 || a.rows != 24 {
		t.Errorf("size = %dx%d", a.cols, a.rows)
	}

	// attach したあとは、そこから先が流れる。
	h.typeIn(t, "t1", "printf 'AF%s' TER\n")
	waitFor(t, "after attach", func() bool { return strings.Contains(h.output("t1"), "AFTER") })
}

// 範囲の中なら ack の度に続きが送られる。
func TestAckResumes(t *testing.T) {
	h := newHost(t)
	h.start(t, "t1")
	const total = 600 << 10
	// 終わりの印 DONE は printf の書式で組み立てる。打ち込んだ行のエコーに DONE がそのまま出ると、
	// 出力が届き切る前に待ちを抜けてしまう。
	h.typeIn(t, "t1", "head -c 614400 /dev/zero | tr '\\0' 'b'; printf 'DO%s' NE\n")
	h.ackUntil(t, "t1", "DONE")
	if n := strings.Count(h.output("t1"), "b"); n < total || n > total+8 { // 打ち込んだ行のエコーにも b がある
		t.Errorf("got %d b", n)
	}
	if n, last := h.sent("t1"); last != int64(n) {
		t.Errorf("seq %d, bytes %d", last, n)
	}
}

// リングが溢れたあとも、ack すれば続きが流れる（捨てられた分は seq が飛ぶ）。
func TestResumesAfterOverflow(t *testing.T) {
	h := newHostAck(t, time.Millisecond) // ack を待たずに溢れさせる
	h.start(t, "t1")
	h.typeIn(t, "t1", "head -c 2097152 /dev/zero | tr '\\0' 'a'; printf END\n")
	waitFor(t, "first window", func() bool { _, last := h.sent("t1"); return last > ackWindow-chunkSize })
	var a snapshot
	waitFor(t, "overflow", func() bool { a = h.attach(t, "t1"); return a.seq >= 2<<20 })
	// attach は末尾まで進めてしまうので、溢れを作り直す: もう 2 MiB 出して ack 無しで待つ。
	// FIN は printf の書式で組み立てる。打ち込んだ行のエコー（printf FIN\r\n）に当たって、待たずに抜けないように。
	h.typeIn(t, "t1", "head -c 2097152 /dev/zero | tr '\\0' 'c'; printf 'FI%s' N\n")
	waitFor(t, "window", func() bool { _, last := h.sent("t1"); return last > a.seq })
	time.Sleep(300 * time.Millisecond)
	h.ackUntil(t, "t1", "FIN")
}

// リングが溢れても、ack が無ければ 256 KiB より先は送らない（送り続けると GUI に溜まり、打ったキーや ping の返事が遅れる）。
// ack すれば、残っている先頭から（seq が飛んで）また 256 KiB だけ届き、GUI は欠けを知って取り直せる。
func TestFlowControlSurvivesOverflow(t *testing.T) {
	h := newHost(t)
	h.start(t, "t1")
	done := filepath.Join(t.TempDir(), "done")
	h.typeIn(t, "t1", "head -c 16777216 /dev/zero; : > '"+done+"'\n")
	waitFor(t, "all output read", func() bool { _, err := os.Stat(done); return err == nil })
	time.Sleep(100 * time.Millisecond)
	n, last := h.sent("t1")
	if last > ackWindow || last <= ackWindow-chunkSize || int64(n) != last {
		t.Fatalf("sent %d bytes up to %d without ack, want about %d", n, last, ackWindow)
	}

	h.ack("t1", last)
	first := n
	waitFor(t, "output after the gap", func() bool { n, _ := h.sent("t1"); return n-first > ackWindow-chunkSize })
	time.Sleep(100 * time.Millisecond)
	if n, last = h.sent("t1"); n-first > ackWindow || last <= int64(n) {
		t.Errorf("sent %d bytes up to %d after one ack, want about %d bytes more and a gap", n, last, ackWindow)
	}
}

// queries は端末への問い合わせ（DA1・DA2・DECRQM・kitty キーボード・XTVERSION）を出す printf の引数。
const queries = `\033[c\033[>c\033[?2026$p\033[?2027$p\033[?u\033[>q`

// checkSnapshotAsksNothing は、書き出しを新しい端末に書いても返事が出ない（問い合わせが入っていない）ことと、
// 書いた先の端末をもう一度書き出すと同じバイト列になること（状態が書き出しに全部入っている）を確かめる。
// 返事を出すのは GUI の coneko-term なので、これが GUI でシェルに謎の文字が届かない根拠になる。
func checkSnapshotAsksNothing(t *testing.T, a snapshot) {
	t.Helper()
	em, err := emulator.New(a.rows, a.cols)
	if err != nil {
		t.Fatal(err)
	}
	defer em.Close()
	dropped, err := em.Write(a.screen)
	if err != nil {
		t.Fatal(err)
	}
	if dropped != 0 {
		t.Errorf("writing the snapshot made the terminal reply (%d bytes): it contains a query", dropped)
	}
	again, err := em.Serialize(5000)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(again, a.screen) {
		t.Errorf("snapshot does not reproduce itself: %d bytes vs %d", len(a.screen), len(again))
	}
}

// TUI のように、起動時に問い合わせを出して、代替画面・マウス・kitty キーボードを使うプログラムが動いているとき、
// つなぎ直し（term.attach）の書き出しに問い合わせは入らず、画面とモードは入る。
func TestAttachSnapshotHasNoQueriesAndKeepsModes(t *testing.T) {
	h := newHost(t)
	h.start(t, "t1")
	h.typeIn(t, "t1", `printf '`+queries+`\033[?1049h\033[?1000h\033[?1006h\033[?2004h\033[?1h\033[>1u\033[2J\033[HTUI-TOP\033[3;1HTUI-ROW3'; echo; echo MA""RK`+"\n")
	waitFor(t, "output", func() bool { return strings.Contains(h.output("t1"), "MARK\r\n") })
	a := h.attach(t, "t1")
	for _, want := range []string{"TUI-TOP", "TUI-ROW3", "\x1b[?1000h", "\x1b[?1006h", "\x1b[?2004h", "\x1b[?1h"} {
		if !bytes.Contains(a.screen, []byte(want)) {
			t.Errorf("snapshot lacks %q", want)
		}
	}
	checkSnapshotAsksNothing(t, a)
	// 過去のバイト列は流し直さない（問い合わせの文字列が、書き出しのどこにも無い）
	for _, q := range []string{"\x1b[c", "\x1b[>c", "\x1b[?u", "\x1b[>q"} {
		if bytes.Contains(a.screen, []byte(q)) {
			t.Errorf("snapshot contains the query %q", q)
		}
	}
}

// 出力が溢れて欠けたあとの取り直し（ack が無いまま ring を超える）でも、書き出しに問い合わせは入らない。
// ring には先頭の問い合わせがもう残っていないが、画面の状態は ring によらない。
func TestAttachAfterOverflowHasNoQueries(t *testing.T) {
	h := newHost(t)
	h.start(t, "t1")
	h.typeIn(t, "t1", `printf '`+queries+`\033[?1049h\033[?1000h'; head -c 2097152 /dev/zero | tr '\0' 'a'; printf '`+queries+`\r\nEN%s' D`+"\n")
	var a snapshot
	waitFor(t, "END in the snapshot", func() bool {
		a = h.attach(t, "t1")
		return a.seq >= 2<<20 && bytes.Contains(a.screen, []byte("END"))
	})
	checkSnapshotAsksNothing(t, a)
}

// 書き出しの seq と、そのあとの term.output が、抜けも重なりもなくつながる。
func TestAttachSeqJoinsOutput(t *testing.T) {
	h := newHost(t)
	h.start(t, "t1")
	h.typeIn(t, "t1", "printf 'BEF%s\\n' ORE\n")
	waitFor(t, "before", func() bool { return strings.Contains(h.output("t1"), "BEFORE\r\n") })
	a := h.attach(t, "t1")
	if !bytes.Contains(a.screen, []byte("BEFORE")) {
		t.Fatalf("snapshot lacks BEFORE")
	}
	h.typeIn(t, "t1", "printf 'AF%s\\n' TER\n")
	waitFor(t, "after", func() bool { return strings.Contains(h.output("t1"), "AFTER\r\n") })
	// 届いた出力は、先頭からの全部で、attach の seq をまたいでも抜けも重なりも無い
	n, last := h.sent("t1")
	if int64(n) != last || last <= a.seq {
		t.Errorf("%d bytes up to seq %d, attached at %d", n, last, a.seq)
	}
}

// 引き継いだあとの term.attach は、引き継ぐ前と同じ画面（画面・scrollback・モード）と seq を返す。
func TestHandoverKeepsScreen(t *testing.T) {
	h := newHost(t)
	tm := h.start(t, "t1")
	h.typeIn(t, "t1", `i=0; while [ $i -lt 60 ]; do echo "scroll-$i"; i=$((i+1)); done; printf '\033[?1000h\033[?1006h\033[?2004h\033[?1h\033[>1u\033]0;the-title\007\033[31mRED\033[0m'; echo; echo MA""RK`+"\n")
	waitFor(t, "output", func() bool { return strings.Contains(h.output("t1"), "MARK\r\n") })
	// プロンプトまで出し切って、出力が止まってから取る
	a := h.attach(t, "t1")
	for prev := int64(-1); a.seq != prev; a = h.attach(t, "t1") {
		prev = a.seq
		time.Sleep(150 * time.Millisecond)
	}

	next := newHost(t)
	// 止めたままだと、終わったシェルを刈り取れない。終わりに読みを戻す
	if err := tm.Handover.Freeze(func(release func()) { t.Cleanup(release) }); err != nil {
		t.Fatal(err)
	}
	st := tm.Handover.Collect()
	st.PTY = dup(t, st.PTY) // 次の serve は、受け取った PTY を自分のものとして持つ
	x := next.adopt(t, "t1", st)

	b := next.attach(t, "t1")
	if a.seq != b.seq || a.cols != b.cols || a.rows != b.rows {
		t.Fatalf("attach before %d %dx%d, after %d %dx%d", a.seq, a.cols, a.rows, b.seq, b.cols, b.rows)
	}
	if !bytes.Equal(a.screen, b.screen) {
		t.Fatalf("the screen changed across the handover:\nbefore %q\nafter  %q", a.screen, b.screen)
	}
	for _, want := range []string{"scroll-0", "RED", "\x1b[?1000h", "\x1b[?2004h"} {
		if !bytes.Contains(b.screen, []byte(want)) {
			t.Errorf("snapshot lacks %q", want)
		}
	}
	if title := x.State().Title; title != "the-title" {
		t.Errorf("title after handover: %q", title)
	}
}

// dup は f を複製する（f.Fd() は、f を blocking にして読みを止められなくするので使わない）。
func dup(t *testing.T, f *os.File) *os.File {
	t.Helper()
	rc, err := f.SyscallConn()
	if err != nil {
		t.Fatal(err)
	}
	var n int
	var failed error
	if err := rc.Control(func(fd uintptr) { n, failed = syscall.Dup(int(fd)) }); err != nil || failed != nil {
		t.Fatal(err, failed)
	}
	return os.NewFile(uintptr(n), f.Name())
}

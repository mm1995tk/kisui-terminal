package server

// 動いている App 1 つの、こちらの端の読み書き（apps.go）。
//
//   - Window → App：app.send のメッセージを queue に積み、writeLoop が順に書く。App が遅くても、app.send は待たない。
//   - App → Window：readLoop が読み、1 回に読めた行をまとめて app.message で送る。Window が app.ack で返した seq から
//     ackWindow より先は読まない（App は書けずに待つ）。見ている Window がいない間は、読んで捨てる（Window は、app.open の
//     たびに全部をもらい直す）。
//   - App が終わったことは、標準出力の終わり（EOF）と、プロセスの終わり（watch）のどちらかで知る。App の子が、App の標準入力か
//     標準出力（同じソケット）を持ったまま残っていると、EOF は来ない。プロセスが終わったら、残っている分だけを読んで終わりにする。
//   - 引き継ぎ（apphandover.go）の間は、2 つとも、読み書きの期限を過去にして止める（frozen）。

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"sync"
	"syscall"
	"time"

	"github.com/mm1995tk/kisui-terminal/core/handover"
	"github.com/mm1995tk/kisui-terminal/core/internal/rpc"
)

const (
	// ackWindow は、Window が app.ack で返した seq から先へ、App の出力を送ってよい量。
	ackWindow = 256 << 10
	// appGrace は、標準入力を閉じてから、終わらない App を止めるまで待つ時間。
	appGrace = 3 * time.Second
	// maxAppQueue は、App に書くのを待つ量の上限。超えた app.send は断る。
	maxAppQueue = 64 << 20
	// maxAppLine は、App の 1 行の長さの上限。超えたら App を止める。
	maxAppLine = rpc.DefaultMaxLine
	// appStderrTail は、app.exit に入れる標準エラー出力の長さの上限。
	appStderrTail = 4 << 10
)

// app は動いている App 1 つ。
type app struct {
	mgr      *appManager
	wsID, id string
	conn     *net.UnixConn
	stderr   *os.File  // App の標準エラー出力が入るファイル。引き継ぎで受け取れなければ nil
	cmd      *exec.Cmd // このサーバーが始めた App。引き継いだ App（子ではない）は nil
	process  *os.Process
	gone     chan struct{} // プロセスが終わったら、mu を持って閉じる
	done     chan struct{} // 終わって、後片付けも済んだら閉じる

	mu   sync.Mutex
	cond *sync.Cond // 以下のどれかが変わったら知らせる

	queue    []byte // App に書くのを待つ行
	received int64  // app.send で受けたメッセージの数（App が始まってから）
	refusing bool   // app.send を断った。次の app.open まで断り続ける（途中のメッセージだけが抜けないように）

	partial  []byte   // App から読んだ、改行の来ていない分
	viewer   *session // App を見ている Window（最後に app.open した接続）
	views    int64    // これまでの app.open の数（appOpenResult.View）
	sent     int64    // app.message で送った量（seq）
	acked    int64    // Window が app.ack で返した seq
	unsaved  bool     // App が最後に知らせた、保存していないものがあるか（AppUnsavedLine）
	leaves   bool     // App が、自分から終わることを知らせた（AppExitLine）。落ちた・止められたのでない
	again    []byte   // App が、終わったら始め直すことを頼んだ（AppAgainLine）。次の App に渡す JSON。頼んでいなければ nil
	exitCode int      // 終了コード。App が知らせたもの（AppExitLine）で、子なら、終わったときに OS から取ったものに替える。まだなら -1
	broken   error    // こちらから App を止めた理由

	frozen           bool // 引き継ぎのために止めている
	reading, writing bool // readLoop・writeLoop が、mu を持たずに読み書きしている
	draining         bool // プロセスが終わったのを見て、readLoop が、残っている分だけを読んでいる
	closing          bool // queue を書き終えたら、標準入力を閉じる
	ended            bool // 標準出力が閉じた。以後は書かない
}

// newApp は、pid のプロセスとつながった conn から app を作る。
func newApp(m *appManager, wsID, id string, conn *net.UnixConn, stderr *os.File, cmd *exec.Cmd, process *os.Process) *app {
	a := &app{
		mgr: m, wsID: wsID, id: id, conn: conn, stderr: stderr, cmd: cmd, process: process,
		gone: make(chan struct{}), done: make(chan struct{}),
		mu: sync.Mutex{}, cond: nil, queue: nil, received: 0, refusing: false,
		partial: nil, viewer: nil, views: 0, sent: 0, acked: 0, unsaved: false, leaves: false, again: nil, exitCode: -1, broken: nil,
		frozen: false, reading: false, writing: false, draining: false, closing: false, ended: false,
	}
	a.cond = sync.NewCond(&a.mu)
	return a
}

// run は読み書きを始める。
func (a *app) run() {
	go a.readLoop()
	go a.writeLoop()
	go a.watch()
}

// watch は、プロセスが終わるのを待って、readLoop に知らせる。子なら刈り取る（引き継いだあとの古い serve でも続ける）。
func (a *app) watch() {
	if isClosed(a.gone) { // 終わってから引き継いだ。pid は、もう別のプロセスのものかもしれない
		return
	}
	if a.cmd != nil {
		_ = a.cmd.Wait()
	} else {
		handover.WaitGone(a.process, 0)
	}
	a.change(func() {
		if a.cmd != nil {
			a.exitCode = exitStatus(a.cmd.ProcessState)
		}
		close(a.gone)
		a.setDeadlines()
	})
}

// exitStatus は終了コード。合図で終わったら 128 + 合図の番号。
func exitStatus(st *os.ProcessState) int {
	if ws, ok := st.Sys().(syscall.WaitStatus); ok && ws.Signaled() {
		return 128 + int(ws.Signal())
	}
	return st.ExitCode()
}

// setDeadlines は、読み書きの期限を今の状態に合わせる：止める間（frozen）は過去にする。プロセスが終わったら、readLoop がそれを
// 見るまで、読みだけ過去にする（待っている読みを返す）。a.mu を持って呼ぶ。
func (a *app) setDeadlines() {
	var read, write time.Time
	if a.frozen {
		read, write = handover.PastDeadline, handover.PastDeadline
	}
	if isClosed(a.gone) && !a.draining {
		read = handover.PastDeadline
	}
	_ = a.conn.SetReadDeadline(read)
	_ = a.conn.SetWriteDeadline(write)
}

// change は f で状態を変えて、待っている goroutine を起こす。
func (a *app) change(f func()) {
	a.mu.Lock()
	defer a.mu.Unlock()
	f()
	a.cond.Broadcast()
}

// AppExitLine は、App が終わるときに標準出力の最後に書く 1 行。App のメッセージ（JSON）とは、JSON でないことで分ける。
// 引き継いだ App は serve の子ではなく、終了コードを OS から取れないので、これで知る（無ければ、途中で落ちたとみなす）。
func AppExitLine(code int) string { return fmt.Sprintf("exit %d\n", code) }

// AppUnsavedLine は、ペインを閉じると失われるもの（保存していない編集など）の有無が変わったときに、App が標準出力に書く 1 行。
// AppExitLine と同じく、JSON でないことでメッセージと分ける。まだ書いていなければ、無いとみなす。ある間は、閉じる前に確かめる
// （unsavedApp）。
func AppUnsavedLine(on bool) []byte {
	if on {
		return []byte("unsaved 1\n")
	}
	return []byte("unsaved 0\n")
}

// AppAgainLine は、終わったあとで、入っている版の自分を始め直してほしいときに、App が標準出力に書く 1 行。このあと終了コード 0 で
// 終わると、ペインを閉じずに、この serve の実行ファイルで App を始め直し、left（JSON。中身は App が決める）を渡す（AppResumeFlag）。
// App のプロセスは serve を新しい版に替えても動き続ける（apphandover.go）ので、これで新しい版に替わる。
func AppAgainLine(left []byte) []byte { return append(append([]byte(againLine), left...), '\n') }

const againLine = "again "

// AppResumeFlag は、始め直した App の `kisui app` に、App の名前より先に付ける引数。標準入力の初めの 1 行が、前の App が残した
// もの（AppAgainLine の left）で、App のメッセージはその次の行から始まる。
const AppResumeFlag = "--resume"

// AppFieldFlag は、ほかの App の画面に置く欄（appField）として始める App の `kisui app <名前>` に付ける引数。次の引数が appField.Name。
const AppFieldFlag = "--field"

// appOpenResult は app.open の返事。Window は、つなぎ直したとき、PID が前と同じなら（同じ App が動き続けている）、
// Received から、返事の来なかった app.send のうちどこまでが届いたかを知って、残りを送り直す。
type appOpenResult struct {
	PID int `json:"pid"`
	// Received は、その App が始まってから app.send で受けたメッセージの数
	Received int64 `json:"received"`
	// View は、この app.open の番号。app.leave で、どの app.open をやめるのかを指す
	View int64 `json:"view"`
}

// view は app.open。以後、App のメッセージを ss に送る。
func (a *app) view(ss *session) appOpenResult {
	var r appOpenResult
	a.change(func() {
		a.viewer, a.acked, a.refusing = ss, a.sent, false
		a.views++
		r = appOpenResult{PID: a.process.Pid, Received: a.received, View: a.views}
	})
	return r
}

// unview は、ss が見ていたなら、見ている Window をいないことにする。
func (a *app) unview(ss *session) {
	a.change(func() {
		if a.viewer == ss {
			a.viewer = nil
		}
	})
}

// leave は app.leave：Window が、番号 view の app.open で見始めた App を見るのをやめた（別の Tab を出したなど）。そのあとに
// app.open し直していれば、何もしない。
func (a *app) leave(ss *session, view int64) {
	a.change(func() {
		if a.viewer == ss && a.views == view {
			a.viewer = nil
		}
	})
}

// viewed は、見ている Window があるか。
func (a *app) viewed() bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.viewer != nil
}

// ack は app.ack：Window が seq までを受け取った。
func (a *app) ack(ss *session, seq int64) {
	a.change(func() {
		if a.viewer == ss && seq > a.acked && seq <= a.sent {
			a.acked = seq
		}
	})
}

// send は app.send：messages を、この順に App に書く。書くのは待たない。
func (a *app) send(messages []json.RawMessage) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.closing || a.ended {
		return rpc.Errorf(rpc.CodeNotFound, "the app is not running: %s", a.id)
	}
	if len(a.queue) > maxAppQueue {
		a.refusing = true
	}
	if a.refusing {
		return rpc.Errorf(rpc.CodeBusy, "the app does not read its input: %s", a.id)
	}
	for _, m := range messages {
		a.queue = append(append(a.queue, m...), '\n') // 要求が 1 行の JSON なので、m に改行は無い
	}
	a.received += int64(len(messages))
	a.cond.Broadcast()
	return nil
}

// close は App を終わらせる（標準入力を閉じる。appGrace たっても終わらなければ止める）。
func (a *app) close() {
	a.change(func() { a.closing, a.viewer = true, nil })
	time.AfterFunc(appGrace, a.kill)
}

// kill はプロセスを止める。もう終わっていれば何もしない。
func (a *app) kill() {
	if !isClosed(a.done) && !isClosed(a.gone) {
		_ = a.process.Kill()
	}
}

// writeLoop は queue を App に書く。
func (a *app) writeLoop() {
	for {
		a.mu.Lock()
		for a.frozen || (len(a.queue) == 0 && !a.closing && !a.ended) {
			a.cond.Wait()
		}
		if a.ended || len(a.queue) == 0 {
			a.mu.Unlock()
			_ = a.conn.CloseWrite()
			return
		}
		chunk := a.queue
		a.writing = true
		a.mu.Unlock()
		n, err := a.conn.Write(chunk)
		a.change(func() {
			a.writing = false
			if a.queue = a.queue[n:]; len(a.queue) == 0 {
				a.queue = nil
			}
			if err != nil && !errors.Is(err, os.ErrDeadlineExceeded) {
				a.ended = true
			}
		})
	}
}

// readLoop は App の出力を読んで Window に送り、終わったら後片付けをする。
func (a *app) readLoop() {
	buf := make([]byte, 64<<10)
	for {
		a.mu.Lock()
		for a.frozen || (a.viewer != nil && a.sent-a.acked >= ackWindow) {
			a.cond.Wait()
		}
		if isClosed(a.gone) && !a.draining {
			a.draining = true
			a.setDeadlines()
		}
		read := a.conn.Read
		if a.draining {
			read = a.readRest
		}
		a.reading = true
		a.mu.Unlock()
		n, err := read(buf)
		if n > 0 {
			a.take(buf[:n])
		}
		if err != nil && !errors.Is(err, os.ErrDeadlineExceeded) {
			break
		}
		a.change(func() { a.reading = false })
	}
	a.finish()
	a.change(func() { a.reading = false })
	close(a.done)
}

// readRest は、App の書いた分がまだ残っていれば読む。conn.Read と違って待たず、もう無ければ io.EOF を返す。
func (a *app) readRest(b []byte) (int, error) {
	rc, err := a.conn.SyscallConn()
	if err != nil {
		return 0, err
	}
	n, rerr := 0, error(nil)
	if err := rc.Read(func(fd uintptr) bool {
		for {
			n, rerr = syscall.Read(int(fd), b)
			if !errors.Is(rerr, syscall.EINTR) {
				return true
			}
		}
	}); err != nil {
		return 0, err
	}
	if rerr != nil || n <= 0 {
		return 0, io.EOF
	}
	return n, nil
}

// take は読んだ分 b を行に分けて、メッセージを Window に送る。
func (a *app) take(b []byte) {
	i := bytes.LastIndexByte(b, '\n')
	if i < 0 {
		a.partial = append(a.partial, b...)
		if len(a.partial) > maxAppLine {
			a.partial = nil
			a.change(func() { a.broken = errors.New("the app wrote a line that is too long") })
			a.kill()
		}
		return
	}
	lines := append(a.partial, b[:i+1]...)
	a.partial = bytes.Clone(b[i+1:])
	var messages []json.RawMessage
	for line := range bytes.Lines(lines) {
		line = bytes.TrimSpace(line)
		var code int
		if json.Valid(line) {
			messages = append(messages, line)
		} else if _, err := fmt.Sscanf(string(line), "exit %d", &code); err == nil {
			a.change(func() {
				a.leaves = true
				if !isClosed(a.gone) || a.exitCode < 0 { // OS から取ったものがあれば、そちらを使う
					a.exitCode = code
				}
			})
		} else if v, ok := bytes.CutPrefix(line, []byte("unsaved ")); ok {
			a.change(func() { a.unsaved = string(v) == "1" })
		} else if v, ok := bytes.CutPrefix(line, []byte(againLine)); ok && json.Valid(v) {
			a.change(func() { a.again = bytes.Clone(v) })
		} else if len(line) > 0 {
			a.mgr.srv.log.Warn("app wrote a line that is not JSON", "id", a.id, "bytes", len(line))
		}
	}
	if len(messages) > 0 {
		a.deliver(messages, int64(len(lines)))
	}
}

// deliver は messages（size バイト）を、見ている Window に送る。いなければ捨てる。
func (a *app) deliver(messages []json.RawMessage, size int64) {
	a.mu.Lock()
	v := a.viewer
	if v != nil {
		a.sent += size
	}
	seq := a.sent
	a.mu.Unlock()
	if v == nil {
		return
	}
	if v.conn.Notify("app.message", map[string]any{"workspaceId": a.wsID, "id": a.id, "seq": seq, "messages": messages}) != nil {
		a.unview(v)
	}
}

// finish は、標準出力が閉じたか、プロセスの終わった App の後片付け。ペインを閉じて終わらせたのでなければ、Window に知らせて、
// 普通に終わった（終了コード 0）ならペインも閉じる。始め直すことを頼んで終わった App（AppAgainLine）は、同じペインで始め直す。
func (a *app) finish() {
	a.change(func() { a.ended = true })
	_ = a.conn.CloseWrite()
	code := a.wait()
	a.conn.Close()
	reason := a.reason(code)
	if a.stderr != nil {
		a.stderr.Close()
	}
	if !a.mgr.ended(a, code) {
		a.mgr.endRun(a.id, code, reason)
		return
	}
	defer a.mgr.settled(a)
	srv := a.mgr.srv
	srv.log.Info("app exited", "id", a.id, "pid", a.process.Pid, "code", code)
	leaves := a.leaves
	if a.again != nil && code == 0 {
		err := a.mgr.startAgain(a)
		if err == nil {
			return
		}
		code, reason, leaves = -1, err.Error(), false // ペインは残す。App の残したものは、人が始め直したときに渡る
	}
	srv.notifyOwner("app.exit", map[string]any{"workspaceId": a.wsID, "id": a.id, "code": code, "error": reason})
	if a.mgr.ranOut(a.id, code, reason, leaves) || code == 0 {
		srv.ws.CloseExtra(a.wsID, a.id)
	}
}

// wait はプロセスが終わるのを待ち（appGrace たっても終わらなければ止める）、終了コードを返す。引き継いだ App で、自分から
// 終わったのでなければ（落ちた・止められた）-1。
func (a *app) wait() int {
	t := time.AfterFunc(appGrace, a.kill)
	defer t.Stop()
	a.mu.Lock()
	leaves := a.leaves // 引き継いだ App が自分で終わった。プロセスが消えるのは待たない（待つと、終わった App が残って見える）
	a.mu.Unlock()
	if a.cmd != nil {
		<-a.gone
	} else if !leaves && !isClosed(a.gone) {
		handover.WaitGone(a.process, 2*appGrace) // 引き継いだ App の watch は、間を空けて見ているので、ここで見る
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.exitCode
}

// reason は app.exit の error：終わった理由。普通に終わったなら空。
func (a *app) reason(code int) string {
	if code == 0 {
		return ""
	}
	if a.broken != nil {
		return a.broken.Error()
	}
	return stderrTail(a.stderr)
}

// stderrTail は、f に書かれた標準エラー出力の終わりの appStderrTail バイトまで（行の途中からは始めない）。Go のプログラムが
// 落ちたときは、理由が goroutine の一覧より前にあるので、そこから。
func stderrTail(f *os.File) string {
	if f == nil {
		return ""
	}
	fi, err := f.Stat()
	if err != nil {
		return ""
	}
	const window = 1 << 20
	from := max(0, fi.Size()-window)
	b := make([]byte, fi.Size()-from)
	n, _ := f.ReadAt(b, from)
	b = b[:n]
	for _, head := range []string{"panic: ", "fatal error: "} {
		if i := bytes.LastIndex(append([]byte{'\n'}, b...), []byte("\n"+head)); i >= 0 {
			b = b[i:]
			b = b[:min(len(b), appStderrTail)]
			return string(bytes.TrimSpace(bytes.ToValidUTF8(b, nil)))
		}
	}
	if len(b) > appStderrTail {
		b = b[len(b)-appStderrTail:]
		if i := bytes.IndexByte(b, '\n'); i >= 0 {
			b = b[i+1:]
		}
	}
	return string(bytes.TrimSpace(bytes.ToValidUTF8(b, nil)))
}

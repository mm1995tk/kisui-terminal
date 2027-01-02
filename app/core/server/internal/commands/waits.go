package commands

// Window に頼んで答えを待つ仕組み。待つところ（Waits）は、App の頼み（app/core/server/backend.go）も使う。

import (
	"context"
	"strconv"
	"sync"
	"time"

	"github.com/mm1995tk/kisui-terminal/app/core/apphost"
	"github.com/mm1995tk/kisui-terminal/app/core/panecmd"
)

// windowWait は GUI の答えを待つ時間（kisui update・kisui pane open）。panecmd.Timeout より短くして、
// 欄の中のコマンドが返事を受け取れるようにする。
const windowWait = 8 * time.Second

// Waits は、GUI の答えを待っている欄の中のコマンド（頼みの id -> 答えの口）。id は prefix と番号。
type Waits[T any] struct {
	prefix string
	mu     sync.Mutex
	next   int
	wait   map[string]chan T
}

// NewWaits は、id が prefix で始まる Waits。
func NewWaits[T any](prefix string) *Waits[T] {
	return &Waits[T]{prefix: prefix, mu: sync.Mutex{}, next: 0, wait: map[string]chan T{}}
}

// Add は、待ちを 1 つ足す。待ち終えたら Remove する。
func (u *Waits[T]) Add() (string, chan T) {
	u.mu.Lock()
	defer u.mu.Unlock()
	u.next++
	id := u.prefix + strconv.Itoa(u.next)
	ch := make(chan T, 1)
	u.wait[id] = ch
	return id, ch
}

// Remove は、id を待つのをやめる。
func (u *Waits[T]) Remove(id string) {
	u.mu.Lock()
	delete(u.wait, id)
	u.mu.Unlock()
}

// Deliver は id を待っているコマンドに r を渡す。待っていなければ（時間切れ・知らない id）捨てる。
func (u *Waits[T]) Deliver(id string, r T) {
	u.mu.Lock()
	ch := u.wait[id]
	delete(u.wait, id)
	u.mu.Unlock()
	if ch != nil {
		ch <- r // 容量 1 で、渡すのは 1 度だけ（取り出した時点で map から消している）
	}
}

// askWindow は GUI に method を通知し（params の "id" に待ちの id を入れる）、答えを待つ paneCmdLater を返す
// （待つのは呼ぶ側）。GUI がつながっていなければ apphost.ErrNoWindow。答えが windowWait のうちに来なければ timeout。
// 来た答えは reply で返事にする。
func askWindow[T any](m *Manager, u *Waits[T], method string, params map[string]any, timeout error, reply func(T) (panecmd.Reply, error)) (panecmd.Reply, error) {
	return askWindowWithin(m, u, method, params, windowWait, timeout, nil, reply)
}

// askWindowWithin は askWindow と同じで、答えを待つ時間 wait を決められる（人の答えを待つことがあるものは長く待つ）。
// 答えを待つのをやめたとき（時間切れ・頼んだコマンドが切れた）は、giveUp（nil でなければ）に待ちの id を渡す：
// GUI に、その頼みを取り下げたと伝えるため。
func askWindowWithin[T any](m *Manager, u *Waits[T], method string, params map[string]any, wait time.Duration, timeout error, giveUp func(id string), reply func(T) (panecmd.Reply, error)) (panecmd.Reply, error) {
	id, ch := u.Add()
	params["id"] = id
	if !m.deps.Window.Notify(method, params) {
		u.Remove(id)
		return panecmd.Reply{}, apphost.ErrNoWindow
	}
	return panecmd.Reply{}, &paneCmdLater{run: func(ctx context.Context) (panecmd.Reply, error) {
		defer u.Remove(id)
		select {
		case r := <-ch:
			return reply(r)
		case <-time.After(wait):
		case <-ctx.Done(): // 頼んだコマンドが切れた（返事を受け取る相手がいない）
		}
		if giveUp != nil {
			giveUp(id)
		}
		return panecmd.Reply{}, timeout
	}}
}

// paneCmdLater は、ペインの中のコマンドの頼みの続き（run）を、引き継ぎを待たせずに（Serving.While の外で）行うことを paneCmd が知らせる値（error として返す）。
// GUI に頼みを送って答えを待つもの（askWindow）と、App のコマンド（Deps.AppCommand）が使う：どちらも長くかかることがあり、
// While の中で待つと、その間 serve の引き継ぎが止まる。
// 呼ぶ側（paneCmdConn）が While を出てから run を呼ぶ。run の ctx は、頼んだコマンドが切れると終わる。
type paneCmdLater struct {
	run func(ctx context.Context) (panecmd.Reply, error)
}

func (*paneCmdLater) Error() string { return "the rest of the request runs later" }

// Package handover は、kisui serve の引き継ぎ（docs/design/gui-protocol.md）で、読みの goroutine を止めて次の serve に渡し、
// 受け取ったプロセスの終わりを知るための道具。本体と、ペインの中で動くものを持つ側の、どちらからも使う。
package handover

import (
	"os"
	"sync"
	"syscall"
	"time"
)

// PauseTimeout は、読みが止まるのを待つ時間。
const PauseTimeout = 5 * time.Second

// PastDeadline は読みと accept をすぐ止める期限。
var PastDeadline = time.Unix(1, 0)

// Pauser は、読みの goroutine（PTY の pump など）を止める仕組み。ゼロ値で使える。
// 止める側は Request で頼んでから読みの期限を過去にし、parked を待つ。読みの側は期限切れで Park を
// 呼んで止まり、release されたら読み直す。読みが終わった goroutine は End で、待っている側を起こす。
type Pauser struct {
	mu      sync.Mutex
	pausing bool
	parked  chan struct{} // 止まったか、読みが終わったら閉じる
	resume  chan struct{} // 閉じると読み直す
}

// Request は止めるよう頼む。parked は止まったら閉じる。release は、clear（読みの期限を消す）を呼んでから読み直させる。
func (p *Pauser) Request(clear func()) (parked <-chan struct{}, release func()) {
	p.mu.Lock()
	p.pausing, p.parked, p.resume = true, make(chan struct{}), make(chan struct{})
	parkedCh, resume := p.parked, p.resume
	p.mu.Unlock()
	return parkedCh, func() {
		clear()
		p.mu.Lock()
		p.pausing = false
		p.mu.Unlock()
		close(resume)
	}
}

// Pausing は、止めるよう頼まれていて、まだ止まっていないか。読みのほかのことを待っている goroutine が、待つのをやめて
// 読みに戻る（期限切れで Park する）ために見る。
func (p *Pauser) Pausing() bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.pausing
}

// Park は、止めるよう頼まれていれば止まったことを知らせて release まで待ち、true を返す。
// 頼まれていなければ（release のあとに残った期限切れ）すぐ false を返す。
func (p *Pauser) Park() bool {
	p.mu.Lock()
	if !p.pausing {
		p.mu.Unlock()
		return false
	}
	parked, resume := p.parked, p.resume
	p.pausing = false // 止まったことは 1 度だけ知らせる
	p.mu.Unlock()
	close(parked)
	<-resume
	return true
}

// End は読みが終わったことを知らせる。止めるよう頼まれていれば、待っている側を起こす。
func (p *Pauser) End() {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.pausing {
		p.pausing = false
		close(p.parked)
	}
}

// WaitParked は、止まったか（parked）、読みが終わったか（done。nil なら見ない）まで待つ。時間切れなら false。
func WaitParked(parked, done <-chan struct{}) bool {
	select {
	case <-parked:
		return true
	case <-done:
		return true
	case <-time.After(PauseTimeout):
		return false
	}
}

// WaitGone は p が無くなる（終わって刈り取られる）まで待つ。limit が 0 でなければ、長くても limit まで。p が nil なら待たない。
func WaitGone(p *os.Process, limit time.Duration) {
	if p == nil {
		return
	}
	start := time.Now()
	for d := 10 * time.Millisecond; limit == 0 || time.Since(start) < limit; d = min(d*2, time.Second) {
		if err := p.Signal(syscall.Signal(0)); err != nil {
			return
		}
		time.Sleep(d)
	}
}

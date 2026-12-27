package backend

import (
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/mm1995tk/kisui-terminal/core/handover"
)

func TestCleanScreenText(t *testing.T) {
	for _, c := range []struct{ in, want string }{
		{"", ""},
		{"\n\n", ""},
		{"$ ls  \nfoo\n\n\n", "$ ls\nfoo\n"},
		{"  a\n\n  b", "  a\n\n  b\n"},
	} {
		if got := cleanScreenText(c.in); got != c.want {
			t.Errorf("cleanScreenText(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

// 画面の状態が追いつかない（feeder が答えない）まま readTimeout が過ぎたら、待たずに断る。
func TestReadScreenTimeout(t *testing.T) {
	defer func(d time.Duration) { readTimeout = d }(readTimeout)
	readTimeout = 50 * time.Millisecond
	// run を動かさない feed：頼みは溜まるだけで、答えが来ない
	tm := &terminal{
		id: "t1",
		feed: &screenFeed{
			wake:    make(chan struct{}, 1),
			log:     nil,
			mu:      sync.Mutex{},
			ops:     nil,
			pending: 0,
			reset:   false,
			closed:  false,
			busy:    false,
			em:      nil,
			idle:    sync.Cond{},
			lost:    atomic.Int64{},
			dropped: atomic.Int64{},
		},
		mgr:     nil,
		pid:     0,
		ptmx:    nil,
		cmd:     nil,
		process: nil,
		sendMu:  sync.Mutex{},
		inputMu: sync.Mutex{},
		mu:      sync.Mutex{},
		cwd:     "",
		cols:    0,
		rows:    0,
		title:   "",
		alive:   false,
		ring:    nil,
		total:   0,
		sent:    0,
		acked:   0,
		osc:     oscScan{state: 0, buf: nil},
		modes: modeScan{
			state:          0,
			priv:           false,
			bad:            false,
			params:         nil,
			bracketedPaste: false,
			appCursor:      false,
		},
		base:     0,
		pumpDone: nil,
		pause:    handover.Pauser{},
	}
	start := time.Now()
	_, err := tm.ReadScreen(0)
	if err == nil || !strings.Contains(err.Error(), "t1 is not ready") {
		t.Fatalf("readScreen = %v, want the error of not ready", err)
	}
	if d := time.Since(start); d > 5*time.Second {
		t.Errorf("readScreen waited %v", d)
	}
}

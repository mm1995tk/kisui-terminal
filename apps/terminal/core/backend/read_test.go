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
		prog:    nil,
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
		base:      0,
		partial:   partialSeq{state: partialNone, osc: false, uploading: false, plain: 0, buf: nil},
		following: false,
		progress:  time.Time{},
		room:      make(chan struct{}, 1),
		pumpDone:  nil,
		pause:     handover.Pauser{},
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

// 画面を字で返す。色と行末の空白は入らず、lines で scrollback を遡る。
func TestReadScreen(t *testing.T) {
	h := newHost(t)
	// 24 行のペインに 40 行と、色の付いた行（行末に空白）を出す
	tm := h.start(t, "t1", "-c", `i=1; while [ $i -le 40 ]; do echo line$i; i=$((i+1)); done; printf '\033[31mred\033[0m   \n'; sleep 30`)
	read := func(lines int) string {
		t.Helper()
		s, err := tm.ReadScreen(lines)
		if err != nil {
			t.Fatal(err)
		}
		return s
	}
	var screen string
	waitFor(t, "the output on the screen", func() bool { screen = read(0); return strings.Contains(screen, "red") })
	if !strings.HasSuffix(screen, "line40\nred\n") || strings.Contains(screen, "\x1b") {
		t.Errorf("the screen: %q", screen)
	}
	if strings.Contains(screen, "line1\n") {
		t.Errorf("the screen without lines has the scrollback: %q", screen)
	}
	if all := read(100); !strings.HasPrefix(all, "line1\nline2\n") || !strings.HasSuffix(all, "line40\nred\n") {
		t.Errorf("100 more lines: %q", all)
	}
	if n := strings.Count(read(2), "\n") - strings.Count(screen, "\n"); n != 2 {
		t.Errorf("2 more lines gave %d", n)
	}
	if _, err := tm.ReadScreen(-1); err == nil || !strings.Contains(err.Error(), "negative") {
		t.Errorf("negative lines: %v", err)
	}
}

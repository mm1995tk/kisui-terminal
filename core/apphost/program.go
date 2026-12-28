package apphost

// ペインの中で動くもの（ターミナル・エディタ・画像など）が、kisui serve に見せる形。serve は、中が何かを知らず、できることを
// Program に入っている関数で知る。「できる」名前の一覧は無く、関数を渡したものが、できること。

// ReasonRunning は、シェルのほかにプログラムが動いているので断るとき（CodeBusy）の data の reason。
const ReasonRunning = "running"

// Program は、ペイン 1 つの中で動くもの。どの関数も、同時に呼ばれることがある。
type Program struct {
	// State は今の様子。
	State func() State
	// ReadFolder は、今のフォルダを読み直して覚え、覚えているフォルダと、それが今の値と言えるか（now）を返す。
	ReadFolder func() (folder string, now bool)
	// End は、中で動いているものを終わらせる（待たない）。ペインに残っているもの（画面など）は残る。
	End func()
	// Discard は、中で動いているものを終わらせて（待たない）、全部を捨てる。ペインを閉じるときに呼び、以後は使わない。
	Discard func()

	// ここから下は、できないものは nil。
	Screen   *Screen   // 文字を読む
	Input    *Input    // 文字とキーを送る
	Restart  *Restart  // 終わったあとに、同じ場所で始め直す
	Handover *Handover // 動いたまま、次の serve へ渡す
}

// State は、Program の今の様子。
type State struct {
	Alive  bool
	PID    int    // 動いているプロセス。無ければ 0
	Title  string // 中のものが付けた題
	Folder string // 覚えている、今のフォルダ（読み直さない）
	Loses  Loss   // 閉じると失うもの
}

// Loss は、ペインを閉じると失うもの。
type Loss int

const (
	LosesNothing Loss = iota
	LosesRunning      // 前面で動いているプログラム（シェルは数えない）
	LosesUnsaved      // 保存していないもの
)

// Screen は、文字の画面（kisui pane read）。
type Screen struct {
	// Read は、見えている画面に、その上の行を新しいほうから lines 行まで足した文字を返す。
	Read func(lines int) (string, error)
	// Size は、画面の桁数と行数。
	Size func() (cols, rows int)
}

// Input は、ほかのペインからの入力（kisui pane send・keys）。
type Input struct {
	Text func(text string) error   // 文字を打ち、Enter を押す
	Keys func(keys []string) error // キーを順に押す
}

// Restart は、終わったあとの始め直し。
type Restart struct {
	// Start は、同じ場所で o のプログラムを始める。Terminals.Start と同じロックを持って呼ばれる。
	Start func(o TerminalOptions) (State, error)
}

// Handover は、serve の引き継ぎ。
type Handover struct {
	// Freeze は、出力を読むのを止める。戻す処理は undo に渡す（error を返すときも、渡したものは呼ばれる）。
	Freeze func(undo func(func())) error
	// Collect は、止めたあとの状態を、新しい serve に渡す形にする。
	Collect func() TerminalHandover
	// Resume は、引き継いだものを動かし始める。Terminals.Start と同じロックを持って呼ばれる。
	Resume func()
	// Release は、持っているものを閉じる（プロセスに合図は送らない。新しい serve が使い続けるか、前の serve に戻す）。
	Release func()
	// Reap は、渡した自分の子のプロセスが終わったら刈り取る（待たない）。
	Reap func()
}

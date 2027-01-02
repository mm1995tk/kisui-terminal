// Package apphost は、App（Pane の中で動くもの）の裏の処理を、kisui serve に差し込む口。
//
// kisui serve（app/core/server）は、どの App があるかを知らない。cmd/kisui が App の Spec を渡し、serve は Spec の名前で始まる
// 要求・通知・ペインの中のコマンドの頼みを、中を見ずにその App の Backend に渡す。App からは、Host の外のもの（app/core/server・
// app/core/internal）は使えない。
package apphost

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"time"

	"github.com/mm1995tk/kisui-terminal/app/core/internal/rpc"
	"github.com/mm1995tk/kisui-terminal/app/core/panecmd"
)

// Spec は、1 つの App の裏の処理。
type Spec struct {
	// Name は App の名前（"db" など）。Window の要求と通知は「<Name>.」、ペインの中のコマンドの頼み（panecmd.Request.Cmd）は
	// 「<Name>-」で始まるものが、この App のもの。
	Name string
	// Capabilities は、session.hello の capabilities に足す印。
	Capabilities []string
	// Files は、この App がペインに出すファイル（kisui open <ファイル>）。無ければ nil。
	Files *Files
	// New は Backend を作る。kisui serve が起動するときに 1 度呼ぶ。
	New func(Host) Backend
}

// Files は、ファイルを 1 つ見せるペインを持つ App の、ファイルの見分け方。ペインの開け閉めと置き場所は serve が持ち、
// 中身を Window に渡すのは App（Backend.Request）が行う。
type Files struct {
	// Kinds は、ペインの種類（FilePane.Kind）の全部。ほかの App の種類と重ならない名前にする。ワークスペースには、種類ごとに 1 つだけ開く。
	Kinds []string
	// What は、出せるファイルを言う英語の言葉（"videos and images" など）。どの App も出せないファイルを断る文に入れる。
	What string
	// Pane は、path（通常のファイルの絶対パス。大きさは size）を出すペインを作る。この App の出すファイルでなければ ok は false。
	// 出すファイルだが開けない（大きすぎるなど）ときは error。
	Pane func(path string, size int64) (p FilePane, ok bool, err error)
}

// FilePane は、ファイルを 1 つ見せるペイン。Window には Workspace.extras で届く。
type FilePane struct {
	Kind string
	Path string
	MIME string
	// Size は、開いたときの大きさ。
	Size int64
}

// Backend は、App の裏の処理。どの関数も、同時に呼ばれることがある。
//
// Request と Command は、serve の状態を変える仕事のロックの外で呼ばれるので、長くかかってよい（serve の引き継ぎを止めない）。
// 代わりに、serve の状態（ワークスペース・ターミナル）は変えない。引き継ぎで serve が終わると、途中のものは打ち切られ、
// Backend の持っている状態は次の serve に渡らない。
type Backend interface {
	// Request は Window の要求 method を行う。session.hello を済ませた、今の持ち主の接続からのものだけが来る。
	// ctx は接続が切れると終わる。知らない method は CodeMethodNotFound で断る。
	Request(ctx context.Context, from Client, method string, params json.RawMessage) (any, error)
	// Command は、このマシンのペインの中のコマンドの頼みを行う（頼んだペインの秘密は確かめてある）。ctx はコマンドが止められると終わる。
	// コマンドが見分ける断りは *CommandError で返す。
	Command(ctx context.Context, rq panecmd.Request) (panecmd.Reply, error)
	// OwnerGone は、持ち主の Window の接続が切れたとき・別の接続が持ち主になったときに呼ばれる。serve のロックの中で、
	// 持ち主が替わるのと同時に呼ばれるので、待つ仕事をしない・Host を呼ばない。
	OwnerGone()
}

// Client は、要求を送った Window の接続。Host に渡し返すためのもので、中は見られない。
type Client any

// Host は、Backend が使える kisui serve の機能。
type Host interface {
	Log() *slog.Logger
	Now() time.Time
	// StateDir は、このマシンの状態（ログや履歴）を置くフォルダ。
	StateDir() (string, error)
	// WhileOwner は、from が今の持ち主の接続なら、持ち主が替わらないようにしたまま f を呼んで true を返す。そうでなければ
	// 何もせず false。持ち主が替わると捨てるもの（OwnerGone）を覚えるときに使う。f の中では Host を呼ばない。
	WhileOwner(from Client, f func()) bool
	// Pane は、ワークスペース workspaceID に今あるペイン id（ターミナルでないもの）。App は、Kind が自分の Files のものかを確かめて使う。
	// 無ければ ok は false。
	Pane(workspaceID, id string) (p FilePane, ok bool)
	// Ask は Window に q を頼み、答えを待つ。Window がつながっていなければ ErrNoWindow、待つのをやめたら ErrNoAnswer。
	Ask(ctx context.Context, q Question) (json.RawMessage, error)
}

// Question は、Window への頼み。Window は、App の名前で始まる通知に、頼みの id を付けて答える。
type Question struct {
	// Method は頼みの通知の名前。Params に "id" を足して送る。
	Method string
	Params map[string]any
	// Wait は答えを待つ時間。
	Wait time.Duration
	// Withdraw は、答えを待つのをやめたとき（時間切れ・ctx の終わり）に送る {id} の通知の名前。
	Withdraw string
}

var (
	// ErrNoWindow は、Window がつながっていないので頼めなかったとき。
	ErrNoWindow = errors.New("the kisui-terminal window is not connected")
	// ErrNoAnswer は、Window の答えが来ないまま、待つのをやめたとき。
	ErrNoAnswer = errors.New("the window did not answer in time")
)

// Error は Window への断り。Request が返すと、コードと data がそのまま Window に届く（ほかの error は CodeInternalError になる）。
type Error = rpc.Error

// Error のコード（docs/design/gui-protocol.md）。
const (
	CodeMethodNotFound   = rpc.CodeMethodNotFound
	CodeInvalidParams    = rpc.CodeInvalidParams
	CodeInternalError    = rpc.CodeInternalError
	CodeNotOwner         = rpc.CodeNotOwner
	CodeNotFound         = rpc.CodeNotFound
	CodeDenied           = rpc.CodeDenied
	CodeBusy             = rpc.CodeBusy
	CodePasswordRequired = rpc.CodePasswordRequired
	CodeDBError          = rpc.CodeDBError
)

// Errorf は Error を作る。
func Errorf(code int, format string, args ...any) *Error { return rpc.Errorf(code, format, args...) }

// CommandError は、ペインの中のコマンドが見分ける断り。
type CommandError struct {
	Code string // panecmd.CodeDenied など。見分けるものが無ければ ""
	Msg  string
}

func (e *CommandError) Error() string { return e.Msg }

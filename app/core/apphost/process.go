package apphost

// App のプロセス（`kisui app <名前>`）と、それを動かす kisui serve の間の取り決めのうち、App のメッセージ（1 行の JSON）でないもの。
// serve の側は app/core/server/internal/apps。

import "fmt"

// EnvAppWorkspace は、App に渡す、ペインのあるワークスペースの id の環境変数。
const EnvAppWorkspace = "KISUI_WORKSPACE"

// AgainPrefix は、AppAgainLine の先頭。
const AgainPrefix = "again "

// AppExitLine は、App が終わるときに標準出力の最後に書く 1 行。App のメッセージ（JSON）とは、JSON でないことで分ける。
// 引き継いだ App は serve の子ではなく、終了コードを OS から取れないので、これで知る（無ければ、途中で落ちたとみなす）。
func AppExitLine(code int) string { return fmt.Sprintf("exit %d\n", code) }

// AppUnsavedLine は、ペインを閉じると失われるもの（保存していない編集など）の有無が変わったときに、App が標準出力に書く 1 行。
// AppExitLine と同じく、JSON でないことでメッセージと分ける。まだ書いていなければ、無いとみなす。ある間は、閉じる前に確かめる。
func AppUnsavedLine(on bool) []byte {
	if on {
		return []byte("unsaved 1\n")
	}
	return []byte("unsaved 0\n")
}

// AppAgainLine は、終わったあとで、入っている版の自分を始め直してほしいときに、App が標準出力に書く 1 行。このあと終了コード 0 で
// 終わると、ペインを閉じずに、この serve の実行ファイルで App を始め直し、left（JSON。中身は App が決める）を渡す（AppResumeFlag）。
// App のプロセスは serve を新しい版に替えても動き続けるので、これで新しい版に替わる。
func AppAgainLine(left []byte) []byte { return append(append([]byte(AgainPrefix), left...), '\n') }

// AppResumeFlag は、始め直した App の `kisui app` に、App の名前より先に付ける引数。標準入力の初めの 1 行が、前の App が残した
// もの（AppAgainLine の left）で、App のメッセージはその次の行から始まる。
const AppResumeFlag = "--resume"

// AppFieldFlag は、ほかの App の画面に置く欄（app.open の field）として始める App の `kisui app <名前>` に付ける引数。次の引数が 欄の名前。
const AppFieldFlag = "--field"

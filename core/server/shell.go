package server

// Window が決める、ターミナルのシェルと始めるフォルダ（#485）。
//
// Window は、手元の設定（[[gui.machines]] の start_dir と shell、手元のマシンは [server] の start_dir と shell）をマシンごとに持ち、
// ターミナルを始める要求に付けて渡す。リモートのマシンの設定ファイルは、だれも書き換えない。
//
//   - workspace.create の startDir：dir が無い・使えないときに始めるフォルダ（そのマシンでのパス。~ と ~/x は、そのマシンのホーム）。
//     これも使えなければ、今までどおり [server] start_dir（無ければ ~）。
//   - workspace.create・term.create・term.restart の shell：始めるシェル（実行できるファイルのパス。~/x も書ける。引数は書けない）。
//     使えなければ、別のシェルに替えずに invalid_params で断る（data.reason は "shell"）。Window で選んだ値なので、Window に理由を出せる。
//   - serve は、Window が最後に渡した shell をワークスペースごとに覚える（workspace パッケージの wsState.shell）。Window を通さずに始まるシェル（止まった serve が
//     作り直すワークスペース、kisui pane split が足す欄）にも、同じシェルを使うため。shell を付けない要求は、覚えているものを
//     使う。空の shell（""）は「このマシンの既定に戻す」で、覚えていたものを忘れる。
//
// shell が使えるか・どのシェルで始めるか・このマシンの既定は何かは、ターミナルの側（apphost.Terminals）が
// 決める。ここは、覚えて渡すだけで、中を見ない。
//
// [server] の start_dir と shell は、使うたびに読み直す（machineDefaults）。手元のマシンでは、Window の設定と同じファイルなので、
// Window が空（「このマシンの既定」）を渡したときに、起動のときの値でなく、今の設定で決まるようにするため。

import (
	"sync"
)

// CapCreateCommand は session.hello の capabilities に入れる、workspace.create の argv・env・name（kisui pane open）を
// 受けられる印。古い serve は知らずに無視してシェルを始めるので、GUI はこれを見てから送る。
const CapCreateCommand = "workspace.create.command"

// CapCreateCloseOnExit は session.hello の capabilities に入れる、workspace.create の closeOnExit（argv のコマンドが終わったら
// ペインを閉じる。Workspace context のメモを書くエディタ）を受けられる印。古い serve は知らずに無視してペインを残すだけなので、
// GUI は印が無ければ送らない（送っても害は無い）。
const CapCreateCloseOnExit = "workspace.create.closeOnExit"

// CapCreateShell は session.hello の capabilities に入れる、workspace.create の startDir・shell と、term.create・term.restart の
// shell（上の決まり）を受けられる印。古い serve は workspace.create と term.restart の shell を知らずに無視するので、
// Window はこれを見てから送る。
const CapCreateShell = "workspace.create.shell"

// CapCreateRequireDir は session.hello の capabilities に入れる、workspace.create の requireDir（dir のフォルダでだけ始め、
// 使えなければ断る。#607）を受けられる印。古い serve は requireDir を知らずに無視し、dir が使えないと黙って start_dir で始めるので、
// Window はこれを見てから送る（印が無ければ、パスを開く操作を出さない）。
const CapCreateRequireDir = "workspace.create.requireDir"

// CapTermCreateDir は session.hello の capabilities に入れる、term.create の dir（そのフォルダでだけ始めるペインを足し、
// 使えなければ断る。#610）を受けられる印。古い serve は dir を知らずに無視し、分けるペインの cwd で始めるので、
// Window はこれを見てから送る（印が無ければ、パスを今のタブのペインで開く操作を出さない）。
const CapTermCreateDir = "term.create.dir"

// defaults は、最後に読めた [server] の start_dir と shell（machineDefaults が持つ）。
type defaults struct {
	mu              sync.Mutex
	read            bool // 1 度でも読めたか（読めるまでは、起動のときの Options.StartDir・Shell）
	startDir, shell string
}

// machineDefaults は、今の設定ファイルの [server] の start_dir と shell（書いていなければ ""）。
// 使うたびに読み直す（Options.ReadDefaults）。serve は長く動き続け、止めるとターミナルが終わるので、起動のときに読んだ値を
// 持ち続けると、設定から消した値が止めるまで残る。読めない・間違いがある間は、最後に読めた値。
func (s *Server) machineDefaults() (startDir, shell string) {
	d := &s.defaults
	d.mu.Lock()
	defer d.mu.Unlock()
	if !d.read {
		d.startDir, d.shell = s.opts.StartDir, s.opts.Shell
	}
	if s.opts.ReadDefaults != nil {
		if dir, sh, ok := s.opts.ReadDefaults(); ok {
			d.startDir, d.shell, d.read = dir, sh, true
		}
	}
	return d.startDir, d.shell
}

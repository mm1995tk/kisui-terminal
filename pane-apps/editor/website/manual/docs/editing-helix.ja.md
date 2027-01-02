# 編集（Helix モード）

Helix 風のモード編集です。

## モード

| モード | ステータスバーの表示 | 入り方 | 抜け方 |
| --- | --- | --- | --- |
| ノーマル | `NOR` | 起動時。`Esc` | — |
| 挿入 | `INS` | `i` `a` `I` `A` `o` `O`、`c` | `Esc` |
| 選択 | `SEL` | `v` | `v` または `Esc` |

Helix と同じく「先に選択し、次に操作する」順で編集します。
たとえば `w` で単語を選び、`d` で削除します。

## ノーマルモード

### 移動

| キー | 動作 |
| --- | --- |
| `h` `j` `k` `l`（矢印キーも可） | 左 / 下 / 上 / 右へ移動。数字を前に付けると回数指定（例：`5j`） |
| `w` `b` `e`（`W` `B` `E`） | 単語を選択しながら移動 |
| `Home` / `End` | 行頭 / 行末 |
| `PgUp` `Ctrl+B` / `PgDn` `Ctrl+F` | 1 画面上 / 下 |
| `Ctrl+U` / `Ctrl+D` | 上 / 下へ動く。キーを離したことを伝える端末（kitty keyboard protocol に対応した端末）では、押している間だけ 1 行ずつスクロールする。それ以外の端末では半画面動き、カーソル行を画面の中央に置く |
| `Ctrl+Alt+U` / `Ctrl+Alt+D` | カーソルを元の行に残したまま、画面だけを上 / 下へスクロールする。動き方は上と同じ（押している間 1 行ずつ、または 1 回で半画面）。カーソルが画面の端に来たら、端に留まって押し出される |
| `\` | 行番号を、設定（`editor.line-number`）と反対の方式（絶対 ⇄ 相対）で出す。キーを離したことを伝える端末では押している間だけ。それ以外の端末では押すたびに切り替える |
| `zh` / `zl`（`Alt+PgUp` / `Alt+PgDn`） | 画面を半画面ぶん左 / 右へスクロールする。カーソルは動かさない。左端と、一番長い行の末尾が見えるところで止まる。マウスの横ホイールと `Shift` + ホイールでも同じ |
| `G` | 最後の行 |
| `f` `t` `F` `T` + 文字 | 行内で文字を探す（`f` `t` は前方、`F` `T` は後方） |
| `mm` | 対応する括弧へ |
| `mi` / `ma` + 対象 | テキストオブジェクトの内側（`mi`）／外側（`ma`）を選択する。対象は `w`（単語）、`W`（空白で区切った単語）、`p`（段落）、括弧 `(` `)` `[` `]` `{` `}` `<` `>`（開き閉じのどちらでも同じ）、引用符 `'` `"` `` ` ``。`maw` は単語の後ろの空白を、`ma(` は括弧自体を含む。マルチカーソルではカーソルごとに選ぶ。tree-sitter を使う対象（`f` `t` `a` `c` など）は未対応 |

### `g` で始まるジャンプ

| キー | 動作 |
| --- | --- |
| `gg` / `ge` | ファイルの先頭 / 末尾 |
| `gh` / `gl` | 行頭 / 行末 |
| `gs` | 行の最初の空白でない文字 |
| `gt` / `gc` / `gb` | 画面の上端 / 中央 / 下端の行 |
| `数字g` | 指定した行（例：`42g`） |
| `gd` / `gr` | 定義へ移動 / 参照の一覧 |
| `Ctrl+O` / `Ctrl+I` | 飛ぶ前の場所へ戻る / 進む（最大 100 件。`gd` `gg` `ge` `数字g` `:行番号` `/` `n` `N` や各ピッカーが履歴に積む） |
| `ga` | 直前に開いていたファイルと今のファイルを行き来 |

### 選択

| キー | 動作 |
| --- | --- |
| `x`（`X`） | 行を選択。続けて押すと下へ広がる |
| `%` | すべて選択 |
| `;` | 選択を解除 |
| `Alt+;` | 選択の向きを反転（カーソルと起点を入れ替える） |
| `v` | 選択モードの切替 |

### 編集

| キー | 動作 |
| --- | --- |
| `d` | 選択範囲（なければカーソルの文字）を削除してヤンク |
| `Alt+D` | ヤンクせずに削除 |
| `c` | 削除して挿入モードへ。`Alt+c`（小文字）はヤンクしない |
| `y` | ヤンク（コピー） |
| `p` / `P` | カーソルの後ろ / 前に貼り付け |
| `R` | 選択範囲をヤンクした内容で置き換え |
| `r` + 文字 | 選択範囲の文字を、指定した文字で置き換え |
| `u` / `U` | 元に戻す / やり直し |
| `>` / `<` | インデントを増やす / 減らす |
| `J` | 行を連結 |
| `.` | 直前の挿入を繰り返す。`i` `a` `I` `A` `o` `O` `c` などで挿入モードに入ってから `Esc` までに押したキーを、もう一度実行する（`d` など挿入モードを通らない変更は繰り返さない。補完で確定した文字列は繰り返すが、スニペットは展開しない） |
| `~` | 大文字と小文字を入れ替える |
| `` ` `` / `` Alt+` `` | 小文字にする / 大文字にする |
| `Ctrl+C` | 行コメントの切替 |

### 検索

| キー | 動作 |
| --- | --- |
| `/` / `?` | 前方 / 後方へ検索 |
| `n` / `N` | 次 / 前の一致 |
| `*` | 選択範囲（1 行以内）を検索語にする |

### その他

| キー | 動作 |
| --- | --- |
| `K` | ホバー（LSP） |
| `]d` / `[d` | 次 / 前の診断 |
| `]m` / `[m` | 次 / 前のエージェントの印。ファイルをまたいで進む（[後で見ての印](agent.ja.md#後で見ての印)） |

## マルチカーソル

| キー | 動作 |
| --- | --- |
| `C` | カーソルを下の行に複製 |
| `Alt+C`（大文字） | カーソルを上の行に複製 |
| `s` | 選択範囲を正規表現で分割し、一致ごとにカーソルを置く |
| `,` | カーソルを 1 つに戻す |

挿入・削除・`c` などの編集は、すべてのカーソルに適用します。
ステータスバーの右にカーソルの数が出ます。

## Space メニュー

`Space` を押してから、次のキーを押します。キーはすぐ動きます。ただしグループのキーを押すと次の一覧が出るので、その中のキーを押します（たとえば `Space b s` で保存）。メニューでは、グループのキーは名前が薄い色で、後ろに `›` が付きます。メニューには、今使えるキーだけが出ます（たとえば Markdown プレビューが全幅のときは、文字を書き換えるキーは出ません）。

| キー | 動作 |
| --- | --- |
| `Space f` | ファイルを開く（Quick Open） |
| `Space b` | グループ：バッファとファイル（下記） |
| `Space /` | プロジェクト全体を検索・置換（フローティング窓。[ファイルと検索](files.ja.md)） |
| `Space e` | ファイルツリーへ移動し、編集中のファイルを選ぶ |
| `Space t` | ターミナルの表示切替 |
| `Space m` | Markdown プレビューの切替（並べて表示 → 全幅 → 閉じる） |
| `Space a` | 現在の文脈をエージェントへ送る |
| `Space y` / `Space p` / `Space P` | システムのクリップボードへコピー / から貼り付け（後ろ / 前） |
| `Space r` | ヤンクの履歴（新しい順、50 件まで）を出し、選んだものを貼り付ける。`d` と `c` で消した文字も入る。一覧の下に全文が出る（長いときは `PgUp` / `PgDn` でスクロール）。`Enter` 後ろに貼る、`Shift+Enter` 前に貼る、`Ctrl+Y` システムのクリップボードへコピー。貼ったものは `p` でも続けて貼れる。履歴は終了すると消える |
| `Space l` | グループ：LSP（下記） |
| `Space k` | グループ：エージェントの印（下記） |
| `Space g` | グループ：差分モード（下記） |
| `Space v` | グループ：レビュー（比較元がプルリクエストの base のとき。[差分モード](review.ja.md)） |
| `Space w` | グループ：ウィンドウ（下記） |
| `Space o` | グループ：設定（下記） |
| `Space q` | グループ：終了（下記） |
| `Space ?` | コマンドパレット |

ホバーと行コメントの切替は、エディタの中の `K` と `Ctrl+C` です。

| グループ | キー |
| --- | --- |
| `Space b` バッファとファイル | `b` 開いているバッファの一覧（最近見た順）、`s` 保存、`S` すべて保存、`a` 別名で保存、`n` 新しいファイル、`d` 閉じる、`o` ほかを閉じる、`D` すべて閉じる、`r` ディスクから読み直す、`y` / `Y` 今のファイルの相対パス / 絶対パスをコピー |
| `Space l` LSP | `r` 名前の変更、`.` コードアクション（診断のヒントを適用する）、`s` / `S` シンボル一覧（ファイル内 / プロジェクト全体）、`d` 診断の一覧、`f` 整形、`p` 引数の案内、`R` 言語サーバーを再起動 |
| `Space k` 印 | `n` / `p` 次 / 前の印（`]m` / `[m` と同じ）、`d` カーソルの行の印を消す（見た）、`D` ファイルの印を全部消す、`l` 印の一覧（[後で見ての印](agent.ja.md#後で見ての印)） |
| `Space g` 差分モード | `p` 差分モード（比較元はプルリクエストの base）を開く / 閉じる、`h` 差分モード（比較元は `HEAD`）を開く / 閉じる、`x` 比べるものを切り替える（PR の base ← 作業ツリー → PR の base ← `HEAD` → `HEAD` ← 作業ツリー）、`c` CHANGES へ移動 |
| `Space w` ウィンドウ | `v` エディタを 2 つに分ける、`h` `l` `w` フォーカスを移す、`q` `o` 分割を閉じる、`r` リサイズモード、`b` ファイルツリーの表示切替 |
| `Space o` 設定 | `t` テーマを切り替える、`r` 設定ファイルを読み直す、`f` フォルダを信頼するかを聞く |
| `Space q` 終了 | `q` 終了（保存していないファイルがあれば終了しない）、`Q` 保存せずに終了、`w` すべて保存して終了、`r` 新しい版で始め直す（下） |

`Space q r` は、kisui-terminal のペインの中だけで使えます。kisui-terminal を更新しても、開いているエディタは、始めたときの版のまま動き続けます。`Space q r` を押すと、同じペインのまま、今入っている版に替わります。開いていたファイル・カーソル・選択・スクロールの位置・左右の分割・ファイルツリー・差分モードは元に戻ります。保存していないファイルか、送っていないレビューのコメントがあるときは、替わらずに断ります。取り消しの履歴は戻りません。エディタにつないでいた Claude Code は、つなぎ直してください。

## 挿入モード

文字を入力します。`Esc` でノーマルモードへ戻ります。

| キー | 動作 |
| --- | --- |
| `Ctrl+X` / `Ctrl+Space` | 補完を手動で出す |
| `Tab` / `Enter` | 補完を確定 |
| `Ctrl+W` / `Alt+Backspace` | 前の単語を削除 |
| `Ctrl+U` | 行頭までを削除 |

補完は `.` などの入力や、2 文字の入力で自動的に出ます。

関数の引数などの穴埋め（スニペット）を確定すると、最初の穴が選択されます。そのまま入力すると置き換わります。`Tab` で次の穴、`Shift+Tab` で前の穴へ移ります。最後の穴（または `$0`）に着くか `Esc` で終わります。同じ番号の穴は同時に書き換わります。穴の外へカーソルを動かしても終わります。

入力中に使えるそのほかのキーです。kisui-terminal のエディタのペインでは、`Ctrl` を少しの間押したままにすると、`Ctrl` と一緒に使えるキーの一覧が右下に出ます。離すと消えます。

| キー | 動作 |
| --- | --- |
| 矢印キー | 移動。`Shift` を足すと選択 |
| `Ctrl+B` / `Ctrl+F`、`Ctrl+P` / `Ctrl+N` | 左 / 右、上 / 下へ移動。補完の一覧が出ている間、`Ctrl+P` / `Ctrl+N` は候補を選ぶ |
| `Ctrl+A` / `Ctrl+E` | 行頭 / 行末（`Home` / `End` と同じ。行頭は、最初の空白でない文字、もう一度押すと 1 桁目） |
| `Ctrl+←` / `Ctrl+→`（`Alt+←` / `Alt+→`、`Alt+B` / `Alt+F`） | 単語単位で移動。`Shift` を足すと選択 |
| `Home` / `End` | 行頭 / 行末。`Shift` を足すと選択 |
| `Ctrl+Home` / `Ctrl+End` | ファイルの先頭 / 末尾。`Shift` を足すと選択 |
| `PgUp` / `PgDn` | 1 画面上 / 下。`Shift` を足すと選択 |
| `Alt+↑` / `Alt+↓` | 行を上 / 下へ移動 |
| `Alt+PgUp` / `Alt+PgDn` | 画面を半画面ぶん左 / 右へスクロールする。カーソルは動かさない。左端と、一番長い行の末尾が見えるところで止まる。マウスの横ホイールと `Shift` + ホイールでも同じ |
| `Ctrl+Z` | 元に戻す |
| `Ctrl+Y` / `Ctrl+Shift+Z` | やり直し |
| `Alt+Delete` | 次の単語を削除 |
| `Ctrl+C` / `Ctrl+V` | コピー / 貼り付け。選択がなければコピーは行全体 |
| `Ctrl+/` | 行コメントの切替 |

macOS では、`Cmd` のキーも VS Code と同じように使えます。kisui-terminal のエディタのペインと、`Cmd` のキーをプログラムに渡すターミナル（kitty keyboard protocol に対応したもの）で効きます。

| キー | 動作 |
| --- | --- |
| `Cmd+←` / `Cmd+→` | 行頭 / 行末。`Shift` を足すと選択 |
| `Cmd+↑` / `Cmd+↓` | ファイルの先頭 / 末尾。`Shift` を足すと選択 |
| `Cmd+Backspace` / `Cmd+Delete` | 行頭まで / 行末までを削除。行頭 / 行末では、前 / 次の行とつなぐ |
| `Cmd+A` / `Cmd+L` | すべて選択 / 行を選択 |
| `Cmd+C` / `Cmd+X` / `Cmd+V` | コピー / 切り取り / 貼り付け。選択がなければコピーと切り取りは行全体 |
| `Cmd+Z` / `Cmd+Shift+Z` | 元に戻す / やり直し |
| `Cmd+Enter` | 下に行を足して移る |
| `Cmd+/` | 行コメントの切替 |
| `Cmd+F` | ファイル内の検索 |
| `Cmd+S` | 保存（どのモードでも） |

## キーの差し替え

`~/.config/shijimi-editor/config.toml` の `[keys.normal]` `[keys.insert]` `[keys.select]` で、キーを差し替えられます。書き方は Helix の `config.toml` と同じです。

```toml
[keys.normal]
"C-s" = ":write"           # : コマンドも書ける
"H" = "goto_line_start"
"A-j" = "move_visual_line_down"
"d" = "delete_selection_noyank"
"q" = "no_op"              # キーを無効にする

[keys.select]
"j" = "extend_line_below"  # 選択モードだけで差し替える

[keys.insert]
"A-j" = "normal_mode"
```

- キーは `C-s`（Ctrl）、`A-x`（Alt）、`S-tab`（Shift）のように書きます。`C-A-x` のように重ねられます。特別なキーは Helix と同じ名前（`ret` `space` `tab` `esc` `backspace` `del` `ins` `left` `right` `up` `down` `home` `end` `pageup` `pagedown` `F1`〜`F12`）です。`-` は `minus`、`<` は `lt`、`>` は `gt`、`+` は `plus` と書きます。
- 値は、下の表のコマンド名か、`:` から始まるコマンド（`":write"` など。[:コマンド一覧](commands.ja.md)）です。
- `[keys.select]` は、`[keys.normal]` を土台にして、その上に重ねます。
- 名前の無いキー（`g` で始まる系列、`/` `n`、`Space` メニューのキー自身など）は、今のまま動きます。また `[keys.normal.g]` のような、キーを続けて押す系列の書き方はまだ使えません。
- `Ctrl+S` `Ctrl+Q` ``Ctrl+` `` など、どのモードでも効く操作のキーは差し替えられません。
- 知らないコマンド名やキー名を書くと、起動時（と `Space o r` のとき）にステータス行で知らせます。そのキーは既定のまま動きます。
- 安全のため、`[keys.*]` は `~/.config/shijimi-editor/config.toml`（と `config.local.toml`）からだけ読みます。プロジェクトの `.shijimi-editor/config.toml` に書いても無視します（`:sh` などを割り当てたリポジトリを開くだけで、プログラムが動くのを防ぐため）。
- `[keys.insert]` には、同じコマンド名か `:` コマンドを書けます。そのキーでは文字が入力されなくなります。

### 使えるコマンド名

「既定のキー」は差し替えないときのキーです。

移動：

| コマンド名 | 既定のキー |
| --- | --- |
| `move_char_left` / `move_char_right` | `h` `←` / `l` `→` |
| `move_visual_line_down` / `move_visual_line_up` | `j` `↓` / `k` `↑` |
| `move_line_down` / `move_line_up` | 上の 2 つと同じ動き（Helix と同じ名前で書けるように） |
| `move_next_word_start` / `move_next_long_word_start` | `w` / `W` |
| `move_prev_word_start` / `move_prev_long_word_start` | `b` / `B` |
| `move_next_word_end` / `move_next_long_word_end` | `e` / `E` |
| `goto_line_start` / `goto_line_end` | `Home` / `End` |
| `page_up` / `page_down` | `PgUp` `Ctrl+B` / `PgDn` `Ctrl+F` |
| `jump_backward` / `jump_forward` | `Ctrl+O` / `Tab` `Ctrl+I` |
| `goto_last_line` | `G` |

`move_*` は、選択モードのときだけ選択を広げます。`extend_*` は、いつでも選択を広げます（`extend_char_left` `extend_char_right` `extend_visual_line_down` `extend_visual_line_up` `extend_line_down` `extend_line_up` `extend_next_word_start` `extend_next_long_word_start` `extend_prev_word_start` `extend_prev_long_word_start` `extend_next_word_end` `extend_next_long_word_end` `extend_to_line_start` `extend_to_line_end`）。

選択：

| コマンド名 | 既定のキー |
| --- | --- |
| `extend_line_below` | `x` |
| `extend_to_line_bounds` | `X` |
| `select_all` | `%` |
| `collapse_selection` | `;` |
| `flip_selections` | `Alt+;` |
| `select_mode` | `v`（選択モードの切替） |
| `normal_mode` | `Esc` |
| `no_op` | なし（キーを無効にする） |

編集：

| コマンド名 | 既定のキー |
| --- | --- |
| `delete_selection` / `delete_selection_noyank` | `d` / `Alt+D` |
| `change_selection` / `change_selection_noyank` | `c` / `Alt+c` |
| `yank` | `y` |
| `paste_after` / `paste_before` | `p` / `P` |
| `replace_with_yanked` | `R` |
| `undo` / `redo` | `u` / `U` |
| `insert_mode` / `append_mode` | `i` / `a` |
| `insert_at_line_start` / `insert_at_line_end` | `I` / `A` |
| `open_below` / `open_above` | `o` / `O` |
| `repeat_last_insert` | `.` |
| `indent` / `unindent` | `>` / `<` |
| `join_selections` | `J` |
| `switch_case` | `~` |
| `switch_to_lowercase` / `switch_to_uppercase` | `` ` `` / `` Alt+` `` |
| `toggle_comments` | `Ctrl+C` |

Space メニューの操作とホバー:

| コマンド名 | 既定のキー | 補足 |
| --- | --- | --- |
| `hover` | `K` | ホバー情報を出す |
| `file_picker` | `Space f` | Quick Open（Helix ではファイルの一覧） |
| `buffer_picker` | `Space b b` | |
| `global_search` | `Space /` | プロジェクト全体を検索・置換 |
| `command_palette` | `Space ?` | |
| `yank_to_clipboard` | `Space y` | システムのクリップボードへコピー |
| `paste_clipboard_after` / `paste_clipboard_before` | `Space p` / `Space P` | |
| `yank_picker` | `Space r` | ヤンクの履歴 |
| `rename_symbol` | `Space l r` | |
| `code_action` | `Space l .` | |
| `symbol_picker` / `workspace_symbol_picker` | `Space l s` / `Space l S` | |
| `diagnostics_picker` | `Space l d` | |
| `goto_next_mark` / `goto_prev_mark` | `Space k n` / `Space k p` | 次 / 前の印（`]m` / `[m` も同じ） |
| `remove_mark` / `remove_file_marks` | `Space k d` / `Space k D` | カーソルの行の印 / ファイルの印を全部消す |
| `mark_picker` | `Space k l` | 印の一覧 |
| `jump_view_left` / `jump_view_right` | `Space w h` / `Space w l` | 左 / 右のエディタへフォーカスを移す |
| `rotate_view` | `Space w w` | もう一方のエディタへフォーカスを移す |
| `wclose` | `Space w q` | 分割を閉じる |
| `resize_window` | `Space w r` | リサイズモード |
| `toggle_sidebar` | `Space w b` | ファイルツリーの表示切替 |
| `save_as` | `Space b a` | パスを聞いて、そこへ保存する |
| `new_file` | `Space b n` | 名前を聞いてファイルを作る（`:new` は名前を引数で渡す） |
| `send_to_agent` | `Space a` | 現在の文脈をエージェントへ送る |
| `focus_file_tree` | `Space e` | ファイルツリーへ移動 |
| `toggle_diff_pr` | `Space g p` | 比較元が PR の base の差分モードを開く。開いていれば読み直す（閉じるのは `Space g q`） |
| `focus_changes` | `Space g c` | CHANGES へ移動 |
| `review_comment` / `review_file_comment` / `review_thread` | `Space v c` / `Space v C` / `Space v t` | 行へのコメント / ファイルへのコメント / スレッドを開く |
| `review_toggle_viewed` | `Space v v` | |
| `review_approve` / `review_request_changes` / `review_comment_only` | `Space v A` / `Space v R` / `Space v S` | レビューを送る |
| `copy_pr_url` / `open_pr_url` | `Space v y` / `Space v o` | |

テキストのタブにフォーカスがあり、Space メニューの同じ操作がそこで動くときだけ動きます。メニューにその操作が出ない状態（たとえば Markdown プレビューが全幅のときの `rename_symbol`）では、コマンドも何もしません。すでに `:` コマンドのある操作の名前は、ここにはありません。`:` コマンドは今も書けるからです（`"A-s" = ":write"`、`"A-t" = ":tree"`、`"A-b" = ":bc"`）。Space メニューのキー自身は差し替えられません。

数字を前に付ける回数指定と、複数のカーソルへの適用は、差し替えたキーでも同じように働きます。

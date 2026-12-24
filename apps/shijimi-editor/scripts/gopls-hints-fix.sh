#!/usr/bin/env bash
# gopls がヒント（診断）として出していて、クイックフィックスが付いているものを、全部の .go に当てる。
# エディタで、ヒントの出ている所の「クイックフィックス」を選ぶのと同じ。scripts/autofix.sh から呼ぶ。
#
# 当てるのは、ヒント 1 つにつき gopls が最初に出す修正（使われていない関数・型・変数の削除、
# 使われていない引数を _ にする、シンプルに書ける所の書き換えなど）。ただし SKIP に挙げた題の修正は当てない。
#
# gopls は動いている OS の build tag でしか見ないので、例えば macOS でだけ使う関数を「使われていない」として
# 消してしまう。そこで当てたあと、OS（GO_FIX_OSES。既定は "linux darwin"）の全部でビルドとテストのコンパイルが
# 通ることを確かめる。通らなければ、ファイルごとに当て直し、通るファイルの修正だけを残す。
#
# PR の CI（scripts/tidy.sh の scripts/gopls-fix.sh）は、安全と確かめた書き換えだけを当てる。こちらは毎日 main で動き、
# 直したあと nix flake check が通ったときだけ commit される（.github/workflows/autofix.yml）。
set -euo pipefail
# このスクリプトが置かれた scripts/ の親（go.mod のあるところ）で動く
cd "$(dirname "$0")/.."
export CGO_ENABLED=0
read -r -a oses <<<"${GO_FIX_OSES:-linux darwin}"

# 当てない修正の題（正規表現）。
# - staticcheck の QF1012（WriteString(fmt.Sprintf(...)) → fmt.Fprintf）: gopls 0.24 の修正は
#   fmt.Sprintf(f, args...) の ... を落とし、出力を変えてしまう
SKIP='^Use fmt\.Fprintf\('

compiles() {
	local os
	for os in "${oses[@]}"; do
		# -exec=true: テストを動かさず、コンパイルだけを確かめる（macOS のテストは Linux では動かせない）
		GOOS=$os go build ./... >/dev/null 2>&1 || return 1
		GOOS=$os go test -exec=true -run='^$' ./... >/dev/null 2>&1 || return 1
	done
}

# 1 つのファイルの修正を、当てるものが無くなるまで 1 つずつ当てる（gopls codeaction -exec は 1 回に 1 つ）
fix_file() {
	local f=$1 title pattern before
	for _ in $(seq 100); do
		title=$(gopls codeaction -kind=quickfix "$f" 2>/dev/null |
			sed -n 's/^[a-z]*\t"\(.*\)" \[quickfix\]$/\1/p' | sed 's/\\"/"/g' |
			grep -Ev "$SKIP" | head -n 1 || true)
		[ -n "$title" ] || return 0
		pattern="^$(sed 's/[][\\.*^$()+?{}|]/\\&/g' <<<"$title")\$"
		before=$(git diff -- . | md5sum)
		gopls codeaction -kind=quickfix -title="$pattern" -exec -write "$f" >/dev/null
		# 何も変わらない修正が出続けるときは、そこで止める
		[ "$(git diff -- . | md5sum)" != "$before" ] || return 0
	done
	echo "gopls-hints-fix: $f の修正が終わりません" >&2
	return 1
}

# 修正で使われなくなった import を消し（gopls の Organize Imports）、整える。消した宣言の跡の空行も詰める
tidy_changed() {
	local f out
	while IFS= read -r f; do
		[ -f "$f" ] || continue
		if ! out=$(gopls codeaction -kind=source.organizeImports -exec -write "$f" 2>&1); then
			case "$out" in
			*"no matching code action"*) ;;
			*) echo "$out" >&2 ;;
			esac
		fi
		gofmt -w "$f"
	done < <(git diff --name-only --relative -- '*.go')
}

# 当てた修正を戻すときに作業中の変更（index や追跡していないファイル）を壊さないよう、綺麗な作業ツリーでだけ動く
if [ -n "$(git status --porcelain)" ]; then
	echo "gopls-hints-fix: 作業中の変更があります。commit か stash してから回してください" >&2
	exit 1
fi

if ! compiles; then
	echo "gopls-hints-fix: 当てる前からコンパイルが通りません" >&2
	exit 1
fi

# ヒントの出ているファイルだけを見る。gopls check は開いたファイルのヒントも出す
files() {
	git ls-files -z --cached --others --exclude-standard '*.go' ':!:**/testdata/**' |
		xargs -0 gopls check -severity=hint 2>/dev/null |
		sed -n "s|^$PWD/\([^:]*\.go\):.*|\1|p" | sort -u
}

# 1 つ当てると、新しいヒントが出ることがある（消した関数だけが使っていた関数が、使われなくなるなど）。
# 何も変わらなくなるまで繰り返す。コンパイルが通らずに戻したファイルは、次からは見ない
rejected=()
# git stash create で取った状態に戻す（空なら HEAD に戻す）。始める前の作業ツリーが綺麗なこと（上）を前提に、
# 追跡しているファイルの作業ツリーだけを戻す
restore() {
	git checkout -- .
	[ -z "$1" ] || git stash apply -q "$1"
}
round() {
	local start snapshot f
	local -a todo=()
	start=$(git stash create) # 当てる前の状態（変更が無ければ空）
	mapfile -t todo < <(files | grep -vxF -f <(printf '%s\n' "${rejected[@]}" ""))
	[ "${#todo[@]}" -gt 0 ] || return 0
	for f in "${todo[@]}"; do
		fix_file "$f" || true
	done
	tidy_changed
	compiles && return 0

	# まとめては通らない。当てる前に戻し、ファイルごとに当てて、通るものだけを残す
	restore "$start"
	for f in "${todo[@]}"; do
		snapshot=$(git stash create)
		fix_file "$f" || true
		tidy_changed
		if ! compiles; then
			echo "::warning file=$f::gopls-hints-fix: 当てると Linux か macOS でコンパイルが通らないので、戻しました"
			rejected+=("$f")
			restore "$snapshot"
		fi
	done
}

for _ in $(seq 10); do
	before=$(git diff -- . | md5sum)
	round
	[ "$(git diff -- . | md5sum)" != "$before" ] || break
done

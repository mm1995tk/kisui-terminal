#!/usr/bin/env bash
# 文字のペイン（スクロールの試作。docs/design/gui-protocol.md の「文字のペイン（試作）」）を、普段の kisui-terminal と分けて試す。
#
#   nix develop --command scripts/try-text-pane.sh            # この PC のファイルだけ
#   nix develop --command scripts/try-text-pane.sh dev-vm     # ssh の行き先 dev-vm のファイルも
#
# kisui・shj・Window をこのソースから作って起動する。開いた Window のターミナルで `kisui open --text <ファイル>` を打つ。
# 普段使っている kisui serve・動いているシェル・タブの記録には触らない（kisui のチャンネルと Window の identifier を別にする）。
# 行き先には ~/.cache/kisui-try-text/ の kisui と shj だけを置く。要らなくなったら、そのフォルダを消す。
set -euo pipefail

cd "$(dirname "$0")/.."
host="${1:-}"
out="$PWD/target/try-text"
remote=".cache/kisui-try-text"

# build <フォルダ>：GOOS・GOARCH の kisui と shj を作る
build() {
  mkdir -p "$1"
  go build -ldflags "-X github.com/mm1995tk/kisui-terminal/core/buildinfo.Channel=try-text" -o "$1/kisui" ./cmd/kisui
  go build -o "$1/shj" ./apps/shijimi-editor/cmd/shj
}

build "$out/local"

if [ -n "$host" ]; then
  read -r os cpu <<<"$(ssh "$host" uname -sm | tail -n 1)"
  case "$os" in Linux) os=linux ;; Darwin) os=darwin ;; *) echo "unsupported OS: $os" >&2 && exit 1 ;; esac
  case "$cpu" in x86_64 | amd64) cpu=amd64 ;; aarch64 | arm64) cpu=arm64 ;; *) echo "unsupported CPU: $cpu" >&2 && exit 1 ;; esac
  GOOS=$os GOARCH=$cpu CGO_ENABLED=0 build "$out/$os-$cpu"
  # 前に試したものが動いていても置けるように、別の名前で送ってから入れ替える
  tar -C "$out/$os-$cpu" -cf - kisui shj |
    ssh "$host" "mkdir -p ~/$remote/new && tar -C ~/$remote/new -xf - && mv -f ~/$remote/new/kisui ~/$remote/new/shj ~/$remote/"
fi

if [ ! -f node_modules/.package-lock.json ] || [ package-lock.json -nt node_modules/.package-lock.json ]; then
  npm ci
fi
npm run tauri -- build --no-bundle --config '{"identifier":"dev.mm1995tk.kisui-terminal.try-text"}'

export SHIJIMI_KISUI="$out/local/kisui"
# ~ は行き先のシェルが展開する
export SHIJIMI_REMOTE_KISUI="~/$remote/kisui"
exec target/release/kisui-terminal

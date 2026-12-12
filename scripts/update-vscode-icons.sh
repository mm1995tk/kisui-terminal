#!/usr/bin/env bash
# ファイルツリーのアイコンの絵（app/src/ui/main-window/sidebar/file-tree/vscodeIcons.gen.ts）を作り直す。
# 絵は vscode-icons のもの（アイコンの絵は CC BY-SA 4.0、app/src/assets/vscode-icons-LICENSE.txt）。npm の @iconify-json/vscode-icons から取る。
# 使う絵は app/src/features/file-tree/icons.ts の対応表にあるものだけ。対応表を変えたら、これを動かし、nix fmt で整えてからコミットする（vscodeIcons.test.ts が表の漏れを見つける）。
set -euo pipefail
cd "$(git rev-parse --show-toplevel)"

version=${1:-1.2.105}
url="https://registry.npmjs.org/@iconify-json/vscode-icons/-/vscode-icons-${version}.tgz"

tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
curl --fail --silent --show-error --location --proto '=https' --proto-redir '=https' --max-time 120 -o "$tmp/pkg.tgz" "$url"
tar -xzf "$tmp/pkg.tgz" -C "$tmp" package/icons.json
node scripts/gen-vscode-icons.ts "$tmp/package/icons.json" "$version"

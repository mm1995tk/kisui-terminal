#!/usr/bin/env bash
# ファイルツリーのアイコンの絵（pane-apps/editor/gui/frontend/views/vscode_icons.gen.ts）を作り直す。
# 絵は vscode-icons のもの（アイコンの絵は CC BY-SA 4.0、app/desktop/src/assets/vscode-icons-LICENSE.txt）。npm の @iconify-json/vscode-icons から取る。
# 使う絵は pane-apps/editor/gui/frontend/features/file_icons.ts の対応表にあるものだけ。対応表を変えたら、これを動かし、nix fmt で整えてからコミットする（忘れると、絵の表の型が合わず、型の検査が止める）。
set -euo pipefail
cd "$(git rev-parse --show-toplevel)"

# 版を上げるときは、version と integrity（npm view @iconify-json/vscode-icons@<版> dist.integrity）を一緒に変える
version=1.2.105
integrity=sha512-NHiHqkRCptAYUNxIw+MoEab9BJciZI+f7opqslEWpHEFCTwALI87haHRzkwDf7j2l+FyKo8aFhkiB4lYQjVd6Q==
url="https://registry.npmjs.org/@iconify-json/vscode-icons/-/vscode-icons-${version}.tgz"

tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
curl --fail --silent --show-error --location --proto '=https' --proto-redir '=https' --max-time 120 -o "$tmp/pkg.tgz" "$url"
got="sha512-$(openssl dgst -sha512 -binary "$tmp/pkg.tgz" | openssl base64 -A)"
if [ "$got" != "$integrity" ]; then
  echo "update-vscode-icons: $url の sha512 が合いません（$got）。作り直しません" >&2
  exit 1
fi
tar -xzf "$tmp/pkg.tgz" -C "$tmp" package/icons.json
node scripts/gen-vscode_icons.ts "$tmp/package/icons.json" "$version"

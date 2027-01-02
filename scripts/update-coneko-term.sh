#!/usr/bin/env bash
# coneko-term を、出ている最新の版に上げる（npm の coneko-term と pane-apps/terminal/backend/emulator/wasm/ の crate をそろえて。AGENTS.md の「Dependencies」）。
# 毎日の .github/workflows/update-flake.yml が動かし、土曜の朝は開発の VM の release-gate が kisui-terminal の安定版を出す前に
# coneko-term の安定版のあとで動かす（platform の dotfiles/features/dev-vm-timers.nix の after と intake）。
# 上げたら emulator.wasm を作り直す（scripts/build-emulator.sh）。ここでは作らない。
#
# - 版は、npm と crates.io の両方に出ているものだけを取る（coneko-term の release.yml が両方に出す。片方だけ出た途中で
#   上げると、GUI と wasm の版がずれる）。今より新しくなければ何もしない。
# - package-lock.json は coneko-term の 2 か所だけを書き換える。npm install で作り直すと、この OS で使わない依存の行
#   （libc など）が消えるため。
# - Cargo.lock は cargo update -p coneko-term で上げる（coneko-term の依存が変われば、その行も動く）。
# - オーナー自身の crate なので、Dependabot の cooldown（7 日）を待たない（同梱する shj と同じ）。
#
# devShell（nix develop）の node・npm・cargo で動く。
set -euo pipefail
cd "$(git rev-parse --show-toplevel)"

current=$(sed -n 's/^coneko-term = "=\([0-9.]*\)"$/\1/p' pane-apps/terminal/backend/emulator/wasm/Cargo.toml)
if [ -z "$current" ]; then
  echo "update-coneko-term: pane-apps/terminal/backend/emulator/wasm/Cargo.toml から coneko-term の版を読めませんでした" >&2
  exit 1
fi

npm_version=$(npm view coneko-term version)
crate_version=$(cargo search coneko-term --limit 1 | sed -n 's/^coneko-term = "\([0-9.]*\)".*/\1/p')
if [ -z "$npm_version" ] || [ -z "$crate_version" ]; then
  echo "update-coneko-term: npm か crates.io から coneko-term の版を読めませんでした" >&2
  exit 1
fi
# 片方にしか出ていなければ、両方に出ている古いほうに合わせる
next=$(printf '%s\n%s\n' "$npm_version" "$crate_version" | sort -V | head -1)

if [ "$(printf '%s\n%s\n' "$current" "$next" | sort -V | tail -1)" = "$current" ]; then
  echo "coneko-term は $current のまま（出ている最新は npm $npm_version・crates.io $crate_version）"
  exit 0
fi

# 書き換えるのは coneko-term の行だけなので、npm の coneko-term に依存が増えた版は手で上げる
if [ -n "$(npm view "coneko-term@$next" dependencies)" ]; then
  echo "update-coneko-term: npm の coneko-term $next に依存があります。package-lock.json を手で作り直してください" >&2
  exit 1
fi
tarball=$(npm view "coneko-term@$next" dist.tarball)
integrity=$(npm view "coneko-term@$next" dist.integrity)

sed -i "s/^coneko-term = \"=$current\"$/coneko-term = \"=$next\"/" pane-apps/terminal/backend/emulator/wasm/Cargo.toml
NEXT=$next TARBALL=$tarball INTEGRITY=$integrity node -e '
  const fs = require("fs");
  const write = (f, j) => fs.writeFileSync(f, JSON.stringify(j, null, 2) + "\n");
  const pkg = JSON.parse(fs.readFileSync("package.json", "utf8"));
  pkg.dependencies["coneko-term"] = process.env.NEXT;
  write("package.json", pkg);
  const lock = JSON.parse(fs.readFileSync("package-lock.json", "utf8"));
  lock.packages[""].dependencies["coneko-term"] = process.env.NEXT;
  const entry = lock.packages["node_modules/coneko-term"];
  entry.version = process.env.NEXT;
  entry.resolved = process.env.TARBALL;
  entry.integrity = process.env.INTEGRITY;
  write("package-lock.json", lock);
'
cargo update -p coneko-term --precise "$next"

echo "coneko-term を $current から $next に上げた"

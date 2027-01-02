#!/usr/bin/env bash
# LSP がヒントとして出していて、自動で直せるもの（クイックフィックス）を当てる。毎日 main で .github/workflows/autofix.yml が動かし、直したものを main に commit する。
# 手元で動かすなら、devShell の中で scripts/autofix.sh（node_modules が要るので、先に npm ci）。
#
# PR の CI では動かさない（PR の CI を遅くしないため）。PR で確かめるのは scripts/tidy.sh の整形と書き換えだけ。
#
#   gopls-hints-fix   → gopls のヒントのクイックフィックスを当てる（使われていないコードの削除を含む。scripts/gopls-hints-fix.sh）
#   ts-unused-imports → 使われていない import を、TypeScript の言語サーバーの「Remove Unused Imports」で消す。
#                       TypeScript 7.0 の言語サーバーは、ほかのヒントには修正を出さない
#   cargo clippy      → rust-analyzer が出す clippy と rustc の警告のうち、機械で当てられる提案（machine-applicable）を当てる
#   build-emulator    → pane-apps/terminal/backend/emulator/wasm/ が変わったときだけ、emulator.wasm を作り直す（checks.emulator-wasm が見る）
#   deadnix           → Nix の使われていない let と引数を消す（nil・nixd が出すヒントと同じもの）。関数の引数の名前（{ pkgs, ... }:）は消さない。
#                       呼ぶ側（callPackage など）が名前で渡すので、消すと呼べなくなることがあるため
#   nix fmt           → 書き換えたものを整える。最後に置く
set -euo pipefail
cd "$(git rev-parse --show-toplevel)"

scripts/gopls-hints-fix.sh
node scripts/ts-unused-imports.mjs tsconfig.json pane-apps/browser/extension/tsconfig.json
cargo clippy --fix --allow-dirty --allow-staged --workspace --all-targets
if ! git diff --quiet -- pane-apps/terminal/backend/emulator/wasm; then
	scripts/build-emulator.sh
fi
git ls-files -z '*.nix' | xargs -0 deadnix --edit --no-lambda-pattern-names
nix fmt

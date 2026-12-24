#!/usr/bin/env bash
# LSP がヒントとして出していて、自動で直せるもの（クイックフィックス）を当てる。毎日 main で .github/workflows/autofix.yml が動かし、直したものを main に commit する。
# 手元で動かすなら nix run .#autofix。
#
# PR の CI では動かさない（PR の CI を遅くしないため）。PR で確かめるのは scripts/tidy.sh の整形と書き換えだけ。
#
#   gopls-hints-fix → gopls のヒントのクイックフィックスを当てる（使われていないコードの削除を含む。scripts/gopls-hints-fix.sh）
#   deadnix         → Nix の使われていない let と引数を消す（nil・nixd が出すヒントと同じもの）。
#                     関数の引数の名前（{ pkgs, ... }:）は消さない。呼ぶ側（callPackage など）が名前で渡すので、
#                     消すと呼べなくなることがあるため
#   nix fmt         → 書き換えたものを整える。最後に置く
set -euo pipefail
# nix run では store の中から動くので、$0 ではなく git でリポジトリの根を探す
cd "$(git rev-parse --show-toplevel)"

scripts/gopls-hints-fix.sh
git ls-files -z '*.nix' | xargs -0 deadnix --edit --no-lambda-pattern-names
nix fmt

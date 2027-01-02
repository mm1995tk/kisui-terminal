#!/usr/bin/env bash
# Workspace context の値に許す字の表を作り直す（決まりは app/core/contextrule）。
# app/core/contextrule/blank.tsv を変えたときと、Go を上げて Unicode の版が変わったときに動かし、変わったファイルをコミットする。
# 動かし方は、devShell の中で scripts/build-contextrule.sh。
#
# 作るもの:
#   app/core/contextrule/allowed.json                                もとの表（kisui が埋め込む）
#   app/desktop/src/features/workspace_context/allowed_chars.ts        画面の写し
#   app/desktop/native/src/context_rule_table.rs                  native 側の写し
# 写しがもとの表と同じことは、それぞれのテストが確かめる。
set -euo pipefail
cd "$(git rev-parse --show-toplevel)"
export CGO_ENABLED=0

go run ./app/core/contextrule/gen
nix fmt

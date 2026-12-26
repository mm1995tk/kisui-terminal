#!/usr/bin/env bash
# 今のブランチの commit を、GitHub の同じ名前のブランチに push する。main で動くワークフロー（autofix.yml・
# update-flake.yml）が、直して確かめて commit したあとに呼ぶ。
#
# 確かめる間に main が進むと、push は拒まれる。そのときは新しい main の上に載せ直し、もう一度確かめてから push する。
# GITHUB_TOKEN の push では main の CI が動かないので、確かめずには push しない。
# 確かめる間にまた進むことがあるので、5 回まで載せ直す。
#
# 終了コード 2: 同じ所が main でも変わっていて、載せ直せない。
set -euo pipefail
branch=$(git branch --show-current)

for _ in $(seq 5); do
	if git push origin "$branch"; then
		exit 0
	fi
	git fetch origin "$branch"
	if ! git rebase FETCH_HEAD; then
		git rebase --abort
		echo "push-with-rebase: 同じ所が $branch でも変わったので、載せ直せません" >&2
		exit 2
	fi
	nix flake check --print-build-logs || exit 1
done
git push origin "$branch"

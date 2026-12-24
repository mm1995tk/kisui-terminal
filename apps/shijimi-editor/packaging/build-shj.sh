#!/usr/bin/env bash
# Builds shj for every OS and CPU it is released for into OUT_DIR, as shj-<os>-<cpu>
# (shj-nightly-<os>-<cpu> on the nightly channel), with the os and cpu names npm uses.
# The npm packages (packaging/npm/pack.sh), the Releases of shj and the shj that
# kisui-terminal ships with (build.yml) are all made from these.
#
#   apps/shijimi-editor/packaging/build-shj.sh CHANNEL OUT_DIR
#
# CHANNEL is stable or nightly. The version is in ui/internal/buildinfo/VERSION, which the
# binary embeds. Needs go. Windows is left out: the build fails there (ui/tui/kitty uses
# unix.IoctlGetWinsize). macOS on Intel is not supported.
set -euo pipefail

usage="usage: apps/shijimi-editor/packaging/build-shj.sh stable|nightly OUT_DIR"
channel="${1:?$usage}"
out="${2:?$usage}"
case "$channel" in
  stable) channel="" ;;
  nightly) ;;
  *)
    echo "$usage" >&2
    exit 1
    ;;
esac

root="$(cd "$(dirname "$0")/.." && pwd)"
mkdir -p "$out"
out="$(cd "$out" && pwd)"

commit="$(git -C "$root" rev-parse --short HEAD)"
if [ -n "$(git -C "$root" status --porcelain)" ]; then
  commit="$commit-dirty"
fi
# The same ldflags as packaging/nix/shijimi-editor.nix, plus -s -w to drop the symbol table and DWARF
buildinfo="github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/ui/internal/buildinfo"
ldflags="-s -w -X $buildinfo.Commit=$commit -X $buildinfo.Channel=$channel"

# Go's GOOS/GOARCH next to the os/cpu names npm and Node.js use
for t in "linux amd64 linux x64" "linux arm64 linux arm64" "darwin arm64 darwin arm64"; do
  read -r goos goarch os cpu <<<"$t"
  (cd "$root" && GOOS="$goos" GOARCH="$goarch" CGO_ENABLED=0 \
    go build -trimpath -ldflags "$ldflags" -o "$out/shj${channel:+-$channel}-$os-$cpu" ./cmd/shj)
done

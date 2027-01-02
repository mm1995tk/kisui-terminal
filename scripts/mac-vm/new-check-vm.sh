#!/usr/bin/env bash
# macOS の確認用 VM（lume）を元イメージから作り直し、kisui-terminal の版と Firefox の拡張を入れる。
#
#   scripts/mac-vm/new-check-vm.sh [-y] [--tag TAG] [--extension ZIP] [--no-extension] [--config TOML]
#
# - 元イメージ（既定 kisui-vm-golden）は make-golden.sh で作る。Firefox（中身は Developer Edition）と
#   cua-driver が入っていて、署名の無い拡張を入れたままにできる。
# - 確認用 VM（既定 kisui-vm）は、あれば消して作り直す。中に残した設定やスクリーンショットも消える。
# - 確認用 VM の MAC アドレスを固定するので、同じホストでは IP アドレスが毎回同じになる（ホストの DHCP が
#   MAC アドレスごとに貸し出しを覚えているため）。何になるかは最後に出す。
# - TAG は GitHub の Release のタグ（既定 nightly）。その Release の .dmg を入れる。
# - 拡張は、指定が無ければ pane-apps/browser/extension/dist の一番新しい zip を入れる（npm run build:extension で作る）。
# - 設定は、指定が無ければ同じフォルダの config.local.toml を、VM の config.local.toml として入れる。
# - 確認用 VM の音は消す（ホストの Mac から鳴るため）。
# - 環境変数 GOLDEN・VM で、元イメージと確認用 VM の名前を変えられる。MAC で MAC アドレスを決められる。
#   MAC を固定するのは、VM が既定の kisui-vm のときか、MAC を指定したときだけ（同じ MAC アドレスの VM が
#   2 つ並ぶと、DHCP が同じ IP アドレスを両方に貸す）。
set -euo pipefail

REPO=mm1995tk/kisui-terminal
GOLDEN=${GOLDEN:-kisui-vm-golden}
VM=${VM:-kisui-vm}
# 確認用 VM の MAC アドレス。ホストの DHCP は、前にこの MAC アドレスに貸した IP アドレスを、また貸す。
# 既定の VM でなければ、指定が無い限り固定しない（元イメージを複製したときの MAC アドレスのまま）
if [ -z "${MAC:-}" ] && [ "$VM" = kisui-vm ]; then
  MAC=a6:91:68:b7:6a:5c
fi
MAC=${MAC:-}
EXT_ID=kisui-terminal@mm1995tk.github.io

tag=nightly
ext=""
no_ext=0
yes=0
cfg=""
while [ $# -gt 0 ]; do
  case "$1" in
  -y) yes=1 ;;
  --tag) tag=$2; shift ;;
  --extension) ext=$2; shift ;;
  --no-extension) no_ext=1 ;;
  --config) cfg=$2; shift ;;
  -h | --help) awk 'NR > 1 && !/^#/ { exit } NR > 1' "$0"; exit 0 ;;
  *) echo "知らない引数: $1" >&2; exit 2 ;;
  esac
  shift
done

here=$(cd "$(dirname "$0")" && pwd)
root=$(cd "$here/../.." && pwd)
cfg=${cfg:-$here/config.local.toml}
[ -f "$cfg" ] || { echo "設定のファイルがありません: $cfg" >&2; exit 1; }
if [ "$no_ext" = 0 ] && [ -z "$ext" ]; then
  ext=$(ls -t "$root"/pane-apps/browser/extension/dist/kisui-terminal-firefox-*.zip 2>/dev/null | head -1 || true)
  if [ -z "$ext" ]; then
    echo "拡張の zip がありません。npm run build:extension で作るか、--extension か --no-extension を付けてください。" >&2
    exit 1
  fi
fi

# shellcheck source=lib.sh
. "$here/lib.sh"

[ "$(vm_status "$GOLDEN")" = stopped ] || { echo "元イメージ $GOLDEN が無いか、止まっていません。" >&2; exit 1; }

# 1. 入れる版をホストに落として確かめる
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
echo "== $REPO の Release $tag を落とします"
gh release download "$tag" -R "$REPO" -p '*.dmg' -p SHA256SUMS -D "$work"
dmg=$(ls "$work"/*.dmg | head -1)
# SHA256SUMS に .dmg が載っていれば確かめる（今の Release は kisui と shj の単体のファイルだけを載せている）
if line=$(grep " $(basename "$dmg")\$" "$work/SHA256SUMS"); then
  (cd "$work" && echo "$line" | shasum -a 256 -c -)
fi

# 2. 確認用 VM を作り直す
if [ "$(vm_status "$VM")" != missing ]; then
  if [ "$yes" = 0 ]; then
    read -r -p "$VM を消して作り直します。中の設定も消えます。続けますか？ [y/N] " a
    [ "$a" = y ] || [ "$a" = Y ] || exit 1
  fi
  [ "$(vm_status "$VM")" = stopped ] || lume stop "$VM"
  lume delete "$VM" --force
fi
lume clone "$GOLDEN" "$VM"
[ -z "$MAC" ] || lume set "$VM" --mac-address "$MAC"
lume run "$VM" --detach --display none

echo "== $VM の起動を待ちます"
ip=$(wait_ssh "$VM")
vssh() { ssh "${VM_SSH_OPTS[@]}" "lume@$ip" "$@"; }

# 操作の警告音や動画の音がホストの Mac から鳴らないように、VM の中の音を消す
echo "== $VM の音を消します"
vssh 'set -e
osascript -e "set volume output volume 0" -e "set volume output muted true" -e "set volume alert volume 0"
for key in beep.feedback beep.volume uiaudio.enabled; do
  defaults write -g "com.apple.sound.$key" -int 0
done
osascript -e "get volume settings"'

# 3. kisui-terminal を入れ替える
echo "== $(basename "$dmg") を入れます"
vssh 'cat > /tmp/kisui.dmg' <"$dmg"
vssh 'set -e
hdiutil attach -nobrowse -quiet /tmp/kisui.dmg -mountpoint /tmp/kisui-dmg
app=$(ls -d /tmp/kisui-dmg/*.app | head -1)
rm -rf "/Applications/$(basename "$app")"
cp -R "$app" /Applications/
hdiutil detach -quiet /tmp/kisui-dmg
rm /tmp/kisui.dmg
echo "$(basename "$app") $(defaults read "/Applications/$(basename "$app")/Contents/Info.plist" CFBundleShortVersionString)"'

# 設定のフォルダの名前は、アプリの名前と同じ（kisui-terminal か kisui-terminal-nightly）
app=$(vssh 'basename "$(ls -d /Applications/kisui-terminal*.app | head -1)" .app')
echo "== 設定 $cfg を ~/.config/$app/config.local.toml に入れます"
vssh "mkdir -p ~/.config/$app && cat > ~/.config/$app/config.local.toml" <"$cfg"

# 4. Firefox の拡張を入れ替える（プロファイルの extensions に置くと、次に Firefox を開いたときに入る）
if [ "$no_ext" = 0 ]; then
  echo "== 拡張 $(basename "$ext") を入れます"
  vssh "cat > /tmp/ext.xpi" <"$ext"
  vssh "set -e
p=\$(ls -d ~/Library/Application\\ Support/Firefox/Profiles/*.dev-edition-default)
mkdir -p \"\$p/extensions\"
mv /tmp/ext.xpi \"\$p/extensions/$EXT_ID.xpi\""
fi

echo "== できました: $VM ($ip)"
echo "画面を見るには: lume attach $VM"

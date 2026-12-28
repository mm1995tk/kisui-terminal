#!/usr/bin/env bash
# allow.sh が VM の中で動かす本体。Mac 本体で直接動かさない。
# --check を付けると、設定を入れてよい VM かだけを確かめ、何も変えない。
set -euo pipefail

[ "$(sysctl -n kern.hv_vmm_present)" = 1 ] || { echo "VM の中ではないので、何もしません。" >&2; exit 1; }
[ "$(id -un)" = lume ] || { echo "ユーザーが lume ではないので、何もしません。" >&2; exit 1; }
csrutil status | grep -q 'status: disabled' || {
  echo "この VM は SIP が有効なので、許可を書けません。止めてから lume sip off で切ってください。" >&2
  exit 1
}
[ "${1:-}" != --check ] || exit 0
sudo -n true 2>/dev/null || { echo "この VM の sudo はパスワードを聞くので、設定を入れられません。" >&2; exit 1; }

# 1. 設定画面の変更でパスワードを聞かない（sudo の分は allow.sh が先に済ませている）
# 後ろの 2 つは、Privacy & Security のスイッチを切り替えるときに、設定画面がまとめて求める（macOS 26.5 で確認）
for right in system.preferences system.preferences.security \
  com.apple.DiskManagement.reserveKEK system.services.directory.configure; do
  sudo -n security authorizationdb write "$right" allow 2>/dev/null
done

# 2. 画面をロックしない・スリープしない
# ロックとスクリーンセーバーの設定は機械ごとに保存され、VM を複製すると引き継がれない。
# ログインするたびに書き直し、画面を点けたままにする（消えると、ロックしてパスワードを聞く）
sudo -n pmset -a displaysleep 0 sleep 0
agent="$HOME/Library/LaunchAgents/kisui-vm.no-lock.plist"
mkdir -p "$(dirname "$agent")"
cat >"$agent" <<'PLIST'
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
  <key>Label</key><string>kisui-vm.no-lock</string>
  <key>ProgramArguments</key>
  <array>
    <string>/bin/sh</string>
    <string>-c</string>
    <string>defaults -currentHost write com.apple.screensaver idleTime -int 0; defaults write com.apple.screensaver askForPassword -int 0; exec caffeinate -d</string>
  </array>
  <key>RunAtLoad</key><true/>
  <key>KeepAlive</key><true/>
</dict>
</plist>
PLIST
launchctl bootout "gui/$(id -u)/kisui-vm.no-lock" 2>/dev/null || true
for _ in 1 2 3 4 5; do launchctl bootstrap "gui/$(id -u)" "$agent" 2>/dev/null && break; sleep 1; done
launchctl print "gui/$(id -u)/kisui-vm.no-lock" >/dev/null

# 3. 許可を書く
db="/Library/Application Support/com.apple.TCC/TCC.db"
replayd="$HOME/Library/Group Containers/group.com.apple.replayd/ScreenCaptureApprovals.plist"
approvals=()

# 「署名の ID が同じ」だけを求める条件を、TCC.db に書く 16 進で出す。署名が無ければ NULL。
# 条件が空だと、画面収録を最初に使ったときに macOS がその時の署名の値を書き足し、作り直すと許可が外れる。
requirement() { # $1 = アプリか実行ファイルのパス
  local id
  id=$(codesign -dv "$1" 2>&1 | sed -n 's/^Identifier=//p' || true)
  if [ -z "$id" ]; then echo NULL; return; fi
  csreq -r="identifier \"$id\"" -b /tmp/kisui-csreq
  echo "X'$(xxd -p /tmp/kisui-csreq | tr -d '\n')'"
  rm /tmp/kisui-csreq
}

allow() { # $1 = client、$2 = 種類（0 はバンドル ID、1 はパス）、$3 = アプリか実行ファイルのパス
  local service csreq client=${1//\'/\'\'}
  csreq=$(requirement "$3")
  for service in Accessibility ScreenCapture PostEvent ListenEvent; do
    sudo -n sqlite3 "$db" "INSERT OR REPLACE INTO access
      (service, client, client_type, auth_value, auth_reason, auth_version, csreq, indirect_object_identifier_type, indirect_object_identifier, flags)
      VALUES ('kTCCService$service', '$client', $2, 2, 4, 1, $csreq, 0, 'UNUSED', 0);"
  done
  # 画面収録の許可とは別に、「bypass the system private window picker」の確認が初回と約 1 か月ごとに出る。
  # 答えた日時の記録を遠い先の日付にして、出さない
  approvals+=("$1")
  echo "許可: $1"
}

allow_path() {
  local path=${1%/} id
  [ -e "$path" ] || { echo "ありません: $path" >&2; return 1; }
  if [ -d "$path" ]; then
    id=$(defaults read "$path/Contents/Info.plist" CFBundleIdentifier)
    allow "$id" 0 "$path"
    # 確認の記録のキーは、バンドル ID のアプリ（cua-driver）と、file:// の URL のアプリ（ad hoc 署名のもの）が
    # あるので、両方書く
    approvals+=("$(osascript -l JavaScript -e 'ObjC.import("Foundation"); function run(a) { return $.NSURL.fileURLWithPath(a[0]).absoluteString.js }' "$path")")
  else
    allow "$path" 1 "$path"
  fi
}

allow_path /usr/libexec/sshd-keygen-wrapper
[ ! -d /Applications/CuaDriver.app ] || allow_path /Applications/CuaDriver.app
for p in "$@"; do allow_path "$p"; done

# 動いている replayd は、覚えている古い記録を後から書き戻すので、書く前に止める（要るときに macOS が起動し直す）
killall -9 replayd 2>/dev/null || true
mkdir -p "$(dirname "$replayd")"
[ -f "$replayd" ] || plutil -create xml1 "$replayd"
far=2099-01-01T00:00:00Z
for client in "${approvals[@]}"; do
  # plutil ではキーの中の「.」が区切りになるので、「\\.」と書く
  plutil -replace "${client//./\\.}" -xml "<dict>
    <key>kScreenCaptureAlertableUsageCount</key><integer>1</integer>
    <key>kScreenCaptureApprovalLastAlerted</key><date>$far</date>
    <key>kScreenCaptureApprovalLastUsed</key><date>$far</date>
    <key>kScreenCapturePrivacyHintDate</key><date>$far</date>
    <key>kScreenCapturePrivacyHintPolicy</key><integer>2592000</integer>
  </dict>" "$replayd"
done

# 設定と許可を読み直させる（どれも、要るときに macOS が起動し直す）
killall cfprefsd replayd 2>/dev/null || true
sudo -n killall tccd 2>/dev/null || true

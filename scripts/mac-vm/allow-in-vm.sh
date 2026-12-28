#!/usr/bin/env bash
# allow.sh が VM の中で動かす本体。Mac 本体で直接動かさない。
set -euo pipefail

[ "$(sysctl -n kern.hv_vmm_present)" = 1 ] || { echo "VM の中ではないので、何もしません。" >&2; exit 1; }
[ "$(id -un)" = lume ] || { echo "ユーザーが lume ではないので、何もしません。" >&2; exit 1; }
csrutil status | grep -q 'status: disabled' || {
  echo "この VM は SIP が有効なので、許可を書けません。止めてから lume sip off で切ってください。" >&2
  exit 1
}
sudo -n true 2>/dev/null || { echo "この VM の sudo はパスワードを聞くので、設定を入れられません。" >&2; exit 1; }

# 1. パスワードを聞かない
printf 'lume ALL=(ALL) NOPASSWD: ALL\n' >/tmp/kisui-sudoers
sudo -n visudo -cqf /tmp/kisui-sudoers
sudo -n install -m 0440 -o root -g wheel /tmp/kisui-sudoers /etc/sudoers.d/kisui-vm
rm /tmp/kisui-sudoers
for right in system.preferences system.preferences.security; do
  sudo -n security authorizationdb write "$right" allow 2>/dev/null
done

# 2. 画面をロックしない・スリープしない
defaults -currentHost write com.apple.screensaver idleTime -int 0
defaults write com.apple.screensaver askForPassword -int 0
sudo -n pmset -a displaysleep 0 sleep 0

# 3. 許可を書く
db="/Library/Application Support/com.apple.TCC/TCC.db"
replayd="$HOME/Library/Group Containers/group.com.apple.replayd/ScreenCaptureApprovals.plist"
approvals=()

allow() { # $1 = client、$2 = 種類（0 はバンドル ID、1 はパス）
  local service client=${1//\'/\'\'}
  for service in Accessibility ScreenCapture PostEvent ListenEvent; do
    sudo -n sqlite3 "$db" "INSERT OR REPLACE INTO access
      (service, client, client_type, auth_value, auth_reason, auth_version, csreq, indirect_object_identifier_type, indirect_object_identifier, flags)
      VALUES ('kTCCService$service', '$client', $2, 2, 4, 1, NULL, 0, 'UNUSED', 0);"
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
    allow "$id" 0
  else
    allow "$path" 1
  fi
}

allow /usr/libexec/sshd-keygen-wrapper 1
[ ! -d /Applications/CuaDriver.app ] || allow_path /Applications/CuaDriver.app
for p in "$@"; do allow_path "$p"; done

mkdir -p "$(dirname "$replayd")"
[ -f "$replayd" ] || plutil -create xml1 "$replayd"
for client in "${approvals[@]}"; do
  # キーの中の「.」は、PlistBuddy では区切りにならない
  /usr/libexec/PlistBuddy -c "Delete :'$client'" "$replayd" >/dev/null 2>&1 || true
  /usr/libexec/PlistBuddy \
    -c "Add :'$client' dict" \
    -c "Add :'$client':kScreenCaptureAlertableUsageCount integer 1" \
    -c "Add :'$client':kScreenCaptureApprovalLastAlerted date Thu Jan 01 00:00:00 UTC 2099" \
    -c "Add :'$client':kScreenCaptureApprovalLastUsed date Thu Jan 01 00:00:00 UTC 2099" \
    -c "Add :'$client':kScreenCapturePrivacyHintDate date Thu Jan 01 00:00:00 UTC 2099" \
    -c "Add :'$client':kScreenCapturePrivacyHintPolicy integer 2592000" "$replayd"
done

# 設定と許可を読み直させる（どれも、要るときに macOS が起動し直す）
killall cfprefsd replayd 2>/dev/null || true
sudo -n killall tccd 2>/dev/null || true

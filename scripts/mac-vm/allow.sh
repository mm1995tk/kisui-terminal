#!/usr/bin/env bash
# 確認用 VM（lume）で、パスワードも macOS の許可も聞かれないようにする。動いている VM に ssh で設定を入れる。
#
#   scripts/mac-vm/allow.sh <VM の名前> [<VM の中のアプリか実行ファイルのパス>...]
#
# - パスの指定が無くても、次は毎回入れる（何度動かしても同じ結果になる）。
#   - sudo と、設定画面（Privacy & Security）の変更で、パスワードを聞かない。画面をロックしない。
#   - cua-driver と、ssh から起動したもの（許可の持ち主は sshd-keygen-wrapper になる）に、
#     Accessibility・画面収録・キーとマウスの送り出しと読み取りを許す。
# - パスを足すと、それにも同じ許可を出す。.app はバンドル ID、ほかはパスで登録する。求めるのは
#   署名の ID が同じことだけなので、同じ ID・同じパスで作り直しても許可は残る。
# - 許可は macOS の許可の一覧（TCC.db）に直接書く。macOS の保護（SIP）が切れている VM でだけ書けるので、
#   切れていなければ何も変えずに止まる。lume の macos-tahoe-cua のイメージは、最初から切れている。
# - この Mac 本体には何もしない。人が使う Mac では使わないこと。
set -euo pipefail

case "${1:-}" in
"" | -h | --help) awk 'NR > 1 && !/^#/ { exit } NR > 1' "$0"; exit 0 ;;
esac
vm=$1
shift

# shellcheck source=lib.sh
. "$(cd "$(dirname "$0")" && pwd)/lib.sh"

[ "$(vm_status "$vm")" = running ] || { echo "VM $vm が動いていません。" >&2; exit 1; }
ip=$(wait_ssh "$vm")

# 設定を入れてよい VM かを、sudo の設定も含めて何も変えないうちに確かめる
ssh "${VM_SSH_OPTS[@]}" "lume@$ip" 'bash -s -- --check' <"$(dirname "$0")/allow-in-vm.sh"

# sudo がまだパスワードを聞く VM では、最初の 1 回だけ、端末で人が入れる。以後と、複製した VM では聞かれない
if ! ssh "${VM_SSH_OPTS[@]}" "lume@$ip" 'sudo -n true' </dev/null 2>/dev/null; then
  [ -t 0 ] || {
    echo "$vm の sudo がパスワードを聞きます。端末で人が $0 $vm を 1 回動かし、VM のユーザー lume のパスワードを入れてください。" >&2
    exit 1
  }
  echo "== VM のユーザー lume のパスワードを 1 回だけ入れてください（配布イメージの既定は lume）"
  ssh "${VM_SSH_OPTS[@]}" -tt "lume@$ip" 'f=$(mktemp) && echo "lume ALL=(ALL) NOPASSWD: ALL" >"$f" &&
    sudo visudo -cqf "$f" && sudo install -m 0440 -o root -g wheel "$f" /etc/sudoers.d/kisui-vm && rm "$f"'
fi

# 引数は、VM のシェルで 1 つずつの語に戻るように包んで渡す
args=""
for a in "$@"; do args+=" $(printf '%q' "$a")"; done
# shellcheck disable=SC2029
ssh "${VM_SSH_OPTS[@]}" "lume@$ip" "bash -s --$args" <"$(dirname "$0")/allow-in-vm.sh"

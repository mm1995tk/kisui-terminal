# macOS の確認用 VM

macOS で kisui-terminal の版を確かめるための VM（[lume](https://github.com/trycua/cua/tree/main/libs/lume)）を、
毎回同じ状態から作るスクリプト。Firefox と拡張を毎回入れ直さずに済む。

## 使い方

```sh
npm run build:extension               # 拡張の zip を pane-apps/browser/extension/dist に作る
scripts/mac-vm/new-check-vm.sh        # kisui-vm を作り直し、nightly と拡張と設定を入れる
lume attach kisui-vm                  # 画面を見る
```

- 別の Release を入れるときは `--tag v0.2.0`。
- 設定を変えるときは `--config <ファイル>`（既定はこのフォルダの `config.local.toml`）。
- `kisui-vm` は毎回消して作り直す。中に残した設定や作業は消える。
- `kisui-vm` の音は消してある（VM の音はホストの Mac から鳴るため）。音を確かめるときは、VM の中で音量を上げる。
- 環境変数 `VM` で確認用 VM の名前を変えられる。名前を変えたときは、`MAC` を指定しない限り MAC アドレスを
  固定しない（同じ MAC アドレスの VM が 2 つ並ぶと、同じ IP アドレスが貸される）。
- `kisui-vm` の MAC アドレスを固定しているので、同じホストでは IP アドレスが毎回同じになる（ホストの DHCP が
  MAC アドレスごとに貸し出しを `/var/db/dhcpd_leases` に覚えているため）。何になるかはスクリプトの最後に出る。
  cua-driver の MCP（`ssh lume@<IP アドレス> /Users/lume/.local/bin/cua-driver mcp`）の接続先は、1 度合わせれば
  変えずに使える。ほかのホストで初めて動かしたときや、貸し出しの記録が消えた後は、別の IP アドレスになる。

## パスワードと許可を聞かれないようにする

`kisui-vm-golden` とその複製では、sudo も、設定画面の変更も、画面収録や Accessibility の許可も、人に聞かない。
`make-golden.sh` が `allow.sh` で設定している。

確かめる道具（画面を撮る・キーを送るアプリなど）を足すときは、動いている VM に入れてから、次で許可を出す。

```sh
scripts/mac-vm/allow.sh kisui-vm /Users/lume/Applications/Measure.app
```

- `.app` はバンドル ID、ほかの実行ファイルはパスで許可する。同じ ID・同じパスなら、作り直しても許可は残る。
- ssh から直接起動した実行ファイルは、許可を足さなくても動く。
- `allow.sh` は、macOS の保護（SIP）が切れている VM でだけ動く。lume の `macos-tahoe-cua` は最初から切れている。
  ほかのイメージでは、VM を止めて `lume sip off <VM の名前>` で切る。
- sudo がまだパスワードを聞く VM では、最初の 1 回だけ、端末で `lume` のパスワードを聞く。`kisui-vm-base` に
  この設定が入っていれば、`kisui-vm-golden` を作り直すときも聞かれない。

## 3 つの VM

| VM                | 中身                                                                                                                                                                                           | 作り方            |
| ----------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ----------------- |
| `kisui-vm-base`   | 元になる macOS（Firefox が入っていても、`make-golden.sh` が入れ直す）。ユーザー `lume` への ssh の鍵と、`~/.local/bin/cua-driver`（画面の操作の権限を許したもの）。sudo はパスワードを聞かない | 手で作る          |
| `kisui-vm-golden` | base に、Firefox（Developer Edition を `Firefox.app` の名前で）、署名の無い拡張を許す設定、Firefox のプロファイル、`allow.sh` の設定を足したもの                                               | `make-golden.sh`  |
| `kisui-vm`        | golden の複製に、確かめる版と拡張と設定を入れたもの                                                                                                                                            | `new-check-vm.sh` |

複製は APFS の複製なので、すぐ終わり、ディスクもほとんど使わない。

## Firefox を Developer Edition にする理由

- 確かめるのは、`npm run build:extension` で手元に作った拡張（まだ addons.mozilla.org に出していない版）で、
  これには署名が無い。普通の Firefox は、署名の無い拡張を about:debugging から一時的にしか入れられず、
  Firefox を閉じると消える。
- Developer Edition は `xpinstall.signatures.required` を false にでき、プロファイルの `extensions` に置いた
  拡張を入れたままにできる。
- kisui-terminal は `open -a Firefox` で Firefox を開くので、`Firefox.app` という名前で入れる。

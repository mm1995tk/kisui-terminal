# shijimi-editor（shj）のパッケージ。安定版（shj）と nightly 版（shj-nightly）は同じプログラムで、channel だけが違う
# （2 つを並べて入れられるように、設定とソケットの置き場の名前が変わる。support/buildinfo）。
#
# go.mod はリポジトリの根に 1 つだけあり、kisui と共有する。ソースは pane-apps/editor/ と入り口（cmd/shj・cmd/internal）と support/ と go.mod だけを渡すので、
# kisui のコードを import するとビルドが落ちる。kisui だけを変えても、ここは作り直さない。
{
  pkgs,
  go,
  commit,
  # コミットの日付（yyyymmddHHMMSS）。nightly の版に使う
  lastModifiedDate,
  channel ? "",
}:
let
  inherit (pkgs) lib;
  root = ../..;
  # shj の版。書いてあるのはこのファイルだけで、shj も自分に埋め込む（kisui-terminal の版とは別）
  version = lib.fileContents ../../pane-apps/editor/VERSION;
  suffix = lib.optionalString (channel != "") "-${channel}";
  bin = "shj${suffix}";
  alias = "shijimi${suffix}";
  module = "github.com/mm1995tk/kisui-terminal";
in
pkgs.buildGoApplication {
  inherit go;
  pname = alias;
  # nightly は X.Y.Z に -nightly、コミットの日付、ハッシュを付ける（npm の版と同じ。packaging/npm/pack.sh）
  version =
    if channel == "" then
      version
    else
      "${version}-${channel}.${builtins.substring 0 8 lastModifiedDate}.${commit}";
  pwd = root;
  src = lib.fileset.toSource {
    inherit root;
    fileset = lib.fileset.unions [
      (root + "/go.mod")
      (root + "/go.sum")
      (root + "/.golangci.yml")
      # gui/frontend/ と gui/schema/wire.ts は kisui-terminal の Window が使う TypeScript
      (lib.fileset.difference (root + "/pane-apps/editor") (
        lib.fileset.unions [
          (root + "/pane-apps/editor/gui/frontend")
          (root + "/pane-apps/editor/gui/schema/wire.ts")
        ]
      ))
      (root + "/cmd/shj")
      (root + "/cmd/internal")
      # kisui-terminal と共有するもの（どちらのアプリも import しない）
      # support/ui は kisui の Window の画面の部品で、shj は使わない
      (lib.fileset.difference (root + "/support") (root + "/support/ui"))
    ];
  };
  modules = root + "/gomod2nix.toml";
  subPackages = [ "cmd/shj" ];
  CGO_ENABLED = 0;
  ldflags = [
    "-X ${module}/support/buildinfo.Commit=${commit}"
    "-X ${module}/support/buildinfo.Channel=${channel}"
  ];
  # 同じ実行ファイルを shijimi（nightly 版は shijimi-nightly）の名前でも呼べるようにする
  postInstall = ''
    ${lib.optionalString (bin != "shj") "mv $out/bin/shj $out/bin/${bin}"}
    ln -s ${bin} $out/bin/${alias}
  '';
  meta = {
    description = "VS Code-style terminal IDE with Helix keybindings";
    license = lib.licenses.mit;
    mainProgram = bin;
  };
}

# 外のブラウザの拡張機能（pane-apps/browser/extension/。パスキーのログインの Cookie を kisui-terminal に送る）。
# 出力は Firefox のフォルダと、addons.mozilla.org に上げる zip（node pane-apps/browser/extension/build.mjs と同じもの）。
# 依存は Node だけ（npm の依存は使わない）。テスト（npm run test:extension）は checks.web-test が回す
{ pkgs }:
let
  fs = pkgs.lib.fileset;
in
pkgs.stdenvNoCC.mkDerivation {
  pname = "kisui-terminal-extension";
  version =
    (builtins.fromJSON (builtins.readFile ../../pane-apps/browser/extension/manifest.json)).version;
  src = fs.toSource {
    root = ../..;
    fileset = ../../pane-apps/browser/extension;
  };
  nativeBuildInputs = [ pkgs.nodejs_26 ];
  dontConfigure = true;
  buildPhase = ''
    runHook preBuild
    node pane-apps/browser/extension/build.mjs "$PWD/build"
    runHook postBuild
  '';
  installPhase = ''
    runHook preInstall
    cp -r build $out
    runHook postInstall
  '';
}

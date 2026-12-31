# 外のブラウザの拡張機能（apps/browser/extension/。パスキーのログインの Cookie を kisui-terminal に送る）。
# 出力は Firefox のフォルダと、addons.mozilla.org に上げる zip（node apps/browser/extension/build.mjs と同じもの）。
# テスト（npm run test:extension と同じ）も回す。依存は Node だけ（npm の依存は使わない）
{ pkgs }:
let
  fs = pkgs.lib.fileset;
in
pkgs.stdenvNoCC.mkDerivation {
  pname = "kisui-terminal-extension";
  version =
    (builtins.fromJSON (builtins.readFile ../../apps/browser/extension/manifest.json)).version;
  src = fs.toSource {
    root = ../..;
    fileset = fs.unions [
      ../../apps/browser/extension
      # テストが、受け口の許す Firefox の拡張機能の id を読む
      ../../apps/browser/ui/gui/shell/src/passkey.rs
    ];
  };
  nativeBuildInputs = [ pkgs.nodejs_26 ];
  dontConfigure = true;
  buildPhase = ''
    runHook preBuild
    node apps/browser/extension/build.mjs "$PWD/build"
    runHook postBuild
  '';
  doCheck = true;
  checkPhase = ''
    runHook preCheck
    node --test "apps/browser/extension/**/*.test.ts"
    runHook postCheck
  '';
  installPhase = ''
    runHook preInstall
    cp -r build $out
    runHook postInstall
  '';
}

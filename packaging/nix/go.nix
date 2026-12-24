# kisui と shj のビルド・テスト・devShell で使う Go と、それに合わせた gopls・golangci-lint。
#
# Go の版を宣言するのは go.mod の go の行だけ。ここも CI（build.yml）も、版はそこから読む。
# その版（Go 1.28 の rc）は nixpkgs にまだ無い（go_1_27 まで）ので、go_1_27 のソースを差し替えて作る。
# nixpkgs に go_1_28 が入ったら、go はそれを使い、このファイルの差し替えは要るものだけを残す。
{ pkgs }:
let
  inherit (pkgs) lib;
  version = lib.removePrefix "go " (
    lib.findFirst (lib.hasPrefix "go ") (throw "go.mod に go の行がありません") (
      lib.splitString "\n" (builtins.readFile ../../go.mod)
    )
  );
  # Go 1.28 をビルドするには Go 1.26 以上が要る。nixpkgs が go_1_27 のビルドに使う 1.24 では足りない
  bootstrap = pkgs.buildPackages.go_1_27;
  go = pkgs.go_1_27.overrideAttrs (old: {
    inherit version;
    src = pkgs.fetchurl {
      url = "https://go.dev/dl/go${version}.src.tar.gz";
      # go.mod の版を上げたら、その版のソースのものに替える（替えないと、ダウンロードの検査で落ちる）
      hash = "sha256-WjA0uqkrYviRZcYglKNGNDQ4v1fraTjvYHZ4Ndot3cI=";
    };
    env = old.env // {
      GOROOT_BOOTSTRAP = "${bootstrap}/share/go";
    };
    disallowedReferences = [ bootstrap ];
  });
  buildGoModule = pkgs.buildGo127Module.override { inherit go; };
in
{
  inherit go;

  # gopls は、自分をビルドした Go より新しいコードを読めない。go と同じ Go でビルドする。
  # 0.24（nixpkgs の版）は Go 1.28 のコンパイラが書き出す型の情報を読めないので、0.25 にする。
  # nixpkgs が 0.25 以上になれば、版の差し替えは消してよい。
  gopls = (pkgs.gopls.override { buildGoLatestModule = buildGoModule; }).overrideAttrs (old: {
    version = "0.25.0";
    # Go のモジュールのプロキシが配る zip（gopls のモジュールだけが入っている）
    src = pkgs.fetchurl {
      url = "https://proxy.golang.org/golang.org/x/tools/gopls/@v/v0.25.0.zip";
      hash = "sha256-B+eoNM+jGaN59m4XioKTeYDFj3QBVKt2Do3ekF8r2Ak=";
    };
    nativeBuildInputs = old.nativeBuildInputs ++ [ pkgs.unzip ];
    sourceRoot = "golang.org/x/tools/gopls@v0.25.0";
    modRoot = "./";
    vendorHash = "sha256-fPnB0e+WJRNpL3ue7tbMFwqT3tMOzISfxFurx3yUGUw=";
  });

  # golangci-lint（.golangci.yml）。golangci-lint は自分をビルドした Go より新しい go.mod の版を検査しないので、
  # go と同じ Go でビルドする。2.16.0 の golang.org/x/tools（0.53）は Go 1.28 のコンパイラが書き出す型の情報を
  # 読めないので、パッチで 0.54 にする。nixpkgs の golangci-lint が 0.54 以上を使うようになれば、パッチは消してよい。
  golangci-lint =
    (pkgs.golangci-lint.override { buildGo127Module = buildGoModule; }).overrideAttrs
      (_: {
        patches = [ ./golangci-lint-go1.28.patch ];
        vendorHash = "sha256-n1yM0fiFintoL+tsNLfOQAlT11QoHugKEmxHNaKwruI=";
      });
}

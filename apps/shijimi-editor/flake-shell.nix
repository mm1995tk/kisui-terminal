{
  pkgs,
  project-name,
  go,
  golangci-lint,
  ...
}:
let
  goEnv = pkgs.mkGoEnv {
    pwd = ./.;
    inherit go;
  };
in
{
  default = pkgs.mkShell {
    buildInputs = [
      goEnv
      pkgs.gomod2nix
      pkgs.gopls
      golangci-lint
      pkgs.git
      # packaging/npm/pack.sh
      pkgs.nodejs_26
    ];

    CGO_ENABLED = "0";
    PROJECT_NAME = project-name;
  };
}

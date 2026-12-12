{
  pkgs,
  project-name,
  go,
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
      pkgs.git
      # packaging/npm/pack.sh
      pkgs.nodejs_26
    ];

    CGO_ENABLED = "0";
    PROJECT_NAME = project-name;
  };
}

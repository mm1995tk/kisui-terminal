# home-manager module: programs.shijimi-editor
self:
{
  config,
  lib,
  pkgs,
  ...
}:
let
  cfg = config.programs.shijimi-editor;
  toml = pkgs.formats.toml { };
  # The nightly package is shj-nightly and reads its config from shijimi-editor-nightly/,
  # so the directory follows the package's main program (see internal/buildinfo).
  bin = cfg.package.meta.mainProgram or "shj";
  configDir = "shijimi-editor${lib.removePrefix "shj" bin}";
in
{
  imports = [
    # The options of kisui-terminal are in the module next to this one, homeManagerModules.kisui-terminal (programs.kisui-terminal).
    (lib.mkRemovedOptionModule [ "programs" "shijimi-editor" "kisui-terminal" ]
      "kisui-terminal has a module of its own: import homeManagerModules.kisui-terminal of github:mm1995tk/kisui-terminal and set programs.kisui-terminal.enable."
    )
    (lib.mkRemovedOptionModule [ "programs" "shijimi-editor" "gui" ]
      "kisui-terminal has a module of its own: import homeManagerModules.kisui-terminal of github:mm1995tk/kisui-terminal and set programs.kisui-terminal.enable."
    )
    (lib.mkRemovedOptionModule [ "programs" "shijimi-editor" "herdr" ]
      "shijimi-editor no longer creates a pane in herdr, so there is no pane for a key of herdr to hide. Remove this option and `keysCommand` from your herdr config."
    )
  ];

  options.programs.shijimi-editor = {
    enable = lib.mkEnableOption "shijimi";

    package = lib.mkOption {
      type = lib.types.package;
      default = self.packages.${pkgs.stdenv.hostPlatform.system}.shijimi-editor;
      defaultText = lib.literalExpression "kisui-terminal.packages.\${system}.shijimi-editor";
      description = "The shijimi package to install.";
    };

    settings = lib.mkOption {
      type = toml.type;
      default = { };
      example = lib.literalExpression ''
        {
          editor.line-number = "relative";
        }
      '';
      description = "Written to {file}`$XDG_CONFIG_HOME/shijimi-editor/config.toml` (the same way of writing as Helix's config.toml; keys shijimi-editor does not read are ignored with a warning), or {file}`shijimi-editor-nightly/config.toml` for the nightly package.";
    };

    languages = lib.mkOption {
      type = toml.type;
      default = { };
      example = lib.literalExpression ''
        {
          language-server.gopls.command = "gopls";
          language = [{ name = "go"; language-servers = ["gopls"]; }];
        }
      '';
      description = "Written to {file}`$XDG_CONFIG_HOME/shijimi-editor/languages.toml` (the same way of writing as Helix's languages.toml; keys shijimi-editor does not read are ignored with a warning), or {file}`shijimi-editor-nightly/languages.toml` for the nightly package.";
    };
  };

  config = lib.mkIf cfg.enable {
    home.packages = [ cfg.package ];
    xdg.configFile."${configDir}/config.toml" = lib.mkIf (cfg.settings != { }) {
      source = toml.generate "shijimi-config.toml" cfg.settings;
    };
    xdg.configFile."${configDir}/languages.toml" = lib.mkIf (cfg.languages != { }) {
      source = toml.generate "shijimi-languages.toml" cfg.languages;
    };
  };
}

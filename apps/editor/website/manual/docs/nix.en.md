# Nix and home-manager

## home-manager

Import `homeManagerModules.shijimi-editor` of the flake of kisui-terminal, whose repository holds shijimi-editor too.

- `settings` is written to `~/.config/shijimi-editor/config.toml`.
- `languages` is written to `~/.config/shijimi-editor/languages.toml`.
- These files are read-only. To change a setting on one machine without changing the home-manager configuration, write it in `config.local.toml` or `languages.local.toml` in the same folder; they win over the files home-manager writes ([Configuration files](config.md)).
- With `package = inputs.kisui-terminal.packages.${pkgs.system}.shijimi-editor-nightly` you get the nightly build ([Installation](install.md)). The two files above are then written to `~/.config/shijimi-editor-nightly/` instead.
- kisui-terminal's settings (the machines in `[[gui.machines]]`, `[server]`) are not written here. They belong to the home-manager module of kisui-terminal (`programs.kisui-terminal`, from the `homeManagerModules.kisui-terminal` of the same flake), which writes `~/.config/kisui-terminal/config.toml` (see its README).

```nix
{
  # inputs.kisui-terminal.url = "github:mm1995tk/kisui-terminal/shj-release";
  imports = [ inputs.kisui-terminal.homeManagerModules.shijimi-editor ];
  programs.shijimi-editor = {
    enable = true;
    settings = { editor.line-number = "relative"; };
    languages = {
      language-server.gopls.command = "gopls";
      language = [ { name = "go"; language-servers = [ "gopls" ]; } ];
    };
  };
}
```

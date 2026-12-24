# Nix と home-manager

## home-manager

kisui-terminal の flake（リポジトリに shijimi-editor も入っています）の `homeManagerModules.shijimi-editor` を読み込みます。

- `settings` は `~/.config/shijimi-editor/config.toml` に書き出します。
- `languages` は `~/.config/shijimi-editor/languages.toml` に書き出します。
- これらのファイルは読み取り専用です。home-manager の設定を変えずに、そのマシンだけで設定を変えるには、同じフォルダの `config.local.toml` か `languages.local.toml` に書きます。home-manager が書き出したファイルより優先されます（[設定ファイル](config.md)）。
- `package = inputs.kisui-terminal.packages.${pkgs.system}.shijimi-editor-nightly` にすると nightly 版が入ります（[インストール](install.md)）。このとき、上の 2 つのファイルは `~/.config/shijimi-editor-nightly/` に書き出します。
- kisui-terminal の設定（`[[gui.machines]]` のマシンや `[server]`）は、ここには書きません。kisui-terminal の home-manager のモジュール（同じ flake の `homeManagerModules.kisui-terminal` の `programs.kisui-terminal`）が `~/.config/kisui-terminal/config.toml` に書き出します（kisui-terminal の README）。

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

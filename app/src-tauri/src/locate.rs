//! kisui の探し方。
//!
//! - **ローカル**：GUI と一緒に配った `kisui`（[`bundled_kisui`]）で `kisui attach` を起動する。PATH の `kisui` は
//!   探さない（GUI と同じ版しか使わないため）。ただし、Finder や Dock から起動した macOS のアプリは
//!   ログインシェルの PATH を引き継がない（`/usr/bin:/bin:/usr/sbin:/sbin` だけ）。`kisui attach` が起動する
//!   `kisui serve` の中のターミナルが `shj` などを見つけられるよう、ログインシェルに PATH を聞き（時間切れ付き）、
//!   GUI の PATH とよく使う場所（[`COMMON_DIRS`]）を足した PATH を子プロセスの PATH にする。
//! - **ssh 先**：GUI の版のキャッシュ（`~/.cache/kisui-terminal/<版>/kisui`）だけを見る（[`remote_kisui_script`]）。
//!   無ければ、入れるかを聞く（C6。入れる先はキャッシュだけ）。リモートの PATH の `kisui` は使わない。

use std::ffi::{OsStr, OsString};
use std::io::Read;
use std::path::{Path, PathBuf};
use std::process::{Child, Command, Stdio};
use std::sync::{mpsc, OnceLock};
use std::time::Duration;

/// PATH に無くても見に行く場所。`$HOME` と `$USER` はそれぞれの場所で置き換える。
/// Nix（home-manager・nix-darwin・NixOS・単独の nix profile）、Homebrew、`go install`、`~/.local/bin`。
pub const COMMON_DIRS: &[&str] = &[
    "$HOME/.nix-profile/bin",
    "/etc/profiles/per-user/$USER/bin",
    "/run/current-system/sw/bin",
    "/nix/var/nix/profiles/default/bin",
    "/opt/homebrew/bin",
    "/usr/local/bin",
    "$HOME/.local/bin",
    "$HOME/go/bin",
];

/// ログインシェルの答えを待つ上限。プロファイルが重い・止まるときは諦めて、よく使う場所だけで探す。
pub(crate) const LOGIN_SHELL_TIMEOUT: Duration = Duration::from_secs(5);
const PATH_MARKER: &str = "@@shj-path@@";

/// ログインシェルの PATH（取れなければ None）。初めの 1 回だけ聞いて覚える。
/// 答えを待つ間は止まるので、メインスレッドからは呼ばない（`connect` は async のコマンド）。
fn login_shell_path() -> Option<&'static OsString> {
    static CACHE: OnceLock<Option<OsString>> = OnceLock::new();
    CACHE
        .get_or_init(|| {
            let shell = std::env::var_os("SHELL")?;
            ask_login_shell_path(Path::new(&shell), LOGIN_SHELL_TIMEOUT)
        })
        .as_ref()
}

/// 起動のときに、別スレッドでログインシェルに PATH を聞き始めておく（「ローカル」につなぐときの待ちを短くする）。
pub fn warm_up() {
    std::thread::spawn(|| {
        let _ = login_shell_path();
    });
}

/// shell にログインシェルとして PATH を聞く。timeout までに閉じる側の印が来なければ None。
fn ask_login_shell_path(shell: &Path, timeout: Duration) -> Option<OsString> {
    ask_login_shell_var(shell, "PATH", timeout)
}

/// shell にログインシェルとして環境変数 var（英大文字と `_` だけの名前）の値を聞く。timeout までに閉じる側の印が来ない・空なら None。
/// 聞くコマンドは `printf '<印>%s<印>' "$VAR"` で、sh・bash・zsh・fish のどれでも同じに動く
/// （Workspace context のメモを書く `$EDITOR` も、これで聞く。#612）。
pub(crate) fn ask_login_shell_var(shell: &Path, var: &str, timeout: Duration) -> Option<OsString> {
    if !shell.is_absolute()
        || var.is_empty()
        || !var.bytes().all(|b| b.is_ascii_uppercase() || b == b'_')
    {
        return None;
    }
    // -i も付ける（VS Code と同じ）。nix の設定を ~/.zshrc などに書いている人もいるため。
    // 標準入力は閉じ、プロファイルが出す文字は印で切り分ける。
    let mut cmd = Command::new(shell);
    cmd.args(["-l", "-i", "-c"])
        .arg(format!("printf '{PATH_MARKER}%s{PATH_MARKER}' \"${var}\""))
        .stdin(Stdio::null())
        .stdout(Stdio::piped())
        .stderr(Stdio::null());
    // 時間切れのとき、プロファイルが起こした子孫ごと止められるよう、新しいプロセスグループにする
    #[cfg(unix)]
    std::os::unix::process::CommandExt::process_group(&mut cmd, 0);
    let mut child = cmd.spawn().ok()?;
    let mut stdout = child.stdout.take()?;
    let (tx, rx) = mpsc::channel();
    std::thread::spawn(move || {
        // EOF を待たず、閉じる側の印が来た時点で答える（標準出力を握ったままの子孫が残っても待たない）
        let mut buf = Vec::new();
        let mut chunk = [0u8; 4096];
        loop {
            match stdout.read(&mut chunk) {
                Ok(0) | Err(_) => break,
                Ok(n) => buf.extend_from_slice(&chunk[..n]),
            }
            if let Some(p) = parse_marked_path(&String::from_utf8_lossy(&buf)) {
                let _ = tx.send(p);
                return;
            }
        }
    });
    let out = rx.recv_timeout(timeout).ok();
    kill_group(&mut child);
    out.map(OsString::from)
}

/// child とそのプロセスグループ（プロファイルが起こした子孫）を止めて、片付ける。
fn kill_group(child: &mut Child) {
    #[cfg(unix)]
    {
        let _ = Command::new("kill")
            .args(["-KILL", "--", &format!("-{}", child.id())])
            .stdout(Stdio::null())
            .stderr(Stdio::null())
            .status();
    }
    let _ = child.kill();
    let _ = child.wait();
}

/// `…@@shj-path@@<PATH>@@shj-path@@…` から PATH を取り出す（プロファイルの出力が前後にあってもよい）。
fn parse_marked_path(out: &str) -> Option<String> {
    let start = out.rfind(PATH_MARKER)?;
    let before = &out[..start];
    let open = before.rfind(PATH_MARKER)?;
    let path = &before[open + PATH_MARKER.len()..];
    (!path.is_empty()).then(|| path.to_string())
}

/// [`COMMON_DIRS`] の `$HOME` と `$USER` を置き換える。分からないものを含む場所は外す。
fn expand_common_dirs(home: Option<&str>, user: Option<&str>) -> Vec<PathBuf> {
    COMMON_DIRS
        .iter()
        .filter_map(|d| {
            let mut s = d.to_string();
            for (var, val) in [("$HOME", home), ("$USER", user)] {
                if s.contains(var) {
                    s = s.replace(var, val.filter(|v| !v.is_empty())?);
                }
            }
            Some(PathBuf::from(s))
        })
        .collect()
}

/// 前から順に、重なりを除いてつなげた PATH。
fn merge_paths<'a>(parts: impl IntoIterator<Item = &'a OsStr>, extra: &[PathBuf]) -> OsString {
    let mut dirs: Vec<PathBuf> = Vec::new();
    let all = parts
        .into_iter()
        .flat_map(|p| std::env::split_paths(p).collect::<Vec<_>>())
        .chain(extra.iter().cloned());
    for d in all {
        if !d.as_os_str().is_empty() && !dirs.contains(&d) {
            dirs.push(d);
        }
    }
    std::env::join_paths(dirs).unwrap_or_default()
}

#[cfg(unix)]
fn is_executable(p: &Path) -> bool {
    use std::os::unix::fs::PermissionsExt;
    std::fs::metadata(p)
        .map(|m| m.is_file() && m.permissions().mode() & 0o111 != 0)
        .unwrap_or(false)
}

#[cfg(not(unix))]
fn is_executable(p: &Path) -> bool {
    p.is_file()
}

/// GUI の版が nightly（`X.Y.Z-nightly.<日付>.g<sha>`）なら、`(X.Y.Z, Some(g<sha>))`。安定版（`X.Y.Z`）なら `(X.Y.Z, None)`。
/// それ以外の形なら None。
pub(crate) fn split_version(v: &str) -> Option<(&str, Option<&str>)> {
    let is_xyz = |s: &str| {
        let parts: Vec<&str> = s.split('.').collect();
        parts.len() == 3
            && parts
                .iter()
                .all(|p| !p.is_empty() && p.chars().all(|c| c.is_ascii_digit()))
    };
    if let Some((base, rest)) = v.split_once("-nightly.") {
        let (_date, sha) = rest.split_once('.')?;
        let ok_sha = sha.chars().all(|c| c.is_ascii_alphanumeric() || c == '-');
        return (is_xyz(base) && ok_sha).then_some((base, Some(sha)));
    }
    is_xyz(v).then_some((v, None))
}

/// GUI と一緒に配った `kisui` を、GUI の実行ファイル（`exe`）の場所から探す。
/// 1. 隣の `kisui`（AppImage の `usr/bin/kisui`、.app の `Contents/MacOS/kisui`。Tauri の `externalBin`）。
/// 2. `../libexec/kisui`（Nix のパッケージ。PATH に `kisui` を置かないよう、libexec に入れる）。
fn bundled_kisui(exe: &Path) -> Option<PathBuf> {
    let dir = exe.parent()?;
    [dir.join(KISUI), dir.join("../libexec").join(KISUI)]
        .into_iter()
        .find(|p| is_executable(p))
}

/// GUI と一緒に配った shj のあるフォルダ（`../libexec/shj-bin/shj`。Nix のパッケージ。shj を PATH の `bin/` に出さないため、
/// kisui の隣には無い）。AppImage と .app は kisui の隣に shj があり、kisui が自分で見つけるので、ここでは None。
fn libexec_shj_dir(exe: &Path) -> Option<PathBuf> {
    let dir = exe.parent()?.join("../libexec/shj-bin");
    is_executable(&dir.join("shj")).then_some(dir)
}

/// 配った kisui の名前。nightly でも同じ（Tauri が `externalBin` の名前から作る）。
const KISUI: &str = if cfg!(windows) { "kisui.exe" } else { "kisui" };

/// 子プロセス（ローカルの `kisui`、ssh）に渡す PATH。ログインシェルの PATH・GUI の PATH・よく使う場所の順に重ねる。
/// Dock や Finder から起動した macOS のアプリの PATH は短いので、ssh の `ProxyCommand` や `Match exec` に書いた
/// コマンド（Homebrew や Nix にあるもの）も、これを渡さないと見つからない。ログインシェルへの問い合わせは初めの 1 回だけ。
pub fn launch_path() -> OsString {
    let home = std::env::var("HOME").ok();
    let user = std::env::var("USER").ok();
    let gui_path = std::env::var_os("PATH");
    merge_paths(
        login_shell_path()
            .map(OsString::as_os_str)
            .into_iter()
            .chain(gui_path.as_deref()),
        &expand_common_dirs(home.as_deref(), user.as_deref()),
    )
}

/// 「ローカル」の kisui を起動するコマンド（引数はまだ付けない）。
/// `SHIJIMI_KISUI` があればそれを使う（開発用）。無ければ GUI と一緒に配った kisui。
/// 見つからなければ、あるはずの場所のまま（起動に失敗し、画面は「つなげませんでした」にその場所を出す）。
/// GUI と kisui の版が違えば `session.hello` で分かる。
pub fn local_kisui_command() -> Command {
    let path = launch_path();
    let exe = std::env::current_exe().ok();
    let kisui = std::env::var_os("SHIJIMI_KISUI")
        .or_else(|| {
            exe.as_deref()
                .and_then(bundled_kisui)
                .map(PathBuf::into_os_string)
        })
        .unwrap_or_else(|| {
            exe.as_deref()
                .and_then(Path::parent)
                .map_or_else(|| KISUI.into(), |d| d.join(KISUI).into_os_string())
        });
    let mut c = Command::new(kisui);
    c.env("PATH", path);
    // kisui は欄の中の PATH の先頭に、この shj を足す（server.EnvShjDir）
    if let Some(d) = exe.as_deref().and_then(libexec_shj_dir) {
        c.env("KISUI_SHJ_DIR", d);
    }
    c
}

/// ssh 先で動かす `kisui <sub>`（`attach` か `relay`。POSIX sh のスクリプト。単一引用符と `\` は含まない）。
/// GUI の版のキャッシュ（`cache_rel`、`$HOME` からの相対）に kisui があればそれを使う。
/// 無ければ `exit_missing` で終わる（画面は GUI と同じ版を入れるかを聞く。C6・設計書 3 章）。
pub fn remote_kisui_script(cache_rel: &str, sub: &str, exit_missing: i32) -> String {
    format!(
        "c=\"$HOME/{cache_rel}/kisui\"; if [ -x \"$c\" ]; then exec \"$c\" {sub}; fi; exit {exit_missing}"
    )
}

#[cfg(test)]
mod tests {
    use super::*;
    use std::time::Instant;

    #[test]
    fn marked_path_ignores_profile_noise() {
        assert_eq!(
            parse_marked_path("Welcome!\n@@shj-path@@/a/bin:/b/bin@@shj-path@@\nbye\n").as_deref(),
            Some("/a/bin:/b/bin")
        );
        assert_eq!(parse_marked_path("/a/bin:/b/bin"), None);
        assert_eq!(parse_marked_path("@@shj-path@@@@shj-path@@"), None);
        assert_eq!(parse_marked_path("@@shj-path@@/a"), None);
    }

    #[cfg(unix)]
    fn temp_root(tag: &str) -> PathBuf {
        let d = std::env::temp_dir().join(format!("shj-{tag}-{}", std::process::id()));
        let _ = std::fs::remove_dir_all(&d);
        std::fs::create_dir_all(&d).unwrap();
        d
    }

    /// 実行できるファイルを書く。中身は別のプロセス（`cp`）に書かせる。
    /// このプロセスが書き込み用に開いている間に、並んで動く別のテストが子プロセスを fork すると、子は exec するまで
    /// その fd を持ち続ける。その間にこのファイルを exec すると ETXTBSY（Text file busy）で起動に失敗する。
    /// `cp` が書いて終われば、書き込み用の fd を持つプロセスは残らない。
    #[cfg(unix)]
    fn write_exe(p: &Path, body: &str) {
        use std::os::unix::fs::PermissionsExt;
        std::fs::create_dir_all(p.parent().unwrap()).unwrap();
        let mut src = p.as_os_str().to_owned();
        src.push(".src");
        let src = PathBuf::from(src);
        std::fs::write(&src, body).unwrap();
        let _ = std::fs::remove_file(p);
        let st = Command::new("cp").arg(&src).arg(p).status().unwrap();
        assert!(st.success(), "cp {src:?} {p:?}");
        std::fs::remove_file(&src).unwrap();
        std::fs::set_permissions(p, std::fs::Permissions::from_mode(0o755)).unwrap();
    }

    /// ログインシェルの代わりの偽物（/bin/sh のスクリプト）で、取れる・時間切れ・取れないを確かめる。
    #[cfg(unix)]
    #[test]
    fn login_shell_path_with_fake_shells() {
        let root = temp_root("login");
        let t = Duration::from_secs(5);

        // 雑音のあとに印を出す（-l -i -c <cmd> の <cmd> を sh で動かす）
        let noisy = root.join("noisy");
        write_exe(
            &noisy,
            "#!/bin/sh\necho Welcome\nPATH=/x/bin:/y/bin\nexport PATH\neval \"$4\"\necho bye\n",
        );
        assert_eq!(
            ask_login_shell_path(&noisy, t),
            Some(OsString::from("/x/bin:/y/bin"))
        );

        // 標準出力を握ったままの子孫を残しても、印が来た時点で答える
        let daemon = root.join("daemon");
        write_exe(
            &daemon,
            "#!/bin/sh\nsleep 30 &\nPATH=/d/bin\nexport PATH\neval \"$4\"\n",
        );
        let start = Instant::now();
        assert_eq!(
            ask_login_shell_path(&daemon, t),
            Some(OsString::from("/d/bin"))
        );
        assert!(start.elapsed() < Duration::from_secs(3));

        // 止まるシェルは時間切れで諦める
        let hang = root.join("hang");
        write_exe(&hang, "#!/bin/sh\nexec sleep 30\n");
        let start = Instant::now();
        assert_eq!(
            ask_login_shell_path(&hang, Duration::from_millis(300)),
            None
        );
        assert!(start.elapsed() < Duration::from_secs(3));

        // 印を出さずに終わる・無いシェル・相対パス
        let quiet = root.join("quiet");
        write_exe(&quiet, "#!/bin/sh\necho nothing\n");
        assert_eq!(ask_login_shell_path(&quiet, t), None);
        assert_eq!(ask_login_shell_path(&root.join("missing"), t), None);
        assert_eq!(ask_login_shell_path(Path::new("sh"), t), None);

        // ほかの環境変数（$EDITOR。#612）。空なら None。名前は英大文字と _ だけ
        let editor = root.join("editor");
        write_exe(
            &editor,
            "#!/bin/sh\necho hi\nEDITOR='nvim -f'\nexport EDITOR\neval \"$4\"\n",
        );
        assert_eq!(
            ask_login_shell_var(&editor, "EDITOR", t),
            Some(OsString::from("nvim -f"))
        );
        assert_eq!(ask_login_shell_var(&editor, "NO_SUCH_VAR", t), None);
        assert_eq!(ask_login_shell_var(&editor, "X;rm", t), None);

        std::fs::remove_dir_all(&root).unwrap();
    }

    #[test]
    fn common_dirs_cover_nix_and_homebrew() {
        let d = expand_common_dirs(Some("/Users/me"), Some("me"));
        for want in [
            "/Users/me/.nix-profile/bin",
            "/etc/profiles/per-user/me/bin",
            "/run/current-system/sw/bin",
            "/opt/homebrew/bin",
            "/usr/local/bin",
            "/Users/me/.local/bin",
        ] {
            assert!(d.contains(&PathBuf::from(want)), "{want} missing");
        }
        // HOME や USER が分からなければ、その場所は外す（`/.nix-profile/bin` などにしない）
        let d = expand_common_dirs(None, Some(""));
        assert!(d.iter().all(|p| !p.to_string_lossy().contains('$')));
        assert!(!d.contains(&PathBuf::from("/.nix-profile/bin")));
        assert!(!d.contains(&PathBuf::from("/etc/profiles/per-user//bin")));
        assert!(d.contains(&PathBuf::from("/run/current-system/sw/bin")));
    }

    /// ssh に渡す PATH は、GUI の PATH を残したうえで、よく使う場所（Homebrew など）を足したもの。
    #[test]
    fn launch_path_extends_the_gui_path() {
        let dirs: Vec<PathBuf> = std::env::split_paths(&launch_path()).collect();
        assert!(dirs.contains(&PathBuf::from("/opt/homebrew/bin")));
        assert!(dirs.contains(&PathBuf::from("/usr/local/bin")));
        if let Some(gui) = std::env::var_os("PATH") {
            for d in std::env::split_paths(&gui).filter(|d| !d.as_os_str().is_empty()) {
                assert!(dirs.contains(&d), "{d:?} missing");
            }
        }
    }

    #[test]
    fn merge_keeps_order_and_drops_duplicates() {
        let p = merge_paths(
            [
                OsStr::new("/login/bin:/usr/bin"),
                OsStr::new("/usr/bin:/bin"),
            ],
            &[PathBuf::from("/login/bin"), PathBuf::from("/extra")],
        );
        assert_eq!(p, OsString::from("/login/bin:/usr/bin:/bin:/extra"));
    }

    #[cfg(unix)]
    #[cfg(unix)]
    #[test]
    fn finds_the_bundled_kisui_only_when_executable() {
        let root = temp_root("bundled");
        let exe = root.join("app/bin/gui");
        // 無い
        assert_eq!(bundled_kisui(&exe), None);
        // 実行できないものは使わない
        std::fs::create_dir_all(root.join("app/bin")).unwrap();
        std::fs::write(root.join("app/bin/kisui"), "").unwrap();
        assert_eq!(bundled_kisui(&exe), None);
        // Nix の libexec
        write_exe(&root.join("app/libexec/kisui"), "");
        assert_eq!(
            bundled_kisui(&exe),
            Some(root.join("app/bin/../libexec/kisui"))
        );
        // 隣が先
        write_exe(&root.join("app/bin/kisui"), "");
        assert_eq!(bundled_kisui(&exe), Some(root.join("app/bin/kisui")));
        std::fs::remove_dir_all(&root).unwrap();
    }

    #[cfg(unix)]
    #[test]
    fn finds_the_libexec_shj_only_when_executable() {
        let root = temp_root("shjdir");
        let exe = root.join("app/bin/gui");
        assert_eq!(libexec_shj_dir(&exe), None);
        std::fs::create_dir_all(root.join("app/bin")).unwrap();
        write_exe(&root.join("app/libexec/shj-bin/shj"), "");
        assert_eq!(
            libexec_shj_dir(&exe),
            Some(root.join("app/bin/../libexec/shj-bin"))
        );
        std::fs::remove_dir_all(&root).unwrap();
    }

    #[test]
    fn version_patterns() {
        assert_eq!(split_version("0.7.0"), Some(("0.7.0", None)));
        assert_eq!(
            split_version("0.7.0-nightly.20261101.abc1234"),
            Some(("0.7.0", Some("abc1234")))
        );
        assert_eq!(split_version("0.7"), None);
        assert_eq!(split_version("0.7.0-rc1"), None);
    }

    #[test]
    fn remote_script_has_no_quotes_and_only_looks_at_the_cache() {
        let s = remote_kisui_script(".cache/kisui-terminal/1.2.3", "attach", 97);
        // sh -c '…' で包むので単一引用符は使えない。fish の単一引用符の中で意味を持つ \ も避ける
        assert!(!s.contains('\'') && !s.contains('\\'), "{s}");
        assert!(s.contains("$HOME/.cache/kisui-terminal/1.2.3/kisui"));
        // PATH の kisui は探さない
        assert!(!s.contains("command -v") && !s.contains("--version"));
        assert!(s.ends_with("exit 97"));
    }

    /// 書いたスクリプトを本物の sh で動かす（開発機の kisui に左右されないよう、HOME は一時フォルダ）。
    #[cfg(unix)]
    #[test]
    fn remote_script_runs_in_sh() {
        let root = temp_root("remote");
        let home = root.join("home");
        let run = |path: &str| {
            let script = remote_kisui_script(".cache/kisui-terminal/1.2.3", "attach", 97);
            Command::new("/bin/sh")
                .arg("-c")
                .arg(&script)
                .env_clear()
                .env("HOME", &home)
                .env("PATH", path)
                .output()
                .unwrap()
        };
        let onpath = root.join("onpath");
        let with_path = format!("{}:/usr/bin:/bin", onpath.display());

        // キャッシュに無ければ、PATH に kisui があっても 97（入れるかを聞く）
        write_exe(&onpath.join("kisui"), "#!/bin/sh\necho path \"$1\"\n");
        assert_eq!(run(&with_path).status.code(), Some(97));

        // キャッシュにあれば、それを attach つきで動かす
        write_exe(
            &home.join(".cache/kisui-terminal/1.2.3/kisui"),
            "#!/bin/sh\necho cache \"$1\"\n",
        );
        let out = run(&with_path);
        assert_eq!(String::from_utf8_lossy(&out.stdout), "cache attach\n");

        std::fs::remove_dir_all(&root).unwrap();
    }
}

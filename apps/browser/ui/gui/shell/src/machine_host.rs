//! ページが、自分でほかのマシンの localhost を開こうとしたら断る。設計書 docs/design/browser-and-proxy.md の
//! 「マシンの名前の付いた localhost」。
//!
//! ssh 先のマシンの localhost は、画面が `http://<マシン名>.localhost:<中継のポート>/` で開く。同じホストで、ポートが中継の
//! 待ち受けのものでない URL（ページの中のリンクの `http://vm-b.localhost:3000/` など）は、OS がこのマシン自身につなぐので、
//! 開くと URL はほかのマシンなのに、手元のマシンのページが出る。要求を送る前に断り、画面に理由を出させる。
//!
//! 名前は画面が決める（apps/browser/ui/gui/frontend/features/machineHost.ts）ので、変わるたびに受け取る。

use std::collections::HashMap;
use std::sync::Mutex;

use serde::{Deserialize, Serialize};
use tauri::{AppHandle, Manager, State, Url, Webview};

use kisui_shell::caller::from_main;
use kisui_shell::open_url::{parse_url, resolve, Forwards};

/// ページの遷移を断った知らせ（画面へ）。
const EVENT_REFUSED: &str = "browser-refused";

/// ホストに書くマシンの名前（`http://<name>.localhost/`）と、それが指すマシン。
#[derive(Deserialize)]
pub struct MachineHost {
    name: String,
    target: String,
}

/// 画面が決めた、マシンの名前。
#[derive(Default)]
struct Known {
    /// 名前 → マシン
    hosts: HashMap<String, String>,
    /// 通信を記録しているタブの、localhost の別名の土台（loopback.ts）
    aliases: Vec<String>,
}

#[derive(Default)]
pub struct MachineHosts(Mutex<Known>);

/// ページの移動の種類。画面が、断った移動を開き直してよいかを決める。
#[derive(Serialize, Clone, Copy, PartialEq, Eq, Debug)]
#[serde(rename_all = "camelCase")]
pub enum Move {
    /// ページ全体の GET の移動
    #[cfg_attr(not(target_os = "macos"), allow(dead_code))]
    Page,
    /// 新しい Window で開く GET
    NewWindow,
    /// 開き直してはいけないもの。iframe の中・本文のある要求・見分けられないもの（macOS 以外）
    Other,
}

#[derive(Serialize, Clone)]
struct Refused {
    tab: String,
    url: String,
    kind: Move,
}

/// host の、`.<base>` のすぐ前の区切り。base の下のホストでなければ None。
fn label_under<'a>(host: &'a str, base: &str) -> Option<&'a str> {
    host.strip_suffix(base)?
        .strip_suffix('.')?
        .rsplit('.')
        .next()
}

impl Known {
    /// u を開くと、名前のマシンでない所につながるか。`relayed` は、マシンの中継が手元のポートで待っているか。
    fn misleads(&self, u: &Url, relayed: impl Fn(&str, u16) -> bool) -> bool {
        let Some(host) = u.host_str() else {
            return false;
        };
        let host = host.trim_end_matches('.');
        // 別名は、マシンの名前の付いていない形で開いてある。プロキシは名前を読まず、記録しているマシンにつなぐ
        let aliased = self.aliases.iter().find_map(|base| label_under(host, base));
        if let Some(name) = aliased {
            return self.hosts.contains_key(name);
        }
        let Some(target) = label_under(host, "localhost").and_then(|n| self.hosts.get(n)) else {
            return false;
        };
        !u.port_or_known_default()
            .is_some_and(|p| relayed(target, p))
    }
}

/// タブ tab のページが u を開こうとした。断るなら true（画面に知らせる）。
/// 今のページは残す。
pub fn refuse(app: &AppHandle, tab: &str, u: &Url, kind: Move) -> bool {
    let (Some(hosts), Some(forwards)) =
        (app.try_state::<MachineHosts>(), app.try_state::<Forwards>())
    else {
        return false;
    };
    let refused = hosts
        .0
        .lock()
        .unwrap()
        .misleads(u, |target, port| forwards.listens(target, port));
    if refused {
        let app = app.clone();
        let e = Refused {
            tab: tab.to_string(),
            url: u.to_string(),
            kind,
        };
        // webview の処理の最中に呼ばれるので、知らせるのは別のスレッドで行う
        std::thread::spawn(move || crate::browser::tell_main(&app, EVENT_REFUSED, e));
    }
    refused
}

/// マシンの名前と、別名の土台を受け取る（前のものは捨てる）。
#[tauri::command]
pub fn browser_machine_hosts(
    webview: Webview,
    state: State<MachineHosts>,
    hosts: Vec<MachineHost>,
    aliases: Vec<String>,
) -> Result<(), String> {
    from_main(&webview)?;
    *state.0.lock().unwrap() = Known {
        hosts: hosts.into_iter().map(|h| (h.name, h.target)).collect(),
        aliases,
    };
    Ok(())
}

/// 内蔵ブラウザのタブで `url` を開くときに、タブに実際に開かせる URL を返す（#203）。`target` はタブのワークスペースのマシン。
/// リモートのマシンの localhost 系なら、`kisui relay` の中継を用意して、手元の待ち受けの URL（`127.0.0.1:<ポート>`）を返す。
/// そのポートで誰も待っていなければ理由を返す。ほかの URL はそのまま返す。開いてよいのは `parse_url` が通る URL だけ。
#[tauri::command(async)]
pub fn browser_resolve_url(
    forwards: State<Forwards>,
    webview: Webview,
    target: String,
    url: String,
) -> Result<String, String> {
    from_main(&webview)?;
    Ok(resolve(&forwards, &target, parse_url(&url)?)?.to_string())
}

#[cfg(test)]
mod tests {
    use super::*;

    fn misleads(url: &str) -> bool {
        let known = Known {
            hosts: [("vm-a", "a"), ("vm-b", "b")]
                .map(|(n, t)| (n.to_string(), t.to_string()))
                .into(),
            aliases: vec!["k0.localhost".into()],
        };
        // a の中継は 20001、b の中継は 20002 で待っている
        known.misleads(&Url::parse(url).unwrap(), |target, port| {
            matches!((target, port), ("a", 20001) | ("b", 20002))
        })
    }

    #[test]
    fn only_the_relay_of_the_named_machine() {
        assert!(!misleads("http://vm-a.localhost:20001/x"));
        assert!(!misleads("http://app.vm-a.localhost:20001/"));
        for bad in [
            "http://vm-b.localhost:3000/",
            "http://VM-B.localhost.:3000/",
            "http://app.vm-b.localhost:3000/",
            "http://vm-b.localhost/",
            // ほかのマシンの中継
            "http://vm-b.localhost:20001/",
        ] {
            assert!(misleads(bad), "{bad}");
        }
    }

    #[test]
    fn other_hosts_are_left_alone() {
        for ok in [
            "http://localhost:3000/",
            "http://app.localhost:3000/",
            "http://vm-b.example.com/",
            "http://vm-b/",
            "http://notlocalhost/",
            "http://127.0.0.1:3000/",
            "about:blank",
        ] {
            assert!(!misleads(ok), "{ok}");
        }
    }

    #[test]
    fn aliases_of_recorded_tabs() {
        assert!(misleads("http://vm-b.k0.localhost:3000/"));
        assert!(!misleads("http://k0.localhost:3000/"));
        assert!(!misleads("http://app.k0.localhost:3000/"));
        // 渡していない別名（もう無いタブのもの）
        assert!(!misleads("http://vm-b.k1.localhost:3000/"));
    }
}

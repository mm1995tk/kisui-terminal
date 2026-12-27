//! ページが、自分でほかのマシンの localhost を開こうとしたら断る。設計書 docs/design/browser-and-proxy.md の
//! 「マシンの名前の付いた localhost」。
//!
//! ssh 先のマシンの localhost は、画面が `http://<マシン名>.localhost:<中継のポート>/` で開く。同じホストで、ポートが中継の
//! 待ち受けのものでない URL（ページの中のリンクの `http://vm-b.localhost:3000/` など）は、OS がこのマシン自身につなぐので、
//! 開くと URL はほかのマシンなのに、手元のマシンのページが出る。要求を送る前に断り、画面に理由を出させる。
//!
//! 名前は画面が決める（apps/browser/features/machineHost.ts）ので、変わるたびに受け取る。

use std::collections::HashMap;
use std::sync::Mutex;

use serde::{Deserialize, Serialize};
use tauri::{AppHandle, Manager, State, Url, Webview};

use crate::caller::from_main;
use crate::open_url::Forwards;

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
    /// 手元のマシンの通信を記録しているタブの、localhost の別名の土台（loopback.ts）
    local_aliases: Vec<String>,
}

#[derive(Default)]
pub struct MachineHosts(Mutex<Known>);

#[derive(Serialize, Clone)]
struct Refused {
    tab: String,
    url: String,
}

/// host の、`.<base>` のすぐ前の区切り。base の下のホストでなければ None。
fn label_under<'a>(host: &'a str, base: &str) -> Option<&'a str> {
    host.strip_suffix(base)?
        .strip_suffix('.')?
        .rsplit('.')
        .next()
}

impl Known {
    /// u を開くと、名前のマシンでない所（手元のマシン）につながるか。`relayed` は、マシンの中継が手元のポートで待っているか。
    fn misleads(&self, u: &Url, relayed: impl Fn(&str, u16) -> bool) -> bool {
        let Some(host) = u.host_str() else {
            return false;
        };
        let host = host.trim_end_matches('.');
        // 別名は、プロキシが手元の localhost に戻してつなぐ。中継には行かない
        let aliased = self
            .local_aliases
            .iter()
            .find_map(|base| label_under(host, base));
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
/// 上のフレームか iframe かは分からない（wry が渡さない）ので、どちらも断り、今のページは残す。
pub fn refuse(app: &AppHandle, tab: &str, u: &Url) -> bool {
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
        };
        // webview の処理の最中に呼ばれるので、知らせるのは別のスレッドで行う
        std::thread::spawn(move || crate::browser::tell_main(&app, EVENT_REFUSED, e));
    }
    refused
}

/// マシンの名前と、手元のマシンの別名の土台を受け取る（前のものは捨てる）。
#[tauri::command]
pub fn browser_machine_hosts(
    webview: Webview,
    state: State<MachineHosts>,
    hosts: Vec<MachineHost>,
    local_aliases: Vec<String>,
) -> Result<(), String> {
    from_main(&webview)?;
    *state.0.lock().unwrap() = Known {
        hosts: hosts.into_iter().map(|h| (h.name, h.target)).collect(),
        local_aliases,
    };
    Ok(())
}

#[cfg(test)]
mod tests {
    use super::*;

    fn misleads(url: &str) -> bool {
        let known = Known {
            hosts: [("vm-a", "a"), ("vm-b", "b")]
                .map(|(n, t)| (n.to_string(), t.to_string()))
                .into(),
            local_aliases: vec!["k0.localhost".into()],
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
    fn aliases_of_the_local_machine() {
        assert!(misleads("http://vm-b.k0.localhost:3000/"));
        assert!(!misleads("http://k0.localhost:3000/"));
        assert!(!misleads("http://app.k0.localhost:3000/"));
        // ほかのマシンの別名の下の名前は、そのマシンのもの
        assert!(!misleads("http://vm-b.k1.localhost:3000/"));
    }
}

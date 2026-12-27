//! URL を手元の外部ブラウザ（OS 既定のブラウザ）で開く（#96）。設計書 docs/design/browser-and-proxy.md の「GUI の外部ブラウザ」。
//!
//! 開くのは `open`（macOS）・`xdg-open`（それ以外）に URL を渡すだけ。リモート（ssh）のマシンの `localhost` 系の URL は、
//! そのまま開くと手元の別のマシンに行ってしまうので、`kisui relay`（relay.rs。#127）の中継越しに見せる。手元の
//! `127.0.0.1` の空きポートで待ち受け、ブラウザの接続を、そのマシンの `kisui relay` の上でリモートのポートへ運ぶ。
//! 開くのは手元の URL（`127.0.0.1:<ポート>`）。`kisui relay` はマシンごとに 1 本、待ち受けはマシンと URL のポートごとに
//! 1 つで、どちらも使い回し、GUI が終わるときに止める。
//! 待ち受けのポートは、マシンとリモートのポートから決まる番号を先に試す（`preferred_port`）。起動し直しても同じ番号に
//! なりやすく、ページの origin（`127.0.0.1:<ポート>`）の localStorage などが残る（#203）。使われていれば、空きポートにする。
//!
//! 内蔵ブラウザ（browser.rs）のタブで開くときも、同じ中継を使う。タブに開かせる URL を返すのが `browser_resolve_url`（#203）。
//!
//! 命令はメイン Window の画面からだけ呼べる（caller.rs の `from_main`）。開いてよい URL は http と https だけ（`parse_url`）。

use std::collections::HashMap;
use std::net::{IpAddr, Ipv4Addr, TcpListener, TcpStream};
use std::process::Stdio;
use std::sync::atomic::{AtomicBool, AtomicU64, Ordering};
use std::sync::{Arc, Mutex};
use std::time::{Duration, Instant};

use tauri::{State, Url, Webview};

use crate::askpass::AskpassServer;
use crate::caller::from_main;
use crate::connection::{spawn_relay, LOCAL};
use crate::relay::{ProbeError, Relay, Transport};

/// `kisui relay` が使えるようになるのを待つ上限（ssh の質問に答える時間を含む）。
const START_TIMEOUT: Duration = Duration::from_secs(90);
/// URL を開く前に、リモートのポートにつながるかを確かめるのを待つ上限（`kisui relay` がつなぐのを待つのは 10 秒）。
const PROBE_TIMEOUT: Duration = Duration::from_secs(15);
/// ブラウザの接続を受けたときに `kisui relay` を張り直して失敗したら、この間はブラウザの接続のために張り直さない
/// （開発サーバーの HMR のように、ページが何度もつなぎ直すと、そのたびに ssh を起こしてしまうため）。
/// URL を開くとき（`ensure`）は、いつでも張り直す。
const RETRY_AFTER: Duration = Duration::from_secs(10);
/// 手元に作る中継の待ち受けの数の上限。リモートのマシンの URL を開くたびに、ポートごとに 1 つ作り、アプリの終了まで残すので、
/// 数を限る。
const MAX_LISTENERS: usize = 32;

/// マシン 1 つの `kisui relay`。
#[derive(Default)]
struct Slot {
    relay: Option<Arc<Relay>>,
    /// ブラウザの接続のために張り直して失敗した時刻
    failed_at: Option<Instant>,
}

type Spawn = dyn Fn(&str) -> Result<Transport, String> + Send + Sync;

/// マシンごとの `kisui relay`。
struct Relays {
    spawn: Box<Spawn>,
    /// マシン → その `kisui relay`。張るあいだは Slot の錠を持つので、同じマシンには 1 本しか張らない
    slots: Mutex<HashMap<String, Arc<Mutex<Slot>>>>,
    closed: AtomicBool,
}

impl Relays {
    /// `target` のマシンの、生きている `kisui relay` を返す。無ければ張る。
    /// `from_browser` は、ブラウザの接続を受けて呼んだとき（失敗したばかりなら張り直さない）。
    fn get(&self, target: &str, from_browser: bool) -> Result<Arc<Relay>, String> {
        let slot = Arc::clone(
            self.slots
                .lock()
                .unwrap()
                .entry(target.to_string())
                .or_default(),
        );
        let mut s = slot.lock().unwrap();
        if let Some(r) = &s.relay {
            if r.alive() {
                return Ok(Arc::clone(r));
            }
        }
        s.relay = None;
        if from_browser && s.failed_at.is_some_and(|t| t.elapsed() < RETRY_AFTER) {
            return Err("kisui relay failed a moment ago".into());
        }
        if self.closed.load(Ordering::SeqCst) {
            return Err("closing".into());
        }
        let r = (self.spawn)(target).and_then(|t| Relay::start(t, START_TIMEOUT));
        let r = match r {
            Ok(r) => r,
            Err(e) => {
                if from_browser {
                    s.failed_at = Some(Instant::now());
                }
                return Err(e);
            }
        };
        s.failed_at = None;
        // 張るあいだに GUI が終わり始めていたら、止める
        if self.closed.load(Ordering::SeqCst) {
            r.close();
            return Err("closing".into());
        }
        s.relay = Some(Arc::clone(&r));
        Ok(r)
    }

    fn close_all(&self) {
        self.closed.store(true, Ordering::SeqCst);
        let slots: Vec<_> = self.slots.lock().unwrap().values().cloned().collect();
        for slot in slots {
            // 張っている最中（ssh の質問を待っている など）のものは待たない。終わりがけに closed を見て止める
            if let Ok(mut s) = slot.try_lock() {
                if let Some(r) = s.relay.take() {
                    r.close();
                }
            }
        }
    }
}

/// 手元の待ち受け 1 つ：手元の `port` への接続を、マシンのリモートのポートへ中継する。
struct Listener {
    port: u16,
    stop: Arc<AtomicBool>,
}

/// リモートのマシンの localhost の URL を、`kisui relay` 越しに手元で見せる仕組み。
pub struct Forwards {
    relays: Arc<Relays>,
    /// (マシン, リモートのポート) → 手元の待ち受け
    listeners: Mutex<HashMap<(String, u16), Listener>>,
    /// URL を開く前の確かめを待つ上限（試験では短くする）
    probe_timeout: Duration,
}

/// 開いてよい URL か。http と https だけ（file:・javascript:・tauri: などは開かない）。
/// ユーザー名とパスワードを含むものも断る（本当の行き先を隠す書き方に使われる）。
pub fn parse_url(s: &str) -> Result<Url, String> {
    let s = s.trim();
    if s.is_empty() || s.len() > 4096 || s.chars().any(|c| c.is_control()) {
        return Err(format!("invalid URL: {s:?}"));
    }
    let u = Url::parse(s).map_err(|e| format!("invalid URL: {e}"))?;
    if !matches!(u.scheme(), "http" | "https") || u.host_str().is_none() {
        return Err(format!("only http and https URLs are allowed: {s:?}"));
    }
    if !u.username().is_empty() || u.password().is_some() {
        return Err("URLs with a user name or password are not allowed".into());
    }
    Ok(u)
}

/// そのマシン自身を指す host か（リモートのマシンでは、`kisui relay` の中継で見せる）。
/// IP アドレスは数として見る（`127.0.0.0/8` 全体、`::1`、`::ffff:127.0.0.1` のような IPv4 を写した IPv6、`0.0.0.0`・`::`）。
pub fn is_loopback(host: &str) -> bool {
    let h = host.trim_matches(|c| c == '[' || c == ']');
    if let Ok(ip) = h.parse::<IpAddr>() {
        return match ip {
            IpAddr::V4(v4) => v4.is_loopback() || v4.is_unspecified(),
            IpAddr::V6(v6) => {
                v6.is_loopback()
                    || v6.is_unspecified()
                    || v6
                        .to_ipv4_mapped()
                        .is_some_and(|v4| v4.is_loopback() || v4.is_unspecified())
            }
        };
    }
    let h = h.trim_end_matches('.').to_ascii_lowercase();
    h == "localhost" || h.ends_with(".localhost")
}

/// `kisui relay` の中継でつなぐ先と同じ相手を指す host か。中継はリモートのマシンの `localhost` にだけつなぐので、
/// `127.0.0.2` のようなほかのループバックのアドレスは、同じポートでも別のサービスのことがある。
fn reaches_localhost(host: &str) -> bool {
    let h = host.trim_matches(|c| c == '[' || c == ']');
    match h.parse::<IpAddr>() {
        Ok(IpAddr::V4(v4)) => v4 == Ipv4Addr::LOCALHOST || v4.is_unspecified(),
        Ok(IpAddr::V6(v6)) => {
            v6.is_loopback()
                || v6.is_unspecified()
                || v6
                    .to_ipv4_mapped()
                    .is_some_and(|v4| v4 == Ipv4Addr::LOCALHOST || v4.is_unspecified())
        }
        Err(_) => is_loopback(h),
    }
}

/// リモートのマシンの `remote` のポートを、手元の `local` で見るための URL（host は 127.0.0.1 にする）。
pub fn rewrite(u: &Url, local: u16) -> Url {
    let mut v = u.clone();
    let _ = v.set_host(Some("127.0.0.1"));
    let _ = v.set_port(Some(local));
    v
}

/// 待ち受けのポートに先に試す番号（20000〜29999）。マシンとリモートのポートだけから決まる（FNV-1a）ので、起動し直しても同じ。
/// OS が空きポートを選ぶ範囲（Linux は 32768〜、macOS は 49152〜）の外にして、ほかの接続とぶつかりにくくする。
fn preferred_port(target: &str, remote: u16) -> u16 {
    let mut h: u32 = 0x811c_9dc5;
    for b in target.bytes().chain([0]).chain(remote.to_be_bytes()) {
        h ^= u32::from(b);
        h = h.wrapping_mul(0x0100_0193);
    }
    20000 + (h % 10000) as u16
}

/// 手元の 127.0.0.1 で待ち受ける。`preferred` が使えればそれを、使えなければ空きポートを使う。
/// 先に `preferred` へつないでみて、誰かが答えたら使わない（macOS では、ほかのプログラムが 0.0.0.0 で待っているポートにも
/// 127.0.0.1 で bind できてしまい、そのプログラムへの手元の接続を横取りするため）。
fn bind_listener(preferred: u16) -> Result<TcpListener, String> {
    let taken = TcpStream::connect_timeout(
        &(Ipv4Addr::LOCALHOST, preferred).into(),
        Duration::from_millis(200),
    )
    .is_ok();
    if !taken {
        if let Ok(l) = TcpListener::bind((Ipv4Addr::LOCALHOST, preferred)) {
            return Ok(l);
        }
    }
    TcpListener::bind((Ipv4Addr::LOCALHOST, 0)).map_err(|e| e.to_string())
}

/// `kisui relay` の断りを、ユーザーに見せる文にする。
fn explain(e: ProbeError, target: &str, remote: u16) -> String {
    match e {
        ProbeError::Refused(r) if r.starts_with("unreachable") => {
            format!("nothing is listening on port {remote} of {target} ({r})")
        }
        ProbeError::Refused(r) => {
            format!("could not open port {remote} of {target} through kisui relay: {r}")
        }
        ProbeError::NoAnswer => format!(
            "kisui relay on {target} did not answer while opening port {remote} (the ssh connection may be broken; try again)"
        ),
    }
}

impl Forwards {
    /// 本番の Forwards：`ssh <マシン> -- <kisui> relay` を、askpass つきで起こす。
    pub fn new(ask: Arc<AskpassServer>) -> Self {
        let seq = AtomicU64::new(0);
        Self::with_spawn(Box::new(move |target| {
            let conn = format!("relay-{}", seq.fetch_add(1, Ordering::Relaxed));
            spawn_relay(target, &ask, &conn)
        }))
    }

    fn with_spawn(spawn: Box<Spawn>) -> Self {
        Forwards {
            relays: Arc::new(Relays {
                spawn,
                slots: Mutex::default(),
                closed: AtomicBool::new(false),
            }),
            listeners: Mutex::default(),
            probe_timeout: PROBE_TIMEOUT,
        }
    }

    /// `target` のマシンの `remote` ポートにつながるかを確かめる。`kisui relay` が答えなければ（ssh が FIN を返さずに
    /// 切れた など）、その relay を止めて 1 度だけ張り直す。止めた relay は、ブラウザの接続のときにも張り直される。
    fn probe(&self, target: &str, remote: u16) -> Result<(), String> {
        let relay = self.relays.get(target, false)?;
        match relay.probe(remote, self.probe_timeout) {
            Ok(()) => return Ok(()),
            Err(ProbeError::NoAnswer) => relay.close(),
            Err(e) => return Err(explain(e, target, remote)),
        }
        let relay = self.relays.get(target, false)?;
        relay
            .probe(remote, self.probe_timeout)
            .map_err(|e| explain(e, target, remote))
    }

    /// `target` のマシンの `remote` ポートを見せる手元のポートを返す。つながらなければ（そのポートで誰も待っていない など）理由を返す。
    /// `kisui relay` も待ち受けも、あれば使い回す。
    fn ensure(&self, target: &str, remote: u16) -> Result<u16, String> {
        self.probe(target, remote)?;
        let key = (target.to_string(), remote);
        let mut map = self.listeners.lock().unwrap();
        if let Some(l) = map.get(&key) {
            return Ok(l.port);
        }
        if map.len() >= MAX_LISTENERS {
            return Err(format!(
                "could not open port {remote} of {target}: kisui-terminal already relays {MAX_LISTENERS} ports (restart kisui-terminal to close them)"
            ));
        }
        let l = bind_listener(preferred_port(target, remote))?;
        let port = l.local_addr().map_err(|e| e.to_string())?.port();
        let stop = Arc::new(AtomicBool::new(false));
        let relays = Arc::clone(&self.relays);
        let st = Arc::clone(&stop);
        let target = target.to_string();
        std::thread::spawn(move || {
            for c in l.incoming() {
                if st.load(Ordering::SeqCst) {
                    break;
                }
                let Ok(sock) = c else { continue };
                let relays = Arc::clone(&relays);
                let target = target.clone();
                // ssh が切れていれば張り直す（ssh の質問を待つことがあるので、受ける糸の外で）
                std::thread::spawn(move || {
                    if let Ok(r) = relays.get(&target, true) {
                        r.pipe(sock, remote);
                    }
                });
            }
        });
        map.insert(key, Listener { port, stop });
        Ok(port)
    }

    /// 手元の `port` が、`target` のマシンの中継の待ち受けか。
    pub fn listens(&self, target: &str, port: u16) -> bool {
        self.listeners
            .lock()
            .unwrap()
            .iter()
            .any(|((t, _), l)| t == target && l.port == port)
    }

    /// 全部の待ち受けと `kisui relay` を止める（アプリの終了時）。
    pub fn close_all(&self) {
        let all: Vec<Listener> = self
            .listeners
            .lock()
            .unwrap()
            .drain()
            .map(|(_, l)| l)
            .collect();
        for l in all {
            l.stop.store(true, Ordering::SeqCst);
            // 受けるのを待っている糸を起こす
            let _ = TcpStream::connect_timeout(
                &(Ipv4Addr::LOCALHOST, l.port).into(),
                Duration::from_millis(200),
            );
        }
        self.relays.close_all();
    }
}

/// target のマシンで u を見るときの、実際に開く URL。リモートのマシンで localhost 系なら、中継越しの URL にする。
fn resolve(f: &Forwards, target: &str, u: Url) -> Result<Url, String> {
    let Some(host) = u.host_str() else {
        return Err("no host".into());
    };
    if target == LOCAL || !is_loopback(host) {
        return Ok(u);
    }
    // 手元で開くと手元の別のサービスに行き、中継すると localhost の別のサービスに行くことがあるので、開かない
    if !reaches_localhost(host) {
        return Err(format!(
            "could not open {host}: the relay reaches only localhost of the remote machine"
        ));
    }
    let remote = u
        .port_or_known_default()
        .ok_or_else(|| "no port".to_string())?;
    let local = f.ensure(target, remote)?;
    Ok(rewrite(&u, local))
}

/// OS の既定のブラウザで `u` を開く（`open` / `xdg-open`）。
fn open_with_os(u: &Url) -> Result<(), String> {
    let opener = if cfg!(target_os = "macos") {
        "open"
    } else {
        "xdg-open"
    };
    std::process::Command::new(opener)
        .arg(u.as_str())
        .stdin(Stdio::null())
        .stdout(Stdio::null())
        .stderr(Stdio::null())
        .spawn()
        .map(|mut c| {
            std::thread::spawn(move || {
                let _ = c.wait();
            });
        })
        .map_err(|e| format!("failed to start {opener}: {e}"))
}

/// URL を、手元の既定のブラウザで開く。`target` はその URL が見えているマシン（ターミナルのあるマシン。「ローカル」か ssh の宛先）。
/// リモートのマシンの localhost 系は、`kisui relay` の中継を用意して、手元の待ち受けの URL で開く（#96・#127）。
/// 開いてよいのは `parse_url` が通る URL（http と https。ユーザー名とパスワードを含むものは断る）だけ。
#[tauri::command(async)]
pub fn open_url_external(
    forwards: State<Forwards>,
    webview: Webview,
    target: String,
    url: String,
) -> Result<(), String> {
    from_main(&webview)?;
    let u = resolve(&forwards, &target, parse_url(&url)?)?;
    open_with_os(&u)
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
    use crate::relay::fake;
    use std::io::{Read, Write};

    #[test]
    fn only_http_and_https() {
        assert!(parse_url("https://example.com/a?b=1").is_ok());
        assert!(parse_url(" http://localhost:3000 ").is_ok());
        for bad in [
            "",
            "example.com",
            "file:///etc/passwd",
            "javascript:alert(1)",
            "tauri://localhost/",
            "ipc://localhost/x",
            "data:text/html,hi",
            "https://user:pw@example.com/",
            "https://user@example.com/",
            "http://a b",
            "http://x\n.example",
        ] {
            assert!(parse_url(bad).is_err(), "{bad:?} must be rejected");
        }
    }

    #[test]
    fn loopback_hosts() {
        for h in [
            "localhost",
            "127.0.0.1",
            "[::1]",
            "0.0.0.0",
            "app.localhost",
            "LOCALHOST",
            "localhost.",
            "127.0.0.2",
            "127.1.2.3",
            "[::ffff:127.0.0.1]",
            "[::]",
            "[0:0:0:0:0:0:0:1]",
        ] {
            assert!(is_loopback(h), "{h}");
        }
        for h in [
            "example.com",
            "192.168.0.2",
            "localhost.example.com",
            "[::ffff:192.168.0.2]",
            "[fe80::1]",
            "127.0.0.1.example.com",
        ] {
            assert!(!is_loopback(h), "{h}");
        }
    }

    #[test]
    fn relays_only_hosts_that_mean_localhost() {
        for h in [
            "localhost",
            "app.localhost",
            "127.0.0.1",
            "0.0.0.0",
            "[::1]",
            "[::]",
            "[::ffff:127.0.0.1]",
        ] {
            assert!(reaches_localhost(h), "{h}");
        }
        for h in ["127.0.0.2", "127.1.2.3", "[::ffff:127.0.0.2]"] {
            assert!(is_loopback(h) && !reaches_localhost(h), "{h}");
        }
    }

    #[test]
    fn another_loopback_address_of_a_remote_machine_is_not_opened() {
        let (f, _) = fake_forwards();
        let u = parse_url("http://127.0.0.2:3000/").unwrap();
        let err = resolve(&f, "dev", u).unwrap_err();
        assert!(err.contains("only localhost"), "{err}");
        f.close_all();
    }

    #[test]
    fn rewrite_to_the_local_listener() {
        let u = parse_url("http://localhost:3000/a/b?x=1#f").unwrap();
        assert_eq!(
            rewrite(&u, 41234).as_str(),
            "http://127.0.0.1:41234/a/b?x=1#f"
        );
        // 既定のポート（https の 443）の URL も、手元の待ち受けのポートに直る
        let s = parse_url("https://localhost/").unwrap();
        assert_eq!(rewrite(&s, 5000).as_str(), "https://127.0.0.1:5000/");
    }

    /// 偽の `kisui relay` を起こす Forwards。起こした数と、起こした偽物の手を見られる。
    fn fake_forwards() -> (Forwards, Arc<Mutex<Vec<(String, fake::Handle)>>>) {
        let started: Arc<Mutex<Vec<(String, fake::Handle)>>> = Arc::default();
        let s = Arc::clone(&started);
        let f = Forwards::with_spawn(Box::new(move |target| {
            let (t, h) = fake::start("", "@@kisui-relay 1@@\n", true);
            s.lock().unwrap().push((target.to_string(), h));
            Ok(t)
        }));
        (f, started)
    }

    /// ブラウザの代わりに、手元の待ち受けにつないで送り、返ってきたものを読む。
    fn fetch(local: u16, data: &[u8]) -> Vec<u8> {
        let mut c = TcpStream::connect((Ipv4Addr::LOCALHOST, local)).unwrap();
        c.set_read_timeout(Some(Duration::from_secs(10))).unwrap();
        c.write_all(data).unwrap();
        c.shutdown(std::net::Shutdown::Write).unwrap();
        let mut got = Vec::new();
        c.read_to_end(&mut got).unwrap();
        got
    }

    #[test]
    fn opens_through_the_relay_and_reuses_it() {
        let (f, started) = fake_forwards();
        let p1 = fake::echo_server();
        let p2 = fake::echo_server();
        let a = f.ensure("dev", p1).unwrap();
        assert_eq!(
            fetch(a, b"GET / HTTP/1.0\r\n\r\n"),
            b"GET / HTTP/1.0\r\n\r\n"
        );
        // 同じマシンとポートは、同じ待ち受けと同じ relay
        assert_eq!(f.ensure("dev", p1).unwrap(), a);
        // 同じマシンの別のポートは、別の待ち受けで、relay は同じ
        let b = f.ensure("dev", p2).unwrap();
        assert_ne!(a, b);
        assert_eq!(fetch(b, b"x"), b"x");
        assert_eq!(started.lock().unwrap().len(), 1);
        // 別のマシンは、別の relay
        f.ensure("other", p1).unwrap();
        let names: Vec<String> = started
            .lock()
            .unwrap()
            .iter()
            .map(|(t, _)| t.clone())
            .collect();
        assert_eq!(names, ["dev", "other"]);
        f.close_all();
    }

    // 中継の待ち受けは MAX_LISTENERS 個まで。それより多くは作らず、理由を返す。作ったものは使い回せる。
    #[test]
    fn limits_the_number_of_listeners() {
        let (f, _) = fake_forwards();
        let ports: Vec<u16> = (0..=MAX_LISTENERS).map(|_| fake::echo_server()).collect();
        let first = f.ensure("dev", ports[0]).unwrap();
        for &p in &ports[1..MAX_LISTENERS] {
            f.ensure("dev", p).unwrap();
        }
        let err = f.ensure("dev", ports[MAX_LISTENERS]).unwrap_err();
        assert!(err.contains("already relays"), "{err}");
        assert_eq!(f.ensure("dev", ports[0]).unwrap(), first);
        f.close_all();
    }

    // 待ち受けのポートは、マシンとリモートのポートだけで決まる（起動し直しても同じ origin になる）
    #[test]
    fn preferred_ports_are_stable() {
        let a = preferred_port("dev", 3000);
        assert_eq!(a, preferred_port("dev", 3000));
        assert!((20000..30000).contains(&a), "{a}");
        assert_ne!(a, preferred_port("dev", 3001));
        assert_ne!(a, preferred_port("other", 3000));
    }

    // 起動し直した（別の Forwards）ときも、同じマシンとポートは同じ待ち受けのポートになる
    #[test]
    fn the_same_local_port_after_a_restart() {
        let p = fake::echo_server();
        let (f, _) = fake_forwards();
        let a = f.ensure("restart-test", p).unwrap();
        f.close_all();
        // 先に試すポートがたまたまほかのプログラムに使われていて、空きポートになったときは、確かめられないので飛ばす
        if a != preferred_port("restart-test", p) {
            eprintln!(
                "skipped: port {} is in use",
                preferred_port("restart-test", p)
            );
            return;
        }
        // 止めた待ち受けの糸がソケットを閉じるのを待つ（本当の起動し直しでは、前のプロセスごと無くなっている）
        let until = Instant::now() + Duration::from_secs(5);
        while TcpStream::connect((Ipv4Addr::LOCALHOST, a)).is_ok() && Instant::now() < until {
            std::thread::sleep(Duration::from_millis(20));
        }
        let (g, _) = fake_forwards();
        let b = g.ensure("restart-test", p).unwrap();
        assert_eq!(a, b);
        assert_eq!(fetch(b, b"x"), b"x");
        g.close_all();
    }

    // 先に試すポートでほかのプログラムが待っていれば、そこを使わずに空きポートにする
    #[test]
    fn skips_a_preferred_port_in_use() {
        let other = TcpListener::bind((Ipv4Addr::LOCALHOST, 0)).unwrap();
        let taken = other.local_addr().unwrap().port();
        let l = bind_listener(taken).unwrap();
        assert_ne!(l.local_addr().unwrap().port(), taken);
    }

    #[test]
    fn tells_when_nothing_listens_on_the_remote_port() {
        let (f, _) = fake_forwards();
        let e = f.ensure("dev", fake::closed_port()).unwrap_err();
        assert!(e.starts_with("nothing is listening on port"), "{e}");
        f.close_all();
    }

    /// ssh が切れたら、次にブラウザがつなぐときに張り直す（待ち受けのポートは変わらない）。
    #[test]
    fn reconnects_after_ssh_ends() {
        let (f, started) = fake_forwards();
        let p = fake::echo_server();
        let local = f.ensure("dev", p).unwrap();
        assert_eq!(fetch(local, b"one"), b"one");
        let (_, h) = started.lock().unwrap()[0].clone();
        h.die();
        // 切れたのが分かるまで待つ
        let start = Instant::now();
        loop {
            let slot = f.relays.slots.lock().unwrap()["dev"].clone();
            if !slot.lock().unwrap().relay.as_ref().unwrap().alive() {
                break;
            }
            assert!(start.elapsed() < Duration::from_secs(10));
            std::thread::sleep(Duration::from_millis(10));
        }
        assert_eq!(fetch(local, b"two"), b"two");
        assert_eq!(started.lock().unwrap().len(), 2);
        // URL を開き直しても、同じ待ち受け
        assert_eq!(f.ensure("dev", p).unwrap(), local);
        assert_eq!(started.lock().unwrap().len(), 2);
        f.close_all();
    }

    /// ssh が FIN を返さずに切れて relay が答えなくなったら、URL を開くときに止めて張り直す
    /// （ServerAliveInterval で ssh が自分で終わるより前でも、開けるように）。
    #[test]
    fn restarts_a_relay_that_does_not_answer() {
        let (mut f, started) = fake_forwards();
        f.probe_timeout = Duration::from_millis(300);
        let p = fake::echo_server();
        let local = f.ensure("dev", p).unwrap();
        let (_, h) = started.lock().unwrap()[0].clone();
        h.silent.store(true, Ordering::SeqCst);
        assert_eq!(f.ensure("dev", p).unwrap(), local);
        assert_eq!(started.lock().unwrap().len(), 2);
        assert_eq!(fetch(local, b"after"), b"after");
        f.close_all();
    }

    /// 張り直しても答えなければ、「誰も待っていない」とは分けた理由を出す。
    #[test]
    fn says_when_the_relay_does_not_answer() {
        let calls = Arc::new(AtomicU64::new(0));
        let c = Arc::clone(&calls);
        let mut f = Forwards::with_spawn(Box::new(move |_| {
            c.fetch_add(1, Ordering::SeqCst);
            let (t, h) = fake::start("", "@@kisui-relay 1@@\n", true);
            h.silent.store(true, Ordering::SeqCst);
            Ok(t)
        }));
        f.probe_timeout = Duration::from_millis(200);
        let e = f.ensure("dev", fake::echo_server()).unwrap_err();
        assert!(e.contains("did not answer"), "{e}");
        assert_eq!(calls.load(Ordering::SeqCst), 2);
        f.close_all();
    }

    /// relay を張れなかったら、ブラウザの接続のためには、しばらく張り直さない（URL を開くときは張り直す）。
    #[test]
    fn does_not_respawn_ssh_for_every_browser_connection_after_a_failure() {
        let calls = Arc::new(AtomicU64::new(0));
        let c = Arc::clone(&calls);
        let f = Forwards::with_spawn(Box::new(move |_| {
            c.fetch_add(1, Ordering::SeqCst);
            Err("ssh: connect to host dev: Connection refused".into())
        }));
        assert!(f.relays.get("dev", true).is_err());
        assert!(f.relays.get("dev", true).is_err());
        assert_eq!(calls.load(Ordering::SeqCst), 1);
        let e = f.ensure("dev", 3000).unwrap_err();
        assert!(e.contains("Connection refused"), "{e}");
        assert_eq!(calls.load(Ordering::SeqCst), 2);
    }

    // Tauri の API を外の URL に渡さない：どの capability にも `remote`（外の URL に権限を渡す指定）を書かない。
    #[test]
    fn no_capability_for_remote_pages() {
        let dir = concat!(env!("CARGO_MANIFEST_DIR"), "/capabilities");
        for e in std::fs::read_dir(dir).unwrap() {
            let s = std::fs::read_to_string(e.unwrap().path()).unwrap();
            let v: serde_json::Value = serde_json::from_str(&s).unwrap();
            assert!(
                v.get("remote").is_none(),
                "a capability must not have remote"
            );
            // 権限を持つのは、Main Window の画面（webview の main）と、Detached Window の画面（detached_window.rs）と、
            // kisui-terminal の外から開く履歴の Window（clipboard_popup.rs）だけ。
            // Main Window と Detached Window は Window（windows）で指さない。Window で指すと、同じ Window に重ねる内蔵ブラウザのタブ
            // （子の webview。browser.rs）にも当たる。
            // ワイルドカードは、Detached Window のラベル（殻が作る `detached-<番号>`）に当てる 1 つだけ
            let none = serde_json::json!([]);
            let windows = v.get("windows").unwrap_or(&none);
            let webviews = v.get("webviews").unwrap_or(&none);
            let detached = format!("{}*", crate::detached_window::LABEL_PREFIX);
            assert!(
                (*windows == none
                    && (*webviews == serde_json::json!([crate::caller::MAIN])
                        || *webviews == serde_json::json!([detached])))
                    || (*windows == serde_json::json!([crate::clipboard_popup::LABEL])
                        && *webviews == none),
                "unexpected windows or webviews in a capability: {windows} {webviews}"
            );
            // どの指し方も、内蔵ブラウザのタブのページ（子の webview。ラベルは `browser-…`）には当たらない。
            // Detached Window に置いたタブでも、Window のラベルは windows で指していないので当たらない
            let tab = crate::browser::label("t1");
            assert!(crate::browser::is_tab_label(&tab));
            for p in windows
                .as_array()
                .unwrap()
                .iter()
                .chain(webviews.as_array().unwrap())
            {
                let p = p.as_str().unwrap();
                assert!(!matches_label(p, &tab), "{p} matches a browser tab");
                // 当たるのは、決めたラベルだけ
                for (label, want) in [
                    (crate::caller::MAIN, p == crate::caller::MAIN),
                    ("detached-1", p == detached),
                    ("detached-27", p == detached),
                    (
                        crate::clipboard_popup::LABEL,
                        p == crate::clipboard_popup::LABEL,
                    ),
                ] {
                    assert_eq!(matches_label(p, label), want, "{p} {label}");
                }
            }
        }
    }

    /// capability の `windows`・`webviews` の 1 つ `pattern` が、ラベルに当たるか。この試験が許す形（そのままの名前か、
    /// 終わりに `*` が 1 つ）だけを読む。ほかのワイルドカードの字があれば、当たるとみなして落とす。
    fn matches_label(pattern: &str, label: &str) -> bool {
        match pattern.strip_suffix('*') {
            Some(prefix) => {
                assert!(
                    !prefix.is_empty() && !prefix.contains(['*', '?', '[', ']']),
                    "unexpected wildcard in a capability: {pattern}"
                );
                label.starts_with(prefix)
            }
            None => {
                assert!(
                    !pattern.contains(['*', '?', '[', ']']),
                    "unexpected wildcard in a capability: {pattern}"
                );
                pattern == label
            }
        }
    }
}

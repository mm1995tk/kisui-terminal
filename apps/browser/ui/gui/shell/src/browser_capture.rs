//! 内蔵ブラウザのタブを、通信を記録するプロキシ（`kisui serve` の proxy.*。#409）に通す。設計書 docs/design/browser-and-proxy.md の
//! 「通信を記録するプロキシ（#409）」。
//!
//! プロキシは、手元のマシンの `kisui serve` が 127.0.0.1 のポートで動かす（Go の proxy パッケージ）。画面が、通すと決めた
//! タブの webview を、そのポートをプロキシにして作り直す（`browser_open` の `proxy`）。
//!
//! - **通すのはそのタブだけ**：プロキシの設定は、OS の WebView ではタブ（webview）ごとではなく、ページのデータ
//!   （Cookie などの置き場。macOS は WKWebsiteDataStore、Linux は WebsiteDataManager）ごとに付く。共有のデータに付けると、
//!   ほかのタブも通ってしまう。そこで、通すタブには、そのタブだけの、ディスクに残さないデータを使う（シークレットのタブと同じ）。
//!   通している間は、共有のログインが見えない（通したタブの中でログインし直す。その通信も記録に出る）。
//!   ページが開いた新しい Window のタブは、開いた元のタブと同じデータを使うので、同じプロキシに通る。
//! - **証明書**：プロキシは HTTPS の間に入り、自前の認証局で作った証明書を返す。認証局は OS に入れないので、
//!   WebView はその証明書を信じない。OS の WebView には、認証局をデータごとに足す口が無い。そこで、通すタブのデータに限って、
//!   証明書の確かめ方を変える。macOS は、証明書の確認の問い合わせで、プロキシの認証局（`kisui serve` が `proxy.start` で
//!   返す証明書）だけを根にして確かめ直し、それに連なる証明書（行き先の名前も合うもの）だけを「使う」と答える。ほかは断る
//!   （127.0.0.1 のポートを、プロキシの代わりに別のプログラムが待ち受けても、そのタブの通信は読めない）。Linux は TLS の
//!   エラーを無視する設定にしている（kisui-terminal は macOS だけをサポートする）。
//!   このタブの通信は、すべて 127.0.0.1 のプロキシに行き、行き先の証明書はプロキシが OS の認証局で確かめる
//!   （正しくなければ、プロキシが 502 を返す）。ほかのタブ・メインの画面の確かめ方は変えない。
//! - **macOS の ATS**：App Transport Security が掛かっている間は、「使う」と答えても信頼の確認を緩められず、TLS が
//!   errSSLATSViolation（-9880）で失敗する。そこで、Info.plist（ui/gui/src-tauri/Info.plist）の
//!   `NSAllowsArbitraryLoadsInWebContent` で、WebView の通信に限って ATS を外している。外れるのは ATS の上乗せの確認
//!   （TLS 1.2 以上など）と外の `http://` を止める動きだけで、通していないタブの証明書の確認は変わらない。
//! - **localhost のページ**：macOS の WebView は、ループバック宛ての通信をプロキシに渡さない。画面は、localhost などの URL を、
//!   プロキシだけが知っている別名のホストに替えて開く（apps/browser/ui/gui/frontend/features/loopback.ts。設計書の「localhost のページ」）。
//!   ページの中の、元の名前を指す通信と遷移は、`loopback_script` のスクリプトが別名に替える。
//! - macOS は 14 以降（データごとのプロキシの設定 `proxyConfigurations` が要る）。13 以前では、通せないと答える。

use tauri::Url;

/// PEM の証明書（最初の 1 つ）の DER。読めなければ None。
pub fn ca_der(pem: &str) -> Option<Vec<u8>> {
    const BEGIN: &str = "-----BEGIN CERTIFICATE-----";
    const END: &str = "-----END CERTIFICATE-----";
    let body = pem.split_once(BEGIN)?.1.split_once(END)?.0;
    let der = base64_decode(body)?;
    (!der.is_empty()).then_some(der)
}

/// 標準の base64（空白と改行は飛ばす）。正しくなければ None。
fn base64_decode(s: &str) -> Option<Vec<u8>> {
    let mut out = Vec::new();
    let mut acc: u32 = 0;
    let mut bits = 0;
    let mut pad = 0;
    for c in s.bytes() {
        let v = match c {
            b'A'..=b'Z' => c - b'A',
            b'a'..=b'z' => c - b'a' + 26,
            b'0'..=b'9' => c - b'0' + 52,
            b'+' => 62,
            b'/' => 63,
            b'=' => {
                pad += 1;
                continue;
            }
            b' ' | b'\t' | b'\r' | b'\n' => continue,
            _ => return None,
        };
        // 埋め草の後に字は来ない
        if pad > 0 {
            return None;
        }
        acc = (acc << 6) | u32::from(v);
        bits += 6;
        if bits >= 8 {
            bits -= 8;
            out.push((acc >> bits) as u8);
            acc &= (1 << bits) - 1;
        }
    }
    (pad <= 2).then_some(out)
}

/// プロキシの待ち受け口（127.0.0.1 の port）の URL。
pub fn proxy_url(port: u16) -> Result<Url, String> {
    if port == 0 {
        return Err("invalid proxy port".into());
    }
    Url::parse(&format!("http://127.0.0.1:{port}")).map_err(|e| e.to_string())
}

/// localhost などの別名の土台として、ページのスクリプトに入れてよい名前か（`k<でたらめな字>.localhost`）。
pub fn valid_loopback(base: &str) -> bool {
    base.strip_suffix(".localhost").is_some_and(|label| {
        (1..=63).contains(&label.len())
            && label
                .bytes()
                .all(|b| b.is_ascii_lowercase() || b.is_ascii_digit())
    })
}

/// 別名 base のページの中の、元の名前（localhost など）を指す通信と遷移を、別名に替えるスクリプト（browser_loopback.js）。
/// base は `valid_loopback` で確かめたもの。
pub fn loopback_script(base: &str) -> String {
    include_str!("browser_loopback.js").replace("__BASE__", base)
}

/// Linux：このタブだけのデータを使い、proxy（`proxy_url` の URL）のプロキシに通す webview にする。
#[cfg(target_os = "linux")]
pub fn with_proxy(
    builder: tauri::WebviewBuilder<tauri::Wry>,
    proxy: Url,
) -> tauri::WebviewBuilder<tauri::Wry> {
    builder.incognito(true).proxy_url(proxy)
}

/// Linux：作った webview のデータに、TLS のエラーを無視させてから、url を開く。
/// 設定の前に読み込みが始まらないよう、webview は `about:blank` で作っておく（呼ぶ側）。
#[cfg(target_os = "linux")]
pub fn trust_and_load(v: &tauri::Webview, url: Url) -> Result<(), String> {
    v.with_webview(move |pv| {
        use webkit2gtk::{TLSErrorsPolicy, WebViewExt, WebsiteDataManagerExt};
        let w = pv.inner();
        match w.website_data_manager() {
            Some(m) => {
                m.set_tls_errors_policy(TLSErrorsPolicy::Ignore);
                w.load_uri(url.as_str());
            }
            // データが取れなければ、開かない（証明書のエラーのページを出すより、何も出さない方が分かりやすい）
            None => {
                eprintln!("kisui-terminal: cannot set up the proxied tab; the page is not opened")
            }
        }
    })
    .map_err(|e| e.to_string())
}

#[cfg(target_os = "macos")]
pub use mac::{add_method, configuration, forget, log_failure, Configuration};

#[cfg(target_os = "macos")]
mod mac {
    use std::cell::RefCell;
    use std::ffi::{c_char, c_void, CStr, CString};
    use std::sync::OnceLock;

    use block2::Block;
    use core_foundation::base::TCFType;
    use objc2::encode::{Encoding, RefEncode};
    use objc2::rc::Retained;
    use objc2::runtime::{AnyObject, Imp, NSObject, NSObjectProtocol, Sel};
    use objc2::{class, msg_send, sel};
    use objc2_foundation::{NSArray, NSString};
    use objc2_web_kit::{WKWebView, WKWebViewConfiguration, WKWebsiteDataStore};
    use security_framework::certificate::SecCertificate;
    use security_framework::policy::SecPolicy;
    use security_framework::secure_transport::SslProtocolSide;
    use security_framework::trust::SecTrust as Trust;
    use tauri::{AppHandle, Manager};

    /// 通すタブに使う WebView の設定（そのタブだけの、ディスクに残さないデータストアにプロキシを当てたもの）。
    pub struct Configuration(pub Retained<WKWebViewConfiguration>);

    // SAFETY: 作ったメインスレッドの外では、持って運ぶだけで、メッセージを送らない。
    unsafe impl Send for Configuration {}

    thread_local! {
        /// 通しているタブのデータストア（元のタブの id → データストア）。証明書の確認の問い合わせで、通しているタブの
        /// webview かを見分ける。メインスレッドだけが触る。
        /// 3 つ目は、そのタブのプロキシの認証局の証明書（DER）。
        static STORES: RefCell<Vec<(String, Retained<WKWebsiteDataStore>, Vec<u8>)>> = const { RefCell::new(Vec::new()) };
        /// 「この証明書を使う」と答えたことを、もうログに書いたデータストア（アドレス）。データストアごとに最初の 1 回だけ
        /// 書く（見たサイトの名前が、通している間ずっとログに溜まらないように）。メインスレッドだけが触る。
        static ANSWERED: RefCell<Vec<usize>> = const { RefCell::new(Vec::new()) };
    }

    /// データストア store で、初めて「この証明書を使う」と答えたか（初めてなら覚える）。
    fn first_answer(store: &WKWebsiteDataStore) -> bool {
        let addr = std::ptr::from_ref(store) as usize;
        ANSWERED.with(|a| {
            let mut a = a.borrow_mut();
            if a.contains(&addr) {
                return false;
            }
            a.push(addr);
            true
        })
    }

    type NwObject = *mut NSObject;

    #[link(name = "Network", kind = "framework")]
    extern "C" {
        fn nw_endpoint_create_host(hostname: *const c_char, port: *const c_char) -> NwObject;
    }

    #[link(name = "Foundation", kind = "framework")]
    extern "C" {
        fn NSLog(format: &NSString, ...);
    }

    /// 通すタブのことを、macOS のログ（`log stream` で見える。プロセスは kisui-terminal）に 1 行書く。
    /// 通したタブのページが出ないとき（#409）、証明書の確認の問い合わせが来たか・どう答えたか・読み込みがどう失敗したかを、
    /// 後から見分けるため。
    fn note(msg: &str) {
        let line = NSString::from_str(&format!("kisui-terminal: proxied tab: {msg}"));
        // SAFETY: 書式は %@ 1 つで、渡すのは生きている NSString
        unsafe { NSLog(objc2_foundation::ns_string!("%@"), &*line) };
    }

    /// `nw_proxy_config_create_http_connect`（macOS 14 から）。古い macOS でも起動できるよう、リンクせずに探す。
    fn http_connect_fn() -> Option<unsafe extern "C" fn(NwObject, NwObject) -> NwObject> {
        static F: OnceLock<Option<usize>> = OnceLock::new();
        let p = (*F.get_or_init(|| {
            // SAFETY: 名前は NUL で終わる。見つからなければ null
            let p = unsafe {
                libc::dlsym(
                    libc::RTLD_DEFAULT,
                    c"nw_proxy_config_create_http_connect".as_ptr(),
                )
            };
            (!p.is_null()).then_some(p as usize)
        }))?;
        // SAFETY: 探した関数は、Network.framework の宣言（endpoint と TLS の設定を受けて設定を返す）と同じ型
        Some(unsafe { std::mem::transmute::<*mut c_void, _>(p as *mut c_void) })
    }

    /// 127.0.0.1 の port を HTTP CONNECT のプロキシにする設定。
    fn http_connect_config(port: u16) -> Option<Retained<NSObject>> {
        let create = http_connect_fn()?;
        let host = CString::new("127.0.0.1").ok()?;
        let port = CString::new(port.to_string()).ok()?;
        // SAFETY: 引数は生きている。返るのは retain 済み（+1）のオブジェクトか null
        unsafe {
            let endpoint =
                Retained::from_raw(nw_endpoint_create_host(host.as_ptr(), port.as_ptr()))?;
            Retained::from_raw(create(
                Retained::as_ptr(&endpoint).cast_mut(),
                std::ptr::null_mut(),
            ))
        }
    }

    /// 元のタブ root を port のプロキシに通す WebView の設定を作る。ca はプロキシの認証局の証明書（DER）。
    /// 作れなければ、その理由。
    pub async fn configuration(
        app: &AppHandle,
        root: String,
        port: u16,
        ca: Vec<u8>,
    ) -> Result<Configuration, String> {
        if SecCertificate::from_der(&ca).is_err() {
            return Err("cannot read the certificate authority of the proxy".into());
        }
        let main = app
            .get_webview(kisui_shell::caller::MAIN)
            .ok_or("no main webview")?;
        let (tx, rx) = tokio::sync::oneshot::channel();
        main.with_webview(move |pv| {
            let _ = tx.send(configure(&pv, root, port, ca));
        })
        .map_err(|e| e.to_string())?;
        rx.await.map_err(|e| e.to_string())?
    }

    /// メインスレッドで、データストアと設定を作り、証明書の確認の受け口を足す。
    fn configure(
        pv: &tauri::webview::PlatformWebview,
        root: String,
        port: u16,
        ca: Vec<u8>,
    ) -> Result<Configuration, String> {
        let (main, mtm) = kisui_shell::webview::wk_webview(pv).ok_or("not on the main thread")?;
        // SAFETY: メインスレッドで呼ぶ（mtm）
        unsafe {
            let store = WKWebsiteDataStore::nonPersistentDataStore(mtm);
            if !store.respondsToSelector(sel!(setProxyConfigurations:)) {
                return Err("the proxy needs macOS 14 or later".into());
            }
            let proxy = http_connect_config(port).ok_or("the proxy needs macOS 14 or later")?;
            if !install_handlers(main) {
                note("cannot add the handler of certificate checks to the navigation delegate");
                return Err("cannot make the page trust the proxy".into());
            }
            let configs = NSArray::from_retained_slice(&[proxy]);
            // proxyConfigurations は NSArray<nw_proxy_config_t>（macOS 14 から。上で確かめた）
            let _: () = msg_send![&store, setProxyConfigurations: &*configs];
            let config = WKWebViewConfiguration::new(mtm);
            config.setWebsiteDataStore(&store);
            note(&format!(
                "made a data store {:p} that goes through 127.0.0.1:{port}",
                Retained::as_ptr(&store)
            ));
            // 前に閉じたデータストアと同じアドレスに作られることがあるので、新しいデータストアとして書き直す
            let addr = Retained::as_ptr(&store) as usize;
            ANSWERED.with(|a| a.borrow_mut().retain(|x| *x != addr));
            STORES.with(|s| {
                let mut s = s.borrow_mut();
                s.retain(|(r, _, _)| *r != root);
                s.push((root, store, ca));
            });
            Ok(Configuration(config))
        }
    }

    /// 元のタブ root の下のタブが全部閉じた、または root を通さずに作り直す。データストアを忘れる
    /// （どのスレッドから呼んでもよい）。忘れたデータストアは、通しているタブのものとみなさない（証明書の確認は既定の扱い）。
    pub fn forget(app: &AppHandle, root: &str) {
        let root = root.to_string();
        let _ = app.run_on_main_thread(move || {
            STORES.with(|s| s.borrow_mut().retain(|(r, _, _)| *r != root))
        });
    }

    /// webview のデータストアと、それが通しているタブのもの（覚えたデータストア）なら、そのプロキシの認証局の証明書（DER）。
    fn proxied_ca(webview: &WKWebView) -> (Retained<WKWebsiteDataStore>, Option<Vec<u8>>) {
        // SAFETY: メインスレッドで呼ばれる（WKNavigationDelegate の受け口の中）
        let store = unsafe { webview.configuration().websiteDataStore() };
        let ca = STORES.with(|s| {
            s.borrow()
                .iter()
                .find(|(_, kept, _)| std::ptr::eq(Retained::as_ptr(kept), Retained::as_ptr(&store)))
                .map(|(_, _, ca)| ca.clone())
        });
        (store, ca)
    }

    /// webview のデータストアと、それが通しているタブのものか。
    fn proxied_store(webview: &WKWebView) -> (Retained<WKWebsiteDataStore>, bool) {
        let (store, ca) = proxied_ca(webview);
        (store, ca.is_some())
    }

    /// 行き先 host の証明書（trust）が、認証局 ca だけを根にし、host の名前の SSL の決まりで確かめ直したときに正しいか。
    ///
    /// # Safety
    /// trust は、問い合わせが持つ生きている SecTrustRef。
    unsafe fn chains_to(trust: *mut SecTrust, ca: &[u8], host: &str) -> bool {
        if host.is_empty() {
            return false;
        }
        let Ok(ca) = SecCertificate::from_der(ca) else {
            return false;
        };
        let mut t = Trust::wrap_under_get_rule(trust.cast());
        // 名前の確かめを、WebKit が渡す trust の決まりに頼らず、行き先の名前で入れ直す
        let policy = SecPolicy::create_ssl(SslProtocolSide::SERVER, Some(host));
        t.set_policy(&policy).is_ok()
            && t.set_anchor_certificates(&[ca]).is_ok()
            && t.set_trust_anchor_certificates_only(true).is_ok()
            && t.set_network_fetch_allowed(false).is_ok()
            && t.evaluate_with_error().is_ok()
    }

    /// 通しているタブがあるか（無ければ、ほかのタブの問い合わせをログに書かない）。
    fn any_proxied() -> bool {
        STORES.with(|s| !s.borrow().is_empty())
    }

    /// SecTrustRef の指す先（中は見ない）。
    #[repr(C)]
    struct SecTrust {
        _private: [u8; 0],
    }

    // SAFETY: Security.framework の SecTrustRef は `struct __SecTrust *`
    unsafe impl RefEncode for SecTrust {
        const ENCODING_REF: Encoding = Encoding::Pointer(&Encoding::Struct("__SecTrust", &[]));
    }

    /// NSURLSessionAuthChallengeDisposition の値。
    const USE_CREDENTIAL: isize = 0;
    const DEFAULT_HANDLING: isize = 1;
    const CANCEL: isize = 2;

    /// `webView:didReceiveAuthenticationChallenge:completionHandler:`。通しているタブの、サーバーの証明書の確認では、
    /// プロキシの認証局に連なる証明書にだけ「この証明書を使う」と答え、ほかは断る（行き先の本当の証明書を確かめるのはプロキシ）。
    /// ほかは、何も足さなかったときと同じ既定の扱いにする。
    /// 通しているタブがある間は、問い合わせが来たことと答えをログに書く（ほかのタブの問い合わせは、行き先の名前を書かない）。
    unsafe extern "C-unwind" fn did_receive_challenge(
        _this: &AnyObject,
        _cmd: Sel,
        webview: &WKWebView,
        challenge: &AnyObject,
        handler: &Block<dyn Fn(isize, *mut AnyObject)>,
    ) {
        let space: Option<Retained<AnyObject>> = msg_send![challenge, protectionSpace];
        let Some(space) = space else {
            if any_proxied() {
                note("a challenge without a protection space; default handling");
            }
            handler.call((DEFAULT_HANDLING, std::ptr::null_mut()));
            return;
        };
        let method: Option<Retained<NSString>> = msg_send![&*space, authenticationMethod];
        let method = method.map(|m| m.to_string()).unwrap_or_default();
        let (store, ca) = proxied_ca(webview);
        let proxied = ca.is_some();
        let server_trust = method == "NSURLAuthenticationMethodServerTrust";
        if let (Some(ca), true) = (ca, server_trust) {
            let host: Option<Retained<NSString>> = msg_send![&*space, host];
            let host = host.map(|h| h.to_string()).unwrap_or_default();
            let trust: *mut SecTrust = msg_send![&*space, serverTrust];
            if trust.is_null() {
                note(&format!(
                    "server trust for {host} without a trust object; default handling"
                ));
            } else if !chains_to(trust, &ca, &host) {
                // プロキシの認証局に連ならない。127.0.0.1 のポートで、プロキシでないものが答えている
                note(&format!(
                    "server trust for {host}; the certificate is not from the proxy; cancelled"
                ));
                handler.call((CANCEL, std::ptr::null_mut()));
                return;
            } else {
                let credential: Option<Retained<AnyObject>> =
                    msg_send![class!(NSURLCredential), credentialForTrust: trust];
                if let Some(c) = credential {
                    if first_answer(&store) {
                        note(&format!(
                            "server trust for {host}; answered use-credential (written once per data store)"
                        ));
                    }
                    handler.call((USE_CREDENTIAL, Retained::as_ptr(&c).cast_mut()));
                    return;
                }
                note(&format!(
                    "server trust for {host}; cannot make a credential; default handling"
                ));
            }
        } else if proxied {
            note(&format!("challenge {method}; default handling"));
        } else if any_proxied() {
            // 通しているタブのはずが、データストアで見分けられていないときに気付けるよう、データストアを書く
            note(&format!(
                "challenge {method} for a tab that is not proxied (data store {:p}); default handling",
                Retained::as_ptr(&store)
            ));
        }
        handler.call((DEFAULT_HANDLING, std::ptr::null_mut()));
    }

    /// 通しているタブの読み込みが、ページが出る前に失敗したときの、原因を調べるためのログ（`webView:didFailProvisionalNavigation:withError:`
    /// の受け口は browser_load.rs が足し、そこから呼ぶ）。
    /// エラーの種類と番号だけをログに書く：エラーの domain と code、下の層のエラー（`NSUnderlyingError`）の domain と code、
    /// TLS のエラーの番号（`_kCFStreamErrorDomainKey`・`_kCFStreamErrorCodeKey`）、行き先のホストの名前、行き先の証明書が
    /// 届いていたか（`NSErrorPeerCertificateChainKey`）。エラーの `description` は書かない（失敗した URL の全体が入り、クエリに
    /// 載るトークンなどが、ディスクに残るログに出るため）。通していないタブは何も書かない。
    pub unsafe fn log_failure(webview: &WKWebView, error: &AnyObject) {
        let (store, proxied) = proxied_store(webview);
        if !proxied {
            return;
        }
        let info: Option<Retained<AnyObject>> = msg_send![error, userInfo];
        let value = |key: &str| -> Option<Retained<AnyObject>> {
            let info = info
                .as_deref()
                .filter(|i| is_kind(i, class!(NSDictionary)))?;
            let key = NSString::from_str(key);
            msg_send![info, objectForKey: &*key]
        };
        let number = |key: &str| -> String {
            match value(key).filter(|n| is_kind(n, class!(NSNumber))) {
                Some(n) => {
                    let n: isize = msg_send![&*n, integerValue];
                    n.to_string()
                }
                None => "-".into(),
            }
        };
        let underlying = match value("NSUnderlyingError").filter(|u| is_kind(u, class!(NSError))) {
            Some(u) => domain_and_code(&u),
            None => "-".into(),
        };
        let host = value("NSErrorFailingURLKey")
            .filter(|u| is_kind(u, class!(NSURL)))
            .and_then(|u| -> Option<Retained<NSString>> { msg_send![&*u, host] })
            .map(|h| h.to_string())
            .unwrap_or_else(|| "-".into());
        let chain = if value("NSErrorPeerCertificateChainKey").is_some() {
            "yes"
        } else {
            "no"
        };
        note(&format!(
            "loading failed (data store {:p}): error {} underlying {} stream {}/{} host {host} peer certificates {chain}",
            Retained::as_ptr(&store),
            domain_and_code(error),
            underlying,
            number("_kCFStreamErrorDomainKey"),
            number("_kCFStreamErrorCodeKey"),
        ));
    }

    /// obj が cls（かその子のクラス）のオブジェクトか。`userInfo` の値は決まりの型でないこともあり得るので、メッセージを
    /// 送る前に確かめる（受け口の無いメッセージを送ると例外になり、ログのために Window が落ちる）。
    unsafe fn is_kind(obj: &AnyObject, cls: &objc2::runtime::AnyClass) -> bool {
        msg_send![obj, isKindOfClass: cls]
    }

    /// NSError の `domain code`。
    unsafe fn domain_and_code(error: &AnyObject) -> String {
        let domain: Option<Retained<AnyObject>> = msg_send![error, domain];
        let domain: Option<Retained<NSString>> =
            domain.and_then(|d| is_kind(&d, class!(NSString)).then(|| Retained::cast_unchecked(d)));
        let code: isize = msg_send![error, code];
        format!(
            "{} {code}",
            domain.map(|d| d.to_string()).unwrap_or_default()
        )
    }

    /// cls に、受け口 sel を足す。もう持っていれば足さずに false（上書きしない）。
    ///
    /// # Safety
    /// imp は types の型の関数で、メインスレッドで呼ぶ。
    pub unsafe fn add_method(
        cls: &objc2::runtime::AnyClass,
        sel: Sel,
        imp: Imp,
        types: &CStr,
    ) -> bool {
        if cls.instance_method(sel).is_some() {
            return false;
        }
        objc2::ffi::class_addMethod(std::ptr::from_ref(cls).cast_mut(), sel, imp, types.as_ptr())
            .as_bool()
    }

    /// 証明書の確認の受け口を、wry が webview に付ける WKNavigationDelegate のクラスに足す
    /// （1 度だけ）。証明書の確認の受け口を足せたら true。
    ///
    /// wry はこの受け口を持たず、外から足す口も無い。WebKit は、delegate を webview に付けたときに、受け口があるかを
    /// 調べて覚えるので、通すタブの webview を作る前に足す。それより前に作った webview（メインの画面・ほかのタブ）は
    /// 「無い」と覚えたままで、今までどおり既定の扱いになる。あとから作る webview では呼ばれるが、通しているタブで
    /// なければ既定の扱いを返す。
    /// wry が証明書の確認の受け口を持つようになっていたら、足さずに false を返す（上書きしない）。読み込みの失敗の受け口は
    /// browser_load.rs が足す（すべてのタブに）。
    fn install_handlers(main: &WKWebView) -> bool {
        thread_local! {
            static INSTALLED: std::cell::Cell<Option<bool>> = const { std::cell::Cell::new(None) };
        }
        if let Some(done) = INSTALLED.with(|i| i.get()) {
            return done;
        }
        // SAFETY: メインスレッドで呼ぶ。navigationDelegate は、wry が付けた delegate（無ければ None）。
        // 足す関数の型は、それぞれの受け口の型（types）と同じ
        let done = unsafe {
            let delegate: Option<Retained<AnyObject>> = msg_send![main, navigationDelegate];
            match delegate {
                None => false,
                Some(d) => {
                    let cls = d.class();
                    // 型は v@:@@@?（戻り値なし・self・_cmd・webview・challenge・completionHandler の block）
                    let trust: Imp = std::mem::transmute::<
                        unsafe extern "C-unwind" fn(
                            &AnyObject,
                            Sel,
                            &WKWebView,
                            &AnyObject,
                            &Block<dyn Fn(isize, *mut AnyObject)>,
                        ),
                        Imp,
                    >(did_receive_challenge);
                    let done = add_method(
                        cls,
                        sel!(webView:didReceiveAuthenticationChallenge:completionHandler:),
                        trust,
                        c"v@:@@@?",
                    );
                    done
                }
            }
        };
        INSTALLED.with(|i| i.set(Some(done)));
        done
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn the_proxy_is_on_the_loopback() {
        assert_eq!(
            proxy_url(8080).map(|u| u.to_string()),
            Ok("http://127.0.0.1:8080/".to_string())
        );
        assert!(proxy_url(0).is_err());
    }

    #[test]
    fn only_a_plain_name_goes_into_the_page_script() {
        assert!(valid_loopback("k0123abc.localhost"));
        for bad in [
            "",
            "localhost",
            ".localhost",
            "k0123.example.com",
            "k\".localhost",
            "a.b.localhost",
        ] {
            assert!(!valid_loopback(bad), "{bad}");
        }
        let script = loopback_script("k0123abc.localhost");
        assert!(script.contains("const BASE = \"k0123abc.localhost\";"));
        assert!(!script.contains("__BASE__"));
    }

    #[test]
    fn reads_the_der_of_a_pem_certificate() {
        let pem = "-----BEGIN CERTIFICATE-----\nAAEC\nA/8=\n-----END CERTIFICATE-----\n";
        assert_eq!(ca_der(pem), Some(vec![0, 1, 2, 3, 255]));
        assert_eq!(ca_der("no certificate"), None);
        assert_eq!(
            ca_der("-----BEGIN CERTIFICATE-----\n-----END CERTIFICATE-----"),
            None
        );
        assert_eq!(
            ca_der("-----BEGIN CERTIFICATE-----\nA*==\n-----END CERTIFICATE-----"),
            None
        );
        assert_eq!(
            ca_der("-----BEGIN CERTIFICATE-----\nAA==AA\n-----END CERTIFICATE-----"),
            None
        );
    }
}

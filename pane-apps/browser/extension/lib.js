// kisui-terminal の拡張機能の、ブラウザの API に触れない部分（background.js が使う。テストは tests/login_rules.ts）。
// 取り決めは docs/passkey-extension.md。
//
// Firefox の background の scripts（manifest.json の background.scripts。lib.js を先に読む）で読めるよう、
// ES module にせず、大域の KisuiPasskey に入れる。
//
// 型は JSDoc で書き、tsc -p pane-apps/browser/extension（npm test）で検査する。ビルドはしない。

/**
 * サイト（許可サイトの項目）を待っている受け口
 * @typedef {{ host: string, url: string }} Waiting
 */
/**
 * 受け口の答え。つなげなかったものは reply が null
 * @typedef {{ host: string, reply: unknown }} Answer
 */
/**
 * kisui-terminal に送る Cookie（取り決めの形）
 * @typedef {{ name: string, value: string, domain: string, hostOnly: boolean, path: string, secure: boolean, httpOnly: boolean, session: boolean, sameSite?: string, expirationDate?: number }} WireCookie
 */
/**
 * ブラウザが返す Cookie（cookies.Cookie の、ここで使う部分）
 * @typedef {{ name: string, value: string, domain: string, hostOnly?: boolean, path?: string, secure?: boolean, httpOnly?: boolean, session?: boolean, sameSite?: string, expirationDate?: number }} BrowserCookie
 */

var KisuiPasskey = (() => {
  // native messaging の受け口の名前。普通の版と nightly 版を並べて入れていることがあるので、両方に聞く
  const HOSTS = [
    "dev.mm1995tk.kisui_terminal",
    "dev.mm1995tk.kisui_terminal_nightly",
  ];

  // 1 回に送る Cookie の上限（kisui-terminal が受ける上限）
  const MAX_COOKIES = 1000;

  // 新しいタブの最初のページが、kisui-terminal が開いたものかを見るのは、タブができてからこの間だけ
  const NEW_TAB_MS = 30 * 1000;

  // パスキーが通ったあと、落ち着いたと見るまでの長さ:
  // ページの読み込みが済み、そのサイトの Cookie が SETTLE_QUIET_MS の間変わらなければ落ち着いた。
  // 早すぎないよう、パスキーが通ってから SETTLE_MIN_MS は待つ。SETTLE_MAX_MS を過ぎたら、落ち着かなくても送る
  const SETTLE_MIN_MS = 2000;
  const SETTLE_QUIET_MS = 1500;
  const SETTLE_MAX_MS = 15000;

  // URL の host（小文字）。http(s) でなければ null
  /** @param {string} url @returns {string | null} */
  function hostOf(url) {
    let u;
    try {
      u = new URL(url);
    } catch {
      return null;
    }
    if (u.protocol !== "https:" && u.protocol !== "http:") return null;
    return u.hostname.toLowerCase();
  }

  // host が許可サイトの項目 `site` に当たるか。`github.com` は host が完全に同じときだけ、
  // `.google.com` は google.com とそのすべてのサブドメインに当たる（kisui-terminal の passkey.rs の site_matches と同じ決まり）
  /** @param {string} host @param {string} site @returns {boolean} */
  function inSite(host, site) {
    if (site.startsWith("."))
      return host === site.slice(1) || host.endsWith(site);
    return host === site;
  }

  // host に当たる許可サイトの項目（`sites` に書いた形）を、選ぶ順に並べたもの：host と完全に同じもの、次に細かい（長い）もの
  /** @param {string | null | undefined} host @param {string[]} sites @returns {string[]} */
  function sitesOf(host, sites) {
    if (!host) return [];
    const rank = (/** @type {string} */ s) =>
      s === host ? Infinity : s.length;
    return sites
      .filter((s) => inSite(host, s))
      .sort((a, b) => rank(b) - rank(a));
  }

  // host に当たる許可サイトの項目のうち、選ぶ順で最初のもの。当たらなければ null
  // （kisui-terminal の passkey.rs の site_of と同じ決まり）
  /** @param {string | null | undefined} host @param {string[]} sites @returns {string | null} */
  function siteOf(host, sites) {
    return sitesOf(host, sites)[0] ?? null;
  }

  // host に当たる許可サイトの項目のうち、kisui-terminal が待っているものを、選ぶ順で最初のもの。無ければ null。
  // `sites` は普通の版と nightly 版の答えを合わせたものなので、2 つの版の passkey_sites が違うと、siteOf の選ぶ項目と、
  // 待っている項目（その版の site_of が選んだもの）がずれることがある。待っているものを先に選んで合わせる
  /** @param {string | null | undefined} host @param {string[]} sites @param {Map<string, Waiting>} waiting @returns {string | null} */
  function waitingSiteOf(host, sites, waiting) {
    return sitesOf(host, sites).find((s) => waiting.has(s)) ?? null;
  }

  // `sites` の答えの形を確かめて、{ sites, waiting } にする。形が違えば null
  /** @param {any} reply 信用できない入力（形はここで確かめる） @returns {{ sites: string[], waiting: { site: string, url: string }[] } | null} */
  function parseSites(reply) {
    if (!reply || reply.type !== "sites" || !Array.isArray(reply.sites))
      return null;
    /** @type {string[]} */
    const sites = reply.sites.filter(
      (/** @type {unknown} */ s) => typeof s === "string",
    );
    const waiting = Array.isArray(reply.waiting)
      ? reply.waiting.filter(
          (/** @type {any} */ w) =>
            w && typeof w.site === "string" && sites.includes(w.site),
        )
      : [];
    return { sites, waiting };
  }

  // 各受け口の答え（{ host, reply }。つなげなかったものは reply が null）から、許可サイトすべてと、
  // サイトごとの待っている受け口を作る
  /** @param {Answer[]} answers @returns {{ sites: string[], waiting: Map<string, Waiting> }} */
  function combine(answers) {
    const sites = new Set();
    const waiting = new Map();
    for (const { host, reply } of answers) {
      const p = parseSites(reply);
      if (!p) continue;
      for (const s of p.sites) sites.add(s);
      for (const w of p.waiting) {
        if (!waiting.has(w.site)) waiting.set(w.site, { host, url: w.url });
      }
    }
    return { sites: [...sites].sort(), waiting };
  }

  // 許可サイトのページに入れるスクリプトの matches。`.google.com` は `*.google.com`（google.com とすべてのサブドメイン）
  /** @param {string[]} sites @returns {string[]} */
  function matchPatterns(sites) {
    return sites.map((s) =>
      s.startsWith(".") ? `https://*${s}/*` : `https://${s}/*`,
    );
  }

  // Cookie が許可サイトの項目 `site` のものか（kisui-terminal が受けるのと同じ決まり）。
  // `github.com` の書き方なら、そのページに送られるもの（ドメインが同じか、host だけでない上のドメインのもの）。
  // `.google.com` の書き方なら、google.com とその下のドメインのものと、host だけでない上のドメインのもの
  /** @param {BrowserCookie | null | undefined} cookie @param {string} site @returns {boolean} */
  function appliesTo(cookie, site) {
    if (!cookie || typeof cookie.domain !== "string") return false;
    const hostOnly = cookie.hostOnly === true && !cookie.domain.startsWith(".");
    const domain = cookie.domain.replace(/^\.+/, "").toLowerCase();
    const sub = site.startsWith(".");
    const base = sub ? site.slice(1) : site;
    if (domain === base || (sub && domain.endsWith(`.${base}`))) return true;
    return !hostOnly && domain.includes(".") && base.endsWith(`.${domain}`);
  }

  // 読んだ Cookie から `site`（今のタブの host）に送られるものだけを残し、同じもの（名前・ドメイン・パス）を 1 つにし、
  // 取り決めの形にして返す（多ければ上限で切る）
  /** @param {BrowserCookie[]} cookies @param {string} site @returns {WireCookie[]} */
  function pickCookies(cookies, site) {
    const seen = new Set();
    const out = [];
    for (const c of cookies) {
      if (!appliesTo(c, site)) continue;
      const key = `${c.name}\u0000${c.domain}\u0000${c.path}`;
      if (seen.has(key)) continue;
      seen.add(key);
      /** @type {WireCookie} */
      const w = {
        name: c.name,
        value: c.value,
        domain: c.domain,
        hostOnly: c.hostOnly === true,
        path: typeof c.path === "string" ? c.path : "/",
        secure: c.secure === true,
        httpOnly: c.httpOnly === true,
        session: c.session === true,
      };
      if (typeof c.sameSite === "string") w.sameSite = c.sameSite;
      if (typeof c.expirationDate === "number")
        w.expirationDate = c.expirationDate;
      out.push(w);
      if (out.length >= MAX_COOKIES) break;
    }
    return out;
  }

  // パスキーが通ってから落ち着いたか。now・successAt・lastCookieChange は ms。tabComplete はページの読み込みが済んだか
  /** @param {{ now: number, successAt: number, lastCookieChange?: number, tabComplete: boolean }} p @returns {boolean} */
  function settled({ now, successAt, lastCookieChange, tabComplete }) {
    const since = now - successAt;
    if (since >= SETTLE_MAX_MS) return true;
    if (since < SETTLE_MIN_MS || !tabComplete) return false;
    const last = Math.max(successAt, lastCookieChange || 0);
    return now - last >= SETTLE_QUIET_MS;
  }

  // 新しいタブの最初のページが、kisui-terminal が開いたものか。
  // できてから NEW_TAB_MS のうちに、待っているサイトのページを開いたタブを、kisui-terminal が開いたものと見る
  // （サイトが最初にリダイレクトしても見分けられるよう、URL でなくサイト（当たった許可サイトの項目）で比べる）。
  // 返す url は、kisui-terminal が開いた URL（`waiting` の url。タブの最初のページはリダイレクトの後のことがあるので、こちらを使う）
  /** @param {{ url: string, createdAt: number, now: number, sites: string[], waiting: Map<string, Waiting> }} p @returns {{ site: string, host: string, url: string } | null} */
  function openedByKisui({ url, createdAt, now, sites, waiting }) {
    if (now - createdAt > NEW_TAB_MS) return null;
    const site = waitingSiteOf(hostOf(url), sites, waiting);
    if (!site) return null;
    const w = waiting.get(site);
    return w ? { site, host: w.host, url: w.url } : null;
  }

  // ログインの途中らしいページ（ログイン・2 段階認証・確認・アカウントの選択など）を見分ける語。
  // URL の path の区切り（`/`）ごとに、小文字にして英数字だけを残したものに、どれかが含まれていればログインの途中と見る
  // （`/sessions/two-factor/app` は `sessions` と `twofactor`、`/v3/signin/challenge/totp` は `signin` と `challenge`）。
  // 外れて、ログインの途中でないページを途中と見ても、自動で送らないだけ（手で戻るボタンは使える）なので、広めに取る
  const LOGIN_WORDS = [
    "login",
    "logon",
    "signin",
    "signon",
    "signup",
    "session",
    "auth",
    "sso",
    "saml",
    "twofactor",
    "2fa",
    "mfa",
    "otp",
    "u2f",
    "challenge",
    "verif",
    "confirm",
    "checkpoint",
    "passkey",
    "webauthn",
    "password",
    "recover",
    "consent",
    "captcha",
    "accountchooser",
    "selectaccount",
  ];
  // ログインのためだけの host の最初のラベル（`accounts.google.com`・`login.microsoftonline.com` など）。
  // 語を含むかでなく、ラベル全体で比べる（`myaccount.google.com` はログインを終えて着くページ）
  const LOGIN_HOST_LABELS = ["accounts", "login", "signin", "auth", "sso"];

  // URL がログインの途中らしいページか（LOGIN_WORDS と LOGIN_HOST_LABELS）。URL として読めなければ true（送らない側に倒す）
  /** @param {string} url @returns {boolean} */
  function loginLike(url) {
    let u;
    try {
      u = new URL(url);
    } catch {
      return true;
    }
    if (LOGIN_HOST_LABELS.includes(u.hostname.toLowerCase().split(".")[0]))
      return true;
    return u.pathname.split("/").some((part) => {
      let d = part;
      try {
        d = decodeURIComponent(part);
      } catch {
        // そのまま見る
      }
      const p = d.toLowerCase().replace(/[^a-z0-9]/g, "");
      return p !== "" && LOGIN_WORDS.some((w) => p.includes(w));
    });
  }

  // kisui-terminal が開いたタブの今の URL が、ログインを終えて着いたページらしいか（#438）。
  // - "outside"：待っている項目 `site` に当たらない（送らない）
  // - "login"：ログインの途中らしいページ（loginLike。送らない）
  // - "opened"：開いた URL（`openedUrl`）のまま（送らない）。ただし、そのあとログインの途中らしいページを通っていれば（`passedLogin`）、
  //   ログインを済ませて元のページに戻ったと見て "landed" にする（リーダーの `o s` で開いたページが、ログインのページへ
  //   リダイレクトし、済むと元のページに戻るサイト）
  // - "landed"：そのほか。落ち着いたら Cookie を送る
  /** @param {{ url: string, openedUrl: string, site: string, passedLogin: boolean }} p @returns {"outside" | "login" | "opened" | "landed"} */
  function landing({ url, openedUrl, site, passedLogin }) {
    const host = hostOf(url);
    if (!host || !inSite(host, site)) return "outside";
    if (loginLike(url)) return "login";
    if (sameUrl(url, openedUrl) && !passedLogin) return "opened";
    return "landed";
  }

  // 2 つの URL が同じページか（ブラウザが書き直す形の違いと、# の後ろは見ない）
  /** @param {string} a @param {string} b @returns {boolean} */
  function sameUrl(a, b) {
    try {
      const x = new URL(a);
      const y = new URL(b);
      x.hash = "";
      y.hash = "";
      return x.href === y.href;
    } catch {
      return false;
    }
  }

  return {
    HOSTS,
    MAX_COOKIES,
    NEW_TAB_MS,
    SETTLE_MIN_MS,
    SETTLE_QUIET_MS,
    SETTLE_MAX_MS,
    hostOf,
    inSite,
    siteOf,
    waitingSiteOf,
    parseSites,
    combine,
    matchPatterns,
    appliesTo,
    pickCookies,
    settled,
    openedByKisui,
    loginLike,
    landing,
    sameUrl,
  };
})();

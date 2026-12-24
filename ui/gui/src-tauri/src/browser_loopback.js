// 通信を記録するプロキシ（#409）に通したタブのページに入れるスクリプト（browser_capture.rs。設計は docs/design/browser-and-proxy.md
// の「localhost のページ」）。ページの世界で、文書の始まりに、すべてのフレームで動く。
//
// localhost などのページは、別名のホスト（BASE。`k<でたらめな字>.localhost`）で開いてある。ページのスクリプトやリンクが、元の名前を
// 直接書いた URL（`http://localhost:3001/api` など）を指すと、プロキシを通らず、ページの origin も違って見える。そこで、別名のページの
// 中だけで、次のものが指すループバックの URL を、別名に替える：fetch・XMLHttpRequest・WebSocket・EventSource・sendBeacon・
// window.open・history・リンク・フォーム・遷移（Navigation API のある WebView だけ）。
// 替えないもの：HTML に直接書いた img・script など（元の名前のまま、プロキシを通らずに読む）・Worker の中・postMessage の行き先。
//
// ホストの対応は、services/proxy/loopback.go と同じ。
(() => {
  const BASE = "__BASE__";
  const isAlias = (h) => h === BASE || h.endsWith(`.${BASE}`);
  try {
    if (!isAlias(new URL(self.origin).hostname)) return;
  } catch {
    return; // origin の無いページ（sandbox など）
  }

  const aliasHost = (hostname) => {
    const h = hostname.replace(/\.$/, "");
    if (isAlias(h)) return undefined;
    if (h === "localhost") return BASE;
    if (h.endsWith(".localhost")) return h.replace(/localhost$/, BASE);
    if (/^127(\.\d+){3}$|^0\.0\.0\.0$/.test(h))
      return `ip4--${h.replaceAll(".", "-")}.${BASE}`;
    return h === "[::1]" ? `ip6--1.${BASE}` : undefined;
  };
  /** url（文書からの相対でもよい）がループバックを指すなら、別名の URL。ほかは undefined。 */
  const aliased = (url) => {
    try {
      const u = new URL(url, document.baseURI);
      const host = /^(https?|wss?):$/.test(u.protocol)
        ? aliasHost(u.hostname)
        : undefined;
      if (host === undefined) return undefined;
      u.hostname = host;
      return u.href;
    } catch {
      return undefined;
    }
  };
  const swap = (url) =>
    url === undefined || url === null ? url : (aliased(url) ?? url);

  /** 引数 args の at 番目の URL を替えて呼ぶ関数で、holder の name を包む。 */
  const wrapCall = (holder, name, at) => {
    if (typeof holder?.[name] !== "function") return;
    holder[name] = new Proxy(holder[name], {
      apply(target, self, args) {
        if (args.length > at) args[at] = swap(args[at]);
        return Reflect.apply(target, self, args);
      },
    });
  };
  /** 1 つ目の引数の URL を替えて作るクラスで、window の name を包む。 */
  const wrapNew = (name) => {
    if (typeof window[name] !== "function") return;
    window[name] = new Proxy(window[name], {
      construct(target, args, newTarget) {
        if (args.length > 0) args[0] = swap(args[0]);
        return Reflect.construct(target, args, newTarget);
      },
    });
  };

  const NativeRequest = window.Request;
  const REQUEST_FIELDS = [
    ...["method", "headers", "mode", "credentials", "cache", "redirect"],
    ...["referrer", "referrerPolicy", "integrity", "keepalive", "signal"],
  ];
  /** 要求 request を、行き先だけ url に替えて作り直す。本文は読んでから渡す（Request の本文をそのまま渡すのは、WebKit では断られる）。 */
  const redirected = async (request, url) => {
    const init = Object.fromEntries(REQUEST_FIELDS.map((k) => [k, request[k]]));
    if (request.method !== "GET" && request.method !== "HEAD") {
      const body = await request.arrayBuffer();
      if (body.byteLength > 0) init.body = body;
    }
    return new NativeRequest(url, init);
  };
  window.fetch = new Proxy(window.fetch, {
    apply(target, self, args) {
      const [input, ...rest] = args;
      if (!(input instanceof NativeRequest)) {
        if (args.length > 0) args[0] = swap(input);
        return Reflect.apply(target, self, args);
      }
      const url = aliased(input.url);
      return url === undefined || input.bodyUsed
        ? Reflect.apply(target, self, args)
        : redirected(input, url).then((r) =>
            Reflect.apply(target, self, [r, ...rest]),
          );
    },
  });
  wrapCall(window.XMLHttpRequest?.prototype, "open", 1);
  wrapCall(window.Navigator?.prototype, "sendBeacon", 0);
  wrapCall(window, "open", 0);
  wrapCall(window.History?.prototype, "pushState", 2);
  wrapCall(window.History?.prototype, "replaceState", 2);
  wrapNew("WebSocket");
  wrapNew("EventSource");

  // リンクとフォーム。ページの受け口より先に替える（window の capture は、いちばん先に呼ばれる）
  const swapAttribute = (el, attribute, url) => {
    const to = aliased(url);
    if (to !== undefined) el.setAttribute(attribute, to);
  };
  const onLink = (e) => {
    const link = e
      .composedPath()
      .find((n) => n instanceof Element && n.matches("a[href], area[href]"));
    if (link) swapAttribute(link, "href", link.getAttribute("href"));
  };
  window.addEventListener("click", onLink, true);
  window.addEventListener("auxclick", onLink, true);
  window.addEventListener(
    "submit",
    (e) => {
      // action という名前の入力欄があると form.action は欄を指すので、属性を読む
      if (e.target?.hasAttribute?.("action"))
        swapAttribute(e.target, "action", e.target.getAttribute("action"));
      if (e.submitter?.hasAttribute("formaction"))
        swapAttribute(
          e.submitter,
          "formaction",
          e.submitter.getAttribute("formaction"),
        );
    },
    true,
  );
  // スクリプトの遷移（location.href への代入など）。戻る・進む・再読み込みと、フォームの送信は、替えない
  window.navigation?.addEventListener("navigate", (e) => {
    if (!e.cancelable || e.formData || e.downloadRequest != null) return;
    if (e.navigationType !== "push" && e.navigationType !== "replace") return;
    const to = aliased(e.destination.url);
    if (to === undefined) return;
    e.preventDefault();
    const replace = e.navigationType === "replace";
    setTimeout(() => (replace ? location.replace(to) : location.assign(to)));
  });
})();

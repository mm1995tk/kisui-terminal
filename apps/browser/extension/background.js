// kisui-terminal の拡張機能の本体。取り決めは docs/passkey-extension.md、作りは docs/browser-extension.md。
//
// 1. kisui-terminal に native messaging で許可サイトの一覧（sites）を聞き、そのサイトのページにだけ page.js と relay.js を入れる。
// 2. kisui-terminal がパスキーのために開いたタブ（できてすぐ、ログインを待っているサイトのページを開いたタブ）を覚える。
// 3. そのタブでパスキーが通ったら（page.js が知らせる）、ページの移動と Cookie の書き換えが落ち着くのを待ち、
//    そのサイトの Cookie を kisui-terminal に送り、タブを閉じる。
// 4. そのタブの URL が、開いた URL から、ログインを終えて着いたらしいページ（待っているサイトの中で、ログインの途中らしくない URL）に
//    変わったら、同じように落ち着くのを待って送る（Firefox でログイン済みのときと、パスワードでログインしたとき。#438）。
// 5. 拡張機能のボタンを押すと、今のタブのサイトの Cookie を、そのサイトを待っている kisui-terminal に送り、タブを閉じる。
//
// Cookie を読むのは、kisui-terminal の答えの sites にあるサイトのものだけ。

/**
 * kisui-terminal が開いたタブ（site は待っている許可サイトの項目（`github.com` か `.google.com`）、host は native messaging の受け口、
 * url は kisui-terminal が開いた URL、passedLogin はそのタブがログインの途中らしいページを通ったか。url と passedLogin は 0.2.5 から）
 * @typedef {{ site: string, host: string, url?: string, passedLogin?: boolean }} Hit
 */
/**
 * タブ。id は、ここで扱うタブ（ウィンドウのあるもの）では必ずある。cookieStoreId は Firefox のもの
 * @typedef {chrome.tabs.Tab & { id: number, cookieStoreId?: string }} Tab
 */
/**
 * 落ち着くのを待っているタブ。reason は待ち始めたわけ（"passkey" はパスキーが通った、"url" はログインを終えて着いたらしいページに
 * 移った）。successAt はそのときの時刻（"url" ではページを移るたびに更新する）。landedUrl は "url" のときの着いたページ
 * @typedef {Hit & { reason: "passkey" | "url", successAt: number, lastCookieChange: number, landedUrl?: string }} Settling
 */

// Firefox の browser（promise を返す）。型は @types/chrome のものを使う（globals.d.ts）
const api = browser;
const K = KisuiPasskey;

// 入れるときにもらう権限（manifest.json の host_permissions。tests/extension.ts が同じことを確かめる）。
// http://*/* は持たない。Firefox では https://*/* だけで、https のサイトの Secure の付かない Cookie（Google の SID など）にも当たる
// （Firefox の toolkit/components/extensions/parent/ext-cookies.js の query() と MatchPattern.cpp の MatchPatternCore::MatchesCookie。Issue #286）
const ORIGINS = ["https://*/*"];
// 許可サイトの一覧を聞き直すまでの長さ
const SITES_TTL_MS = 60 * 1000;
// 落ち着いたかを見る間隔
const SETTLE_POLL_MS = 500;
const SCRIPT_IDS = ["kisui-page", "kisui-relay"];

// ---- 覚えておくもの（background のスクリプトが止まっても残るよう storage.session に置く）

async function loadState() {
  /** @type {{ sites?: string[], sitesAt?: number }} */
  const s = await api.storage.session.get(["sites", "sitesAt"]);
  return {
    sites: s.sites ?? [],
    sitesAt: s.sitesAt ?? 0,
  };
}

/** @param {Record<string, unknown>} patch */
async function saveState(patch) {
  await api.storage.session.set(patch);
}

// ---- kisui-terminal とのやり取り

/** @param {string} host @param {object} message @returns {Promise<any>} 信用できない答え（形は使う側が確かめる） */
async function ask(host, message) {
  try {
    return await api.runtime.sendNativeMessage(host, message);
  } catch {
    // その版が入っていない・サイトを書いていない（登録のファイルが無い）
    return null;
  }
}

// 両方の受け口に sites を聞く。どれかが答えたら、覚えている一覧と、ページに入れるスクリプトを合わせる。
// 聞いた時刻は答えが無くても覚え、kisui-terminal が動いていない間に新しいタブのたびに聞き直さないようにする
async function refreshSites() {
  const answers = await Promise.all(
    K.HOSTS.map(async (host) => ({
      host,
      reply: await ask(host, { type: "sites" }),
    })),
  );
  const combined = K.combine(answers);
  const anyReply = answers.some(({ reply }) => K.parseSites(reply));
  if (anyReply) {
    await saveState({ sites: combined.sites, sitesAt: Date.now() });
    await syncScripts(combined.sites);
  } else {
    await saveState({ sitesAt: Date.now() });
  }
  return combined;
}

// ---- 許可サイトのページに入れるスクリプト

/** @param {string[]} sites */
async function syncScripts(sites) {
  const matches = K.matchPatterns(sites);
  /** @type {chrome.scripting.RegisteredContentScript[]} */
  let current = [];
  try {
    current = await api.scripting.getRegisteredContentScripts({
      ids: SCRIPT_IDS,
    });
  } catch {
    current = [];
  }
  const same =
    current.length === SCRIPT_IDS.length &&
    current.every(
      (c) =>
        JSON.stringify([...(c.matches ?? [])].sort()) ===
        JSON.stringify([...matches].sort()),
    );
  if (same) return;
  if (current.length > 0) {
    await api.scripting
      .unregisterContentScripts({ ids: current.map((c) => c.id) })
      .catch(() => {});
  }
  if (matches.length === 0) return;
  try {
    await api.scripting.registerContentScripts([
      {
        id: "kisui-page",
        js: ["page.js"],
        matches,
        runAt: "document_start",
        world: "MAIN",
      },
      { id: "kisui-relay", js: ["relay.js"], matches, runAt: "document_start" },
    ]);
  } catch (e) {
    // 権限が無い（Firefox で入れるときに断った）など。手で戻るボタンは使える
    console.warn("kisui-terminal: could not register content scripts", e);
  }
}

// ---- kisui-terminal が開いたタブを見分ける

// できたばかりで、まだ http(s) のページを開いていないタブ（tabId → できた時刻）。
// タブができてから最初のページまでは短く、その間は background のスクリプトが止まらないので、メモリに置く
/** @type {Map<number, number>} */
const newTabs = new Map();

/** @param {Tab} tab */
async function onTabCreated(tab) {
  newTabs.set(tab.id, Date.now());
  const url = tab.url;
  if (url && K.hostOf(url)) await checkNewTab(tab.id, url);
}

/** @param {number} tabId @param {{ url?: string }} changeInfo */
async function onTabUpdated(tabId, changeInfo) {
  if (!changeInfo.url) return;
  await checkNewTab(tabId, changeInfo.url);
  await watchUrl(tabId);
}

// できたばかりのタブの最初の http(s) のページを見る（見るのは 1 回だけ）
/** @param {number} tabId @param {string} url */
async function checkNewTab(tabId, url) {
  const host = K.hostOf(url);
  if (!host) return;
  const createdAt = newTabs.get(tabId);
  if (createdAt === undefined) return;
  newTabs.delete(tabId);
  const st = await loadState();
  // 許可サイトでなければ聞かない（一覧が古ければ聞き直す）
  if (!K.siteOf(host, st.sites) && Date.now() - st.sitesAt < SITES_TTL_MS)
    return;
  const { sites, waiting } = await refreshSites();
  const hit = K.openedByKisui({
    url,
    createdAt,
    now: Date.now(),
    sites,
    waiting,
  });
  if (hit) await track(tabId, hit);
}

// ブラウザが動いていなかったとき、kisui-terminal はブラウザを URL 付きで起動する。
// そのタブは拡張機能が動き出す前にできているので、待っている URL と同じページを開いているタブを探す
async function checkExistingTabs() {
  const { sites, waiting } = await refreshSites();
  if (waiting.size === 0) return;
  const tabs = await api.tabs.query({});
  for (const tab of tabs) {
    const url = tab.url ?? "";
    const site = K.waitingSiteOf(K.hostOf(url), sites, waiting);
    const w = site && waiting.get(site);
    if (site && w && K.sameUrl(url, w.url))
      await track(/** @type {Tab} */ (tab).id, {
        site,
        host: w.host,
        url: w.url,
      });
  }
}

// kisui-terminal が開いたタブ（{ site, host }）は、タブごとの鍵に置く（全体を読んで書き戻すと、
// 覚えるのと別のタブを忘れるのが重なったときに片方が消えるため）
/** @param {number} tabId */
const trackedKey = (tabId) => `tracked:${tabId}`;

/** @param {number} tabId @returns {Promise<Hit | undefined>} */
async function tracked(tabId) {
  const key = trackedKey(tabId);
  /** @type {Record<string, Hit | undefined>} */
  const got = await api.storage.session.get([key]);
  return got[key];
}

// タブを覚え、そのタブの今のページにも page.js と relay.js を入れる。一覧に足したばかりのサイトを初めて開いたときは、
// 登録（syncScripts）がページの読み込みの後になり、そのページには入っていないため（2 回入っても、どちらも 1 回しか動かない）
/** @param {number} tabId @param {Hit} hit */
async function track(tabId, hit) {
  await saveState({ [trackedKey(tabId)]: hit });
  // 入れるのは、今のページがそのサイトのときだけ（聞いている間に別のサイトへリダイレクトしていれば入れない）
  const tab = await api.tabs.get(tabId).catch(() => null);
  // 覚えるまでの間にもうページが移っている（Firefox でログイン済みで、ログインのページがすぐリダイレクトした）ことがあるので、今の URL も見る
  if (tab) await watchUrl(tabId);
  if (!tab || !urlInSite(tab.url, hit.site)) return;
  const target = { tabId };
  await api.scripting
    .executeScript({ target, files: ["page.js"], world: "MAIN" })
    .catch(() => {});
  await api.scripting
    .executeScript({ target, files: ["relay.js"] })
    .catch(() => {});
}

/** @param {number} tabId */
async function untrack(tabId) {
  await api.storage.session.remove(trackedKey(tabId));
}

// ページの URL が許可サイトの項目 `site` に当たるか
/** @param {string | undefined} url @param {string} site */
function urlInSite(url, site) {
  const host = K.hostOf(url ?? "");
  return host !== null && K.inSite(host, site);
}

// ---- パスキーが通ったあと・ログインを終えて着いたらしいページに移ったあと、落ち着くのを待つ

// 落ち着くのを待っているタブ（tabId → Settling）
/** @type {Map<number, Settling>} */
const settling = new Map();

/** @param {{ cookie: chrome.cookies.Cookie }} change */
function onCookieChanged({ cookie }) {
  for (const s of settling.values()) {
    if (K.appliesTo(cookie, s.site)) s.lastCookieChange = Date.now();
  }
}

/** @param {any} message @param {chrome.runtime.MessageSender} sender */
async function onMessage(message, sender) {
  if (!message || message.type !== "passkey-success" || !sender.tab) return;
  const tabId = /** @type {Tab} */ (sender.tab).id;
  const t = await tracked(tabId);
  if (!t || !urlInSite(sender.url ?? sender.tab.url, t.site)) return;
  const s = settling.get(tabId);
  if (s) {
    // URL で待っていたときも、パスキーが通ったら、パスキーの待ち方にする（送る前に URL を見るのは、サイトの中かだけ）
    s.reason = "passkey";
    s.successAt = Date.now();
    return;
  }
  settling.set(tabId, {
    ...t,
    reason: "passkey",
    successAt: Date.now(),
    lastCookieChange: 0,
  });
  waitAndSend(tabId);
}

// kisui-terminal が開いたタブの URL が変わったとき（覚えたときの今の URL も）。ログインを終えて着いたらしいページ（K.landing が
// "landed"）なら、落ち着くのを待って送る。ログインの途中らしいページを通ったことは覚えておく（background のスクリプトが止まっても
// 残るよう、覚えたタブと同じ所に置く）。着いたらしいページから、別のページに移ったら待ち直し、ログインの途中らしいページ・
// 開いた URL・サイトの外に移ったら待つのをやめる。
// 分けるのは、知らせの URL でなく、タブの今の URL（知らせは「変わった」という合図にだけ使う）。覚えるまでの間（kisui-terminal に
// 聞いている間）にタブが先のページへ移っていると、前の知らせの処理が、後のページで始めた待ちを古い URL で取り消してしまうため
/** @param {number} tabId */
async function watchUrl(tabId) {
  const t = await tracked(tabId);
  // 0.2.4 までに覚えたタブは、開いた URL を持たないので見ない（パスキーと手で戻るボタンで戻る）
  if (!t || !t.url) return;
  const tab = await api.tabs.get(tabId).catch(() => null);
  const url = tab && tab.url;
  if (!url) return;
  const where = K.landing({
    url,
    openedUrl: t.url,
    site: t.site,
    passedLogin: t.passedLogin === true,
  });
  if (where === "login" && !t.passedLogin)
    await saveState({ [trackedKey(tabId)]: { ...t, passedLogin: true } });
  // 待っているかは、待つ（await）のが済んでから見る
  const s = settling.get(tabId);
  if (s && s.reason === "passkey") return;
  if (where !== "landed") {
    if (s) settling.delete(tabId);
    return;
  }
  if (s && s.landedUrl && K.sameUrl(s.landedUrl, url)) return;
  if (s) {
    s.landedUrl = url;
    s.successAt = Date.now();
    return;
  }
  settling.set(tabId, {
    ...t,
    reason: "url",
    landedUrl: url,
    successAt: Date.now(),
    lastCookieChange: 0,
  });
  waitAndSend(tabId);
}

/** @param {number} tabId */
async function waitAndSend(tabId) {
  for (;;) {
    await new Promise((r) => setTimeout(r, SETTLE_POLL_MS));
    const s = settling.get(tabId);
    if (!s) return;
    let tab;
    try {
      tab = await api.tabs.get(tabId);
    } catch {
      // タブが閉じられた
      settling.delete(tabId);
      return;
    }
    // 待つ間に待ち直した（別のページに移った）・やめた
    if (settling.get(tabId) !== s) continue;
    // URL の知らせより先に、タブが別のページに移っていたら、そこから待ち直す（送るかは、着いたページで決める）
    if (s.reason === "url" && !K.sameUrl(tab.url ?? "", s.landedUrl ?? "")) {
      s.landedUrl = tab.url;
      s.successAt = Date.now();
      continue;
    }
    const done = K.settled({
      now: Date.now(),
      successAt: s.successAt,
      lastCookieChange: s.lastCookieChange,
      tabComplete: tab.status === "complete",
    });
    if (!done) continue;
    settling.delete(tabId);
    if (s.reason === "url") {
      // 待つ間に、ログインの途中らしいページやサイトの外に移っていたら送らない（URL の知らせが遅れたとき）
      const t = await tracked(tabId);
      if (
        !t ||
        !t.url ||
        K.landing({
          url: tab.url ?? "",
          openedUrl: t.url,
          site: t.site,
          passedLogin: t.passedLogin === true,
        }) !== "landed"
      )
        return;
    }
    // ページの移動で別のサイトに出ていたら送らない（手で戻るボタンは使える）。`.google.com` で待っていれば、
    // accounts.google.com から myaccount.google.com に移っていても同じサイト
    if (!urlInSite(tab.url, s.site)) return;
    // 読む前に、今も許可サイトで、今も待っているかを聞き直す（覚えた後に一覧から消えた・待ちが終わったサイトの
    // Cookie は読まない）。送る先も今の答えの受け口にする
    const { sites, waiting } = await refreshSites();
    const w = sites.includes(s.site) ? waiting.get(s.site) : undefined;
    // URL で待っていたときは、ユーザーは何も頼んでいない（ログインをやめてタブを残し、待ちが終わった後にサイトの中を
    // 移動しただけのことがある）ので、!を出さずにタブを忘れる。忘れれば、移動のたびに kisui-terminal に聞くことも無くなる
    if (!w && s.reason === "url") return untrack(tabId);
    if (!sites.includes(s.site)) return showError(tabId, "not-allowed");
    if (!w) return showError(tabId, "not-waiting");
    await sendCookies(/** @type {Tab} */ (tab), s.site, w.host);
    return;
  }
}

// ---- Cookie を読んで送る

/** @param {Tab} tab @returns {Promise<string | undefined>} */
async function storeIdOf(tab) {
  if (tab.cookieStoreId) return tab.cookieStoreId;
  const stores = await api.cookies.getAllCookieStores();
  const s = stores.find((x) => (x.tabIds ?? []).includes(tab.id));
  return s ? s.id : undefined;
}

/** @param {any} details @returns {Promise<chrome.cookies.Cookie[]>} */
async function getAll(details) {
  try {
    return await api.cookies.getAll(details);
  } catch {
    // first-party isolation を入れていると firstPartyDomain が要る
    return await api.cookies.getAll({ ...details, firstPartyDomain: null });
  }
}

// `host`（今のタブの host）のページに送られる Cookie だけを返す。url で引くと、path が `/` に当たらない Cookie（`/login` だけのものなど）が落ちるので、
// domain でも引いて合わせる（domain で引くと下のドメインのものも来るが、pickCookies が捨てる）
/** @param {Tab} tab @param {string} host */
async function readCookies(tab, host) {
  const storeId = await storeIdOf(tab);
  const base = storeId ? { storeId } : {};
  const [byUrl, byDomain] = await Promise.all([
    getAll({ ...base, url: `https://${host}/` }),
    getAll({ ...base, domain: host }),
  ]);
  return K.pickCookies([...byUrl, ...byDomain], host);
}

// 今のタブのページに送られる Cookie を、許可サイトの項目 `site` の Cookie として、受け口 `host` に送る
/** @param {Tab} tab @param {string} site @param {string} host */
async function sendCookies(tab, site, host) {
  // 呼ぶ側も確かめているが、念のため（項目に当たらないページの Cookie は読まない）
  const page = K.hostOf(tab.url ?? "");
  if (!page || !K.inSite(page, site)) return showError(tab.id, "not-allowed");
  let reply;
  try {
    const cookies = await readCookies(tab, page);
    // url は、ログインを終えたページ。kisui-terminal は、内蔵ブラウザのタブでこれを開き直す（移る前の URL は、
    // Google の accounts.google.com/v3/signin/challenge/pk のようなログインの途中のページのことがあるため。#276）
    reply = await ask(host, { type: "cookies", site, cookies, url: tab.url });
  } catch (e) {
    console.warn("kisui-terminal: could not read cookies", e);
    reply = null;
  }
  if (reply && reply.type === "done") {
    await untrack(tab.id);
    await api.tabs.remove(tab.id).catch(() => {});
    return;
  }
  await showError(
    tab.id,
    reply && reply.type === "error" ? reply.code : "not-running",
  );
}

// ---- 手で戻るボタン

/** @param {Tab} tab */
async function onActionClicked(tab) {
  // Firefox では、入れるときに権限を断れる。ボタンを押したとき（ユーザーの操作の中）に頼み直す
  let granted = false;
  try {
    granted = await api.permissions.request({ origins: ORIGINS });
  } catch {
    // 頼めないとき（入れるときにもらった権限で足りるなど）は、持っているかを見る
    granted = await api.permissions
      .contains({ origins: ORIGINS })
      .catch(() => false);
  }
  if (!granted) return showError(tab.id, "no-permission");
  const { sites, waiting } = await refreshSites();
  // 当たる許可サイトの項目（`.google.com` で待っていれば、myaccount.google.com のタブからも送れる）
  const host = K.hostOf(tab.url ?? "");
  if (!K.siteOf(host, sites)) return showError(tab.id, "not-allowed");
  const site = K.waitingSiteOf(host, sites, waiting);
  const w = site && waiting.get(site);
  if (!site || !w) return showError(tab.id, "not-waiting");
  await sendCookies(tab, site, w.host);
}

/** @param {number} tabId @param {string} code */
async function showError(tabId, code) {
  const key =
    {
      "bad-request": "errorBadRequest",
      "not-allowed": "errorNotAllowed",
      "not-waiting": "errorNotWaiting",
      "no-cookies": "errorNoCookies",
      failed: "errorFailed",
      "not-running": "errorNotRunning",
      "no-permission": "errorNoPermission",
    }[code] ?? "errorFailed";
  const message = api.i18n.getMessage(key) || code;
  await api.action
    .setBadgeBackgroundColor({ tabId, color: "#c0392b" })
    .catch(() => {});
  await api.action.setBadgeText({ tabId, text: "!" }).catch(() => {});
  await api.action
    .setTitle({
      tabId,
      title: `${api.i18n.getMessage("actionTitle")}\n${message}`,
    })
    .catch(() => {});
}

// ---- つなぐ（background のスクリプトが起き直すたびに、同期で登録する）

api.tabs.onCreated.addListener(
  (tab) => void onTabCreated(/** @type {Tab} */ (tab)),
);
api.tabs.onUpdated.addListener(
  (tabId, changeInfo) => void onTabUpdated(tabId, changeInfo),
);
api.tabs.onRemoved.addListener((tabId) => {
  settling.delete(tabId);
  newTabs.delete(tabId);
  void untrack(tabId);
});
api.cookies.onChanged.addListener(onCookieChanged);
api.runtime.onMessage.addListener((message, sender) => {
  void onMessage(message, sender);
});
api.action.onClicked.addListener(
  (tab) => void onActionClicked(/** @type {Tab} */ (tab)),
);
api.runtime.onStartup.addListener(() => void checkExistingTabs());
api.runtime.onInstalled.addListener(() => void refreshSites());

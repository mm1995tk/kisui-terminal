// 外の Firefox で済んだログインを、内蔵ブラウザに返す流れ（background.js）。ブラウザの API と、kisui-terminal の受け口の偽物で動かす。
// 決まりそのもの（どのサイト・どの Cookie・どのページ）は login_rules.ts が確かめる。
import { describe, expect, it } from "vitest";

import { lib as K, plain, run, settle } from "./support/extension.ts";

const HOST = "dev.mm1995tk.kisui_terminal";

const event = () => {
  const fns: ((...a: any[]) => unknown)[] = [];
  return {
    addListener: (f: (...a: any[]) => unknown) => fns.push(f),
    fire: (...a: unknown[]) => void fns.forEach((f) => f(...a)),
  };
};

const cookie = (name: string, domain: string, hostOnly = true) => ({
  name,
  value: "v",
  domain,
  hostOnly,
  path: "/",
});
const COOKIES = [
  cookie("user_session", "github.com"),
  cookie("_gh_sess", "gist.github.com"),
  cookie("other", "example.com"),
  cookie("SID", ".google.com", false),
  cookie("ACCOUNT", "myaccount.google.com"),
  cookie("MAIL", "mail.google.com"),
];

const LOGIN = "https://github.com/login";

/** 拡張機能を入れたブラウザ。site のログインを、kisui-terminal が url で開いて待っている（書き換えると、待ちが変わる）。 */
function browser({
  site = "github.com",
  url = LOGIN,
  waits = true,
  /** kisui-terminal が動いている（受け口が答える） */
  up = true,
} = {}) {
  const kisui = { waiting: waits ? [{ site, url }] : [] };
  let clock = 1_000_000;
  let nextId = 1;
  const session: Record<string, unknown> = {};
  const tabs = new Map<number, { id: number; url: string; status: string }>();
  /** 受け口に送ったもの */
  const native: any[] = [];
  const scripts: any[] = [];
  const injected: unknown[] = [];
  const cookieQueries: { url?: string; domain?: string }[] = [];
  const badges: string[] = [];
  const on = {
    created: event(),
    updated: event(),
    removed: event(),
    message: event(),
    button: event(),
    startup: event(),
    installed: event(),
    cookie: event(),
  };
  const api = {
    storage: {
      session: {
        get: async (keys: string[]) =>
          Object.fromEntries(
            keys.filter((k) => k in session).map((k) => [k, session[k]]),
          ),
        set: async (p: object) => Object.assign(session, structuredClone(p)),
        remove: async (k: string) => delete session[k],
      },
    },
    runtime: {
      sendNativeMessage: async (host: string, message: any) => {
        native.push(message);
        if (!up || host !== HOST) throw new Error("not found");
        return message.type === "sites"
          ? { type: "sites", version: 2, sites: [site], ...kisui }
          : { type: "done", accepted: message.cookies.length, dropped: 0 };
      },
      onMessage: on.message,
      onStartup: on.startup,
      onInstalled: on.installed,
    },
    scripting: {
      getRegisteredContentScripts: async () => scripts,
      unregisterContentScripts: async () => void (scripts.length = 0),
      registerContentScripts: async (s: unknown[]) => scripts.push(...s),
      executeScript: async (d: unknown) => injected.push(d),
    },
    tabs: {
      onCreated: on.created,
      onUpdated: on.updated,
      onRemoved: on.removed,
      get: async (id: number) => {
        if (!tabs.has(id)) throw new Error("no tab");
        return tabs.get(id);
      },
      query: async () => [...tabs.values()],
      remove: async (id: number) => tabs.delete(id),
    },
    cookies: {
      onChanged: on.cookie,
      getAllCookieStores: async () => [{ id: "0", tabIds: [...tabs.keys()] }],
      getAll: async (q: { url?: string; domain?: string }) => {
        cookieQueries.push(q);
        return COOKIES.filter((c) =>
          q.url
            ? K.appliesTo(c, K.hostOf(q.url))
            : c.domain === q.domain || c.domain.endsWith(`.${q.domain}`),
        );
      },
    },
    permissions: { request: async () => true, contains: async () => true },
    action: {
      onClicked: on.button,
      setBadgeText: async (b: { text: string }) => badges.push(b.text),
      setBadgeBackgroundColor: async () => {},
      setTitle: async () => {},
    },
    i18n: { getMessage: (k: string) => k },
  };
  run(
    {
      browser: api,
      URL,
      console,
      structuredClone,
      Date: class extends Date {
        static override now = () => clock;
      },
      // 待つたびに時計を進める
      setTimeout: (f: () => void, ms: number) => {
        clock += ms;
        queueMicrotask(f);
      },
    },
    "lib.js",
    "background.js",
  );

  const tab = (url: string) => {
    const t = { id: nextId++, url, status: "complete" };
    tabs.set(t.id, t);
    return {
      id: t.id,
      /** ページが url に移った。 */
      go(url: string) {
        t.url = url;
        on.updated.fire(t.id, { url });
      },
      /** ページでパスキーが通った。 */
      passkey: () =>
        on.message.fire({ type: "passkey-success" }, { tab: t, url: t.url }),
      /** 拡張機能のボタン（手で戻る）を押した。 */
      button: () => on.button.fire(t),
      isOpen: () => tabs.has(t.id),
      /** 拡張機能が、このタブについて覚えているもの。 */
      tracked: () => plain(session[`tracked:${t.id}`] ?? null),
    };
  };
  return {
    kisui,
    on,
    session,
    native,
    scripts,
    injected,
    cookieQueries,
    badges,
    /** 前からあるタブ。 */
    tab,
    /** url を開いた、新しいタブ。拡張機能が知らせに応え終わるまで待つ。 */
    async open(url: string) {
      const t = tab(url);
      on.created.fire({ id: t.id, url });
      await settle();
      return t;
    },
    /** kisui-terminal に送った Cookie：サイト・開き直す URL・Cookie の名前。 */
    sent: () =>
      plain(native)
        .filter((m: { type: string }) => m.type === "cookies")
        .map(
          (m: { site: string; url: string; cookies: { name: string }[] }) => [
            m.site,
            m.url,
            m.cookies.map((c) => c.name).sort(),
          ],
        ),
    advance: (ms: number) => void (clock += ms),
  };
}

/** github.com の Cookie を 1 回だけ、url を開き直すものとして送った。 */
const sentGitHub = (url: string) => [["github.com", url, ["user_session"]]];

it("入れたとき、許可サイトにだけページのスクリプトを入れる", async () => {
  const b = browser();
  b.on.installed.fire();
  await settle();
  expect(
    b.scripts.map((s) => [s.id, s.world ?? "ISOLATED", [...s.matches]]),
  ).toStrictEqual([
    ["kisui-page", "MAIN", ["https://github.com/*"]],
    ["kisui-relay", "ISOLATED", ["https://github.com/*"]],
  ]);
});

describe("kisui-terminal が開いたタブを覚える", () => {
  it("待っているサイトを開いた新しいタブだけ。別のタブが閉じるのが重なっても、消えない", async () => {
    const b = browser();
    const t = b.tab(LOGIN);
    b.on.created.fire({ id: t.id, url: LOGIN });
    b.on.removed.fire(99);
    await settle();
    expect(t.tracked()).toStrictEqual({
      site: "github.com",
      host: HOST,
      url: LOGIN,
      // ログインのページを開いたので、ログインの途中らしいページを通ったと覚える
      passedLogin: true,
    });
    const idle = browser({ waits: false });
    expect((await idle.open(LOGIN)).tracked()).toBeNull();
  });

  it("ブラウザを起動したときは、待っている URL を開いているタブ", async () => {
    const b = browser();
    const [login, top] = [b.tab(LOGIN), b.tab("https://github.com/")];
    b.on.startup.fire();
    await settle();
    expect(login.tracked()).not.toBeNull();
    expect(top.tracked()).toBeNull();
  });

  it("別の host にリダイレクトしていたら、スクリプトは入れない", async () => {
    const b = browser();
    const t = b.tab("https://sso.example.com/");
    b.on.created.fire({ id: t.id, url: LOGIN });
    await settle();
    expect(t.tracked()).not.toBeNull();
    expect(b.injected).toStrictEqual([]);
  });

  it("kisui-terminal が答えないときも、聞いてから 1 分は新しいタブで聞き直さない", async () => {
    const b = browser({ up: false });
    await b.open("https://example.com/");
    await b.open("https://example.com/");
    // 1 つ目のタブで 2 つの受け口に 1 回ずつ聞き、2 つ目では聞かない
    expect(b.native.length).toBe(2);
    b.advance(60 * 1000);
    await b.open("https://example.com/");
    expect(b.native.length).toBe(4);
  });
});

describe("パスキーが通ったら、Cookie を送ってタブを閉じる", () => {
  it("読むのも送るのも、そのサイトのものだけ。ログインを終えたページの URL も送る（kisui-terminal はそれを開き直す。#276）", async () => {
    const b = browser();
    const t = await b.open(LOGIN);
    t.passkey();
    await settle();
    expect(b.sent()).toStrictEqual(sentGitHub(LOGIN));
    for (const q of b.cookieQueries)
      expect([q.url, q.domain]).toContain(
        q.url ? "https://github.com/" : "github.com",
      );
    expect(t.isOpen()).toBe(false);
  });

  it(".google.com で待っていれば（#279）、別のサブドメインに移っても、移った先のページの Cookie を送る", async () => {
    const url = "https://accounts.google.com/v3/signin";
    const b = browser({ site: ".google.com", url });
    const t = await b.open(url);
    t.passkey();
    t.go("https://myaccount.google.com/");
    await settle();
    expect(b.sent()).toStrictEqual([
      [".google.com", "https://myaccount.google.com/", ["ACCOUNT", "SID"]],
    ]);
    expect(t.isOpen()).toBe(false);
    // スクリプトは google.com とすべてのサブドメインに入れる
    expect([...b.scripts[0].matches]).toStrictEqual(["https://*.google.com/*"]);
  });

  it("kisui-terminal が開いていないタブ（前からあるタブ）では、送らない", async () => {
    const b = browser();
    const t = b.tab(LOGIN);
    t.passkey();
    await settle();
    expect(b.sent()).toStrictEqual([]);
    expect(t.isOpen()).toBe(true);
  });

  it("覚えた後に待ちが終わっていたら、Cookie を読まず、! を出す", async () => {
    const b = browser();
    const t = await b.open(LOGIN);
    b.kisui.waiting = [];
    t.passkey();
    await settle();
    expect(b.cookieQueries).toStrictEqual([]);
    expect(t.isOpen()).toBe(true);
    expect(b.badges.at(-1)).toBe("!");
  });
});

// Firefox でログイン済みのとき・パスワードでログインしたとき
describe("ログインを終えて着いたらしいページに移ったら、ボタンを押さずに送る（#438）", () => {
  it("ログイン済みで、ログインのページがすぐ移った", async () => {
    const b = browser();
    const t = b.tab("https://github.com/");
    b.on.created.fire({ id: t.id });
    t.go("https://github.com/");
    await settle();
    expect(b.sent()).toStrictEqual(sentGitHub("https://github.com/"));
    expect(t.isOpen()).toBe(false);
  });

  it("覚えるまでの間に先のページへ移っても、前の知らせの古い URL で待ちを取り消さない", async () => {
    const b = browser();
    const t = b.tab(LOGIN);
    b.on.created.fire({ id: t.id });
    // ログインのページを一度出してから、スクリプトで移る（kisui-terminal に聞いている間に移る）
    t.go(LOGIN);
    t.go("https://github.com/");
    await settle();
    expect(b.sent()).toStrictEqual(sentGitHub("https://github.com/"));
    expect(t.isOpen()).toBe(false);
  });

  it("パスワードでログインすると、2 段階認証の途中では送らず、済んでから送る", async () => {
    const b = browser();
    const t = await b.open(LOGIN);
    t.go("https://github.com/session");
    await settle();
    t.go("https://github.com/sessions/two-factor/app");
    await settle();
    expect(b.sent()).toStrictEqual([]);
    expect(t.isOpen()).toBe(true);
    t.go("https://github.com/");
    await settle();
    expect(b.sent()).toStrictEqual(sentGitHub("https://github.com/"));
    expect(t.isOpen()).toBe(false);
  });

  it("着いたらしいページから、落ち着く前に 2 段階認証のページへ移ったら送らない", async () => {
    const b = browser();
    const t = await b.open(LOGIN);
    t.go("https://github.com/dashboard");
    t.go("https://github.com/sessions/two-factor/app");
    await settle();
    expect(b.sent()).toStrictEqual([]);
    expect(t.isOpen()).toBe(true);
  });

  it("開いた URL のままなら送らず、ログインのページを通って戻ってきたら送る（リーダーの o s）", async () => {
    const url = "https://github.com/settings";
    const b = browser({ url });
    const t = await b.open(url);
    expect(b.sent()).toStrictEqual([]);
    t.go(`${LOGIN}?return_to=%2Fsettings`);
    await settle();
    t.go(url);
    await settle();
    expect(b.sent()).toStrictEqual(sentGitHub(url));
  });

  it("待っていないサイトに移ったら、Cookie を読まない", async () => {
    const b = browser();
    const t = await b.open(LOGIN);
    for (const url of ["https://example.com/", "https://gist.github.com/"]) {
      t.go(url);
      await settle();
    }
    expect(b.cookieQueries).toStrictEqual([]);
    expect(t.isOpen()).toBe(true);
  });

  it("待ちが終わった後なら、! を出さずにタブを忘れる", async () => {
    const b = browser();
    const t = await b.open(LOGIN);
    b.kisui.waiting = [];
    t.go("https://github.com/mm1995tk");
    await settle();
    expect(b.cookieQueries).toStrictEqual([]);
    expect(b.badges).toStrictEqual([]);
    expect(t.isOpen()).toBe(true);
    expect(t.tracked()).toBeNull();
  });

  it("覚えたのが 0.2.4 までのタブ（開いた URL が無い）は、URL では送らない", async () => {
    const b = browser();
    const t = b.tab(LOGIN);
    b.session[`tracked:${t.id}`] = { site: "github.com", host: HOST };
    t.go("https://github.com/");
    await settle();
    expect(b.sent()).toStrictEqual([]);
  });
});

describe("手で戻るボタン", () => {
  it.each([
    ["github.com", LOGIN, "https://github.com/settings", ["user_session"]],
    [
      ".google.com",
      "https://accounts.google.com/v3/signin",
      "https://myaccount.google.com/",
      ["ACCOUNT", "SID"],
    ],
  ])(
    "%s を待っていれば、そのサイトのタブの Cookie を送ってタブを閉じる",
    async (site, url, at, names) => {
      const b = browser({ site, url });
      const t = b.tab(at);
      t.button();
      await settle();
      expect(b.sent()).toStrictEqual([[site, at, names]]);
      expect(t.isOpen()).toBe(false);
    },
  );

  it.each([
    ["github.com", "https://example.com/"],
    [".google.com", "https://evilgoogle.com/"],
  ])(
    "%s だけを許しているとき、%s の Cookie は読まず、! を出す",
    async (site, at) => {
      const b = browser({ site });
      const t = b.tab(at);
      t.button();
      await settle();
      expect(b.cookieQueries).toStrictEqual([]);
      expect(b.sent()).toStrictEqual([]);
      expect(t.isOpen()).toBe(true);
      expect(b.badges.at(-1)).toBe("!");
    },
  );
});

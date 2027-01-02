// `kisui browser`（#515）：Pane の中のコマンドが Window に頼む、Browser tab の操作（new・url・back・forward・reload・stop・close・rename・
// external・copy-url・bookmark・find・devtools・login）。commands/window_run.ts の受け持ちの表を作る。行うことは、キー操作の Command
// （browser.*）と同じ（ページへの操作は、ブラウザのタブの Dialog と同じ whyNot の決まりで、今できないときは理由で断る）で、違いは、
// 相手の Tab を引数（id か名前）で指すことと、Dialog を出さないことと、結果を返すこと（足したブックマークの Toast と、読めなかったときの Toast は、
// キー操作と同じに出る）。画面にも Tauri にも触らない。
// ページの中身を読む・ページを操作する頼みは作らない。
//
// 届く範囲：Browser tab は手元の PC の Tab として扱う（`kisui tab` と同じ。sessions/machine_reach.ts の windowReachAllowed）。
//   - 手元の PC の Pane からは、いつでも届く。
//   - リモートの Machine の Pane からは、Window の前の人が時間を決めて許している間（pane_grant.ts。Machine の Dialog の `p`）だけ届く。
//     許していなければ、一覧にも出さず、指されたら「無い」ときと同じ文で断る。ブックマークの一覧と `new` も、同じ許しが要る。
//   - 許している間でも、手元の PC に「操作のたびに聞く」と決めた Pane があるうちは、URL を開く・人が続きを行う画面を開く・人の手元の
//     情報を返す頼み（new に URL・url・external・devtools・login・copy-url・find・bookmark list）は、リモートの Machine には通さない
//     （needNoAskEach に理由を書いた）。
//   - 人のキーの行き先が変わるのは、手元の PC の Tab（Browser tab）へだけ。リモートの Machine の Pane は許している間しか届かず、
//     その間は、その Machine はもう手元の PC の Pane にキーを送れる。`new`（足した Tab を表示する）は、念のため keysMayMove を通す。
// 内蔵ブラウザを使わない設定のときは、どれも理由を出して断る。
import { untrack, type Accessor } from "solid-js";

import { T } from "../i18n/index.ts";
import {
  argFlag,
  argOptionalString,
  argString,
  WindowCommandError,
  type WindowCaller,
  type WindowCommand,
  type WindowCommandTable,
} from "#desktop/features/commands/window_run.ts";
import type { Sessions } from "#desktop/features/sessions/controller.ts";
import { windowReachAllowed } from "#desktop/features/sessions/machine_reach.ts";
import { LOCAL } from "#desktop/features/sessions/native.ts";
import { isOpenableUrl } from "#desktop/features/url_open.ts";
import {
  gwsOfTerm,
  refKey,
  type GwsState,
  type BrowserRef,
} from "#desktop/features/workspaces/model.ts";
import { nameErrorText } from "#desktop/features/workspaces/names.ts";
import type { Row } from "#desktop/features/workspaces/rows.ts";
import type { Tabs } from "#desktop/features/workspaces/tabs/controller.ts";
import {
  keysMayMove,
  pickTab,
  reachableTabs,
  tabEntries,
  type TabEntry,
} from "#desktop/features/workspaces/tabs/reachable_tabs.ts";
import type { Bookmarks } from "./bookmarks-store.ts";
import type { BrowserOs } from "./os.ts";
import type { Pages } from "./pages.ts";
import type { BrowserTab } from "./tabs.ts";
import type { BrowserTabs } from "./tabs-store.ts";
import { loginRefusal, whyNot, type BrowserOp } from "./window.ts";

/** `kisui browser bookmark list --json` の 1 つ（app/cli/browser.go の bookmarkInfo と同じ形）。 */
export interface BookmarkInfo {
  url: string;
  title: string;
}

/** ページ（子の webview）がなければできない操作。 */
const NEEDS_VIEW: ReadonlySet<BrowserOp> = new Set<BrowserOp>([
  "reload",
  "find",
  "devtools",
  "login",
]);

/** 開いてよい URL の長さの上限（バイト。app/core/server/extra.go の maxOpenURL と同じ）。 */
const MAX_URL = 4096;

/**
 * 引数の URL を確かめて、整えた形を返す。http か https の、ホストのある URL だけ（ユーザー名とパスワードを含まない。制御文字を含まない。
 * serve の `kisui open` が通す URL と同じ）。ほかは断る。
 */
function checkUrl(raw: string): string {
  const s = raw.trim();
  if (
    s === "" ||
    new TextEncoder().encode(s).length > MAX_URL ||
    // eslint-disable-next-line no-control-regex
    /[\u0000-\u001f\u007f-\u009f]/.test(s) ||
    !isOpenableUrl(s)
  )
    throw new WindowCommandError(T("browserCli.err.url", { url: s }));
  const u = new URL(s);
  if (u.username !== "" || u.password !== "")
    throw new WindowCommandError(T("browserCli.err.url", { url: s }));
  return u.href;
}

/** `kisui browser` の受け持ちの表を作る。 */
export function createBrowserCommands(deps: {
  sessions: Pick<Sessions, "machines" | "labelOf">;
  gws: Accessor<GwsState>;
  /** Sidebar の行（workspaces/controller.ts の rows） */
  rows: Accessor<readonly Row[]>;
  /** 内蔵ブラウザを使うか（使わなければ、どれも断る） */
  browser: boolean;
  browserTabs: Pick<BrowserTabs, "tabs">;
  tabs: Pick<
    Tabs,
    "closeContent" | "setTabName" | "newBrowserTab" | "newBrowserTabAt"
  >;
  pages: Pick<
    Pages,
    | "navPage"
    | "stopPage"
    | "goToChecked"
    | "hasPage"
    | "isOthers"
    | "openOutside"
  >;
  bookmarks: Pick<Bookmarks, "bookmarkPageChecked" | "readBookmarks">;
  os: Pick<BrowserOs, "findInTab" | "openTabDevtools" | "startPasskeyLogin">;
  /** Machine from に、手元の PC の Pane の操作を、今、時間を決めて許しているか（pane_grant.ts） */
  granted(from: string): boolean;
  /** 手元の PC に、操作のたびに人に聞くと決めた Pane が 1 つでもあるか（pane_approval.ts） */
  anyAskEach(): boolean;
}): WindowCommandTable {
  const { machines, labelOf } = deps.sessions;

  /**
   * 内蔵ブラウザを使っていなければ断る。リモートの Machine の Pane には、届く範囲の確かめ（needReach・届く Tab を探す）のあとに
   * 掛ける：許していない Pane に、手元の PC の設定（内蔵ブラウザを使っているか）を教えない。
   */
  function needEnabled() {
    if (!deps.browser)
      throw new WindowCommandError(T("browserCli.err.disabled"));
  }

  /** Machine from の Pane が、ほかの Machine の localhost を開こうとしたら断る。 */
  function needOwnMachine(from: string, url: string) {
    if (deps.pages.isOthers(from, url))
      throw new WindowCommandError(T("err.url.otherMachine", { url }));
  }

  /** Machine from の Pane が、手元の PC の Browser tab に届かなければ断る。 */
  function needReach(c: WindowCaller) {
    if (
      !windowReachAllowed(
        untrack(machines),
        c.from,
        LOCAL,
        deps.granted(c.from),
      )
    )
      throw new WindowCommandError(
        T("browserCli.err.reach", { from: labelOf(c.from) }),
      );
  }

  /**
   * 手元の PC に「操作のたびに聞く」と決めた Pane があるうちは、次の頼みを、リモートの Machine の Pane には通さない（許している間でも）。
   * 人が「リモートの Machine の操作は、1 つずつ確かめる」と決めたことを、`kisui browser` で聞かずに済ませないため（`kisui tab close` と同じ）。
   *   - 通さない：安全な側に倒して、人の画面や人のデータに「出す・開く・返す」頼みを全部入れる。
   *     URL を開く（`new` に URL を付けた・`url`・`external`）、人が続きを行う画面を開く（`devtools`・`login`）、
   *     人の手元の情報を Pane に返す（`copy-url` の URL・`bookmark list` の一覧・`find` の見つかったか）。
   *     `find` は、字を変えて繰り返せばページの中身を少しずつ確かめられるので、Pane の `read`（これも「毎回聞く」の対象）に近い。
   *   - 通す：ページの状態を変えるだけで、何も出さず、開かない頼み。`back`・`forward`・`reload`・`stop`・`close`・`rename`・`bookmark add`・
   *     URL の無い `new`。人が Window で見て、同じことを元に戻せる。
   * 手元の PC の Pane は、いつも通す（人が自分の Pane に決めたことは、人が見ている）。
   */
  function needNoAskEach(c: WindowCaller) {
    if (c.from !== LOCAL && deps.anyAskEach())
      throw new WindowCommandError(T("browserCli.err.askEach"));
  }

  /**
   * Machine from の Pane が、人のキーの行き先を、手元の PC の Browser tab へ変えてよいか確かめる（`new` は、足した Tab を表示する）。
   * 決まりは reachable_tabs.ts の keysMayMove：行き先は手元の PC なので、手元の PC の Pane と、許している Machine の Pane だけ通る
   * （needReach を通ったあとは、どちらかなので、いつも通る。決まりを 1 か所に保つために通す）。
   */
  function needKeysMayMove(c: WindowCaller) {
    const entries = tabEntries(untrack(deps.gws), untrack(deps.rows));
    if (!keysMayMove(entries, c.from, deps.granted(c.from), LOCAL))
      throw new WindowCommandError(
        T("browserCli.err.reach", { from: labelOf(c.from) }),
      );
  }

  /** 引数 tab が指す、届く Browser tab 1 つ。無い・届かない・2 つ以上に当たる・Browser tab でないときは断る。 */
  function resolve(
    args: Record<string, unknown>,
    c: WindowCaller,
  ): { e: TabEntry; ref: BrowserRef; t: BrowserTab } {
    // 手元の PC の Pane と、許している Machine の Pane には、先に断る。許していない Machine の Pane には、届く Tab を探して、
    // Browser tab でないと断ってから断る（自分の Terminal tab を指されても、内蔵ブラウザを使っているかを教えない）
    if (c.from === LOCAL || deps.granted(c.from)) needEnabled();
    const tab = argString(args, "tab").trim();
    const reach = reachableTabs(
      untrack(machines),
      untrack(deps.gws),
      untrack(deps.rows),
      c.from,
      deps.granted(c.from),
    );
    const e = pickTab(reach, tab, c.from, labelOf);
    if (e.ref.kind !== "browser")
      throw new WindowCommandError(T("browserCli.err.notBrowser", { tab }));
    needEnabled();
    const t = untrack(deps.browserTabs.tabs).tabs.find((x) => x.id === e.id);
    if (!t) throw new WindowCommandError(T("tabCli.err.noTab", { tab }));
    return { e, ref: e.ref, t };
  }

  /**
   * ページへの操作 op の受け持ち。act が行い、返した値が結果になる（無ければ { id }）。
   * 今できない操作は、ブラウザのタブの Dialog が行に出す理由と同じ理由で断る。guarded が true の操作は、needNoAskEach の確かめも掛ける。
   */
  function pageCommand(
    op: BrowserOp,
    guarded: boolean,
    act: (
      t: BrowserTab,
      args: Record<string, unknown>,
      from: string,
    ) => unknown | Promise<unknown>,
  ): WindowCommand {
    return {
      remote: true,
      run: async (args, c) => {
        const { e, t } = resolve(args, c);
        if (guarded) needNoAskEach(c);
        const why = whyNot(t, op);
        if (why) throw new WindowCommandError(why);
        // ページ（webview）はタブを初めて出すときに作られる。まだ出していないタブでは、これらは何もできない（native 側が生の文で断る・黙って捨てる）
        if (NEEDS_VIEW.has(op) && !deps.pages.hasPage(t))
          throw new WindowCommandError(
            T("browserCli.err.noView", { tab: e.name }),
          );
        return (await act(t, args, c.from)) ?? { id: e.id };
      },
    };
  }

  return {
    "browser.new": {
      remote: true,
      run: async (args, c) => {
        needReach(c);
        needEnabled();
        needKeysMayMove(c);
        const raw = argOptionalString(args, "url");
        const priv = argFlag(args, "private");
        // 作るのは、頼んだ Pane の Terminal tab がある Workspace（キー操作の browser.new は今いる Workspace）
        const g = gwsOfTerm(untrack(deps.gws), c.from, c.tab);
        if (!g) throw new WindowCommandError(T("browserCli.err.noWorkspace"));
        // 開いたところは、頼んだ Pane の Machine と Terminal tab（localhost 系の URL は、その Machine の中継で開く。`kisui open` と同じ）
        const origin = { target: c.from, ws: c.tab };
        if (raw === undefined)
          return { id: deps.tabs.newBrowserTab(g, priv, origin) };
        const url = checkUrl(raw);
        needNoAskEach(c);
        needOwnMachine(c.from, url);
        return { id: await deps.tabs.newBrowserTabAt(g, url, priv, origin) };
      },
    },

    "browser.url": pageCommand("url", true, async (t, args, from) => {
      const url = checkUrl(argString(args, "url"));
      needOwnMachine(from, url);
      await deps.pages.goToChecked(t.id, url);
      return undefined;
    }),

    "browser.back": pageCommand("back", false, (t) => {
      deps.pages.navPage(t.id, "back");
      return undefined;
    }),
    "browser.forward": pageCommand("forward", false, (t) => {
      deps.pages.navPage(t.id, "forward");
      return undefined;
    }),
    "browser.reload": pageCommand("reload", false, (t) => {
      deps.pages.navPage(t.id, "reload");
      return undefined;
    }),
    "browser.stop": pageCommand("stop", false, (t) => {
      deps.pages.stopPage(t.id);
      return undefined;
    }),

    "browser.close": {
      remote: true,
      run: (args, c) => {
        const { e, ref } = resolve(args, c);
        // 違う種類の Pane と並べていても、指したページだけを閉じる
        deps.tabs.closeContent(ref);
        return { id: e.id };
      },
    },

    "browser.rename": {
      remote: true,
      run: async (args, c) => {
        const { e } = resolve(args, c);
        const name = argString(args, "name");
        const bad = nameErrorText(name);
        if (bad) throw new WindowCommandError(bad);
        await deps.tabs.setTabName(e.gws.id, refKey(e.ref), name);
        return { id: e.id };
      },
    },

    "browser.external": pageCommand("external", true, async (t) => {
      if (!isOpenableUrl(t.url))
        throw new WindowCommandError(T("browserCli.err.url", { url: t.url }));
      await deps.pages.openOutside(t.target, t.url);
      return undefined;
    }),

    // クリップボードには書かない（URL を結果として返す）
    "browser.copyUrl": pageCommand("copyUrl", true, (t) => ({
      id: t.id,
      url: t.url,
    })),

    "browser.bookmark": pageCommand("bookmark", false, async (t) => {
      await deps.bookmarks.bookmarkPageChecked(t);
      return undefined;
    }),

    "browser.bookmarks": {
      remote: true,
      run: async (_args, c): Promise<{ bookmarks: BookmarkInfo[] }> => {
        needReach(c);
        needEnabled();
        needNoAskEach(c);
        const list = await deps.bookmarks
          .readBookmarks()
          .catch((e: unknown) => {
            throw new WindowCommandError(
              e instanceof Error ? e.message : String(e),
            );
          });
        // Firefox のブックマークは、読むだけの別のもので、一覧に含めない
        return { bookmarks: list.map((b) => ({ url: b.url, title: b.title })) };
      },
    },

    "browser.find": pageCommand("find", true, async (t, args) => {
      const text = argString(args, "text");
      if (text === "")
        throw new WindowCommandError(T("windowRun.err.arg", { name: "text" }));
      return {
        id: t.id,
        found: await deps.os.findInTab(t.id, text, "first"),
      };
    }),

    "browser.devtools": pageCommand("devtools", true, async (t) => {
      await deps.os.openTabDevtools(t.id);
      return undefined;
    }),

    "browser.login": pageCommand("login", true, async (t) => {
      const r = await deps.os.startPasskeyLogin(t.id);
      if (r !== "opened") throw new WindowCommandError(loginRefusal(r, t.url));
      return undefined;
    }),
  };
}

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;
  const { browserKey, termKey } =
    await import("#desktop/features/workspaces/model.ts");
  type PasskeyLogin = import("./os.ts").PasskeyLogin;

  const GWS = "gaaaaaaaaaa";
  const state: GwsState = {
    list: [
      {
        id: GWS,
        name: "",
        num: 1,
        tabs: [
          { kind: "term", target: LOCAL, ws: "wlocal", title: "" },
          { kind: "term", target: "dev-vm", ws: "wdev", title: "" },
          { kind: "browser", id: "tpage" },
          { kind: "browser", id: "tnew" },
        ],
      },
    ],
  };
  const row = {
    gws: GWS,
    band: { focused: true },
    tabs: {
      shown: termKey(LOCAL, "wlocal"),
      focused: true,
      items: [
        { key: termKey(LOCAL, "wlocal"), title: "repo" },
        { key: termKey("dev-vm", "wdev"), title: "dev" },
        { key: browserKey("tpage"), title: "Docs" },
        { key: browserKey("tnew"), title: "New" },
      ],
    },
  } as unknown as Row;
  const page: BrowserTab = {
    id: "tpage",
    target: LOCAL,
    workspace: "",
    url: "https://example.com/a",
    title: "Docs",
    history: { back: true, forward: true },
    loading: { progress: 50 },
  };
  const fresh: BrowserTab = { ...page, id: "tnew", url: "", title: "" };

  /** `kisui browser` を、手元の PC の Pane（local）と、リモートの Machine の Pane（remote）から動かす。calls は、行ったこと。 */
  function setup(
    opts: {
      /** リモートの Machine に、手元の PC の操作を許している */
      granted?: boolean;
      /** 「操作のたびに聞く」と決めた Pane がある */
      askEach?: boolean;
      /** 内蔵ブラウザを使わない */
      off?: boolean;
      /** ページ（webview）がまだ無い */
      noView?: boolean;
      login?: PasskeyLogin;
      tab?: Partial<BrowserTab>;
    } = {},
  ) {
    const calls: unknown[][] = [];
    const note =
      <R>(name: string, result: R) =>
      (...args: unknown[]) => {
        calls.push([name, ...args]);
        return result;
      };
    const done = Promise.resolve();
    const table = createBrowserCommands({
      sessions: {
        machines: () => [{ target: "dev-vm", name: "dev" }],
        labelOf: (t) => t,
      },
      gws: () => state,
      rows: () => [row],
      browser: !opts.off,
      browserTabs: {
        tabs: () => ({ tabs: [{ ...page, ...opts.tab }, fresh], views: {} }),
      },
      tabs: {
        closeContent: note("close", undefined),
        setTabName: note("rename", done),
        newBrowserTab: (g, ...rest) => note("new", "tcreated")(g.id, ...rest),
        newBrowserTabAt: async (g, ...rest) =>
          note("newAt", "tcreated2")(g.id, ...rest),
      },
      pages: {
        navPage: note("nav", undefined),
        stopPage: note("stop", undefined),
        hasPage: (t) => !opts.noView && t.id === "tpage",
        isOthers: (from, url) =>
          from !== LOCAL && url.includes("//other.localhost"),
        openOutside: note("external", done),
        goToChecked: note("go", done),
      },
      bookmarks: {
        bookmarkPageChecked: async (t) => note("bookmark", undefined)(t.id),
        readBookmarks: async () => [{ url: "https://a.example/", title: "A" }],
      },
      os: {
        findInTab: async (_id, text) => text === "yes",
        openTabDevtools: note("devtools", done),
        startPasskeyLogin: note(
          "login",
          Promise.resolve(opts.login ?? "opened"),
        ),
      },
      granted: () => opts.granted === true,
      anyAskEach: () => opts.askEach === true,
    });
    const from =
      (target: string, tab: string) =>
      async (command: string, args: Record<string, unknown>) =>
        table[command]!.run(args, {
          from: target,
          pane: "t1",
          tab,
          signal: new AbortController().signal,
        } satisfies WindowCaller);
    return {
      table,
      calls,
      local: from(LOCAL, "wlocal"),
      /** どの Workspace にも無い Terminal tab の Pane */
      lost: from(LOCAL, "wnone"),
      remote: from("dev-vm", "wdev"),
    };
  }

  /** 頼みが断られ、画面の文が why に合う。 */
  const refused = async (r: Promise<unknown>, why: RegExp, name?: string) => {
    const e = await r.catch((e: unknown) => e);
    expect(e, name).toBeInstanceOf(WindowCommandError);
    expect((e as Error).message, name).toMatch(why);
  };

  const tab = { tab: "tpage" };
  const url = { tab: "tpage", url: "https://b.example" };
  /** 全部のコマンドと、手元の PC の Pane から頼んだときの答え・行うこと（無ければ、何もしない）。 */
  const ALL: [string, Record<string, unknown>, unknown, unknown[]?][] = [
    [
      "browser.new", // 頼んだ Pane の Workspace に足す
      { private: true },
      { id: "tcreated" },
      ["new", GWS, true, { target: LOCAL, ws: "wlocal" }],
    ],
    [
      "browser.url",
      url,
      { id: "tpage" },
      ["go", "tpage", "https://b.example/"],
    ],
    ["browser.back", tab, { id: "tpage" }, ["nav", "tpage", "back"]],
    ["browser.forward", tab, { id: "tpage" }, ["nav", "tpage", "forward"]],
    ["browser.reload", tab, { id: "tpage" }, ["nav", "tpage", "reload"]],
    ["browser.stop", tab, { id: "tpage" }, ["stop", "tpage"]],
    [
      "browser.close",
      tab,
      { id: "tpage" },
      ["close", { kind: "browser", id: "tpage" }],
    ],
    [
      "browser.rename",
      { ...tab, name: "x" },
      { id: "tpage" },
      ["rename", GWS, browserKey("tpage"), "x"],
    ],
    [
      "browser.external",
      tab,
      { id: "tpage" },
      ["external", LOCAL, "https://example.com/a"],
    ],
    ["browser.copyUrl", tab, { id: "tpage", url: "https://example.com/a" }],
    ["browser.bookmark", tab, { id: "tpage" }, ["bookmark", "tpage"]],
    [
      "browser.bookmarks",
      {},
      { bookmarks: [{ url: "https://a.example/", title: "A" }] },
    ],
    ["browser.find", { ...tab, text: "yes" }, { id: "tpage", found: true }],
    ["browser.devtools", tab, { id: "tpage" }, ["devtools", "tpage"]],
    ["browser.login", tab, { id: "tpage" }, ["login", "tpage"]],
  ];

  describe("checkUrl", () => {
    it("http と https の URL だけを通し、整えた形を返す", () => {
      expect(checkUrl(" https://example.com ")).toBe("https://example.com/");
      for (const bad of [
        "",
        "ftp://x.example/",
        "file:///etc/passwd",
        "javascript:alert(1)",
        "https://u:p@example.com/",
        "https://example.com/\nx",
        "https://example.com/" + "a".repeat(5000),
      ])
        expect(() => checkUrl(bad), bad).toThrow(WindowCommandError);
    });
  });

  it("コマンドは、下の表の全部で、どれもリモートの Machine の Pane の頼みを受ける（remote）", () => {
    const { table } = setup();
    expect(Object.keys(table).sort()).toStrictEqual(
      ALL.map(([name]) => name).sort(),
    );
    for (const c of Object.values(table)) expect(c.remote).toBe(true);
  });

  describe("手元の PC の Pane から", () => {
    it.each(ALL)(
      "%s %j は、キーと同じ操作を行う",
      async (name, args, want, did) => {
        const { calls, local } = setup();
        expect(await local(name, args)).toStrictEqual(want);
        expect(calls).toStrictEqual(did ? [did] : []);
      },
    );

    it("Tab は名前でも指せる。Browser tab でない Tab は断る", async () => {
      const { calls, local } = setup();
      await local("browser.reload", { tab: "Docs" });
      expect(calls).toStrictEqual([["nav", "tpage", "reload"]]);
      await refused(
        local("browser.reload", { tab: "wlocal" }),
        /not a browser tab/,
      );
    });

    it("new に URL を付ければ、その URL で足す。Pane の Workspace が無ければ断る", async () => {
      const { calls, local, lost } = setup();
      expect(
        await local("browser.new", { url: "https://c.example" }),
      ).toStrictEqual({ id: "tcreated2" });
      expect(calls).toStrictEqual([
        [
          "newAt",
          GWS,
          "https://c.example/",
          false,
          { target: LOCAL, ws: "wlocal" },
        ],
      ]);
      await refused(lost("browser.new", {}), /workspace of this pane/);
    });

    it("http と https でない URL は開かない", async () => {
      const { calls, local } = setup();
      await refused(local("browser.new", { url: "gopher://x" }), /gopher/);
      await refused(
        local("browser.url", { ...tab, url: "file:///etc/passwd" }),
        /passwd/,
      );
      expect(calls).toStrictEqual([]);
    });

    it("find は、見つからなければ found: false。探す字が空なら断る", async () => {
      const { local } = setup();
      expect(await local("browser.find", { ...tab, text: "no" })).toStrictEqual(
        { id: "tpage", found: false },
      );
      await refused(local("browser.find", { ...tab, text: "" }), /text/);
    });

    it("login は、native 側の断りを理由にする", async () => {
      await refused(
        setup({ login: "not-allowed" }).local("browser.login", tab),
        /example\.com/,
      );
    });
  });

  describe("今できない操作は、理由で断る", () => {
    it("履歴が無い・読み込んでいない・新しいタブ", async () => {
      const { calls, local } = setup({
        tab: { history: undefined, loading: undefined },
      });
      for (const [name, why] of [
        ["back", /go back/],
        ["forward", /go forward/],
        ["stop", /not loading/],
      ] as const)
        await refused(local(`browser.${name}`, tab), why, name);
      for (const name of ["reload", "find"])
        await refused(
          local(`browser.${name}`, { tab: "tnew", text: "a" }),
          /No page is open/,
          name,
        );
      expect(calls).toStrictEqual([]);
    });

    it("まだページ（webview）が無い Tab。保存した URL に頼む操作は、ページが無くても行う", async () => {
      const { calls, local } = setup({ noView: true });
      for (const name of ["reload", "find", "devtools", "login"])
        await refused(
          local(`browser.${name}`, { ...tab, text: "a" }),
          /has no page yet/,
          name,
        );
      await local("browser.copyUrl", tab);
      await local("browser.url", url);
      expect(calls).toStrictEqual([["go", "tpage", "https://b.example/"]]);
    });

    it("内蔵ブラウザが無効なら、どれも断る", async () => {
      const { local } = setup({ off: true });
      for (const [name, args] of ALL)
        await refused(local(name, args), /built-in browser is off/, name);
    });
  });

  describe("リモートの Machine の Pane から", () => {
    it.each([{ off: false }, { off: true }])(
      "許されていなければ、どれにも届かない。Tab は無いときと同じ文で断り、内蔵ブラウザが無効か（%j）は教えない",
      async (opts) => {
        const { calls, remote } = setup(opts);
        for (const [name, args] of ALL)
          await refused(
            remote(name, args),
            "tab" in args
              ? /No tab has the id or the name "tpage"/
              : /allows dev-vm/,
            name,
          );
        // 自分の Terminal tab を指しても同じ
        await refused(
          remote("browser.reload", { tab: "wdev" }),
          /not a browser tab/,
        );
        expect(calls).toStrictEqual([]);
      },
    );

    it("許している間は届く。内蔵ブラウザが無効なら、その旨で断る", async () => {
      const { calls, remote } = setup({ granted: true });
      await remote("browser.reload", tab);
      expect(await remote("browser.new", {})).toStrictEqual({ id: "tcreated" });
      expect(calls).toStrictEqual([
        ["nav", "tpage", "reload"],
        ["new", GWS, false, { target: "dev-vm", ws: "wdev" }],
      ]);
      await refused(
        setup({ granted: true, off: true }).remote("browser.reload", tab),
        /built-in browser is off/,
      );
    });

    it("許している間でも、ほかの Machine の localhost は開けない（手元の PC の Pane は開ける）", async () => {
      const { calls, local, remote } = setup({ granted: true });
      const url = "http://other.localhost:3000/";
      await refused(remote("browser.new", { url }), /other\.localhost/);
      await refused(remote("browser.url", { ...tab, url }), /other\.localhost/);
      expect(calls).toStrictEqual([]);
      await local("browser.url", { ...tab, url });
      expect(calls).toStrictEqual([["go", "tpage", url]]);
    });

    it("許していても、操作のたびに聞く Pane があるうちは、URL を開く・人の画面を開く・情報を返す頼みを通さない", async () => {
      const { calls, local, remote } = setup({ granted: true, askEach: true });
      for (const [name, args] of [
        ["browser.new", { url: "https://c.example" }],
        ["browser.url", url],
        ["browser.external", tab],
        ["browser.devtools", tab],
        ["browser.login", tab],
        ["browser.copyUrl", tab],
        ["browser.find", { ...tab, text: "a" }],
        ["browser.bookmarks", {}],
      ] as const)
        await refused(remote(name, args), /ask the person every time/, name);
      expect(calls).toStrictEqual([]);
      // 手元の PC の Pane は通す。何も出さない・開かない操作も通す
      await local("browser.devtools", tab);
      await remote("browser.reload", tab);
      await remote("browser.bookmark", tab);
      expect(calls.map(([name]) => name)).toStrictEqual([
        "devtools",
        "nav",
        "bookmark",
      ]);
    });
  });
}

import { assert, describe, expect, it } from "vitest";

import {
  WindowCommandError,
  type WindowCaller,
} from "#desktop/features/commands/windowRun.ts";
import type { Machine } from "#desktop/features/sessions/machines.ts";
import { LOCAL } from "#desktop/features/sessions/native.ts";
import {
  browserKey,
  termKey,
  type GwsState,
} from "#desktop/features/workspaces/model.ts";
import type { Row } from "#desktop/features/workspaces/rows.ts";
import { checkUrl, createBrowserCommands } from "./browserCommands.ts";
import type { PasskeyLogin } from "./os.ts";
import type { BrowserTab } from "./tabs.ts";

const state: GwsState = {
  list: [
    {
      id: "gaaaaaaaaaa",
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

const rows: Row[] = [
  {
    gws: "gaaaaaaaaaa",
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
  },
] as unknown as Row[];

const machines: Machine[] = [{ target: "dev-vm", name: "dev" }];

const page: BrowserTab = {
  id: "tpage",
  target: LOCAL,
  workspace: "",
  url: "https://example.com/a",
  title: "Docs",
  history: { back: true, forward: false },
};
const fresh: BrowserTab = { ...page, id: "tnew", url: "", title: "" };

function setup(
  opts: {
    granted?: boolean;
    askEach?: boolean;
    browser?: boolean;
    noView?: boolean;
    login?: PasskeyLogin;
    tab?: Partial<BrowserTab>;
  } = {},
) {
  const calls: unknown[][] = [];
  const table = createBrowserCommands({
    sessions: { machines: () => machines, labelOf: (t) => t },
    gws: () => state,
    rows: () => rows,
    browser: opts.browser ?? true,
    browserTabs: {
      tabs: () => ({ tabs: [{ ...page, ...opts.tab }, fresh], views: {} }),
    },
    tabs: {
      closeContent: (ref) => calls.push(["close", ref]),
      setTabName: async (gid, key, name) => {
        calls.push(["rename", gid, key, name]);
      },
      newBrowserTab: (g, priv, origin) => {
        calls.push(["new", g.id, priv, origin]);
        return "tcreated";
      },
      newBrowserTabAt: async (g, url, priv, origin) => {
        calls.push(["newAt", g.id, url, priv, origin]);
        return "tcreated2";
      },
    },
    pages: {
      navPage: (id, a) => calls.push(["nav", id, a]),
      stopPage: (id) => calls.push(["stop", id]),
      hasPage: (t) => !opts.noView && t.id === "tpage",
      isOthers: (from, url) =>
        from !== LOCAL && url.includes("//other.localhost"),
      openOutside: async (t, u) => {
        calls.push(["external", t, u]);
      },
      goToChecked: async (id, url) => {
        calls.push(["go", id, url]);
      },
    },
    bookmarks: {
      bookmarkPageChecked: async (t) => {
        calls.push(["bookmark", t.id]);
      },
      readBookmarks: async () => [{ url: "https://a.example/", title: "A" }],
    },
    os: {
      findInTab: async (id, text) => {
        calls.push(["find", id, text]);
        return text === "yes";
      },
      openTabDevtools: async (id) => {
        calls.push(["devtools", id]);
      },
      startPasskeyLogin: async (id) => {
        calls.push(["login", id]);
        return opts.login ?? "opened";
      },
    },
    granted: () => opts.granted === true,
    anyAskEach: () => opts.askEach === true,
  });
  const run = (
    command: string,
    args: Record<string, unknown>,
    from = LOCAL,
    tab = "wlocal",
  ) =>
    table[command].run(args, {
      from,
      pane: "t1",
      tab,
      signal: new AbortController().signal,
    } satisfies WindowCaller);
  return { calls, run, table };
}

async function refusal(p: () => unknown): Promise<WindowCommandError> {
  try {
    await p();
  } catch (e) {
    assert(e instanceof WindowCommandError, String(e));
    return e;
  }
  expect.unreachable("not refused");
}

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

describe("kisui browser の受け持ち", () => {
  it("どれもリモートの Machine の Pane の頼みを受ける印（remote）が付いている", () => {
    const { table } = setup();
    expect(Object.keys(table).length).toBe(15);
    for (const c of Object.values(table)) expect(c.remote).toBe(true);
  });

  it("内蔵ブラウザが無効なら、どれも理由を出して断る", async () => {
    const { run, table } = setup({ browser: false });
    for (const name of Object.keys(table)) {
      const e = await refusal(() => run(name, { tab: "tpage", url: "x" }));
      expect(e.message, name).toMatch(/built-in browser is off/);
    }
  });

  it("内蔵ブラウザが無効でも、許していないリモートの Machine の Pane には、無効とは言わず、届かないときの文で断る", async () => {
    const { run } = setup({ browser: false });
    for (const [name, args] of [
      ["browser.new", {}],
      ["browser.bookmarks", {}],
      ["browser.reload", { tab: "tpage" }],
    ] as const) {
      const e = await refusal(() => run(name, args, "dev-vm", "wdev"));
      expect(e.message, name).not.toMatch(/built-in browser is off/);
    }
    // 許していない Pane が、自分の Terminal tab を指しても、有効か無効かは分からない（どちらも「Browser tab でない」）
    for (const browser of [true, false]) {
      const s = setup({ browser });
      const e = await refusal(() =>
        s.run("browser.reload", { tab: "wdev" }, "dev-vm", "wdev"),
      );
      expect(e.message, String(browser)).toMatch(/not a browser tab/);
    }
    const g = setup({ browser: false, granted: true });
    const e = await refusal(() =>
      g.run("browser.reload", { tab: "tpage" }, "dev-vm", "wdev"),
    );
    expect(e.message).toMatch(/built-in browser is off/);
  });

  it("手元の PC の Pane からは、Tab を id でも名前でも指して、キーと同じ操作を行う", async () => {
    const { run, calls } = setup();
    await run("browser.reload", { tab: "tpage" });
    await run("browser.back", { tab: "Docs" });
    await run("browser.close", { tab: "tpage" });
    await run("browser.rename", { tab: "tpage", name: "x" });
    expect(calls).toStrictEqual([
      ["nav", "tpage", "reload"],
      ["nav", "tpage", "back"],
      ["close", { kind: "browser", id: "tpage" }],
      ["rename", "gaaaaaaaaaa", browserKey("tpage"), "x"],
    ]);
  });

  it("Browser tab でない Tab は断る", async () => {
    const { run } = setup();
    const e = await refusal(() => run("browser.reload", { tab: "wlocal" }));
    expect(e.message).toMatch(/not a browser tab/);
  });

  it("今できない操作は、Dialog と同じ理由で断る", async () => {
    const { run, calls } = setup({ tab: { history: undefined } });
    await refusal(() => run("browser.back", { tab: "tpage" }));
    await refusal(() => run("browser.forward", { tab: "tpage" }));
    await refusal(() => run("browser.stop", { tab: "tpage" }));
    await refusal(() => run("browser.reload", { tab: "tnew" }));
    await refusal(() => run("browser.find", { tab: "tnew", text: "a" }));
    expect(calls).toStrictEqual([]);
  });

  it("まだページ（webview）が無い Tab への reload・find・devtools・login は、理由で断る", async () => {
    const { run, calls } = setup({ noView: true });
    for (const [name, args] of [
      ["browser.reload", { tab: "tpage" }],
      ["browser.find", { tab: "tpage", text: "a" }],
      ["browser.devtools", { tab: "tpage" }],
      ["browser.login", { tab: "tpage" }],
    ] as const) {
      const e = await refusal(() => run(name, args));
      expect(e.message, name).toMatch(/has no page yet/);
    }
    // 保存した URL に頼む操作は、ページが無くても行う
    await run("browser.copyUrl", { tab: "tpage" });
    await run("browser.url", { tab: "tpage", url: "https://b.example" });
    expect(calls).toStrictEqual([["go", "tpage", "https://b.example/"]]);
  });

  it("copy-url は URL を返す", async () => {
    const { run } = setup();
    expect(await run("browser.copyUrl", { tab: "tpage" })).toStrictEqual({
      id: "tpage",
      url: "https://example.com/a",
    });
  });

  it("find は見つかったかを返す", async () => {
    const { run } = setup();
    expect(
      await run("browser.find", { tab: "tpage", text: "yes" }),
    ).toStrictEqual({
      id: "tpage",
      found: true,
    });
    expect(
      await run("browser.find", { tab: "tpage", text: "no" }),
    ).toStrictEqual({
      id: "tpage",
      found: false,
    });
    await refusal(() => run("browser.find", { tab: "tpage", text: "" }));
  });

  it("url は http と https の URL だけを開く", async () => {
    const { run, calls } = setup();
    await run("browser.url", { tab: "tpage", url: "https://b.example" });
    await refusal(() =>
      run("browser.url", { tab: "tpage", url: "file:///etc/passwd" }),
    );
    expect(calls).toStrictEqual([["go", "tpage", "https://b.example/"]]);
  });

  it("new は頼んだ Pane の Workspace に足し、URL があれば URL で足す", async () => {
    const { run, calls } = setup();
    expect(await run("browser.new", { private: true })).toStrictEqual({
      id: "tcreated",
    });
    expect(
      await run("browser.new", { url: "https://c.example" }),
    ).toStrictEqual({
      id: "tcreated2",
    });
    await refusal(() => run("browser.new", { url: "gopher://x" }));
    await refusal(() => run("browser.new", {}, LOCAL, "wnone"));
    expect(calls).toStrictEqual([
      ["new", "gaaaaaaaaaa", true, { target: LOCAL, ws: "wlocal" }],
      [
        "newAt",
        "gaaaaaaaaaa",
        "https://c.example/",
        false,
        { target: LOCAL, ws: "wlocal" },
      ],
    ]);
  });

  it("external・devtools・login は人の画面を開く。login は native 側の断りを理由にする", async () => {
    const { run, calls } = setup();
    await run("browser.external", { tab: "tpage" });
    await run("browser.devtools", { tab: "tpage" });
    await run("browser.login", { tab: "tpage" });
    expect(calls).toStrictEqual([
      ["external", LOCAL, "https://example.com/a"],
      ["devtools", "tpage"],
      ["login", "tpage"],
    ]);
    const s = setup({ login: "not-allowed" });
    const e = await refusal(() => s.run("browser.login", { tab: "tpage" }));
    expect(e.message).toMatch(/example\.com/);
  });

  it("bookmark add と bookmark list", async () => {
    const { run, calls } = setup();
    await run("browser.bookmark", { tab: "tpage" });
    expect(calls).toStrictEqual([["bookmark", "tpage"]]);
    expect(await run("browser.bookmarks", {})).toStrictEqual({
      bookmarks: [{ url: "https://a.example/", title: "A" }],
    });
  });
});

describe("kisui browser の届く範囲", () => {
  const all: [string, Record<string, unknown>][] = [
    ["browser.new", {}],
    ["browser.url", { tab: "tpage", url: "https://b.example" }],
    ["browser.back", { tab: "tpage" }],
    ["browser.forward", { tab: "tpage" }],
    ["browser.reload", { tab: "tpage" }],
    ["browser.stop", { tab: "tpage" }],
    ["browser.close", { tab: "tpage" }],
    ["browser.rename", { tab: "tpage", name: "x" }],
    ["browser.external", { tab: "tpage" }],
    ["browser.copyUrl", { tab: "tpage" }],
    ["browser.bookmark", { tab: "tpage" }],
    ["browser.bookmarks", {}],
    ["browser.find", { tab: "tpage", text: "a" }],
    ["browser.devtools", { tab: "tpage" }],
    ["browser.login", { tab: "tpage" }],
  ];

  it("リモートの Machine の Pane は、許されていなければ、どれにも届かない（Tab は無いときと同じ文で断る）", async () => {
    const { run, calls } = setup();
    for (const [name, args] of all) {
      const e = await refusal(() => run(name, args, "dev-vm", "wdev"));
      expect(e.message, name).toMatch(
        name === "browser.new" || name === "browser.bookmarks"
          ? /allows dev-vm/
          : /No tab has the id or the name "tpage"/,
      );
    }
    expect(calls).toStrictEqual([]);
  });

  it("許している間でも、リモートの Machine の Pane は、ほかの Machine の localhost を開けない", async () => {
    const { run, calls } = setup({ granted: true });
    const url = "http://other.localhost:3000/";
    await refusal(() => run("browser.new", { url }, "dev-vm", "wdev"));
    await refusal(() =>
      run("browser.url", { tab: "tpage", url }, "dev-vm", "wdev"),
    );
    expect(calls).toStrictEqual([]);
    await run("browser.url", { tab: "tpage", url });
    expect(calls).toStrictEqual([["go", "tpage", url]]);
  });

  it("許している間は、リモートの Machine の Pane も届く", async () => {
    const { run, calls } = setup({ granted: true });
    await run("browser.reload", { tab: "tpage" }, "dev-vm", "wdev");
    expect(await run("browser.new", {}, "dev-vm", "wdev")).toStrictEqual({
      id: "tcreated",
    });
    expect(calls).toStrictEqual([
      ["nav", "tpage", "reload"],
      ["new", "gaaaaaaaaaa", false, { target: "dev-vm", ws: "wdev" }],
    ]);
  });

  it("許していても、操作のたびに聞く Pane があるうちは、URL を開く・人の画面を開く・情報を返す頼みを、リモートの Machine には通さない", async () => {
    const { run, calls } = setup({ granted: true, askEach: true });
    for (const [name, args] of [
      ["browser.new", { url: "https://c.example" }],
      ["browser.url", { tab: "tpage", url: "https://b.example" }],
      ["browser.external", { tab: "tpage" }],
      ["browser.devtools", { tab: "tpage" }],
      ["browser.login", { tab: "tpage" }],
      ["browser.copyUrl", { tab: "tpage" }],
      ["browser.find", { tab: "tpage", text: "a" }],
      ["browser.bookmarks", {}],
    ] as const) {
      const e = await refusal(() => run(name, args, "dev-vm", "wdev"));
      expect(e.message, name).toMatch(/ask the person every time/);
    }
    expect(calls).toStrictEqual([]);
    // 人が聞くと決めていても、手元の PC の Pane は通す。何も出さない・開かない操作も通す
    await run("browser.devtools", { tab: "tpage" });
    await run("browser.reload", { tab: "tpage" }, "dev-vm", "wdev");
    await run("browser.bookmark", { tab: "tpage" }, "dev-vm", "wdev");
    expect(calls).toStrictEqual([
      ["devtools", "tpage"],
      ["nav", "tpage", "reload"],
      ["bookmark", "tpage"],
    ]);
  });
});

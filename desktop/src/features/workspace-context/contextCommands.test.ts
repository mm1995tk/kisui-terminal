// `kisui workspace context`（#613）の受け持ち（contextCommands.ts）：どのワークスペースの Workspace context を読めるかと、出すもの。
// `kisui workspace context add`：検査・人に聞く・頼んだ Machine を付ける・もう登録してあるものは変えない。
import { assert, describe, expect, it } from "vitest";

import {
  createWindowRun,
  WindowCommandError,
  type WindowCaller,
} from "../commands/windowRun.ts";
import { T } from "../../i18n/index.ts";
import type { Machine } from "../sessions/machines.ts";
import { LOCAL } from "../sessions/native.ts";
import type { GwsState } from "../workspaces/model.ts";
import type { ContextAddAsk } from "./addPrompt.ts";
import {
  contextAddItem,
  contextInfo,
  contextInfos,
  createContextCommands,
  MAX_ASKING_PER_MACHINE,
  type ContextAddOutput,
  type ContextOutput,
} from "./contextCommands.ts";
import { GLOBAL, isShownName, type ContextItem } from "./items.ts";
import type { AddResult } from "./store.ts";

// shared に手元の PC と dev の Terminal tab、localonly に手元の PC の Terminal tab だけ、devonly に dev の Terminal tab だけ、
// empty は手元の PC の Terminal tab だけで、何も登録していない
const SHARED = "gaaaaaaaaaa";
const LOCAL_ONLY = "gbbbbbbbbbb";
const DEV_ONLY = "gcccccccccc";
const EMPTY = "gdddddddddd";
const state: GwsState = {
  list: [
    {
      id: SHARED,
      name: "shared",
      num: 1,
      tabs: [
        { kind: "term", target: LOCAL, ws: "wlocal", title: "" },
        { kind: "term", target: "dev-vm", ws: "wdev", title: "" },
        { kind: "browser", id: "tpage" },
      ],
    },
    {
      id: LOCAL_ONLY,
      name: "localonly",
      num: 2,
      tabs: [{ kind: "term", target: LOCAL, ws: "wlocal2", title: "" }],
    },
    {
      id: DEV_ONLY,
      name: "",
      num: 3,
      tabs: [{ kind: "term", target: "dev-vm", ws: "wdev2", title: "" }],
    },
    {
      id: EMPTY,
      name: "empty",
      num: 4,
      tabs: [{ kind: "term", target: LOCAL, ws: "wlocal3", title: "" }],
    },
  ],
};

const machines: Machine[] = [
  { target: "dev-vm", name: "dev" },
  { target: "build" },
];

const saved: Record<string, ContextItem[]> = {
  [SHARED]: [
    { kind: "url", url: "https://example.com/design", title: "設計" },
    { kind: "path", machine: "dev-vm", path: "~/src/app", title: "" },
    { kind: "path", machine: LOCAL, path: "/home/me/notes", title: "notes" },
  ],
  [DEV_ONLY]: [
    { kind: "path", machine: "gone-vm", path: "/srv/old", title: "" },
  ],
  [LOCAL_ONLY]: [
    { kind: "url", url: "https://example.com/private", title: "" },
  ],
};

function setup(
  opts: {
    fail?: boolean;
    /** 人の答え（無ければ答えず、待ったまま） */
    answer?: boolean;
    /** 足すときの native 側の答え（既定は added） */
    added?: AddResult | Error;
    /** 読んで返す項目（既定は saved） */
    items?: Record<string, ContextItem[]>;
    /** native 側が項目を直した答え（既定は、そのまま） */
    fix?: (item: ContextItem) => { item: ContextItem } | { error: string };
  } = {},
) {
  const read: string[] = [];
  const asked: ContextAddAsk[] = [];
  const cancelled: ContextAddAsk[] = [];
  const addedTo: { gid: string; item: ContextItem }[] = [];
  const table = createContextCommands({
    sessions: { machines: () => machines },
    gws: () => state,
    itemsOf: async (gid) => {
      read.push(gid);
      if (opts.fail) throw new Error("disk");
      return (opts.items ?? saved)[gid] ?? [];
    },
    fix: async (item) => opts.fix?.(item) ?? { item },
    addTo: async (gid, item) => {
      addedTo.push({ gid, item });
      const r = opts.added ?? { status: "added" };
      if (r instanceof Error) throw r;
      return r;
    },
    ask: (a) => {
      asked.push(a);
      let settle!: (ok: boolean) => void;
      const allowed = new Promise<boolean>((r) => (settle = r));
      if (opts.answer !== undefined) settle(opts.answer);
      return {
        allowed,
        cancel: () => {
          cancelled.push(a);
          settle(false);
        },
      };
    },
    machineLabel: (t) => (t === LOCAL ? "This computer" : `label of ${t}`),
    tabName: (c) => (c.tab === "wdev" ? "api server" : undefined),
  });
  const caller = (from: string, tab: string): WindowCaller => ({
    from,
    pane: "p1",
    tab,
    signal: new AbortController().signal,
  });
  const run = (from: string, tab: string, args: Record<string, unknown> = {}) =>
    table["workspace.context"].run(
      args,
      caller(from, tab),
    ) as Promise<ContextOutput>;
  const add = (
    from: string,
    tab: string,
    args: Record<string, unknown>,
    signal = new AbortController().signal,
  ) =>
    table["workspace.context.add"].run(args, {
      ...caller(from, tab),
      signal,
    }) as Promise<ContextAddOutput>;
  return { table, run, add, read, asked, cancelled, addedTo };
}

describe("workspace.context：読めるワークスペース", () => {
  it("手元の PC の Pane は、その Terminal tab が入っているワークスペースのものを読む", async () => {
    const { run } = setup();
    expect(await run(LOCAL, "wlocal")).toStrictEqual({
      workspace: { id: SHARED, name: "shared" },
      items: [
        { kind: "url", title: "設計", url: "https://example.com/design" },
        { kind: "path", title: "", machine: "dev", path: "~/src/app" },
        {
          kind: "path",
          title: "notes",
          machine: "local",
          path: "/home/me/notes",
        },
      ],
      omitted: 0,
    });
  });

  it("リモートの Machine の Pane も、その Terminal tab が入っているワークスペースのものを、許し無しで読む", async () => {
    const { table, run } = setup();
    const out = await run("dev-vm", "wdev");
    expect(out.workspace?.id).toBe(SHARED);
    expect(out.items.length).toBe(3);
    // リモートの Machine の頼みを受ける受け持ち（createWindowRun が断らない）
    const viaWindow = await createWindowRun([table]).run("dev-vm", {
      id: "1",
      pane: "p1",
      tab: "wdev",
      command: "workspace.context",
      args: {},
    });
    expect(viaWindow).toStrictEqual({ result: out });
  });

  it("何も登録していないワークスペースは、空の一覧", async () => {
    const { run } = setup();
    expect(await run(LOCAL, "wlocal3")).toStrictEqual({
      workspace: { id: EMPTY, name: "empty" },
      items: [],
      omitted: 0,
    });
  });

  it("今の Machine の一覧に無い Machine のパスは、ssh の行き先と unlisted の印で出す", async () => {
    const { run } = setup();
    expect(await run("dev-vm", "wdev2")).toStrictEqual({
      workspace: { id: DEV_ONLY, name: "ws3" },
      items: [
        {
          kind: "path",
          title: "",
          machine: "gone-vm",
          path: "/srv/old",
          unlisted: true,
        },
      ],
      omitted: 0,
    });
  });

  it("頼んだ Machine の Terminal tab が 1 つも入っていないワークスペースのものは読めない", async () => {
    const { run, read } = setup();
    // dev が、手元の PC の Terminal tab の id を名乗っても、dev の Terminal tab としては無い
    for (const tab of ["wlocal2", "wlocal", "nothing", ""])
      await expect(run("dev-vm", tab)).rejects.toThrow(WindowCommandError);
    // Terminal tab を 1 つも持たない Machine は、どれも読めない
    for (const tab of ["wlocal", "wdev", "wdev2"])
      await expect(run("build", tab)).rejects.toThrow(WindowCommandError);
    expect(read).toStrictEqual([]);
  });

  it("引数ではワークスペースを選べない", async () => {
    const { run, read } = setup();
    const out = await run("dev-vm", "wdev2", {
      workspace: LOCAL_ONLY,
      id: LOCAL_ONLY,
      tab: "wlocal2",
    });
    expect(out.workspace?.id).toBe(DEV_ONLY);
    expect(read).toStrictEqual([DEV_ONLY]);
  });

  it("足す頼みのほかに、書き込む頼み（変える・消す）は無い", () => {
    expect(Object.keys(setup().table).sort()).toStrictEqual([
      "global.context",
      "global.context.add",
      "workspace.context",
      "workspace.context.add",
    ]);
  });

  it("読めなければ、理由で断る", async () => {
    const { run } = setup({ fail: true });
    await expect(run(LOCAL, "wlocal")).rejects.toSatisfy((e: unknown) => {
      assert(e instanceof WindowCommandError);
      expect(e.message).toMatch(/disk/);
      return true;
    });
  });
});

describe("workspace.context：出すもの", () => {
  const name = (t: string) => (t === LOCAL ? "local" : t);
  const url = (u: string, title = ""): ContextItem => ({
    kind: "url",
    url: u,
    title,
  });
  const path = (p: string, title = "", machine = LOCAL): ContextItem => ({
    kind: "path",
    machine,
    path: p,
    title,
  });

  it("題・URL・パス・Machine の名前に、出してはいけない字を含む項目は出さない", () => {
    const bad: ContextItem[] = [
      url("https://example.com/", "a\u001b[2Jb"),
      url("https://example.com/", "moc.live\u202e"),
      url("https://example.com/\u2066x"),
      url("https://example.com/a\nb"),
      path("/tmp/a\u009bb"),
      path("/tmp/\u202egnp.exe"),
      path("/tmp/ok", "x\u007f"),
      path("/tmp/ok", "", "bad\u001bname"),
    ];
    for (const item of bad)
      expect(contextInfo(item, name), JSON.stringify(item)).toBeUndefined();
    expect(contextInfos(bad, name)).toStrictEqual({ items: [], omitted: 8 });
  });

  it("登録の決まりに合わない項目（手で書き換えたファイル）は出さない", () => {
    const bad: ContextItem[] = [
      url("file:///etc/passwd"),
      url("javascript:alert(1)"),
      url("https://user:pw@example.com/"),
      url(`https://example.com/${"a".repeat(5000)}`),
      url("https://example.com/", "t".repeat(300)),
      path("relative/dir"),
      path("~root/x"),
      path("/tmp/ok", "", ""),
    ];
    for (const item of bad)
      expect(contextInfo(item, name), JSON.stringify(item)).toBeUndefined();
  });

  it("ページから取った題には、その印を付けて出す（利用者が付けた題には付けない）", () => {
    expect(
      contextInfo(
        {
          kind: "url",
          url: "https://a.example/",
          title: "A",
          titleFrom: "page",
        },
        name,
      ),
    ).toStrictEqual({
      kind: "url",
      title: "A",
      titleFrom: "page",
      url: "https://a.example/",
    });
    expect(contextInfo(url("https://a.example/", "A"), name)).toStrictEqual({
      kind: "url",
      title: "A",
      url: "https://a.example/",
    });
  });

  it("メモ（#612）は、まだ出さず、出さなかった数に数える", () => {
    const out = contextInfos(
      [
        url("https://a.example/"),
        { kind: "memo", id: "m0123456789abcdef", title: "手順" },
      ],
      name,
    );
    expect(out).toStrictEqual({
      items: [{ kind: "url", title: "", url: "https://a.example/" }],
      omitted: 1,
    });
  });

  it("出せない項目だけを落とし、ほかは足した順に出して、落とした数を返す", () => {
    const out = contextInfos(
      [url("https://a.example/"), url("ftp://b.example/"), path("/c", "C")],
      name,
    );
    expect(out).toStrictEqual({
      items: [
        { kind: "url", title: "", url: "https://a.example/" },
        { kind: "path", title: "C", machine: "local", path: "/c" },
      ],
      omitted: 1,
    });
  });

  it("全体の大きさの上限を超える分は出さない（途中を抜かず、後ろを落とす）", () => {
    const big = url(`https://example.com/${"a".repeat(600)}`);
    const small = url("https://s.example/");
    const out = contextInfos([small, big, big, small], name, 1000);
    expect(out.items).toStrictEqual([
      { kind: "url", title: "", url: small.kind === "url" ? small.url : "" },
      { kind: "url", title: "", url: big.kind === "url" ? big.url : "" },
    ]);
    expect(out.omitted).toBe(2);
    expect(
      new TextEncoder().encode(JSON.stringify(out.items)).length <= 1000,
    ).toBeTruthy();
  });
});

const rejectsWith = async (p: Promise<unknown>, re: RegExp) =>
  expect(p).rejects.toSatisfy((e: unknown) => {
    assert(e instanceof WindowCommandError);
    expect(e.message).toMatch(re);
    return true;
  });

describe("workspace.context.add：検査", () => {
  it("URL は、入力欄から足すときと同じ検査に通らなければ、人に聞かずに断る", async () => {
    for (const value of [
      "ftp://example.com/",
      "javascript:alert(1)",
      "https://user:pw@example.com/",
      "https://example.com/\u0007",
      "https://example.com/\u202e",
      `https://example.com/${"a".repeat(5000)}`,
      "",
      "  ",
    ]) {
      const { add, asked, addedTo } = setup({ answer: true });
      await expect(
        add(LOCAL, "wlocal", { kind: "url", value }),
        value,
      ).rejects.toThrow(WindowCommandError);
      expect(asked.length, value).toBe(0);
      expect(addedTo.length, value).toBe(0);
    }
  });

  it("パスは、絶対パスか ~・~/… だけ。制御文字・文字の向きを変える字・長すぎるものは断る", async () => {
    for (const value of [
      "src/app",
      "./app",
      "~other/app",
      "/srv/a\u001b[2J",
      "/srv/\u2066a",
      `/${"a".repeat(5000)}`,
    ]) {
      const { add, asked } = setup({ answer: true });
      await expect(
        add("dev-vm", "wdev", { kind: "path", value }),
        value,
      ).rejects.toThrow(WindowCommandError);
      expect(asked.length, value).toBe(0);
    }
  });

  it("題も、制御文字・文字の向きを変える字・長すぎるものは断る", async () => {
    for (const title of ["a\u0007", "moc.live\u202e", "x".repeat(251)]) {
      const { add, asked } = setup({ answer: true });
      await expect(
        add(LOCAL, "wlocal", {
          kind: "url",
          value: "https://example.com/new",
          title,
        }),
      ).rejects.toThrow(WindowCommandError);
      expect(asked.length).toBe(0);
    }
  });

  it("引数の形が違えば断る（kind は url か path だけ。メモは足せない）", async () => {
    for (const args of [
      {},
      { kind: "memo", value: "x" },
      { kind: "url" },
      { kind: "url", value: 1 },
      { kind: "url", value: "https://example.com/", title: 1 },
    ]) {
      const { add, asked } = setup({ answer: true });
      await expect(add(LOCAL, "wlocal", args)).rejects.toThrow(
        WindowCommandError,
      );
      expect(asked.length).toBe(0);
    }
  });

  it("パスの Machine は、頼んだ Machine に決める（引数の machine は見ない）", () => {
    expect(
      contextAddItem(
        { kind: "path", value: "/srv/app", title: " app ", machine: LOCAL },
        "dev-vm",
      ),
    ).toStrictEqual({
      // 題は頼まれたまま（正しい形に直すのは native 側）
      item: {
        kind: "path",
        machine: "dev-vm",
        path: "/srv/app",
        title: " app ",
      },
    });
  });

  it("値は頼まれたまま（前後の空白も削らない。正しい形かを確かめ、直すのは native 側）", () => {
    expect(
      contextAddItem({ kind: "path", value: "/tmp/project " }, LOCAL),
    ).toStrictEqual({
      item: {
        kind: "path",
        machine: LOCAL,
        path: "/tmp/project ",
        title: "",
      },
    });
    expect(
      contextAddItem({ kind: "url", value: " https://example.com/ " }, LOCAL),
    ).toStrictEqual({
      item: { kind: "url", url: " https://example.com/ ", title: "" },
    });
    expect(
      "error" in contextAddItem({ kind: "url", value: "  " }, LOCAL),
    ).toBeTruthy();
  });

  it("native 側が直せないものは、人に聞かずに断る", async () => {
    const { add, asked, addedTo } = setup({
      answer: true,
      fix: () => ({ error: "not in the right form" }),
    });
    await rejectsWith(
      add(LOCAL, "wlocal", { kind: "url", value: "https://example.com/new" }),
      /not in the right form/,
    );
    expect(asked.length).toBe(0);
    expect(addedTo).toStrictEqual([]);
  });

  it("人に見せるのも、覚えるのも、native 側が直した項目", async () => {
    const fixed: ContextItem = {
      kind: "url",
      url: "https://example.com/new",
      title: "a b",
    };
    const { add, asked, addedTo } = setup({
      answer: true,
      fix: () => ({ item: fixed }),
    });
    const out = await add(LOCAL, "wlocal", {
      kind: "url",
      value: "https://EXAMPLE.com/new",
      title: " a  b ",
    });
    const shown = { kind: "url", title: "a b", url: "https://example.com/new" };
    expect(asked[0]?.item).toStrictEqual(shown);
    expect(addedTo).toStrictEqual([{ gid: SHARED, item: fixed }]);
    expect(out.item).toStrictEqual(shown);
  });
});

describe("workspace.context.add：人に聞く", () => {
  it("許さなければ、足さずに断る", async () => {
    const { add, asked, addedTo } = setup({ answer: false });
    await rejectsWith(
      add(LOCAL, "wlocal", { kind: "url", value: "https://example.com/new" }),
      /not allow|許されなかった/,
    );
    expect(asked.length).toBe(1);
    expect(addedTo).toStrictEqual([]);
  });

  it("頼んだ Machine・Terminal tab・ワークスペースと、足すものを全部見せ、許したら頼んだ Machine のパスとして足す", async () => {
    const { add, asked, addedTo } = setup({ answer: true });
    const out = await add("dev-vm", "wdev", {
      kind: "path",
      value: "/srv/api",
      title: "API",
    });
    expect(asked).toStrictEqual([
      {
        machine: "label of dev-vm",
        tab: "api server",
        workspace: "shared",
        item: { kind: "path", title: "API", machine: "dev", path: "/srv/api" },
      },
    ]);
    expect(addedTo).toStrictEqual([
      {
        gid: SHARED,
        item: {
          kind: "path",
          machine: "dev-vm",
          path: "/srv/api",
          title: "API",
        },
      },
    ]);
    expect(out).toStrictEqual({
      status: "added",
      workspace: { id: SHARED, name: "shared" },
      item: { kind: "path", title: "API", machine: "dev", path: "/srv/api" },
    });
  });

  it("名前に文字の向きを変える字や制御文字があれば、名前でなく id を見せる", async () => {
    const odd: GwsState = {
      list: [
        {
          id: SHARED,
          name: "evil\u202eeman",
          num: 1,
          tabs: [{ kind: "term", target: "dev-vm", ws: "wdev", title: "" }],
        },
      ],
    };
    const asked: ContextAddAsk[] = [];
    const table = createContextCommands({
      sessions: { machines: () => machines },
      gws: () => odd,
      itemsOf: async () => [],
      fix: async (item) => ({ item }),
      addTo: async () => ({ status: "added" }),
      ask: (a) => {
        asked.push(a);
        return { allowed: Promise.resolve(false), cancel: () => {} };
      },
      machineLabel: () => "dev\u001b[2J",
      tabName: () => "api\u2066",
    });
    await expect(
      table["workspace.context.add"].run(
        { kind: "url", value: "https://example.com/" },
        {
          from: "dev-vm",
          pane: "p1",
          tab: "wdev",
          signal: new AbortController().signal,
        },
      ) as Promise<unknown>,
    ).rejects.toThrow(WindowCommandError);
    expect(asked[0]?.machine).toBe("dev-vm");
    expect(asked[0]?.tab).toBe("wdev");
    expect(asked[0]?.workspace).toBe(SHARED);
  });

  it("名前の代わりの id にも出してはいけない字があれば、決まった文を出す", async () => {
    const asked: ContextAddAsk[] = [];
    const bad = "w\u202edev";
    const table = createContextCommands({
      sessions: { machines: () => machines },
      gws: () => ({
        list: [
          {
            id: SHARED,
            name: "shared",
            num: 1,
            tabs: [{ kind: "term", target: "dev-vm", ws: bad, title: "" }],
          },
        ],
      }),
      itemsOf: async () => [],
      fix: async (item) => ({ item }),
      addTo: async () => ({ status: "added" }),
      ask: (a) => {
        asked.push(a);
        return { allowed: Promise.resolve(false), cancel: () => {} };
      },
      machineLabel: (t) => t,
      tabName: () => undefined,
    });
    await expect(
      table["workspace.context.add"].run(
        { kind: "url", value: "https://example.com/" },
        {
          from: "dev-vm",
          pane: "p1",
          tab: bad,
          signal: new AbortController().signal,
        },
      ) as Promise<unknown>,
    ).rejects.toThrow(WindowCommandError);
    expect(asked.length).toBe(1);
    expect(isShownName(asked[0]!.tab)).toBeTruthy();
    expect(asked[0]!.tab).not.toBe(bad);
  });

  it("手元の PC の Pane のパスは local の Machine に付く。Tab の名前が分からなければ id を見せる", async () => {
    const { add, asked, addedTo } = setup({ answer: true });
    await add(LOCAL, "wlocal2", { kind: "path", value: "~/notes" });
    expect(asked[0]?.machine).toBe("This computer");
    expect(asked[0]?.tab).toBe("wlocal2");
    expect(asked[0]?.workspace).toBe("localonly");
    expect(addedTo[0]).toStrictEqual({
      gid: LOCAL_ONLY,
      item: { kind: "path", machine: LOCAL, path: "~/notes", title: "" },
    });
  });

  it("リモートの Machine の Pane の頼みも受ける（createWindowRun が断らない）が、必ず人に聞く", async () => {
    const { table, asked } = setup({ answer: true });
    const r = await createWindowRun([table]).run("dev-vm", {
      id: "1",
      pane: "p1",
      tab: "wdev2",
      command: "workspace.context.add",
      args: { kind: "url", value: "https://example.com/x" },
    });
    expect(r).toStrictEqual({
      result: {
        status: "added",
        workspace: { id: DEV_ONLY, name: "ws3" },
        item: { kind: "url", title: "", url: "https://example.com/x" },
      },
    });
    expect(asked.length).toBe(1);
  });

  it("serve が待つのをやめたら、聞くのをやめて足さない", async () => {
    const { add, asked, cancelled, addedTo } = setup();
    const abort = new AbortController();
    const p = add(
      LOCAL,
      "wlocal",
      { kind: "url", value: "https://example.com/new" },
      abort.signal,
    );
    await new Promise((r) => setTimeout(r, 0));
    expect(asked.length).toBe(1);
    abort.abort();
    await expect(p).rejects.toThrow(WindowCommandError);
    expect(cancelled.length).toBe(1);
    expect(addedTo).toStrictEqual([]);
  });

  it("同じ Machine から聞いている頼みが上限に達していれば、聞かずに断る。答えが出れば、また聞く", async () => {
    const { add, asked, cancelled } = setup();
    const aborts: AbortController[] = [];
    const pending: Promise<ContextAddOutput>[] = [];
    for (let i = 0; i < MAX_ASKING_PER_MACHINE; i++) {
      const abort = new AbortController();
      aborts.push(abort);
      const p = add(
        "dev-vm",
        "wdev2",
        { kind: "url", value: `https://example.com/${i}` },
        abort.signal,
      );
      p.catch(() => {});
      pending.push(p);
    }
    await new Promise((r) => setTimeout(r, 0));
    expect(asked.length).toBe(MAX_ASKING_PER_MACHINE);
    // 上限を超える頼みは、聞かずに断る
    await expect(
      add("dev-vm", "wdev2", { kind: "url", value: "https://example.com/x" }),
    ).rejects.toSatisfy(
      (e: unknown) =>
        e instanceof WindowCommandError &&
        e.message === T("contextCli.err.busy"),
    );
    expect(asked.length).toBe(MAX_ASKING_PER_MACHINE);
    // ほかの Machine の頼みは、数に入れない
    const other = new AbortController();
    const q = add(
      LOCAL,
      "wlocal",
      { kind: "url", value: "https://example.com/local" },
      other.signal,
    );
    q.catch(() => {});
    await new Promise((r) => setTimeout(r, 0));
    expect(asked.length).toBe(MAX_ASKING_PER_MACHINE + 1);
    // 1 つ答えが出れば（ここでは取り下げ）、また 1 つ聞ける
    aborts[0]!.abort();
    await expect(pending[0]!).rejects.toThrow(WindowCommandError);
    expect(cancelled.length).toBe(1);
    const again = add(
      "dev-vm",
      "wdev2",
      { kind: "url", value: "https://example.com/y" },
      new AbortController().signal,
    );
    again.catch(() => {});
    await new Promise((r) => setTimeout(r, 0));
    expect(asked.length).toBe(MAX_ASKING_PER_MACHINE + 2);
    for (const a of aborts) a.abort();
    other.abort();
  });

  it("読んでいる間に serve が待つのをやめていたら、聞かずに断る", async () => {
    const { add, asked, addedTo } = setup({ answer: true });
    const abort = new AbortController();
    const p = add(
      LOCAL,
      "wlocal",
      { kind: "url", value: "https://example.com/new" },
      abort.signal,
    );
    // itemsOf を待っている間に取り下げる
    abort.abort();
    await expect(p).rejects.toThrow(WindowCommandError);
    expect(asked.length).toBe(0);
    expect(addedTo).toStrictEqual([]);
  });

  it("聞いている間にワークスペースが閉じられたら、許しても足さない", async () => {
    let now: GwsState = state;
    const added: string[] = [];
    let answer!: (ok: boolean) => void;
    const table = createContextCommands({
      sessions: { machines: () => machines },
      gws: () => now,
      itemsOf: async () => [],
      fix: async (item) => ({ item }),
      addTo: async (gid) => {
        added.push(gid);
        return { status: "added" };
      },
      ask: () => ({
        allowed: new Promise<boolean>((r) => (answer = r)),
        cancel: () => {},
      }),
      machineLabel: (t) => t,
      tabName: () => undefined,
    });
    const p = table["workspace.context.add"].run(
      { kind: "url", value: "https://example.com/new" },
      {
        from: LOCAL,
        pane: "p1",
        tab: "wlocal2",
        signal: new AbortController().signal,
      },
    ) as Promise<unknown>;
    await new Promise((r) => setTimeout(r, 0));
    now = { list: state.list.filter((g) => g.id !== LOCAL_ONLY) };
    answer(true);
    await expect(p).rejects.toThrow(WindowCommandError);
    expect(added).toStrictEqual([]);
  });

  it("覚えられなければ、理由で断る", async () => {
    const { add } = setup({ answer: true, added: new Error("disk full") });
    await rejectsWith(
      add(LOCAL, "wlocal", { kind: "url", value: "https://example.com/new" }),
      /disk full/,
    );
  });
});

describe("workspace.context.add：足す先と、もう登録してあるもの", () => {
  it("もう登録してあれば、聞かず、上書きせず（題も）、had と答える", async () => {
    const { add, asked, addedTo } = setup({ answer: true });
    const out = await add(LOCAL, "wlocal", {
      kind: "url",
      value: "https://example.com/design",
      title: "別の題",
    });
    // 答えるのは、登録してあるもの（題は前のまま）
    expect(out.status).toBe("had");
    expect(out.item).toStrictEqual({
      kind: "url",
      title: "設計",
      url: "https://example.com/design",
    });
    expect(asked.length).toBe(0);
    expect(addedTo).toStrictEqual([]);
  });

  it("同じパスでも、別の Machine のものは別の項目", async () => {
    const { add, asked } = setup({ answer: true });
    // shared には dev-vm の ~/src/app がある。手元の PC の ~/src/app は別のもの
    const out = await add(LOCAL, "wlocal", {
      kind: "path",
      value: "~/src/app",
    });
    expect(out.status).toBe("added");
    expect(asked.length).toBe(1);
  });

  it("聞いている間に、ほかで足されていたら had と、覚えてある項目（題）を答える", async () => {
    const { add } = setup({
      answer: true,
      added: {
        status: "had",
        item: { kind: "url", url: "https://example.com/new", title: "先の題" },
      },
    });
    const out = await add(LOCAL, "wlocal", {
      kind: "url",
      value: "https://example.com/new",
      title: "あとの題",
    });
    expect(out.status).toBe("had");
    expect(out.item).toStrictEqual({
      kind: "url",
      title: "先の題",
      url: "https://example.com/new",
    });
  });

  it("頼んだ組の Terminal tab が入っているワークスペースが無ければ、聞かずに断る", async () => {
    const { add, asked } = setup({ answer: true });
    await expect(
      add("dev-vm", "wlocal", { kind: "url", value: "https://example.com/" }),
    ).rejects.toThrow(WindowCommandError);
    expect(asked.length).toBe(0);
  });

  it("ワークスペースを引数で選べない", async () => {
    const { add, addedTo } = setup({ answer: true });
    await add(LOCAL, "wlocal", {
      kind: "url",
      value: "https://example.com/new",
      workspace: DEV_ONLY,
    });
    expect(addedTo[0]?.gid).toBe(SHARED);
  });

  it("いっぱいなら、聞かずに断る", async () => {
    const full: ContextItem[] = Array.from({ length: 200 }, (_, i) => ({
      kind: "url",
      url: `https://example.com/${i}`,
      title: "",
    }));
    const { add, asked } = setup({ answer: true, items: { [SHARED]: full } });
    await expect(
      add(LOCAL, "wlocal", { kind: "url", value: "https://example.com/new" }),
    ).rejects.toThrow(WindowCommandError);
    expect(asked.length).toBe(0);
  });
});

describe("ソースに、文字の向きを変える文字そのものを書かない", () => {
  it("この機能のファイルは、その字をエスケープで書いている", async () => {
    const { readFile } = await import("node:fs/promises");
    for (const f of [
      "contextCommands.ts",
      "contextCommands.test.ts",
      "addPrompt.ts",
      "addPrompt.test.ts",
    ]) {
      const text = await readFile(new URL(f, import.meta.url), "utf8");
      // 制御文字（改行のほか）・書式の字（文字の向きを変える字・ゼロ幅の字）・行と段落の区切り
      expect(text.replaceAll("\n", ""), f).not.toMatch(
        /[\p{Cc}\p{Cf}\p{Zl}\p{Zp}]/u,
      );
    }
  });
});

describe("global.context：Global context", () => {
  const items: Record<string, ContextItem[]> = {
    ...saved,
    [GLOBAL]: [
      { kind: "url", url: "https://example.com/rules", title: "rules" },
    ],
  };
  const call = (
    s: ReturnType<typeof setup>,
    name: "global.context" | "global.context.add",
    from: string,
    tab: string,
    args: Record<string, unknown> = {},
  ) =>
    s.table[name].run(args, {
      from,
      pane: "p1",
      tab,
      signal: new AbortController().signal,
    }) as Promise<unknown>;

  it("どのワークスペースの、どの Machine の Pane からも、聞かずに同じものを読む", async () => {
    const s = setup({ items });
    for (const [from, tab] of [
      [LOCAL, "wlocal"],
      [LOCAL, "wlocal3"],
      ["dev-vm", "wdev2"],
    ] as const)
      expect(await call(s, "global.context", from, tab)).toStrictEqual({
        items: [
          { kind: "url", title: "rules", url: "https://example.com/rules" },
        ],
        omitted: 0,
      });
    expect(s.asked.length).toBe(0);
    // ワークスペースの項目には触れない
    expect(s.read).toStrictEqual([GLOBAL, GLOBAL, GLOBAL]);
  });

  it("どのワークスペースにも入っていない Terminal tab からは、読むのも足すのも断る", async () => {
    const s = setup({ items, answer: true });
    await rejectsWith(
      call(s, "global.context", "build", "wlocal"),
      /Global context/,
    );
    await rejectsWith(
      call(s, "global.context.add", "build", "wlocal", {
        kind: "url",
        value: "https://example.com/new",
      }),
      /Global context/,
    );
    expect(s.read).toStrictEqual([]);
    expect(s.asked.length).toBe(0);
    expect(s.addedTo).toStrictEqual([]);
  });

  it("足すのは毎回人に聞き、許したら Global context に足す（聞くときに、足す先のワークスペースは無い）", async () => {
    const s = setup({ items, answer: true });
    const args = { kind: "path", value: "/srv/samples" };
    const item = {
      kind: "path",
      title: "",
      machine: "dev",
      path: "/srv/samples",
    };
    for (let i = 0; i < 2; i++)
      expect(
        await call(s, "global.context.add", "dev-vm", "wdev", args),
      ).toStrictEqual({ status: "added", item });
    const ask = {
      machine: "label of dev-vm",
      tab: "api server",
      workspace: undefined,
      item,
    };
    expect(s.asked).toStrictEqual([ask, ask]);
    expect(s.addedTo.map((x) => x.gid)).toStrictEqual([GLOBAL, GLOBAL]);
  });

  it("許さなければ足さない。もうあるものは、聞かずにそう答える", async () => {
    const s = setup({ items, answer: false });
    await rejectsWith(
      call(s, "global.context.add", LOCAL, "wlocal", {
        kind: "url",
        value: "https://example.com/new",
      }),
      /not allow|許されなかった/,
    );
    expect(s.addedTo).toStrictEqual([]);
    expect(
      await call(s, "global.context.add", LOCAL, "wlocal", {
        kind: "url",
        value: "https://example.com/rules",
      }),
    ).toStrictEqual({
      status: "had",
      item: { kind: "url", title: "rules", url: "https://example.com/rules" },
    });
    expect(s.asked.length).toBe(1);
  });

  it("答えを待てる数は、Workspace context に足す頼みと合わせて数える", async () => {
    const s = setup({ items });
    for (let i = 0; i < MAX_ASKING_PER_MACHINE; i++) {
      const args = { kind: "url", value: `https://example.com/${i}` };
      void (
        i === 0
          ? s.add(LOCAL, "wlocal", args)
          : call(s, "global.context.add", LOCAL, "wlocal", args)
      ).catch(() => undefined);
    }
    await new Promise((r) => setTimeout(r, 0));
    expect(s.asked.length).toBe(MAX_ASKING_PER_MACHINE);
    await expect(
      call(s, "global.context.add", LOCAL, "wlocal", {
        kind: "url",
        value: "https://example.com/more",
      }),
    ).rejects.toThrow(WindowCommandError);
    expect(s.asked.length).toBe(MAX_ASKING_PER_MACHINE);
  });
});

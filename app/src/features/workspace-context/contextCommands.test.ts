// `kisui workspace context`（#613）の受け持ち（contextCommands.ts）：どのワークスペースの Workspace context を読めるかと、出すもの。
import assert from "node:assert/strict";
import { describe, it } from "node:test";

import {
  createWindowRun,
  WindowCommandError,
  type WindowCaller,
} from "../commands/windowRun.ts";
import type { Machine } from "../sessions/machines.ts";
import { LOCAL } from "../sessions/shell.ts";
import type { GwsState } from "../workspaces/model.ts";
import {
  contextInfo,
  contextInfos,
  createContextCommands,
  hasUnsafeChar,
  type ContextOutput,
} from "./contextCommands.ts";
import type { ContextItem } from "./items.ts";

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

function setup(opts: { fail?: boolean } = {}) {
  const read: string[] = [];
  const table = createContextCommands({
    sessions: { machines: () => machines },
    gws: () => state,
    itemsOf: async (gid) => {
      read.push(gid);
      if (opts.fail) throw new Error("disk");
      return saved[gid] ?? [];
    },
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
  return { table, run, read };
}

describe("workspace.context：読めるワークスペース", () => {
  it("手元の PC の Pane は、その Terminal tab が入っているワークスペースのものを読む", async () => {
    const { run } = setup();
    assert.deepEqual(await run(LOCAL, "wlocal"), {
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
    assert.equal(out.workspace.id, SHARED);
    assert.equal(out.items.length, 3);
    // リモートの Machine の頼みを受ける受け持ち（createWindowRun が断らない）
    const viaWindow = await createWindowRun([table]).run("dev-vm", {
      id: "1",
      pane: "p1",
      tab: "wdev",
      command: "workspace.context",
      args: {},
    });
    assert.deepEqual(viaWindow, { result: out });
  });

  it("何も登録していないワークスペースは、空の一覧", async () => {
    const { run } = setup();
    assert.deepEqual(await run(LOCAL, "wlocal3"), {
      workspace: { id: EMPTY, name: "empty" },
      items: [],
      omitted: 0,
    });
  });

  it("今の Machine の一覧に無い Machine のパスは、ssh の行き先と unlisted の印で出す", async () => {
    const { run } = setup();
    assert.deepEqual(await run("dev-vm", "wdev2"), {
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
      await assert.rejects(run("dev-vm", tab), WindowCommandError);
    // Terminal tab を 1 つも持たない Machine は、どれも読めない
    for (const tab of ["wlocal", "wdev", "wdev2"])
      await assert.rejects(run("build", tab), WindowCommandError);
    assert.deepEqual(read, []);
  });

  it("引数ではワークスペースを選べない", async () => {
    const { run, read } = setup();
    const out = await run("dev-vm", "wdev2", {
      workspace: LOCAL_ONLY,
      id: LOCAL_ONLY,
      tab: "wlocal2",
    });
    assert.equal(out.workspace.id, DEV_ONLY);
    assert.deepEqual(read, [DEV_ONLY]);
  });

  it("書き込む頼みは無い", () => {
    assert.deepEqual(Object.keys(setup().table), ["workspace.context"]);
  });

  it("読めなければ、理由で断る", async () => {
    const { run } = setup({ fail: true });
    await assert.rejects(run(LOCAL, "wlocal"), (e: unknown) => {
      assert.ok(e instanceof WindowCommandError);
      assert.match(e.message, /disk/);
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

  it("制御文字と、文字の向きを変える文字を見分ける", () => {
    for (const c of [
      "\u0000",
      "\u0007",
      "\t",
      "\n",
      "\r",
      "\u001b",
      "\u007f",
      "\u0080",
      "\u009b",
      "\u009f",
      "\u202a",
      "\u202e",
      "\u2066",
      "\u2069",
    ])
      assert.equal(hasUnsafeChar(`a${c}b`), true, JSON.stringify(c));
    for (const s of ["", "abc", "日本語 の題", " ", " ", "⁪"])
      assert.equal(hasUnsafeChar(s), false, JSON.stringify(s));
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
      assert.equal(contextInfo(item, name), undefined, JSON.stringify(item));
    assert.deepEqual(contextInfos(bad, name), { items: [], omitted: 8 });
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
      assert.equal(contextInfo(item, name), undefined, JSON.stringify(item));
  });

  it("メモ（#612）は、まだ出さず、出さなかった数に数える", () => {
    const out = contextInfos(
      [
        url("https://a.example/"),
        { kind: "memo", id: "m0123456789abcdef", title: "手順" },
      ],
      name,
    );
    assert.deepEqual(out, {
      items: [{ kind: "url", title: "", url: "https://a.example/" }],
      omitted: 1,
    });
  });

  it("出せない項目だけを落とし、ほかは足した順に出して、落とした数を返す", () => {
    const out = contextInfos(
      [url("https://a.example/"), url("ftp://b.example/"), path("/c", "C")],
      name,
    );
    assert.deepEqual(out, {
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
    assert.deepEqual(out.items, [
      { kind: "url", title: "", url: small.kind === "url" ? small.url : "" },
      { kind: "url", title: "", url: big.kind === "url" ? big.url : "" },
    ]);
    assert.equal(out.omitted, 2);
    assert.ok(
      new TextEncoder().encode(JSON.stringify(out.items)).length <= 1000,
    );
  });
});

describe("ソースに、文字の向きを変える文字そのものを書かない", () => {
  it("この機能のファイルは、その字をエスケープで書いている", async () => {
    const { readFile } = await import("node:fs/promises");
    for (const f of ["contextCommands.ts", "contextCommands.test.ts"]) {
      const text = await readFile(new URL(f, import.meta.url), "utf8");
      assert.equal(hasUnsafeChar(text.replaceAll("\n", "")), false, f);
    }
  });
});

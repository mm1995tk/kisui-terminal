// Workspace context（#607）の持ち物（store.ts）の、読むのと書き換えるのが重なったときの動き。
import assert from "node:assert/strict";
import { registerHooks } from "node:module";
import { describe, it } from "node:test";

import type { ContextItem } from "./items.ts";
import type { Looking, WorkspaceContextOs } from "./store.ts";

// node では solid-js がサーバー用（反応しない作り）に解決されるので、ブラウザー用に向け直す
registerHooks({
  resolve: (specifier, context, nextResolve) =>
    nextResolve(
      specifier === "solid-js" ? "solid-js/dist/solid.js" : specifier,
      context,
    ),
});
const { createWorkspaceContext } = await import("./store.ts");

const GID = "g0123456789";
const url = (u: string): ContextItem => ({ kind: "url", url: u, title: "" });
const A = url("https://a.example/");
const B = url("https://b.example/");
const C = url("https://c.example/");

/** 覚える先の偽物。load は、呼んだときの中身を、release を呼ぶまで返さない（遅い読み取り）。 */
function slowOs(initial: ContextItem[]) {
  const saved: Record<string, ContextItem[]> = { [GID]: initial };
  const waiting: (() => void)[] = [];
  let slow = false;
  const os: WorkspaceContextOs = {
    load: () => {
      const snapshot = structuredClone(saved);
      if (!slow) return Promise.resolve(snapshot);
      return new Promise((resolve) => waiting.push(() => resolve(snapshot)));
    },
    save: async (workspace, items) => {
      if (items.length > 0) saved[workspace] = [...items];
      else delete saved[workspace];
    },
    memo: async () => ({ kind: "text", text: "" }),
  };
  return {
    os,
    saved,
    setSlow: (v: boolean) => (slow = v),
    release: () => waiting.splice(0).forEach((f) => f()),
  };
}

const settle = () => new Promise<void>((r) => setTimeout(r, 0));

function start(
  os: WorkspaceContextOs,
  more: {
    looking?: () => Looking | undefined;
    said?: string[];
    ran?: [string, string[]][];
    /** 別の Window で開く（#617）：できるか、開いた URL、知らせた問題 */
    window?: { can: boolean; opened: string[]; problems?: string[] };
  } = {},
) {
  return createWorkspaceContext({
    os,
    current: () => ({ id: GID, name: "w", machine: "@local" }),
    machines: () => [],
    machineOf: (t) =>
      t === "dev"
        ? {
            label: "Dev box",
            connected: true,
            canOpenDir: true,
            canOpenPane: true,
          }
        : undefined,
    openUrl: async (_gid, url) => void more.window?.opened.push(url),
    openUrlInWindow: async (_gid, url) => void more.window?.opened.push(url),
    canOpenInWindow: () => more.window?.can ?? true,
    openDir: async () => {},
    shownTerminal: () => undefined,
    openDirInPane: async () => {},
    runLocal: async (gid, argv) => void more.ran?.push([gid, argv]),
    looking: more.looking ?? (() => undefined),
    showToast: (text) => void more.said?.push(`toast ${text}`),
    copyToClipboard: async () => {},
    setFocusError: (p) => void more.window?.problems?.push(p?.error ?? ""),
    cannot: (_title, error) => void more.said?.push(`cannot ${error}`),
    focusTerminal: () => {},
  });
}

describe("Workspace context の持ち物", () => {
  it("w：URL を別の Window の Browser tab で開く。内蔵ブラウザが無効なら開かず、一覧にも出さない（#617）", async () => {
    const window = {
      can: true,
      opened: [] as string[],
      problems: [] as string[],
    };
    const ctx = start(slowOs([A]).os, { window });
    ctx.openDialog();
    await settle();
    assert.equal(ctx.cannotDo(A, "window"), null);
    ctx.open(A, "window");
    await settle();
    assert.deepEqual(window.opened, ["https://a.example/"]);

    window.can = false;
    assert.notEqual(ctx.cannotDo(A, "window"), null);
    ctx.openDialog();
    ctx.open(A, "window");
    await settle();
    assert.equal(window.opened.length, 1);
  });

  it("手で書き換えた、http・https でない URL は、Enter・o・w のどれでも開かない（#617）", async () => {
    const bad: ContextItem = {
      kind: "url",
      url: "file:///etc/passwd",
      title: "",
    };
    const window = {
      can: true,
      opened: [] as string[],
      problems: [] as string[],
    };
    const ctx = start(slowOs([bad]).os, { window });
    ctx.openDialog();
    await settle();
    for (const how of ["open", "external", "window"] as const) {
      ctx.openDialog();
      ctx.open(bad, how);
      await settle();
    }
    assert.deepEqual(window.opened, []);
    assert.equal(window.problems.length, 3);
  });

  it("読んでいる間に消したものは、あとから届いた古い読み取りで戻らない", async () => {
    const fake = slowOs([A, B]);
    const ctx = start(fake.os);
    ctx.openDialog();
    await settle();
    assert.deepEqual(ctx.items(), [A, B]);

    // 開き直すと、前の一覧を出したまま読み直す。その返事が届く前に A を消す
    ctx.closeDialog();
    fake.setSlow(true);
    ctx.openDialog();
    assert.equal(await ctx.remove(A), undefined);
    assert.deepEqual(ctx.items(), [B]);
    fake.release();
    await settle();
    assert.deepEqual(ctx.items(), [B]);

    // 続けて足しても、消した A は覚え直されない
    assert.equal(await ctx.add(C), undefined);
    assert.deepEqual(fake.saved[GID], [B, C]);
  });

  it("書き換えていなければ、読み直したものを出す", async () => {
    const fake = slowOs([A]);
    const ctx = start(fake.os);
    ctx.openDialog();
    await settle();
    ctx.closeDialog();
    fake.saved[GID] = [A, B];
    ctx.openDialog();
    await settle();
    assert.deepEqual(ctx.items(), [A, B]);
  });

  it("消すのが断られたものは、重ねて行った次の書き換えでも消えない", async () => {
    const saved: Record<string, ContextItem[]> = { [GID]: [A, B, C] };
    // 1 回目の save は、finish を呼ぶまで待ってから断る。2 回目からは覚える
    let failFirst: (() => void) | undefined;
    let calls = 0;
    const ctx = start({
      load: async () => structuredClone(saved),
      memo: async () => ({ kind: "text", text: "" }),
      save: (workspace, items) => {
        if (calls++ === 0)
          return new Promise((_, reject) => {
            failFirst = () => reject(new Error("disk full"));
          });
        saved[workspace] = [...items];
        return Promise.resolve();
      },
    });
    ctx.openDialog();
    await settle();

    const first = ctx.remove(A);
    const second = ctx.remove(B);
    await settle();
    failFirst?.();
    assert.match((await first) ?? "", /disk full/);
    assert.equal(await second, undefined);
    assert.deepEqual(saved[GID], [A, C]);
    assert.deepEqual(ctx.items(), [A, C]);
  });

  it("replace は、同じ場所で置き換えて覚える。ほかの項目と同じものになるなら、覚えずに理由を返す", async () => {
    const fake = slowOs([A, B, C]);
    const ctx = start(fake.os);
    ctx.openDialog();
    await settle();
    const B2 = { ...url("https://b2.example/"), title: "B2" };
    assert.equal(await ctx.replace(B, B2), undefined);
    assert.deepEqual(fake.saved[GID], [A, B2, C]);
    assert.deepEqual(ctx.items(), [A, B2, C]);
    assert.notEqual(await ctx.replace(A, C), undefined);
    assert.deepEqual(fake.saved[GID], [A, B2, C]);
  });

  it("editMemo は、題を変えたときだけ覚え、覚える間に Dialog が閉じたら書き始めない", async () => {
    const M: ContextItem = {
      kind: "memo",
      id: "m0123456789abcdef",
      title: "てじゅん",
    };
    const saved: Record<string, ContextItem[]> = { [GID]: [A, M] };
    let saves = 0;
    let gate: (() => void) | undefined;
    const opened: string[] = [];
    const ctx = start({
      load: async () => structuredClone(saved),
      save: async (gid, items) => {
        saves++;
        if (gate === undefined)
          await new Promise<void>((r) => {
            gate = r;
          });
        saved[gid] = [...items];
      },
      memo: async (id) => {
        opened.push(id);
        return { kind: "run", argv: ["/bin/vi"] };
      },
    });
    ctx.openDialog();
    await settle();
    // 題を変えなければ、覚えずに書き始める
    assert.equal(await ctx.editMemo(M, " てじゅん "), undefined);
    assert.equal(saves, 0);
    assert.deepEqual(opened, [M.id]);
    // 覚える間に Dialog を閉じて開き直すと、題は覚えるが、書き始めない
    ctx.openDialog();
    await settle();
    const p = ctx.editMemo(M, "手順");
    await settle();
    ctx.closeDialog();
    ctx.openDialog();
    gate?.();
    assert.equal(await p, undefined);
    assert.deepEqual(saved[GID], [A, { ...M, title: "手順" }]);
    assert.deepEqual(opened, [M.id]);

    // 覚える間に題の入力欄を閉じたなら、題は覚えるが、書き始めない
    assert.equal(await ctx.editMemo(M, "手順 2", () => false), undefined);
    assert.deepEqual(saved[GID], [A, { ...M, title: "手順 2" }]);
    assert.deepEqual(opened, [M.id]);
    // 書き始めるコマンドを殻に聞く間に入力欄を閉じたなら、答えを捨てる
    let asked = false;
    assert.equal(
      await ctx.editMemo(M, "手順 2", () => {
        // 覚え終えたときは出たまま、殻の答えが届いたときには閉じている
        const r = !asked;
        asked = true;
        return r;
      }),
      undefined,
    );
    assert.deepEqual(opened, [M.id, M.id]);
    assert.equal(ctx.dialog() !== null, true);
    // 入力欄を開いたときの題（てじゅん）に戻すと、今覚えている題（手順）と違うので、覚える
    await settle();
    assert.equal(await ctx.editMemo(M, "てじゅん"), undefined);
    assert.deepEqual(saved[GID], [A, M]);
    assert.deepEqual(opened, [M.id, M.id, M.id]);
  });

  it("editMemo は、ほかのメモを開く答えを待つ間は、書き始めたことにしない", async () => {
    const M: ContextItem = {
      kind: "memo",
      id: "m0123456789abcdef",
      title: "",
    };
    const N: ContextItem = { ...M, id: "mfedcba9876543210" };
    let answer: ((v: unknown) => void) | undefined;
    const asked: string[] = [];
    const ctx = start({
      load: async () => ({ [GID]: [M, N] }),
      save: async () => {},
      memo: (id, mode) => {
        asked.push(`${id} ${mode}`);
        return new Promise((r) => {
          answer = r;
        });
      },
    });
    ctx.openDialog();
    await settle();
    const preview = ctx.openMemo(M, "preview");
    await settle();
    const why = await ctx.editMemo(N, "", () => true);
    assert.equal(typeof why, "string");
    assert.deepEqual(asked, [`${M.id} preview`]);
    answer?.({ kind: "text", text: "x" });
    assert.equal((await preview).kind, "text");
  });

  it("itemsOf は、Dialog を開いていなくても、ファイルから読み直したそのワークスペースの項目を返す", async () => {
    const fake = slowOs([A]);
    const ctx = start(fake.os);
    assert.deepEqual(await ctx.itemsOf(GID), [A]);
    assert.deepEqual(await ctx.itemsOf("gzzzzzzzzzz"), []);
    // ファイルが変わっていれば、前に読んだものではなく、今のものを返す
    fake.saved[GID] = [A, B];
    assert.deepEqual(await ctx.itemsOf(GID), [A, B]);
  });

  it("itemsOf は、書き換えの途中なら、済むのを待ってから読む", async () => {
    const saved: Record<string, ContextItem[]> = { [GID]: [A, B] };
    let finish: (() => void) | undefined;
    const ctx = start({
      load: async () => structuredClone(saved),
      memo: async () => ({ kind: "text", text: "" }),
      save: (workspace, items) =>
        new Promise((resolve) => {
          finish = () => {
            saved[workspace] = [...items];
            resolve();
          };
        }),
    });
    ctx.openDialog();
    await settle();
    const removing = ctx.remove(A);
    const reading = ctx.itemsOf(GID);
    await settle();
    finish?.();
    assert.equal(await removing, undefined);
    assert.deepEqual(await reading, [B]);
  });

  it("itemsOf は、読めなければ断る（前に読んだものでは答えない）", async () => {
    let fail = false;
    const ctx = start({
      load: async () => {
        if (fail) throw new Error("disk");
        return { [GID]: [A] };
      },
      save: async () => {},
      memo: async () => ({ kind: "text", text: "" }),
    });
    assert.deepEqual(await ctx.itemsOf(GID), [A]);
    fail = true;
    await assert.rejects(ctx.itemsOf(GID), /disk/);
  });

  it("addTo（`kisui workspace context add`）は、Dialog を開いていなくても足し、もう登録してあるものは題も書き換えない", async () => {
    const fake = slowOs([{ ...A, title: "前の題" }]);
    const ctx = start(fake.os);
    assert.deepEqual(await ctx.addTo(GID, B), { status: "added" });
    assert.deepEqual(await ctx.addTo(GID, { ...A, title: "新しい題" }), {
      status: "had",
      item: { ...A, title: "前の題" },
    });
    assert.deepEqual(fake.saved[GID], [{ ...A, title: "前の題" }, B]);
    // 別のワークスペースにも足せる
    assert.deepEqual(await ctx.addTo("g9999999999", C), { status: "added" });
    assert.deepEqual(fake.saved["g9999999999"], [C]);
  });
});

describe("今見ているものを、入力せずに足す（リーダーの R。#610）", () => {
  const page = (u: string, title: string, incognito = false): Looking => ({
    kind: "page",
    url: u,
    title,
    incognito,
  });

  it("Browser tab のページの URL と題を足し、登録した URL をそのまま知らせる", async () => {
    const fake = slowOs([A]);
    const said: string[] = [];
    const ctx = start(fake.os, {
      looking: () => page("https://docs.example/x", "Docs"),
      said,
    });
    await ctx.addCurrent();
    assert.deepEqual(fake.saved[GID], [
      A,
      { kind: "url", url: "https://docs.example/x", title: "Docs" },
    ]);
    assert.deepEqual(said, [
      "toast Added to the Workspace context: https://docs.example/x",
    ]);
  });

  it("ペインの作業ディレクトリを、そのタブのマシンと一緒に足し、マシンとパスを知らせる", async () => {
    const fake = slowOs([]);
    const said: string[] = [];
    const ctx = start(fake.os, {
      looking: () => ({
        kind: "pane",
        machine: "dev",
        cwd: async () => "/srv/app",
      }),
      said,
    });
    await ctx.addCurrent();
    assert.deepEqual(fake.saved[GID], [
      { kind: "path", machine: "dev", path: "/srv/app", title: "" },
    ]);
    assert.deepEqual(said, [
      "toast Added to the Workspace context: Dev box: /srv/app",
    ]);
  });

  it("検査に通らない値（http・https でない URL・シークレットのタブ・絶対パスでない答え）は登録せず、理由を伝える", async () => {
    for (const looking of [
      () => page("file:///etc/passwd", "x"),
      () => page("https://secret.example/", "x", true),
      (): Looking => ({ kind: "pane", machine: "dev", cwd: async () => "~" }),
      (): Looking => ({
        kind: "pane",
        machine: "dev",
        cwd: async () => "/srv/\u001b[31m",
      }),
    ]) {
      const fake = slowOs([A]);
      const said: string[] = [];
      await start(fake.os, { looking, said }).addCurrent();
      assert.deepEqual(fake.saved[GID], [A]);
      assert.equal(said.length, 1);
      assert.match(said[0]!, /^cannot /);
    }
  });

  it("作業ディレクトリを聞けなければ（古い kisui serve・つながっていない）、登録せずに理由を伝える", async () => {
    const fake = slowOs([A]);
    const said: string[] = [];
    await start(fake.os, {
      looking: () => ({
        kind: "pane",
        machine: "dev",
        cwd: () => Promise.reject(new Error("too old")),
      }),
      said,
    }).addCurrent();
    assert.deepEqual(fake.saved[GID], [A]);
    assert.deepEqual(said, [
      "cannot Could not read the folder of the pane: too old",
    ]);
  });

  it("見ているものが無ければ（Database tab・タブが無い）、登録せずに伝える", async () => {
    const fake = slowOs([A]);
    const said: string[] = [];
    await start(fake.os, { said }).addCurrent();
    assert.deepEqual(fake.saved[GID], [A]);
    assert.match(said[0] ?? "", /^cannot /);
  });

  it("もう登録してあるものは書き換えない（付けてある題を、ページの題で上書きしない）", async () => {
    const titled: ContextItem = {
      kind: "url",
      url: "https://a.example/",
      title: "My title",
    };
    const fake = slowOs([titled]);
    const said: string[] = [];
    await start(fake.os, {
      looking: () => page("https://a.example/", "Page title"),
      said,
    }).addCurrent();
    assert.deepEqual(fake.saved[GID], [titled]);
    assert.deepEqual(said, [
      "toast Already in the Workspace context: https://a.example/",
    ]);
  });
});

describe("Workspace context のメモ（#612）", () => {
  it("メモを足すと覚え、手元のマシンのペインで $EDITOR を動かす（一覧は閉じる）", async () => {
    const fake = slowOs([A]);
    const asked: [string, string][] = [];
    fake.os.memo = async (id, mode) => {
      asked.push([id, mode]);
      return { kind: "run", argv: ["/bin/sh", "-c", 'vi "$@"', "sh", "/m.md"] };
    };
    const ran: [string, string[]][] = [];
    const ctx = start(fake.os, { ran });
    ctx.openDialog();
    await settle();
    assert.equal(await ctx.addMemo("  手順  "), undefined);
    const memo = fake.saved[GID][1];
    assert.equal(memo.kind, "memo");
    assert.match(memo.kind === "memo" ? memo.id : "", /^m[0-9a-f]{16}$/);
    assert.equal(memo.title, "手順");
    assert.deepEqual(asked, [[memo.kind === "memo" ? memo.id : "", "edit"]]);
    assert.deepEqual(ran, [[GID, ["/bin/sh", "-c", 'vi "$@"', "sh", "/m.md"]]]);
    assert.equal(ctx.dialog(), null);
  });

  it("メモを覚える間に Dialog を閉じて開き直したら、書き始めない（メモは残る）", async () => {
    const fake = slowOs([A]);
    let saveDone: (() => void) | undefined;
    const save = fake.os.save;
    fake.os.save = (workspace, items) =>
      new Promise((resolve) => {
        saveDone = () => resolve(save(workspace, items));
      });
    let asked = 0;
    fake.os.memo = async () => {
      asked++;
      return { kind: "run", argv: ["/bin/sh"] };
    };
    const ran: [string, string[]][] = [];
    const ctx = start(fake.os, { ran });
    ctx.openDialog();
    await settle();
    const adding = ctx.addMemo("手順");
    await settle();
    ctx.closeDialog();
    ctx.openDialog();
    await settle();
    saveDone?.();
    assert.equal(await adding, undefined);
    assert.equal(fake.saved[GID][1]?.title, "手順");
    assert.equal(asked, 0);
    assert.deepEqual(ran, []);
    assert.notEqual(ctx.dialog(), null);
  });

  it("プレビューのコマンドが無ければ、中身を整えて返し、一覧は閉じない", async () => {
    const memo: ContextItem = {
      kind: "memo",
      id: "m0123456789abcdef",
      title: "",
    };
    const fake = slowOs([memo]);
    fake.os.memo = async () => ({
      kind: "text",
      text: "# a\r\n\u001b[31mb<script>‮\n",
    });
    const ran: [string, string[]][] = [];
    const ctx = start(fake.os, { ran });
    ctx.openDialog();
    await settle();
    assert.deepEqual(await ctx.openMemo(memo, "preview"), {
      kind: "text",
      item: memo,
      text: "# a\n[31mb<script>\n",
      truncated: false,
    });
    assert.deepEqual(ran, []);
    assert.notEqual(ctx.dialog(), null);
  });

  it("殻が断ったとき・形の違う答えのときは、理由を返し、ペインを作らない", async () => {
    const memo: ContextItem = {
      kind: "memo",
      id: "m0123456789abcdef",
      title: "",
    };
    const fake = slowOs([memo]);
    const ran: [string, string[]][] = [];
    const ctx = start(fake.os, { ran });
    ctx.openDialog();
    await settle();
    fake.os.memo = async () => {
      throw new Error("is a symbolic link");
    };
    const r = await ctx.openMemo(memo, "edit");
    assert.equal(r.kind, "error");
    assert.match(r.kind === "error" ? r.error : "", /symbolic link/);
    for (const bad of [
      { kind: "run", argv: ["sh", "-c", "x"] },
      { kind: "run", argv: [] },
      { kind: "run", argv: ["/bin/sh", 1] },
      { kind: "other" },
      null,
    ]) {
      fake.os.memo = async () => bad;
      assert.equal((await ctx.openMemo(memo, "edit")).kind, "error");
    }
    assert.deepEqual(ran, []);
  });
});

describe("Workspace context のメモの二度押し（#612）", () => {
  it("殻の答えを待つ間に重ねて開いても、タブは 1 つだけ", async () => {
    const memo: ContextItem = {
      kind: "memo",
      id: "m0123456789abcdef",
      title: "",
    };
    const fake = slowOs([memo]);
    let answer: (() => void) | undefined;
    let asked = 0;
    fake.os.memo = () => {
      asked++;
      return new Promise((resolve) => {
        answer = () => resolve({ kind: "run", argv: ["/bin/sh"] });
      });
    };
    const ran: [string, string[]][] = [];
    const ctx = start(fake.os, { ran });
    ctx.openDialog();
    await settle();
    const first = ctx.openMemo(memo, "preview");
    assert.deepEqual(await ctx.openMemo(memo, "edit"), { kind: "busy" });
    answer?.();
    await first;
    assert.equal(asked, 1);
    assert.deepEqual(ran, [[GID, ["/bin/sh"]]]);
  });

  it("殻の答えを待つ間に Dialog を閉じて開き直したら、答えは捨てる", async () => {
    const memo: ContextItem = {
      kind: "memo",
      id: "m0123456789abcdef",
      title: "",
    };
    const fake = slowOs([memo]);
    let answer: (() => void) | undefined;
    fake.os.memo = () =>
      new Promise((resolve) => {
        answer = () => resolve({ kind: "run", argv: ["/bin/sh"] });
      });
    const ran: [string, string[]][] = [];
    const ctx = start(fake.os, { ran });
    ctx.openDialog();
    await settle();
    const first = ctx.openMemo(memo, "edit");
    ctx.closeDialog();
    ctx.openDialog();
    await settle();
    answer?.();
    assert.deepEqual(await first, { kind: "done" });
    assert.deepEqual(ran, []);
    assert.notEqual(ctx.dialog(), null);
  });
});

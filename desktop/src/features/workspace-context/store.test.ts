// Workspace context（#607）の持ち物（store.ts）の、読むのと書き換えるのが重なったときの動き。
import { assert, describe, expect, it } from "vitest";

import { GLOBAL, type ContextItem } from "./items.ts";
import type { Looking, WorkspaceContextOs } from "./store.ts";

const { createWorkspaceContext } = await import("./store.ts");

const GID = "g0123456789";
const url = (u: string): ContextItem => ({ kind: "url", url: u, title: "" });
const A = url("https://a.example/");
const B = url("https://b.example/");
const C = url("https://c.example/");

/**
 * native 側が項目を直すことの偽物：題の前後の空白を削って間の空白を 1 つにし、http・https でない URL と、制御文字のある題・パスは断る
 * （本物の決まりは、native 側の context_rule.rs）。
 */
const fakeFix = async (item: ContextItem): Promise<unknown> => {
  const control = /[\u0000-\u001f]/;
  const title = item.title.trim().replace(/ +/g, " ");
  if (control.test(title)) return { field: "title", problem: "chars" };
  if (item.kind === "url" && !/^https?:\/\//.test(item.url))
    return { field: "url", problem: "url" };
  if (item.kind === "path" && control.test(item.path))
    return { field: "path", problem: "chars" };
  return { item: { ...item, title } };
};

/** 覚える先の偽物。load は、呼んだときの中身を、release を呼ぶまで返さない（遅い読み取り）。 */
function slowOs(initial: ContextItem[]) {
  const saved: Record<string, ContextItem[]> = { [GID]: initial };
  const waiting: (() => void)[] = [];
  let slow = false;
  const os: WorkspaceContextOs = {
    load: () => {
      const snapshot = structuredClone(saved);
      const loaded = { workspaces: snapshot };
      if (!slow) return Promise.resolve(loaded);
      return new Promise((resolve) => waiting.push(() => resolve(loaded)));
    },
    save: async (workspace, items) => {
      if (items.length > 0) saved[workspace] = [...items];
      else delete saved[workspace];
    },
    fix: fakeFix,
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
    ran?: [string, string[], boolean][];
    /** 別の Window で開く（#617）：できるか、開いた URL、知らせた問題 */
    /** problems は、右下の知らせ（開けなかった理由・native 側が覚えたファイルを片付けたこと） */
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
    runLocal: async (gid, argv, closeOnExit) =>
      void more.ran?.push([gid, argv, closeOnExit]),
    looking: more.looking ?? (() => undefined),
    showToast: (text) => void more.said?.push(`toast ${text}`),
    copyToClipboard: async () => {},
    setFocusError: (p) => void more.window?.problems?.push(p?.error ?? ""),
    cannot: (_title, error) => void more.said?.push(`cannot ${error}`),
    focusTerminal: () => {},
  });
}

describe("Workspace context の持ち物", () => {
  it("itemsNow：最初に聞かれたときに読み始め、読めなくても、聞かれるたびには読み直さない（App に渡す）", async () => {
    const ctx = start(slowOs([A]).os);
    expect(ctx.itemsNow(GID)).toStrictEqual([]);
    await settle();
    expect(ctx.itemsNow(GID)).toStrictEqual([A]);

    let loads = 0;
    const broken = start({
      ...slowOs([A]).os,
      load: () => {
        loads++;
        return Promise.reject(new Error("broken"));
      },
    });
    broken.itemsNow(GID);
    await settle();
    expect(broken.itemsNow(GID)).toStrictEqual([]);
    expect(loads).toBe(1);
  });

  it("w：URL を別の Window の Browser tab で開く。内蔵ブラウザが無効なら開かず、一覧にも出さない（#617）", async () => {
    const window = {
      can: true,
      opened: [] as string[],
      problems: [] as string[],
    };
    const ctx = start(slowOs([A]).os, { window });
    ctx.openDialog();
    await settle();
    expect(ctx.cannotDo(A, "window")).toBeNull();
    ctx.open(A, "window");
    await settle();
    expect(window.opened).toStrictEqual(["https://a.example/"]);

    window.can = false;
    expect(ctx.cannotDo(A, "window")).not.toBeNull();
    ctx.openDialog();
    ctx.open(A, "window");
    await settle();
    expect(window.opened.length).toBe(1);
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
    expect(window.opened).toStrictEqual([]);
    expect(window.problems.length).toBe(3);
  });

  it("読んでいる間に消したものは、あとから届いた古い読み取りで戻らない", async () => {
    const fake = slowOs([A, B]);
    const ctx = start(fake.os);
    ctx.openDialog();
    await settle();
    expect(ctx.items()).toStrictEqual([A, B]);

    // 開き直すと、前の一覧を出したまま読み直す。その返事が届く前に A を消す
    ctx.closeDialog();
    fake.setSlow(true);
    ctx.openDialog();
    expect(await ctx.remove(A)).toBeUndefined();
    expect(ctx.items()).toStrictEqual([B]);
    fake.release();
    await settle();
    expect(ctx.items()).toStrictEqual([B]);

    // 続けて足しても、消した A は覚え直されない
    expect(await ctx.add(C)).toStrictEqual({ item: C });
    expect(fake.saved[GID]).toStrictEqual([B, C]);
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
    expect(ctx.items()).toStrictEqual([A, B]);
  });

  it("消すのが断られたものは、重ねて行った次の書き換えでも消えない", async () => {
    const saved: Record<string, ContextItem[]> = { [GID]: [A, B, C] };
    // 1 回目の save は、finish を呼ぶまで待ってから断る。2 回目からは覚える
    let failFirst: (() => void) | undefined;
    let calls = 0;
    const ctx = start({
      load: async () => ({ workspaces: structuredClone(saved) }),
      fix: fakeFix,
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
    expect((await first) ?? "").toMatch(/disk full/);
    expect(await second).toBeUndefined();
    expect(saved[GID]).toStrictEqual([A, C]);
    expect(ctx.items()).toStrictEqual([A, C]);
  });

  it("replace は、同じ場所で置き換えて覚える。ほかの項目と同じものになるなら、覚えずに理由を返す", async () => {
    const fake = slowOs([A, B, C]);
    const ctx = start(fake.os);
    ctx.openDialog();
    await settle();
    const B2 = { ...url("https://b2.example/"), title: "B2" };
    expect(await ctx.replace(B, B2)).toStrictEqual({ item: B2 });
    expect(fake.saved[GID]).toStrictEqual([A, B2, C]);
    expect(ctx.items()).toStrictEqual([A, B2, C]);
    expect("error" in ((await ctx.replace(A, C)) ?? {})).toBeTruthy();
    expect(fake.saved[GID]).toStrictEqual([A, B2, C]);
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
      load: async () => ({ workspaces: structuredClone(saved) }),
      fix: fakeFix,
      save: async (gid, items) => {
        saves++;
        if (gate === undefined)
          await new Promise<void>((r) => {
            gate = r;
          });
        saved[gid] = [...items];
      },
      memo: async (_workspace, id) => {
        opened.push(id);
        return { kind: "run", argv: ["/bin/vi"], closeOnExit: true };
      },
    });
    ctx.openDialog();
    await settle();
    // 題を変えなければ、覚えずに書き始める
    expect(await ctx.editMemo(M, " てじゅん ")).toBeUndefined();
    expect(saves).toBe(0);
    expect(opened).toStrictEqual([M.id]);
    // 覚える間に Dialog を閉じて開き直すと、題は覚えるが、書き始めない
    ctx.openDialog();
    await settle();
    const p = ctx.editMemo(M, "手順");
    await settle();
    ctx.closeDialog();
    ctx.openDialog();
    gate?.();
    expect(await p).toBeUndefined();
    expect(saved[GID]).toStrictEqual([A, { ...M, title: "手順" }]);
    expect(opened).toStrictEqual([M.id]);

    // 入力欄を開いたときの題（てじゅん）に戻すと、今覚えている題（手順）と違うので、覚える
    await settle();
    expect(await ctx.editMemo(M, "てじゅん")).toBeUndefined();
    expect(saved[GID]).toStrictEqual([A, M]);
    expect(opened).toStrictEqual([M.id, M.id]);
  });

  it("editMemo は、native 側が題を直す答えを待つ間に Dialog が閉じたら、覚えも書き始めもしない", async () => {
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
      load: async () => ({ workspaces: structuredClone(saved) }),
      fix: async (item) => {
        await new Promise<void>((r) => {
          gate = r;
        });
        return fakeFix(item);
      },
      save: async (gid, items) => {
        saves++;
        saved[gid] = [...items];
      },
      memo: async (_workspace, id) => {
        opened.push(id);
        return { kind: "run", argv: ["/bin/vi"], closeOnExit: true };
      },
    });
    ctx.openDialog();
    await settle();
    // 題を変えていなくても、待つ間に開き直した Dialog を閉じて書き始めない
    const p = ctx.editMemo(M, "てじゅん");
    await settle();
    ctx.closeDialog();
    ctx.openDialog();
    gate?.();
    expect(await p).toBeUndefined();
    expect(opened).toStrictEqual([]);
    expect(ctx.dialog()).toBeTruthy();
    // 題を変えていても、覚えない
    await settle();
    const q = ctx.editMemo(M, "手順");
    await settle();
    ctx.closeDialog();
    ctx.openDialog();
    gate?.();
    expect(await q).toBeUndefined();
    expect(saves).toBe(0);
    expect(opened).toStrictEqual([]);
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
      load: async () => ({ workspaces: { [GID]: [M, N] } }),
      fix: fakeFix,
      save: async () => {},
      memo: (_workspace, id, mode) => {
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
    const why = await ctx.editMemo(N, "");
    expect(typeof why).toBe("string");
    expect(asked).toStrictEqual([`${M.id} preview`]);
    answer?.({ kind: "text", text: "x" });
    expect((await preview).kind).toBe("text");
  });

  it("itemsOf は、Dialog を開いていなくても、ファイルから読み直したそのワークスペースの項目を返す", async () => {
    const fake = slowOs([A]);
    const ctx = start(fake.os);
    expect(await ctx.itemsOf(GID)).toStrictEqual([A]);
    expect(await ctx.itemsOf("gzzzzzzzzzz")).toStrictEqual([]);
    // ファイルが変わっていれば、前に読んだものではなく、今のものを返す
    fake.saved[GID] = [A, B];
    expect(await ctx.itemsOf(GID)).toStrictEqual([A, B]);
  });

  it("itemsOf は、書き換えの途中なら、済むのを待ってから読む", async () => {
    const saved: Record<string, ContextItem[]> = { [GID]: [A, B] };
    let finish: (() => void) | undefined;
    const ctx = start({
      load: async () => ({ workspaces: structuredClone(saved) }),
      fix: fakeFix,
      memo: async () => ({ kind: "text", text: "" }),
      save: (workspace, items) =>
        new Promise((resolve) => {
          finish = () => {
            saved[workspace] = [...items];
            resolve(undefined);
          };
        }),
    });
    ctx.openDialog();
    await settle();
    const removing = ctx.remove(A);
    const reading = ctx.itemsOf(GID);
    await settle();
    finish?.();
    expect(await removing).toBeUndefined();
    expect(await reading).toStrictEqual([B]);
  });

  it("itemsOf は、読めなければ断る（前に読んだものでは答えない）", async () => {
    let fail = false;
    const ctx = start({
      load: async () => {
        if (fail) throw new Error("disk");
        return { workspaces: { [GID]: [A] } };
      },
      fix: fakeFix,
      save: async () => {},
      memo: async () => ({ kind: "text", text: "" }),
    });
    expect(await ctx.itemsOf(GID)).toStrictEqual([A]);
    fail = true;
    await expect(ctx.itemsOf(GID)).rejects.toThrow(/disk/);
  });

  it("addTo（`kisui workspace context add`）は、Dialog を開いていなくても足し、もう登録してあるものは題も書き換えない", async () => {
    const fake = slowOs([{ ...A, title: "前の題" }]);
    const ctx = start(fake.os);
    expect(await ctx.addTo(GID, B)).toStrictEqual({ status: "added" });
    expect(await ctx.addTo(GID, { ...A, title: "新しい題" })).toStrictEqual({
      status: "had",
      item: { ...A, title: "前の題" },
    });
    expect(fake.saved[GID]).toStrictEqual([{ ...A, title: "前の題" }, B]);
    // 別のワークスペースにも足せる
    expect(await ctx.addTo("g9999999999", C)).toStrictEqual({
      status: "added",
    });
    expect(fake.saved["g9999999999"]).toStrictEqual([C]);
  });
});

describe("足す・直す項目は、native 側に正しい形に直してもらってから覚える", () => {
  it("add と replace は、直した項目を覚え、それを返す", async () => {
    const fake = slowOs([A]);
    const ctx = start(fake.os);
    ctx.openDialog();
    await settle();
    const fixed = { ...B, title: "a b" };
    expect(await ctx.add({ ...B, title: "  a  b " })).toStrictEqual({
      item: fixed,
    });
    expect(fake.saved[GID]).toStrictEqual([A, fixed]);
    const again = { ...B, title: "c" };
    expect(await ctx.replace(fixed, { ...B, title: " c " })).toStrictEqual({
      item: again,
    });
    expect(fake.saved[GID]).toStrictEqual([A, again]);
  });

  it("直せないもの・native 側が答えられないとき・形の違う答えは、覚えずに理由を返す", async () => {
    const fake = slowOs([A]);
    const ctx = start(fake.os);
    ctx.openDialog();
    await settle();
    const bad = await ctx.add(url("javascript:alert(1)"));
    expect(bad && "error" in bad).toBeTruthy();
    const control = await ctx.replace(A, { ...A, title: "a\u0007b" });
    expect(control && "error" in control).toBeTruthy();
    fake.os.fix = async () => {
      throw new Error("no shell");
    };
    const down = await ctx.add(B);
    assert(down && "error" in down);
    expect(down.error).toMatch(/no shell/);
    for (const answer of [null, {}, { item: { kind: "x" } }, { item: 1 }]) {
      fake.os.fix = async () => answer;
      const odd = await ctx.add(B);
      expect(odd && "error" in odd, JSON.stringify(answer)).toBeTruthy();
    }
    // native 側が直したと答えたものが、ここの決まりに合わなければ、覚えない
    fake.os.fix = async () => ({ item: url("https://b.example/a b") });
    const disagree = await ctx.add(B);
    expect(disagree && "error" in disagree).toBeTruthy();
    expect(fake.saved[GID]).toStrictEqual([A]);
  });

  it("今見ているページの題が直せなければ、題を外して足す", async () => {
    const fake = slowOs([]);
    const said: string[] = [];
    await start(fake.os, {
      looking: () => ({
        kind: "page",
        url: "https://docs.example/x",
        title: "a\u0007b",
        incognito: false,
      }),
      said,
    }).addCurrent();
    expect(fake.saved[GID]).toStrictEqual([url("https://docs.example/x")]);
    expect(said.length).toBe(1);
    expect(said[0]!).toMatch(/^toast /);
  });
});

describe("native 側が覚えたファイルを片付けたことを知らせる", () => {
  const tidied = (pending: boolean, more: object = {}) => ({
    workspaces: { [GID]: [A] },
    fixed: 1,
    dropped: 2,
    untitled: 1,
    pending,
    ...more,
  });
  const osOf = (load: () => unknown, save: () => unknown = () => undefined) =>
    ({
      load: async () => load(),
      save: async () => save(),
      fix: fakeFix,
      memo: async () => ({ kind: "text", text: "" }),
    }) satisfies WorkspaceContextOs;

  it("外したものがあれば、数と控えのファイルを知らせる。直しただけなら知らせない", async () => {
    let answer: unknown = { workspaces: { [GID]: [A] }, fixed: 3 };
    const window = { can: true, opened: [], problems: [] as string[] };
    const ctx = start(
      osOf(() => answer),
      { window },
    );
    ctx.openDialog();
    await settle();
    expect(window.problems).toStrictEqual([]);
    answer = tidied(false, { droppedFile: "/cfg/dropped.json" });
    ctx.closeDialog();
    ctx.openDialog();
    await settle();
    expect(window.problems.length).toBe(1);
    expect(window.problems[0]!).toMatch(/2/);
    expect(window.problems[0]!).toMatch(/\/cfg\/dropped\.json/);
    expect(ctx.items()).toStrictEqual([A]);
  });

  it("片付けたものをまだ書けていない間は、読むたびには知らせない（1 回だけ）", async () => {
    let answer: unknown = tidied(true);
    const window = { can: true, opened: [], problems: [] as string[] };
    const ctx = start(
      osOf(() => answer),
      { window },
    );
    for (let i = 0; i < 3; i++) {
      ctx.openDialog();
      await settle();
      ctx.closeDialog();
    }
    expect(window.problems.length).toBe(1);
    // 書けたら、控えのファイルと一緒に知らせる
    answer = tidied(false, { droppedFile: "/cfg/dropped.json" });
    ctx.openDialog();
    await settle();
    expect(window.problems.length).toBe(2);
    expect(window.problems[0]).not.toBe(window.problems[1]);
  });

  it("覚えるときに native 側が片付けたものも知らせる", async () => {
    const window = { can: true, opened: [], problems: [] as string[] };
    const ctx = start(
      osOf(
        () => ({ workspaces: { [GID]: [A] } }),
        () => ({ fixed: 0, dropped: 1, untitled: 0, droppedFile: "/d.json" }),
      ),
      { window },
    );
    ctx.openDialog();
    await settle();
    expect(await ctx.add(B)).toStrictEqual({ item: B });
    expect(window.problems.length).toBe(1);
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
    expect(fake.saved[GID]).toStrictEqual([
      A,
      {
        kind: "url",
        url: "https://docs.example/x",
        title: "Docs",
        titleFrom: "page",
      },
    ]);
    expect(said).toStrictEqual([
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
    expect(fake.saved[GID]).toStrictEqual([
      { kind: "path", machine: "dev", path: "/srv/app", title: "" },
    ]);
    expect(said).toStrictEqual([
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
      expect(fake.saved[GID]).toStrictEqual([A]);
      expect(said.length).toBe(1);
      expect(said[0]!).toMatch(/^cannot /);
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
    expect(fake.saved[GID]).toStrictEqual([A]);
    expect(said).toStrictEqual([
      "cannot Could not read the folder of the pane: too old",
    ]);
  });

  it("見ているものが無ければ（Database tab・タブが無い）、登録せずに伝える", async () => {
    const fake = slowOs([A]);
    const said: string[] = [];
    await start(fake.os, { said }).addCurrent();
    expect(fake.saved[GID]).toStrictEqual([A]);
    expect(said[0] ?? "").toMatch(/^cannot /);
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
    expect(fake.saved[GID]).toStrictEqual([titled]);
    expect(said).toStrictEqual([
      "toast Already in the Workspace context: https://a.example/",
    ]);
  });
});

describe("Workspace context のメモ（#612）", () => {
  it("メモを足すと覚え、手元のマシンのペインで $EDITOR を動かす（一覧は閉じる）", async () => {
    const fake = slowOs([A]);
    const asked: [string, string][] = [];
    fake.os.memo = async (_workspace, id, mode) => {
      asked.push([id, mode]);
      return {
        kind: "run",
        argv: ["/bin/sh", "-c", 'vi "$@"', "sh", "/m.md"],
        closeOnExit: true,
      };
    };
    const ran: [string, string[], boolean][] = [];
    const ctx = start(fake.os, { ran });
    ctx.openDialog();
    await settle();
    expect(await ctx.addMemo("  手順  ")).toBeUndefined();
    const memo = fake.saved[GID][1];
    expect(memo.kind).toBe("memo");
    expect(memo.kind === "memo" ? memo.id : "").toMatch(/^m[0-9a-f]{16}$/);
    expect(memo.title).toBe("手順");
    expect(asked).toStrictEqual([
      [memo.kind === "memo" ? memo.id : "", "edit"],
    ]);
    // 書くエディタのタブは、閉じたら消えて元のタブへ戻る
    expect(ran).toStrictEqual([
      [GID, ["/bin/sh", "-c", 'vi "$@"', "sh", "/m.md"], true],
    ]);
    expect(ctx.dialog()).toBeNull();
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
      return { kind: "run", argv: ["/bin/sh"], closeOnExit: true };
    };
    const ran: [string, string[], boolean][] = [];
    const ctx = start(fake.os, { ran });
    ctx.openDialog();
    await settle();
    const adding = ctx.addMemo("手順");
    await settle();
    ctx.closeDialog();
    ctx.openDialog();
    await settle();
    saveDone?.();
    expect(await adding).toBeUndefined();
    expect(fake.saved[GID][1]?.title).toBe("手順");
    expect(asked).toBe(0);
    expect(ran).toStrictEqual([]);
    expect(ctx.dialog()).not.toBeNull();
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
    const ran: [string, string[], boolean][] = [];
    const ctx = start(fake.os, { ran });
    ctx.openDialog();
    await settle();
    expect(await ctx.openMemo(memo, "preview")).toStrictEqual({
      kind: "text",
      item: memo,
      text: "# a\n[31mb<script>\n",
      truncated: false,
    });
    expect(ran).toStrictEqual([]);
    expect(ctx.dialog()).not.toBeNull();
  });

  it("native 側が断ったとき・形の違う答えのときは、理由を返し、ペインを作らない", async () => {
    const memo: ContextItem = {
      kind: "memo",
      id: "m0123456789abcdef",
      title: "",
    };
    const fake = slowOs([memo]);
    const ran: [string, string[], boolean][] = [];
    const ctx = start(fake.os, { ran });
    ctx.openDialog();
    await settle();
    fake.os.memo = async () => {
      throw new Error("is a symbolic link");
    };
    const r = await ctx.openMemo(memo, "edit");
    expect(r.kind).toBe("error");
    expect(r.kind === "error" ? r.error : "").toMatch(/symbolic link/);
    for (const bad of [
      { kind: "run", argv: ["sh", "-c", "x"] },
      { kind: "run", argv: [] },
      { kind: "run", argv: ["/bin/sh", 1] },
      { kind: "other" },
      null,
    ]) {
      fake.os.memo = async () => bad;
      expect((await ctx.openMemo(memo, "edit")).kind).toBe("error");
    }
    expect(ran).toStrictEqual([]);
  });
});

describe("Workspace context のメモの二度押し（#612）", () => {
  it("native 側の答えを待つ間に重ねて開いても、タブは 1 つだけ", async () => {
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
        answer = () =>
          resolve({ kind: "run", argv: ["/bin/sh"], closeOnExit: false });
      });
    };
    const ran: [string, string[], boolean][] = [];
    const ctx = start(fake.os, { ran });
    ctx.openDialog();
    await settle();
    const first = ctx.openMemo(memo, "preview");
    expect(await ctx.openMemo(memo, "edit")).toStrictEqual({ kind: "busy" });
    answer?.();
    await first;
    expect(asked).toBe(1);
    // プレビューのタブは、出力を読めるように残す
    expect(ran).toStrictEqual([[GID, ["/bin/sh"], false]]);
  });

  it("native 側が closeOnExit を付けたプレビュー（shj --preview）は、閉じたら元のタブへ戻る", async () => {
    const memo: ContextItem = {
      kind: "memo",
      id: "m0123456789abcdef",
      title: "",
    };
    const fake = slowOs([memo]);
    fake.os.memo = async () => ({
      kind: "run",
      argv: ["/bin/sh", "-c", "shj --preview"],
      closeOnExit: true,
    });
    const ran: [string, string[], boolean][] = [];
    const ctx = start(fake.os, { ran });
    ctx.openDialog();
    await settle();
    expect(await ctx.openMemo(memo, "preview")).toStrictEqual({ kind: "done" });
    expect(ran).toStrictEqual([
      [GID, ["/bin/sh", "-c", "shj --preview"], true],
    ]);
  });

  it("native 側の答えを待つ間に Dialog を閉じて開き直したら、答えは捨てる", async () => {
    const memo: ContextItem = {
      kind: "memo",
      id: "m0123456789abcdef",
      title: "",
    };
    const fake = slowOs([memo]);
    let answer: (() => void) | undefined;
    fake.os.memo = () =>
      new Promise((resolve) => {
        answer = () =>
          resolve({ kind: "run", argv: ["/bin/sh"], closeOnExit: false });
      });
    const ran: [string, string[], boolean][] = [];
    const ctx = start(fake.os, { ran });
    ctx.openDialog();
    await settle();
    const first = ctx.openMemo(memo, "edit");
    ctx.closeDialog();
    ctx.openDialog();
    await settle();
    answer?.();
    expect(await first).toStrictEqual({ kind: "done" });
    expect(ran).toStrictEqual([]);
    expect(ctx.dialog()).not.toBeNull();
  });
});

describe("Global context（#736）", () => {
  it("足す・直す・消すは、ワークスペースの項目に触れずに、Global context だけを変える", async () => {
    const fake = slowOs([A]);
    const ctx = start(fake.os);
    ctx.openDialog();
    await settle();
    expect(ctx.globalItems()).toStrictEqual([]);
    // 同じ URL を、両方に登録できる
    expect(await ctx.add(A, "global")).toStrictEqual({ item: A });
    expect(await ctx.add(B, "global")).toStrictEqual({ item: B });
    expect(await ctx.replace(A, C, "global")).toStrictEqual({ item: C });
    expect(await ctx.remove(B, "global")).toBeUndefined();
    expect(ctx.items()).toStrictEqual([A]);
    expect(ctx.globalItems()).toStrictEqual([C]);
    expect(fake.saved).toStrictEqual({ [GID]: [A], [GLOBAL]: [C] });
  });

  it("メモは、Global context のメモとして native 側に頼む", async () => {
    const fake = slowOs([]);
    const asked: [string, string][] = [];
    fake.os.memo = async (workspace, _id, mode) => {
      asked.push([workspace, mode]);
      return mode === "edit"
        ? { kind: "run", argv: ["/bin/vi"], closeOnExit: true }
        : { kind: "text", text: "x" };
    };
    const ctx = start(fake.os);
    ctx.openDialog();
    await settle();
    await ctx.addMemo("手順", "global");
    const memo = fake.saved[GLOBAL]?.[0];
    expect(memo?.kind).toBe("memo");
    expect(fake.saved[GID]).toStrictEqual([]);
    // 書き始めると、一覧は閉じる
    ctx.openDialog();
    await settle();
    await ctx.openMemo(memo!, "preview", "global");
    expect(asked).toStrictEqual([
      [GLOBAL, "edit"],
      [GLOBAL, "preview"],
    ]);
  });

  it("覚えられなければ、Global context と分かる理由を返す", async () => {
    const fake = slowOs([]);
    fake.os.save = async () => {
      throw new Error("disk");
    };
    const ctx = start(fake.os);
    ctx.openDialog();
    await settle();
    const r = await ctx.add(A, "global");
    expect(r && "error" in r ? r.error : "").toMatch(/Global context.*disk/);
  });
});

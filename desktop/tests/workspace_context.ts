// Workspace context（#607）：今のワークスペースに URL とパスを登録し、一覧から、いつものタブ・ペイン・OS のブラウザで開く。
// 一覧の中身・できない操作の決まりは、部品の単体テスト（workspace-context/ の store.ts・items.ts）が確かめる。
import { describe, expect, it } from "vitest";

import { LOCAL } from "../src/features/sessions/native.ts";
import type { ContextItem } from "../src/features/workspace-context/items.ts";
import {
  onLocal,
  openPage,
  settle,
  start,
  type Started,
} from "./support/features.ts";

const DOCS = {
  kind: "url",
  url: "https://example.com/docs",
  title: "",
} as const;
const work = (machine = LOCAL) =>
  ({ kind: "path", machine, path: "~/work", title: "" }) as const;

/** 一覧を開いて、項目 item を how で開く */
async function open(
  { f }: Started,
  item: ContextItem,
  how?: "external" | "pane",
) {
  f.workspaceContext.openDialog();
  f.workspaceContext.open(item, how);
  await settle();
}

describe("一覧", () => {
  it("リーダーの r で今のワークスペースの一覧を開き、足す・消すと native 側が覚える。開き直すと、覚えたものが出る", async () => {
    const { f, context } = await start({ serves: onLocal(["a"]) });
    const ctx = f.workspaceContext;
    const gid = f.workspaces.currentId()!;
    f.commands.runCommand({ id: "workspaceContext.open" });
    await settle();
    // そのワークスペースのマシンを、パスのマシンに選んでおく
    expect(ctx.dialog()).toMatchObject({ id: gid, machine: LOCAL });
    expect(ctx.items()).toStrictEqual([]);
    await ctx.add(DOCS);
    await ctx.add(work());
    expect(ctx.items()).toStrictEqual([DOCS, work()]);
    expect(context[gid]).toStrictEqual([DOCS, work()]);
    await ctx.remove(DOCS);
    expect(context[gid]).toStrictEqual([work()]);
    ctx.closeDialog();
    expect(ctx.dialog()).toBeNull();
    f.commands.runCommand({ id: "workspaceContext.open" });
    await settle();
    expect(ctx.items()).toStrictEqual([work()]);
  });

  it("ワークスペースが無ければ、一覧を開かずに、できないことを伝える", async () => {
    const { f } = await start({ serves: onLocal(["a"]) });
    await f.workspaces.closeWorkspace(f.workspaces.currentId()!);
    await settle();
    expect(f.workspaces.currentGws()).toBeUndefined();
    f.commands.runCommand({ id: "workspaceContext.open" });
    expect(f.workspaceContext.dialog()).toBeNull();
    expect(f.focusError()).not.toBeNull();
  });
});

describe("URL を開く", () => {
  it("そのワークスペースの新しい Browser tab で開く。o は OS のブラウザで開き、コピーはクリップボードに入れる", async () => {
    const x = await start({ serves: onLocal(["a"]), browser: true });
    const { f, ui } = x;
    const gid = f.workspaces.currentId();
    await open(x, DOCS);
    expect(f.workspaceContext.dialog()).toBeNull();
    expect(f.apps.pages.shownBrowserTab()?.url).toBe(DOCS.url);
    expect(f.workspaces.currentId()).toBe(gid);
    expect(ui.filter((c) => c.startsWith("openUrl "))).toStrictEqual([]);
    await open(x, DOCS, "external");
    expect(ui).toContain(`openUrl ${LOCAL} ${DOCS.url}`);
    f.workspaceContext.openDialog();
    f.workspaceContext.copy(DOCS);
    await settle();
    expect(ui).toContain(`copy ${DOCS.url}`);
  });

  it("内蔵ブラウザが無効なら、OS のブラウザで開く", async () => {
    const x = await start({ serves: onLocal(["a"]) });
    await open(x, DOCS);
    expect(x.ui).toContain(`openUrl ${LOCAL} ${DOCS.url}`);
  });
});

describe("パスを開く", () => {
  const capabilities = ["workspace.create.requireDir", "term.create.dir"];
  /** 「ローカル」と、ssh 先の other（同じ版）・old（古い kisui serve） */
  const machines = (more: Parameters<typeof onLocal>[1] = { capabilities }) =>
    start({
      serves: {
        ...onLocal(["a"], more),
        other: { ids: ["o"], focus: "o", capabilities },
        old: { ids: ["p"], focus: "p" },
      },
      machines: ["other", "old"],
      browser: true,
    });
  /** 一覧を開いて、パスを how で開けない理由を見る */
  const cannot = ({ f }: Started, machine: string, how: "open" | "pane") => {
    f.workspaceContext.openDialog();
    return f.workspaceContext.cannotDo(work(machine), how);
  };

  it("そのマシンの新しい Terminal tab を、そのフォルダでだけ始める指定（requireDir）で開く。古い kisui serve のマシンには送らない", async () => {
    const x = await machines();
    const { f, serve } = x;
    expect(cannot(x, LOCAL, "open")).toBeNull();
    await open(x, work());
    // 今のタブの cwd（from）も、今のタブのフォルダも付けない
    expect(serve(LOCAL).created).toStrictEqual([
      { dir: "~/work", requireDir: true },
    ]);
    // 作ったタブは、一覧を開いたワークスペースに入る
    expect(f.workspaces.currentGws()?.tabs.length).toBe(2);

    expect(cannot(x, "old", "open")).not.toBeNull();
    await open(x, work("old"));
    expect(f.workspaceContext.dialog()).not.toBeNull();
    expect(serve("old").created).toStrictEqual([]);
  });

  it("今出している Terminal tab のペインを分けて、そのフォルダでだけ始める指定（term.create の dir）で開く（#610）", async () => {
    const x = await machines();
    const { f, serve } = x;
    expect(cannot(x, LOCAL, "pane")).toBeNull();
    await open(x, work(), "pane");
    expect(f.workspaceContext.dialog()).toBeNull();
    // 今のタブ（a）のペインを分け、フォルダは dir で渡す（~ は kisui serve がホームに直す）。新しいタブは作らない
    expect(serve(LOCAL).split).toMatchObject([
      { workspaceId: "a", dir: "~/work" },
    ]);
    expect(serve(LOCAL).created).toStrictEqual([]);
    expect(f.focusError()).toBeNull();
  });

  it.each<[string, () => Promise<{ x: Started; machine: string }>]>([
    [
      "違うマシンのパス（1 つのタブに 1 つのマシン）",
      async () => ({ x: await machines(), machine: "other" }),
    ],
    [
      "term.create の dir を知らない古い kisui serve",
      async () => ({
        x: await machines({ capabilities: ["workspace.create.requireDir"] }),
        machine: LOCAL,
      }),
    ],
    [
      "Browser tab を出している間",
      async () => {
        const x = await machines();
        await openPage(x.f, DOCS.url);
        return { x, machine: LOCAL };
      },
    ],
  ])(
    "%sは、ペインで開く操作を出さず、送らない。新しいタブでは開ける（#610）",
    async (_, prepare) => {
      const { x, machine } = await prepare();
      expect(cannot(x, machine, "pane")).not.toBeNull();
      expect(cannot(x, machine, "open")).toBeNull();
      await open(x, work(machine), "pane");
      expect(x.f.workspaceContext.dialog()).not.toBeNull();
      expect(x.serve(LOCAL).split).toStrictEqual([]);
      expect(x.serve(machine).split).toStrictEqual([]);
    },
  );

  it("ペインで開くフォルダが無ければ、理由を伝える（#610）", async () => {
    const x = await machines({ capabilities, noDir: true });
    await open(x, work(), "pane");
    expect(x.serve(LOCAL).split.length).toBe(1);
    expect(x.f.tabPanes.shown()?.tree).not.toHaveProperty("dir");
    expect(x.f.focusError()?.title).toBe("Could not open the folder in a pane");
    expect(x.f.focusError()?.error).toMatch(/~\/work is not a folder/);
  });
});

describe("今見ているものを足す（リーダーの R。#610）", () => {
  const CWD = { capabilities: ["pane.cwd"], cwd: "/srv/app" };
  /** リーダーの R で足す。覚えたもの・出した知らせ・kisui serve に作業ディレクトリを聞いたペイン */
  async function addCurrent({ f, ui, context, serve }: Started) {
    f.commands.runCommand({ id: "workspaceContext.addCurrent" });
    await settle();
    return {
      saved: context[f.workspaces.currentId()!],
      toasts: ui.filter((c) => c.startsWith("toast ")),
      asked: serve(LOCAL).asked,
    };
  }

  it("Browser tab なら、そのページの URL と題。裏の Terminal tab のフォルダは聞かない", async () => {
    const x = await start({ serves: onLocal(["a"], CWD), browser: true });
    x.f.tabs.openBrowserTab(DOCS.url, "Docs");
    await settle();
    expect(await addCurrent(x)).toStrictEqual({
      saved: [{ ...DOCS, title: "Docs", titleFrom: "page" }],
      toasts: [`toast Added to the Workspace context: ${DOCS.url}`],
      asked: [],
    });
  });

  it("シークレットのタブの URL は足さない", async () => {
    const x = await start({ serves: onLocal(["a"]), browser: true });
    x.f.commands.runCommand({ id: "browser.incognito" });
    await settle();
    const tab = x.f.apps.pages.shownBrowserTab()!;
    expect(tab.incognito).toBe(true);
    x.f.apps.pages.submitUrlBar(tab.id, "https://secret.example/");
    await settle();
    expect((await addCurrent(x)).saved).toBeUndefined();
    expect(x.f.focusError()).not.toBeNull();
  });

  it("Terminal tab なら、キーを向けているペインの作業ディレクトリを kisui serve に聞き、そのタブのマシンと一緒に足す", async () => {
    const x = await start({ serves: onLocal(["a"], CWD) });
    expect(await addCurrent(x)).toStrictEqual({
      saved: [{ kind: "path", machine: LOCAL, path: "/srv/app", title: "" }],
      toasts: [expect.stringMatching(/^toast Added to .*: \/srv\/app$/)],
      asked: [{ workspaceId: "a", pane: "t-a" }],
    });
  });

  it("pane.cwd を知らない古い kisui serve には聞かず、足さずに理由を伝える", async () => {
    const x = await start({ serves: onLocal(["a"], { cwd: CWD.cwd }) });
    expect(await addCurrent(x)).toStrictEqual({
      saved: undefined,
      toasts: [],
      asked: [],
    });
    expect(x.f.focusError()?.title).toBe("Cannot add to the Workspace context");
  });
});

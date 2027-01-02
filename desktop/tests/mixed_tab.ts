// 種類やマシンの違う Pane を並べた 1 つの Tab（#753）：並べる・外す → 間を移る → 閉じる → Detached Window に出す。
import { describe, expect, it } from "vitest";

import { LOCAL } from "../src/features/sessions/native.ts";
import { joinTab } from "../src/features/workspaces/membership.ts";
import {
  displayTabs,
  paneKey,
  paneOfKey,
} from "../src/features/workspaces/mixed.ts";
import {
  browserKey,
  refKey,
  termKey,
} from "../src/features/workspaces/model.ts";
import {
  type F,
  joinPanes,
  leafOf,
  openPage,
  settle,
  showTerm,
  start,
} from "./support/features.ts";
import type { Busy } from "./support/fake_serve.ts";

const key = (ws: string) => termKey(LOCAL, ws);

/** 今のワークスペースにターミナルのタブを足して移る。その id を返す */
async function addTerm(f: F): Promise<string> {
  f.tabs.newTerminalTabOn(f.workspaces.currentId()!, LOCAL);
  await settle();
  return f.workspaces.focus()!.id;
}

/** 今のワークスペースの、サイドバーのタブの行 */
const items = (f: F) => f.workspaces.rows()[0]!.tabs.items;

/** 今出している Tab の並び */
const tree = (f: F) => f.tabPanes.shown()?.tree;

/** ターミナル 2 つ（first・second）とページ 1 つを、1 つの Tab に並べ、ページにキーを向けた所。隣に、ふつうのターミナルのタブ（plain）がある。 */
async function mixedStart() {
  const x = await start({ browser: true });
  const { f } = x;
  const g = f.workspaces.currentId()!;
  const first = f.workspaces.focus()!.id;
  const second = await addTerm(f);
  const plain = await addTerm(f);
  const tab = await openPage(f);
  const page = browserKey(tab);
  await joinPanes(f, g, leafOf(first), page);
  await joinPanes(f, g, page, leafOf(second), "down");
  return { ...x, g, first, second, plain, tab, page, local: x.serve(LOCAL) };
}

/**
 * 上下に分けたターミナルのタブ 1 つ（split）と、ページ 1 つを、1 つの Tab に並べ、上のターミナルにキーを向けた所。
 * 隣に、ふつうのターミナルのタブ（plain）がある。busy は、閉じるのを断るターミナルのタブの id と理由（後から足せる）。
 */
async function splitStart() {
  const busy: Busy = {};
  const x = await start({
    browser: true,
    serves: { [LOCAL]: { ids: [], busy } },
  });
  const { f } = x;
  const local = x.serve(LOCAL);
  const g = f.workspaces.currentId()!;
  const split = f.workspaces.focus()!.id;
  const plain = await addTerm(f);
  const tab = await openPage(f);
  const page = browserKey(tab);
  const upper = leafOf(split, "t-upper");
  const lower = leafOf(split, "t-lower");
  local.workspaces = local.workspaces.map((w) =>
    w.id === split ? { ...w, terms: ["t-upper", "t-lower"] } : w,
  );
  local.notify("workspace.changed", {
    updated: local.workspaces.filter((w) => w.id === split),
  });
  await settle();
  const plainTree = {
    dir: "down" as const,
    ratio: 0.5,
    a: { pane: upper },
    b: { pane: lower },
  };
  f.workspaces.setGws((s) =>
    joinTab(
      s,
      g,
      { leaf: upper, plain: plainTree, dir: "right" },
      { pane: page },
    ),
  );
  await settle();
  f.tabPanes.activate(upper);
  await settle();
  const refs = () => f.workspaces.currentGws()!.tabs.map(refKey);
  return { ...x, busy, g, split, plain, tab, page, upper, lower, refs };
}

describe("並べる・外す（ペインの Dialog）", () => {
  it("ターミナルの隣にページを、その隣にターミナルを足す。足すターミナルは、ページを開いたタブのフォルダで始める", async () => {
    const { f, serve } = await start({ browser: true });
    const first = f.workspaces.focus()!.id;
    const one = leafOf(first);
    const { port } = f.beside;
    const page = await port.add("browser", "right", one);
    await settle();
    expect(page).toBe(browserKey(f.apps.pages.shownBrowserTab()!.id));
    expect(tree(f)).toStrictEqual({
      dir: "right",
      ratio: 0.5,
      a: { pane: one },
      b: { pane: page },
    });
    const added = await port.add("terminal", "down", page!);
    await settle();
    const ws = serve(LOCAL).workspaces.at(-1)!.id;
    expect(ws).not.toBe(first);
    expect(serve(LOCAL).created.at(-1)?.from).toBe(first);
    expect(added).toBe(leafOf(ws));
    expect(f.tabPanes.shown()?.active).toBe(added);
    expect(tree(f)).toStrictEqual({
      dir: "right",
      ratio: 0.5,
      a: { pane: one },
      b: { dir: "down", ratio: 0.5, a: { pane: page }, b: { pane: added } },
    });
    expect(items(f).length).toBe(1);
  });

  it("別のタブを選んで隣に出し、自分だけのタブに戻す", async () => {
    const { f, g, first, second, plain, page } = await mixedStart();
    const { port } = f.beside;
    // 選べるのは、今出していないタブ
    await port.add("tab", "left", page);
    expect(f.beside.choices().map((t) => t.key)).toStrictEqual([key(plain)]);
    f.beside.choose(key(plain));
    await settle();
    expect(f.beside.picking()).toBeNull();
    expect(f.tabPanes.shown()?.active).toBe(leafOf(plain));
    expect(f.tabPanes.shown()?.refs.length).toBe(4);
    // もう選べるタブが無い
    await port.add("tab", "left", page);
    expect(f.beside.picking()).toBeNull();
    // 出しても、今の Tab を出したまま。キーは残りの Pane に向く
    expect(port.canLeave(leafOf(plain))).toBe(true);
    expect(port.leave(leafOf(plain))).toBe(true);
    await settle();
    expect(f.tabPanes.shown()?.refs.map(refKey)).toStrictEqual([
      key(first),
      page,
      key(second),
    ]);
    expect(f.tabPanes.shown()?.active).not.toBe(leafOf(plain));
    expect(f.workspaces.currentId()).toBe(g);
    expect(items(f).length).toBe(2);
  });

  describe("マシン", () => {
    /** 「ローカル」と dev に、ターミナルのタブが 1 つずつ。「ローカル」のタブを出している */
    async function two() {
      const x = await start({
        serves: {
          [LOCAL]: { ids: ["a"], focus: "a" },
          dev: { ids: ["d"], focus: "d" },
        },
        machines: ["dev"],
        browser: true,
      });
      await showTerm(x.f, "a");
      return { ...x, one: leafOf("a"), port: x.f.beside.port };
    }

    it("隣に足すターミナルとページは、マシンを選べる。選ばなければ、その Pane と同じマシン", async () => {
      const { f, serve, one, port } = await two();
      expect(port.machines().map((m) => [m.target, m.label])).toStrictEqual(
        [LOCAL, "dev"].map((t) => [t, f.sessions.labelOf(t)]),
      );
      expect(port.machineOf(one)).toBe(LOCAL);
      // 同じマシンを選んだら、選ばないときと同じで、ターミナルのタブを分ける
      const split = await port.add("terminal", "down", one, LOCAL);
      await settle();
      expect(paneOfKey(split!)?.ws).toBe("a");
      expect(serve(LOCAL).created).toStrictEqual([]);
      // ほかのマシンは、そのマシンに作った新しいターミナルのタブを並べる。フォルダは引き継がない
      const added = await port.add("terminal", "right", one, "dev");
      await settle();
      const ws = serve("dev").workspaces.at(-1)!.id;
      expect(added).toBe(paneKey("dev", ws, `t-${ws}`));
      expect(serve("dev").created.at(-1)?.from).toBeUndefined();
      expect(f.tabPanes.shown()?.active).toBe(added);
      expect(port.machineOf(added!)).toBe("dev");
      // ページは、localhost 系の URL をつなぐ先が、選んだマシンになる
      const page = (await port.add("browser", "down", one, "dev"))!;
      await settle();
      expect(port.machineOf(page)).toBe("dev");
      expect(f.apps.pages.shownBrowserTab()?.target).toBe("dev");
      const here = (await port.add("incognito", "down", added!, LOCAL))!;
      await settle();
      expect(port.machineOf(here)).toBe(LOCAL);
    });

    it("つながっていないマシンは候補に出ず、選んだ後に切れたら足さない", async () => {
      const { f, one, port } = await two();
      await f.sessions.disconnect("dev");
      await settle();
      expect(port.machines().map((m) => m.target)).toStrictEqual([LOCAL]);
      const before = tree(f);
      expect(await port.add("terminal", "right", one, "dev")).toBeUndefined();
      await settle();
      expect(tree(f)).toStrictEqual(before);
      expect(f.focusError()).not.toBeNull();
    });
  });
});

describe("並べた Pane の間を移る", () => {
  it("キーの行き先・サイドバーの行・使うターミナルのタブが合う。隣の Tab へ移って戻ると、最後にキーを向けていた Pane に戻る", async () => {
    const { f, g, first, second, plain, page } = await mixedStart();
    const go = (arg: "left" | "right" | "down") =>
      f.commands.runCommand({ id: "pane.focus", arg });
    expect(items(f).length).toBe(2);
    expect(f.workspaces.rows()[0]!.tabs.shown).toBe(key(first));
    expect(f.tabPanes.shown()?.active).toBe(page);
    // 下のターミナル（別のタブ）へ、左のターミナルへ
    go("down");
    expect(f.tabPanes.shown()?.active).toBe(leafOf(second));
    expect(f.workspaces.focus()?.id).toBe(second);
    expect(f.apps.pages.shownBrowserTab()).toBeUndefined();
    go("left");
    expect(f.workspaces.focus()?.id).toBe(first);
    go("right");
    expect(f.tabPanes.shown()?.active).toBe(page);
    f.tabs.stepTab("next");
    await settle();
    expect(f.tabPanes.shown()?.active).toBe(leafOf(plain));
    f.tabs.selectTab(g, items(f)[0]!.key);
    await settle();
    expect(f.tabPanes.shown()?.active).toBe(page);
  });

  it("つながっていないマシンのターミナルと並べた Tab も、行を押すと開き、並んでいるページにキーを向ける", async () => {
    const { f, g, tab, first } = await mixedStart();
    const row = items(f)[0]!.key;
    f.tabPanes.activate(leafOf(first));
    f.tabs.stepTab("next");
    await settle();
    await f.sessions.disconnect(LOCAL);
    await settle();
    f.tabs.selectTab(g, row);
    await settle();
    expect(f.apps.pages.shownBrowserTab()?.id).toBe(tab);
  });
});

describe("並べた Tab を閉じる", () => {
  it("Pane が無くなっても、同じ Tab の残りを出し続ける。最後の 1 つになれば、ふつうの Tab に戻る", async () => {
    const { f, first, second, tab, local } = await mixedStart();
    const g = () => f.workspaces.currentGws()!;
    // ページを閉じると、並んでいる次の中身（下のターミナル）
    f.commands.runCommand({ id: "pane.close" });
    await settle();
    expect(f.apps.pages.shownBrowserTab()).toBeUndefined();
    expect(f.tabPanes.shown()?.refs.length).toBe(2);
    expect(f.apps.browserTabs.tabs().tabs.map((t) => t.id)).not.toContain(tab);
    // シェルが終わって、Machine の側で消えた
    f.tabPanes.activate(leafOf(second));
    local.workspaces = local.workspaces.filter((w) => w.id !== second);
    local.notify("workspace.changed", { removed: [second] });
    await settle();
    expect(f.workspaces.focus()?.id).toBe(first);
    expect(g().mixed).toBeUndefined();
    expect(displayTabs(g()).length).toBe(2);
    expect(tree(f)).toStrictEqual({ pane: leafOf(first) });
  });

  it("サイドバーの行の ✕ は、並べた中身を全部閉じ、隣の Tab を出す", async () => {
    const { f, g, split, plain, refs } = await splitStart();
    f.tabs.closeTabRow(g, key(split));
    await settle();
    expect(refs()).toStrictEqual([key(plain)]);
    expect(f.apps.browserTabs.tabs().tabs.length).toBe(0);
    expect(f.tabs.currentTabKey()).toBe(key(plain));
    expect(f.tabs.confirmCloseTab()).toBeNull();
  });

  it("`kisui tab close` でターミナルのタブを指すと、そのターミナルだけ。同じ Tab のページを出し、最後に使ったターミナルは隣のタブ", async () => {
    const { f, split, plain, page, refs } = await splitStart();
    expect(await f.tabs.closeTermTabNow(LOCAL, split, false)).toBe("closed");
    await settle();
    expect(new Set(refs())).toStrictEqual(new Set([page, key(plain)]));
    expect(f.tabs.currentTabKey()).toBe(page);
    expect(f.workspaces.currentGws()!.term?.ws).toBe(plain);
  });

  it("`kisui tab close` でページを指すと、ページだけ。キーはターミナルのまま", async () => {
    const { f, split, plain, tab, upper, refs } = await splitStart();
    f.tabs.closeContent({ kind: "browser", id: tab });
    await settle();
    expect(refs()).toStrictEqual([key(split), key(plain)]);
    expect(f.tabPanes.shown()?.active).toBe(upper);
  });

  it("pane.close は、今の Pane だけ。同じターミナルのタブの残りにキーを向ける", async () => {
    const { f, split, page, lower, refs } = await splitStart();
    f.commands.runCommand({ id: "pane.close" });
    await settle();
    expect(refs().length).toBe(3);
    expect(f.tabs.currentTabKey()).toBe(key(split));
    expect(tree(f)).toStrictEqual({
      dir: "down",
      ratio: 0.5,
      a: { pane: page },
      b: { pane: lower },
    });
    expect(f.tabPanes.shown()?.active).toBe(lower);
  });

  it("途中で断られたら、実際に残った中身を出したまま聞く。やめれば、そのまま残る", async () => {
    const { f, g, busy, split, plain, page, refs } = await splitStart();
    // 隣のターミナルのタブも、同じ Tab に並べる。それだけが断る
    await joinPanes(f, g, page, leafOf(plain), "down");
    busy[plain] = "running";
    f.tabs.closeTabRow(g, key(split));
    await settle();
    expect(f.tabs.confirmCloseTab()?.losses[0]).toBe("running");
    const stays = () => {
      expect(new Set(refs())).toStrictEqual(new Set([page, key(plain)]));
      expect(f.tabs.currentTabKey()).toBe(page);
    };
    stays();
    f.tabs.answerCloseTab(false);
    await settle();
    stays();
    // 閉じると答えれば、残りも閉じる。最後の Tab でも、Workspace は残る
    f.tabs.closeTabRow(g, page);
    await settle();
    f.tabs.answerCloseTab(true);
    await settle();
    expect(refs()).toStrictEqual([]);
    expect(f.workspaces.currentId()).toBe(g);
    expect(f.tabs.currentTabKey()).toBeUndefined();
  });

  it("閉じる返事を待つ間に人が選んだ Tab は、返事が来ても替えない", async () => {
    const { f, g, split, plain, page, refs } = await splitStart();
    const closing = f.tabs.closeTermTabNow(LOCAL, split, false);
    f.tabs.selectTab(g, key(plain));
    await closing;
    await settle();
    expect(new Set(refs())).toStrictEqual(new Set([page, key(plain)]));
    expect(f.tabs.currentTabKey()).toBe(key(plain));
  });
});

describe("並べた Tab を Detached Window に出している間", () => {
  it("並びを分けず、タブの Dialog・浮かせる・閉じるの代わりに、その Window を前に出す。ターミナルの Pane を選んでいても同じ", async () => {
    const { f, ui, send } = await start({ browser: true });
    const one = leafOf(f.workspaces.focus()!.id);
    const page = (await f.beside.port.add("browser", "right", one))!;
    await settle();
    const tab = f.apps.pages.shownBrowserTab()!.id;
    send.detached({ tab, label: "detached-1" });
    await settle();
    const before = tree(f);
    expect(f.beside.port.leave(page)).toBe(false);
    expect(f.beside.port.leave(one)).toBe(false);
    expect(tree(f)).toStrictEqual(before);
    expect(f.focusError()).not.toBeNull();
    // ターミナルは Window に無くても、Tab 全体を Window のものとして扱う（Cmd+W で、見えないターミナルを閉じない）
    f.tabPanes.activate(one);
    for (const id of [
      "tab.panes",
      "tab.float",
      "app.window",
      "pane.close",
    ] as const) {
      ui.length = 0;
      f.commands.runCommand({ id });
      await settle();
      expect(ui, id).toStrictEqual(["focusWindow detached-1"]);
    }
    expect(tree(f)).toStrictEqual(before);
  });

  it("その Window がキーを受けられるようになったら、前に出す。閉じようとしたら、並べた中身を全部閉じる", async () => {
    const { f, ui, plain, first, second, tab, send, request } =
      await mixedStart();
    send.detached({ tab, label: "detached-1" });
    ui.length = 0;
    request({ label: "detached-1", op: "ready" });
    expect(ui).toStrictEqual(["focusWindow detached-1"]);
    request({
      label: "detached-1",
      op: "close",
      tabs: [
        ...[first, second].map((workspace) => ({
          kind: "term" as const,
          machine: LOCAL,
          workspace,
        })),
        { kind: "browser", id: tab },
      ],
    });
    await settle();
    expect(f.workspaces.currentGws()!.tabs.map(refKey)).toStrictEqual([
      key(plain),
    ]);
  });

  it("その行に印が付き、行を押すとその Window を前に出す。別のタブの隣には出せない。中身の一部だけでも同じ", async () => {
    const { f, ui, g, plain, tab, send } = await mixedStart();
    const marks = () => items(f).map((t) => t.detached ?? false);
    expect(marks()).toStrictEqual([false, false]);
    send.detached({ tab, label: "detached-1" });
    expect(marks()).toStrictEqual([true, false]);
    const [row, next] = items(f).map((t) => t.key);
    f.tabs.selectTab(g, next!);
    await settle();
    expect(f.tabPanes.shown()?.active).toBe(leafOf(plain));
    // Window に無い中身（ターミナル）も出せない（Tab 全体が Window のもの）
    await f.beside.port.add("tab", "left", leafOf(plain));
    expect(f.beside.choices()).toStrictEqual([]);
    ui.length = 0;
    f.tabs.selectTab(g, row!);
    await settle();
    expect(ui).toContain("focusWindow detached-1");
    send.detached({ tab, label: null });
    expect(marks()).toStrictEqual([false, false]);
  });
});

// タブを足す流れ：空のタブを作って中に作る Pane を選ぶ・ターミナルのタブをマシンに作る・コマンドが終われば閉じるタブ（closeOnExit）。
import { describe, expect, it } from "vitest";

import { LOCAL } from "../src/features/sessions/native.ts";
import { emptyKey, refKey } from "../src/features/workspaces/model.ts";
import {
  type F,
  launch,
  memoryStore,
  onLocal,
  openPage,
  settle,
  showTerm,
  start,
  termIds,
} from "./support/features.ts";
import type { ServeOptions } from "./support/fake_serve.ts";

/** 「ローカル」と host1 に、ターミナルのタブが 1 つずつ。今いるのは「ローカル」 */
async function withHost() {
  const x = await start({
    serves: { ...onLocal(["a"]), host1: { ids: ["r"], focus: "r" } },
    machines: ["host1"],
  });
  await showTerm(x.f, "a");
  return x;
}

const kinds = (f: F) => f.workspaces.currentGws()!.tabs.map((t) => t.kind);

describe("空のタブ", () => {
  /** 空のタブ 1 つを、新しいタブのコマンドで作って出す。その id を返す */
  async function addEmpty(f: F): Promise<string> {
    f.commands.runCommand({ id: "tab.create" });
    await settle();
    return f.tabs.shownEmptyTab()!.id;
  }
  async function emptyStart(opts: Parameters<typeof launch>[0] = {}) {
    const x = await start({ serves: onLocal(["a"]), ...opts });
    return { ...x, id: await addEmpty(x.f) };
  }
  const chooseDb = async (f: F) => {
    f.apps.db.choose({
      target: LOCAL,
      connection: { name: "main" },
    } as Parameters<typeof f.apps.db.choose>[0]);
    await settle();
  };

  it("新しいタブは、空のタブを作って出すだけで、マシンには何も作らない。ターミナルを選ぶと、同じタブがターミナルになる", async () => {
    const { f, id, serve } = await emptyStart();
    expect(kinds(f)).toStrictEqual(["term", "empty"]);
    expect(serve(LOCAL).created).toStrictEqual([]);
    expect(f.commands.shownTabKind()).toBe("empty");
    // 押し続けても、1 つだけ作る
    void f.emptyTabs.fill(id, "terminal");
    await f.emptyTabs.fill(id, "terminal");
    await settle();
    // 同じマシンなので、使っていたペインのフォルダで始める
    expect(serve(LOCAL).created.map((c) => c.from)).toStrictEqual(["a"]);
    const added = serve(LOCAL).workspaces[1]!.id;
    expect(termIds(f)).toStrictEqual(["a", added]);
    expect(kinds(f)).toStrictEqual(["term", "term"]);
    expect(f.workspaces.focus()).toStrictEqual({ target: LOCAL, id: added });
    expect(f.tabs.shownEmptyTab()).toBeUndefined();
  });

  it("ブラウザを選ぶと、同じ場所でブラウザのタブになる", async () => {
    const { f, id } = await emptyStart({ browser: true });
    // もう 1 つ作ると、前からあるものでなく、作ったものを出す
    expect(await addEmpty(f)).not.toBe(id);
    await f.emptyTabs.fill(id, "browser");
    await settle();
    expect(kinds(f)).toStrictEqual(["term", "browser", "empty"]);
    expect(f.workspaces.currentGws()!.tabs[1]).toMatchObject({
      id: f.apps.pages.shownBrowserTab()?.id,
    });
  });

  it("DB は、接続を選ぶ Dialog を出し、選ぶと DB のタブになる。やめると、空のタブのまま", async () => {
    const { f, id } = await emptyStart();
    await f.emptyTabs.fill(id, "db");
    expect(f.apps.db.picker()).not.toBeNull();
    f.apps.db.closePicker();
    expect(f.tabs.shownEmptyTab()?.id).toBe(id);
    await f.emptyTabs.fill(id, "db");
    await chooseDb(f);
    expect(kinds(f)).toStrictEqual(["term", "db"]);
  });

  it("DB の接続を選ぶ間に別のワークスペースへ移しても、選ぶと移した先で DB のタブを出す", async () => {
    const { f, id } = await emptyStart();
    f.workspaces.setGws((s) => ({
      list: [...s.list, { id: "g-other", name: "other", num: 9, tabs: [] }],
    }));
    await f.emptyTabs.fill(id, "db");
    expect(f.tabs.moveTabToWorkspace(emptyKey(id), "g-other")).toBeTruthy();
    await settle();
    await chooseDb(f);
    expect(f.workspaces.currentId()).toBe("g-other");
    expect(kinds(f)).toStrictEqual(["db"]);
    expect(f.apps.db.shownDbTab()).toBeDefined();
  });

  it("Pane のマシンは、使っていたターミナルのマシン。替えると、そのマシンに作る。作れなければ、空のタブのまま", async () => {
    const { f, serve } = await withHost();
    const id = await addEmpty(f);
    expect(f.emptyTabs.machineOf(id)?.target).toBe(LOCAL);
    expect(f.emptyTabs.machines().map((m) => m.target)).toStrictEqual([
      LOCAL,
      "host1",
    ]);
    // つながっていないマシンを、黙ってほかのマシンに替えない
    f.emptyTabs.setMachine(id, "gone");
    expect(f.emptyTabs.machineOf(id)).toMatchObject({
      target: "gone",
      up: false,
    });
    await f.emptyTabs.fill(id, "terminal");
    expect(f.focusError()).not.toBeNull();
    expect(f.tabs.shownEmptyTab()?.id).toBe(id);
    f.emptyTabs.setMachine(id, "host1");
    await f.emptyTabs.fill(id, "terminal");
    await settle();
    expect(serve("host1").created.length).toBe(1);
    expect(f.workspaces.focus()?.target).toBe("host1");
    expect(kinds(f)).toStrictEqual(["term", "term"]);
  });

  it("初めから選んであるマシンが切れても、ほかのマシンに替えず、手元の PC に作らない", async () => {
    const { f } = await withHost();
    await f.tabs.newTerminalTabOn(f.workspaces.currentId()!, "host1");
    await settle();
    const id = await addEmpty(f);
    expect(f.emptyTabs.machineOf(id)?.target).toBe("host1");
    f.sessions.disconnect("host1");
    await settle();
    expect(f.emptyTabs.machineOf(id)).toMatchObject({
      target: "host1",
      up: false,
    });
    const before = kinds(f);
    await f.emptyTabs.fill(id, "terminal");
    await settle();
    expect(kinds(f)).toStrictEqual(before);
    expect(f.focusError()).not.toBeNull();
  });

  it("空のタブに Pane の操作は無い。閉じる操作は、聞かずにタブを閉じ、前のターミナルに戻る", async () => {
    const { f, ui } = await emptyStart();
    ui.length = 0;
    for (const id of [
      "tab.panes",
      "tab.float",
      "app.window",
      "tab.detach",
      "pane.resize",
    ] as const) {
      f.setFocusError(null);
      f.commands.runCommand({ id });
      expect(f.focusError(), id).not.toBeNull();
    }
    expect(ui).toStrictEqual([]);
    f.commands.runCommand({ id: "pane.close" });
    await settle();
    expect(kinds(f)).toStrictEqual(["term"]);
    expect(f.workspaces.focus()).toStrictEqual({ target: LOCAL, id: "a" });
  });

  it("終えて開き直しても、空のタブと、付けた名前と、選んだマシンは残る", async () => {
    const store = memoryStore();
    const { f, id, quit } = await emptyStart({ store });
    f.emptyTabs.setMachine(id, LOCAL);
    f.commands.runCommand({ id: "tab.rename" });
    f.tabs.submitTabRename("あとで");
    await settle();
    quit();
    const again = await start({ serves: onLocal(["a"]), store });
    expect(again.f.workspaces.currentGws()!.tabs[1]).toStrictEqual({
      kind: "empty",
      id,
      target: LOCAL,
      name: "あとで",
    });
  });
});

describe("ターミナルのタブ", () => {
  it("同じワークスペースに入ってフォーカスが移り、閉じると隣のタブへ戻る", async () => {
    const { f, serve } = await start({ serves: onLocal(["a"]) });
    await f.tabs.newTerminalTabOn(f.workspaces.currentId()!, LOCAL);
    await settle();
    expect(serve(LOCAL).workspaces.length).toBe(2);
    const added = serve(LOCAL).workspaces[1]!.id;
    // GUI のワークスペースは増えず、タブが 2 つになる
    expect(f.workspaces.gws().list.length).toBe(1);
    expect(termIds(f)).toStrictEqual(["a", added]);
    expect(f.workspaces.focus()).toStrictEqual({ target: LOCAL, id: added });

    f.commands.runCommand({ id: "tab.close" });
    await settle();
    expect(serve(LOCAL).workspaces.map((w) => w.id)).toStrictEqual(["a"]);
    expect(f.workspaces.focus()).toStrictEqual({ target: LOCAL, id: "a" });
    expect(termIds(f)).toStrictEqual(["a"]);
  });

  it("今のタブと同じマシンなら、フォーカスしているペインの cwd を求める。別のマシンなら、そのフォルダは使わない（#558）", async () => {
    const { f, serve } = await withHost();
    const gid = f.workspaces.currentId()!;
    await f.tabs.newTerminalTabOn(gid, "host1");
    await settle();
    expect(serve("host1").created.map((c) => c.from)).toStrictEqual([
      undefined,
    ]);
    await showTerm(f, "a");
    await f.tabs.newTerminalTabOn(gid, LOCAL);
    await settle();
    expect(serve(LOCAL).created.map((c) => c.from)).toStrictEqual(["a"]);
  });

  it("名前を付けて作るタブは、kisui serve が名前を断っても作って移り、付けられなかった理由の知らせを残す", async () => {
    const { f, serve } = await start({ serves: onLocal(["a"]) });
    // 偽の kisui serve は workspace.rename を断る
    await f.tabs.newTerminalTabOn(f.workspaces.currentId()!, LOCAL, "名前");
    await settle();
    const added = serve(LOCAL).workspaces[1]!.id;
    expect(f.workspaces.focus()).toStrictEqual({ target: LOCAL, id: added });
    expect(f.focusError()?.title).toMatch(/^Could not rename the tab on /);
    expect(f.focusError()?.error).toMatch(/workspace\.rename/);
  });
});

describe("コマンドが終われば閉じるタブ（closeOnExit。Workspace context のメモを書くエディタ）", () => {
  const withCommands = (more: Partial<ServeOptions> = {}) =>
    start({
      serves: onLocal(["a"], {
        capabilities: [
          "workspace.create.command",
          "workspace.create.closeOnExit",
        ],
        ...more,
      }),
      browser: true,
    });
  const edit = async (f: F) => {
    const key = await f.tabs.newCommandTabAt(
      f.workspaces.currentId()!,
      LOCAL,
      ["/bin/vi"],
      true,
    );
    await settle();
    return key;
  };

  it("終われば閉じ、書く前に出していたタブへ戻る。書いている間にほかのタブへ移っていたら、そのタブのまま", async () => {
    const { f, serve } = await withCommands();
    await f.tabs.newTerminalTabOn(f.workspaces.currentId()!, LOCAL);
    await settle();
    const b = serve(LOCAL).workspaces[1]!.id;
    for (const moves of [false, true]) {
      // 書く前に出していたのは、並びで最初のタブ a（閉じたタブの隣の b ではない）
      await showTerm(f, "a");
      expect(await edit(f)).toBeTruthy();
      const s = serve(LOCAL);
      const { id } = s.workspaces.at(-1)!;
      expect(f.workspaces.focus()).toStrictEqual({ target: LOCAL, id });
      expect(s.created.at(-1)?.closeOnExit).toBe(true);
      if (moves) await showTerm(f, b);
      // エディタが終わった（serve がタブを閉じる）
      s.workspaces = s.workspaces.filter((w) => w.id !== id);
      s.notify("workspace.changed", { removed: [id] });
      await settle();
      expect(f.workspaces.focus()?.id).toBe(moves ? b : "a");
    }
  });

  it("返事より先に終わって閉じていたら、タブを入れない（無いタブを残さない）", async () => {
    const { f } = await withCommands({ exitAtOnce: true });
    expect(await edit(f)).toBeUndefined();
    expect(termIds(f)).toStrictEqual(["a"]);
    expect(f.workspaces.focus()).toStrictEqual({ target: LOCAL, id: "a" });
    expect(f.focusError()).toBeNull();
  });

  it.each(["term", "browser"] as const)(
    "足したタブへのフォーカスの返事より先に終わっても、書く前のタブ（%s）へ戻り、移れなかったとは知らせない",
    async (kind) => {
      const { f, serve } = await withCommands({ exitOnFocus: true });
      await f.tabs.newTerminalTabOn(f.workspaces.currentId()!, LOCAL);
      await settle();
      await showTerm(f, "a");
      if (kind === "browser") await openPage(f);
      const before = refKey(f.workspaces.shownContent()!);
      await edit(f);
      expect(serve(LOCAL).workspaces.length).toBe(2);
      expect(refKey(f.workspaces.shownContent()!)).toBe(before);
      expect(f.focusError()).toBeNull();
    },
  );

  it("closeOnExit を知らない kisui serve には送らない（エディタのタブは今までどおり残る）", async () => {
    const { f, serve } = await withCommands({
      capabilities: ["workspace.create.command"],
    });
    await edit(f);
    expect(serve(LOCAL).created.at(-1)).toStrictEqual({
      argv: ["/bin/vi"],
      name: "",
    });
  });
});

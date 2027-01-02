// 起動してから、人が触れるようになるまで：「ローカル」につなぐ → ワークスペースに入る。前に選んでいたタブに戻る（last_tab.ts）。
import { describe, expect, it, vi } from "vitest";

import type { StoredTabs } from "#pane-apps/browser/ui/features/tabs.ts";
import { LOCAL } from "../src/features/sessions/native.ts";
import { loadLastTab } from "../src/features/workspaces/last_tab.ts";
import { paneKey } from "../src/features/workspaces/mixed.ts";
import { addPage } from "../src/features/workspaces/membership.ts";
import { refKey, termKey, termsOf } from "../src/features/workspaces/model.ts";
import {
  type F,
  gate,
  launch,
  memoryStore,
  onLocal,
  settle,
  showTerm,
  start,
  type Started,
  workspaceOf,
} from "./support/features.ts";

describe("最初のワークスペース", () => {
  it("一覧が空なら、ワークスペースを 1 つ作ってフォーカスし、ターミナルにキーを向ける", async () => {
    const store = memoryStore();
    const { f, ui, serve } = await start({ store });
    expect(f.sessions.states()[LOCAL]?.kind).toBe("connected");
    expect(serve(LOCAL).workspaces.length).toBe(1);
    const id = serve(LOCAL).workspaces[0]!.id;
    expect(f.workspaces.focus()).toStrictEqual({ target: LOCAL, id });
    expect(serve(LOCAL).focus).toBe(id);
    // GUI のワークスペースが 1 つでき、中にそのターミナルのタブがある。記録にも残る
    const { list } = f.workspaces.gws();
    expect(list.length).toBe(1);
    expect(termsOf(list[0]!).map((t) => [t.target, t.ws])).toStrictEqual([
      [LOCAL, id],
    ]);
    expect(f.workspaces.rows().length).toBe(1);
    expect(f.workspaces.currentId()).toBe(list[0]!.id);
    expect([...store.map.values()].join()).toContain(id);
    expect(ui).toContain("focusTerminal");
    expect(f.focusError()).toBeNull();
    // フォーカスしているワークスペースのターミナルが出る（serve の並びの順）
    expect(f.terminals.termList().length).toBe(1);
  });

  it("一覧にワークスペースがあれば作らず、shj のフォーカスに合わせる", async () => {
    const { f, serve } = await start({
      serves: onLocal(["a", "b"], { focus: "b" }),
    });
    expect(serve(LOCAL).created).toStrictEqual([]);
    expect(f.workspaces.focus()).toStrictEqual({ target: LOCAL, id: "b" });
    // マシンのワークスペース 1 つが、GUI のワークスペース 1 つになる
    expect(f.workspaces.rows().length).toBe(2);
  });
});

const D2 = { target: "dev", id: "d2" };
const A = { target: LOCAL, id: "a" };
const B = { target: LOCAL, id: "b" };
const URL = "https://example.com/";

/** native 側が覚えている内蔵ブラウザのタブ：出しているページ 1 つ */
const storedPage = (f: F): StoredTabs => {
  const t = f.apps.pages.shownBrowserTab();
  return {
    tabs: t
      ? [
          {
            id: t.id,
            target: t.target,
            workspace: t.workspace,
            url: t.url,
            title: "",
          },
        ]
      : [],
    collapsed: [],
  };
};

/** ターミナルのタブ ws のあるワークスペースへ、キー（n 番目へ）で移る */
async function goTo(f: F, ws: string) {
  const gid = workspaceOf(f, ws).id;
  f.commands.runCommand({
    id: "workspace.nth",
    arg: f.workspaces.rows().findIndex((r) => r.gws === gid),
  });
  await settle();
}

describe("ssh の先のタブを選んだまま終えたあとの起動", () => {
  /** 「ローカル」の kisui serve がフォーカスを持たない（PC を起動し直した）。dev がつながる途中の間は、どのタブも出ない */
  const NO_FOCUS = { ids: ["a", "b"] };

  /** dev のタブ d2 を選んだまま終えた Window の、次の起動（again）を作る。before は、終える前にすること */
  async function quitOnRemote(before?: (x: Started) => Promise<void>) {
    const store = memoryStore();
    const local = onLocal(["a", "b"]);
    const serves = {
      ...local,
      dev: { ids: ["d1", "d2"], focus: "d1" },
    };
    const x = await start({ store, serves, machines: ["dev"], browser: true });
    await showTerm(x.f, "d2", "dev");
    await before?.(x);
    const stored = storedPage(x.f);
    x.quit();
    /** 次の起動。dev へは、connect を呼ぶとつながり、fail を呼ぶとつながらない */
    return (
      opts: {
        /** 今ある dev のワークスペース */
        dev?: string[];
        /** 「ローカル」の様子（省くと、終えたときのまま） */
        local?: { ids: string[]; focus?: string };
        pages?: StoredTabs;
      } = {},
    ) => {
      const connecting = gate();
      const y = launch({
        store,
        serves: {
          [LOCAL]: opts.local ?? local[LOCAL]!,
          dev: {
            ids: opts.dev ?? serves.dev.ids,
            focus: "d1",
            connecting: connecting.passed,
          },
        },
        machines: ["dev"],
        browser: true,
        stored: opts.pages ?? stored,
      });
      return {
        ...y,
        connect: async () => {
          connecting.open();
          await settle();
        },
        fail: () => connecting.refuse(new Error("ssh")),
      };
    };
  }

  /** 「ローカル」の Pane の中のコマンドが、Window に頼む */
  const ask = (x: Started, command: string, args: Record<string, unknown>) =>
    x
      .serve(LOCAL)
      .notify("window.run", { id: "r1", pane: "t-a", tab: "a", command, args });

  /** 出ている Pane にキーが向いた（画面が自分で向ける。人が押したのではない） */
  const paneFocused = (f: F) =>
    expect(f.tabPanes.activate(f.tabPanes.shown()!.active!)).toBe(true);

  it("つながるまでは「ローカル」のタブを出し、つながって一覧に出たら、選んでいたタブに戻る", async () => {
    const again = await quitOnRemote();
    const { f, ui, serve, connect } = again();
    await settle();
    // ワークスペースも別（起動した直後は「ローカル」の kisui serve のフォーカス）
    expect(f.workspaces.focus()).toStrictEqual(A);
    ui.length = 0;
    await connect();
    expect(f.workspaces.focus()).toStrictEqual(D2);
    expect(serve("dev").focus).toBe("d2");
    expect(ui).toContain("focusTerminal");
    // 戻ったあとは、選んだとおりに移る
    await showTerm(f, "b");
    expect(f.workspaces.focus()).toStrictEqual(B);
  });

  it("つながる前にもう一度終えても・つながらなくても、選んでいたタブは忘れず、次の起動で戻る", async () => {
    const again = await quitOnRemote();
    const first = again();
    await settle();
    first.quit();
    const second = again();
    await settle();
    second.fail();
    // つながらなかったと分かり、つなぎ直すのを待つ状態になるまで
    await vi.waitFor(
      () => expect(second.f.sessions.states().dev).toHaveProperty("retryAt"),
      { interval: 1 },
    );
    await settle();
    expect(second.f.workspaces.focus()).toStrictEqual(A);
    second.quit();
    const third = again();
    await settle();
    await third.connect();
    expect(third.f.workspaces.focus()).toStrictEqual(D2);
  });

  it("つながるのを待つ間に、人が何か操作した・別のタブが選ばれたら、戻らない。そのとき出していたタブを覚える", async () => {
    for (const act of [
      (f: F) => f.lastTab.touched(),
      (f: F) => showTerm(f, "b"),
    ]) {
      const again = await quitOnRemote();
      const { f, connect, quit } = again();
      await settle();
      await act(f);
      await settle();
      const now = f.workspaces.focus();
      expect(now?.target).toBe(LOCAL);
      await connect();
      expect(f.workspaces.focus()).toStrictEqual(now);
      quit();
      const next = again();
      await next.connect();
      expect(next.f.workspaces.focus()).toStrictEqual(now);
    }
  });

  // b は、「ローカル」のタブ b へ移るもの
  describe.each<[string, { b: boolean; act: (x: Started) => unknown }]>([
    [
      "サイドバー・Workspace switcher でタブを選ぶ",
      { b: true, act: ({ f }) => showTerm(f, "b") },
    ],
    [
      "Workspace switcher でワークスペースを選ぶ",
      {
        b: true,
        act: ({ f }) =>
          f.workspaces.goRow(
            f.workspaces.rows().find((r) => r.gws === workspaceOf(f, "b").id)!,
          ),
      },
    ],
    [
      "キーで n 番目のワークスペースへ",
      { b: true, act: ({ f }) => goTo(f, "b") },
    ],
    [
      "キーで次のワークスペースへ",
      {
        b: false,
        act: ({ f }) =>
          f.commands.runCommand({ id: "workspace.step", arg: "next" }),
      },
    ],
    [
      "kisui tab show",
      { b: true, act: (x) => ask(x, "tab.show", { tab: "b" }) },
    ],
    [
      "kisui workspace show",
      {
        b: true,
        act: (x) =>
          ask(x, "workspace.show", { workspace: workspaceOf(x.f, "b").id }),
      },
    ],
    [
      "kisui tab move-to",
      {
        b: true,
        act: (x) =>
          ask(x, "tab.moveTo", {
            tab: "b",
            workspace: workspaceOf(x.f, "a").id,
          }),
      },
    ],
    [
      "ターミナルのワークスペースを作る",
      { b: false, act: ({ f }) => f.workspaces.createWorkspace(LOCAL) },
    ],
    [
      "ブラウザのワークスペースを作る",
      { b: false, act: ({ f }) => f.workspaces.createBrowserWorkspace() },
    ],
    [
      "ターミナルのタブを足す",
      {
        b: false,
        act: ({ f }) => f.tabs.newTerminalTabOn(workspaceOf(f, "b").id, LOCAL),
      },
    ],
    [
      "空のタブを足す",
      { b: true, act: ({ f }) => f.emptyTabs.open(workspaceOf(f, "b").id) },
    ],
  ])(
    "どのタブもまだ出ていない間に、人がタブを選ぶ・作る（%s）",
    (_, { b, act }) => {
      it.each([
        ["返事が届いた後に", false],
        ["返事が届く前に", true],
      ])("%sつながっても替わらず、次の起動でもそれを出す", async (_, race) => {
        const again = await quitOnRemote();
        const x = again({ local: NO_FOCUS });
        await settle();
        expect(x.f.workspaces.currentId()).toBeNull();
        void act(x);
        if (!race) await settle();
        const before = race ? undefined : x.f.workspaces.currentId();
        await x.connect();
        const now = x.f.workspaces.focus();
        expect(now).not.toStrictEqual(D2);
        expect(x.f.workspaces.currentId()).toBeTruthy();
        if (before !== undefined)
          expect(x.f.workspaces.currentId()).toBe(before);
        if (!b) return;
        expect(now).toStrictEqual(B);
        x.quit();
        const next = again();
        await next.connect();
        expect(next.f.workspaces.focus()).toStrictEqual(now);
      });
    },
  );

  it.each<[string, (x: Started) => unknown]>([
    ["kisui tab show で選び直す", (x) => ask(x, "tab.show", { tab: "a" })],
    [
      "kisui open でページを開く（今いるワークスペースのタブに出る）",
      ({ f }) => f.apps.pages.openUrlFor(LOCAL, URL, "a"),
    ],
  ])("仮に出しているタブを、%sと、そのワークスペースのまま", async (_, act) => {
    const again = await quitOnRemote();
    const x = again();
    await settle();
    expect(x.f.workspaces.focus()).toStrictEqual(A);
    void act(x);
    await settle();
    await x.connect();
    expect(x.f.workspaces.focus()).toStrictEqual(A);
  });

  it.each<[string, (x: Started) => unknown]>([
    ["まだ何も出ていない画面を押した", ({ f }) => f.lastTab.touched()],
    [
      "つながっていないマシンのタブを押した（できないことを伝えるだけ）",
      ({ f }) => showTerm(f, "d1", "dev"),
    ],
    [
      "Workspace switcher で、空のワークスペースを作った（移らない）",
      ({ f }) => f.workspaces.createEmptyWorkspace("x"),
    ],
    [
      "kisui open（ページのタブを足すだけで、移らない）",
      ({ f }) => f.apps.pages.openUrlFor(LOCAL, URL, "b"),
    ],
    [
      "kisui pane open（移らない）",
      (x) =>
        x.serve(LOCAL).notify("pane.open", {
          id: "o1",
          workspace: workspaceOf(x.f, "b").id,
          name: "n",
          dir: "/",
          argv: [],
        }),
    ],
  ])(
    "人がタブを選んだことに数えず、選んでいたタブに戻る：%s",
    async (_, act) => {
      const again = await quitOnRemote();
      const x = again({ local: NO_FOCUS });
      await settle();
      void act(x);
      await settle();
      expect(x.f.workspaces.currentId()).toBeNull();
      await x.connect();
      expect(x.f.workspaces.focus()).toStrictEqual(D2);
    },
  );

  it("「ローカル」の一覧が空で、アプリが、記録にあった空のワークスペースに入っても・作って入っても、選んでいたタブに戻る", async () => {
    const empty = (await quitOnRemote())({ local: { ids: [] } });
    await settle();
    expect(empty.f.workspaces.currentEmpty()).toBeTruthy();
    await empty.connect();
    expect(empty.f.workspaces.focus()).toStrictEqual(D2);

    const again = await quitOnRemote(async ({ f }) => {
      for (const ws of ["a", "b"])
        await f.workspaces.closeWorkspace(workspaceOf(f, ws).id);
      await settle();
    });
    const made = again({ local: { ids: [] } });
    await settle();
    expect(made.f.workspaces.focus()?.target).toBe(LOCAL);
    paneFocused(made.f);
    await made.connect();
    expect(made.f.workspaces.focus()).toStrictEqual(D2);
  });

  it("つなぐための問い（ssh の質問）に答えるのは、操作に数えない", async () => {
    const again = await quitOnRemote();
    const { f, ask, connect } = again();
    await settle();
    ask({ conn: "c1", target: "dev", requestId: 1, prompt: "Password:" });
    f.lastTab.touched();
    f.sessions.reply(1, "x");
    await connect();
    expect(f.workspaces.focus()).toStrictEqual(D2);
  });

  it("選んでいたタブが閉じられていたら、出しているタブのまま、それを覚える", async () => {
    const again = await quitOnRemote();
    const { f, connect, store } = again({ dev: ["d1"] });
    await connect();
    expect(f.workspaces.focus()).toStrictEqual(A);
    expect(loadLastTab(store)).toStrictEqual({
      term: { target: LOCAL, ws: "a" },
    });
  });

  it.each(["term", "page"] as const)(
    "種類の違う Pane を並べた Tab の %s にキーを向けて終えても、その Tab とその Pane に戻る",
    async (on) => {
      const again = await quitOnRemote(async ({ f }) => {
        // d2 とページを並べた Tab と、「ローカル」のタブ a を、1 つのワークスペースにまとめる
        const g = f.workspaces.currentId()!;
        const leaf = paneKey("dev", "d2", "t-d2");
        await f.beside.port.add("browser", "right", leaf);
        await settle();
        const page = f.apps.pages.shownBrowserTab()!.id;
        expect(f.tabs.moveTabToWorkspace(termKey(LOCAL, "a"), g)).toBeTruthy();
        await settle();
        f.tabs.activateTab(
          g,
          on === "page"
            ? { kind: "browser", id: page }
            : { kind: "term", target: "dev", ws: "d2", title: "" },
        );
        await settle();
        expect(f.tabPanes.shown()?.refs.length).toBe(2);
      });
      const { f, connect } = again();
      await settle();
      expect(f.workspaces.focus()).toStrictEqual(A);
      await connect();
      expect(f.workspaces.focus()).toStrictEqual(D2);
      expect(f.workspaces.shownContent()?.kind).toBe(
        on === "page" ? "browser" : "term",
      );
    },
  );

  it.each([false, true])(
    "待つ間は、仮に入ったワークスペースのページを出さず、つながったら戻す。待つ間に操作したら（%s）、ターミナルのまま",
    async (touch) => {
      let page = "";
      let pages: StoredTabs | undefined;
      const again = await quitOnRemote(async ({ f }) => {
        await showTerm(f, "a");
        await f.apps.pages.openUrlFor(LOCAL, URL, "a");
        await settle();
        page = f.apps.pages.shownBrowserTab()!.id;
        pages = storedPage(f);
        await showTerm(f, "d2", "dev");
      });
      const { f, connect } = again({ pages });
      await settle();
      expect(f.workspaces.focus()).toStrictEqual(A);
      expect(f.apps.pages.shownBrowserTab()).toBeUndefined();
      paneFocused(f);
      if (touch) f.lastTab.touched();
      await connect();
      expect(f.workspaces.focus()).toStrictEqual(touch ? A : D2);
      if (!touch) await goTo(f, "a");
      expect(f.workspaces.focus()).toStrictEqual(A);
      expect(f.apps.pages.shownBrowserTab()?.id).toBe(touch ? undefined : page);
    },
  );

  it("その先のワークスペースのページを出したまま終えたら、つながってから、そのページに戻る", async () => {
    let page = "";
    const again = await quitOnRemote(async ({ f }) => {
      await f.apps.pages.openUrlFor("dev", URL, "d2");
      await settle();
      page = f.apps.pages.shownBrowserTab()!.id;
    });
    const { f, connect } = again();
    await settle();
    expect(f.workspaces.focus()).toStrictEqual(A);
    await connect();
    expect(f.workspaces.focus()).toStrictEqual(D2);
    expect(f.apps.pages.shownBrowserTab()?.id).toBe(page);
  });
});

describe("ページのタブを出したまま終えたあとの起動", () => {
  const serves = onLocal(["a", "b"]);

  it.each([false, true])(
    "そのページを出す。ターミナルの無いワークスペースでも（%s）同じ。内蔵ブラウザを使わない設定にしたら、ターミナルのタブを出す",
    async (alone) => {
      const store = memoryStore();
      const x = await start({ store, serves, browser: true });
      if (alone) x.f.workspaces.createBrowserWorkspace();
      await x.f.apps.pages.openUrlFor(LOCAL, URL, "a");
      await settle();
      const page = x.f.apps.pages.shownBrowserTab()!.id;
      const at = x.f.workspaces.currentId();
      const stored = storedPage(x.f);
      x.quit();
      // 覚えたままなので、その次の起動でも同じ
      for (let i = 0; i < 2; i++) {
        const y = await start({ store, serves, browser: true, stored });
        expect(y.f.apps.pages.shownBrowserTab()?.id).toBe(page);
        expect(y.f.workspaces.currentId()).toBe(at);
        y.quit();
      }
      const off = await start({ store, serves, stored });
      expect(off.f.apps.pages.shownBrowserTab()).toBeUndefined();
      expect(off.f.workspaces.focus()).toStrictEqual(A);
    },
  );

  it.each(["browser", "db"] as const)(
    "裏のワークスペースで出していたページ（%s）は、起動したあとも、そのワークスペースで出す",
    async (kind) => {
      const store = memoryStore();
      const x = await start({ store, serves, browser: true });
      const a = workspaceOf(x.f, "a").id;
      if (kind === "browser") await x.f.apps.pages.openUrlFor(LOCAL, URL, "a");
      else {
        const ref = {
          kind,
          id: "db1",
          target: LOCAL,
          connection: "main",
        } as const;
        x.f.workspaces.setGws((s) => addPage(s, a, ref));
        x.f.tabs.activateTab(a, ref);
      }
      await settle();
      const shown = x.f.workspaces.shownContent()!;
      expect(shown.kind).toBe(kind);
      const stored = storedPage(x.f);
      await showTerm(x.f, "b");
      x.quit();

      const { f } = await start({ store, serves, browser: true, stored });
      expect(f.workspaces.currentId()).toBe(workspaceOf(f, "b").id);
      expect(f.workspaces.shownContent()?.kind).toBe("term");
      await goTo(f, "a");
      expect(f.workspaces.currentId()).toBe(a);
      expect(refKey(f.workspaces.shownContent()!)).toBe(refKey(shown));
    },
  );
});

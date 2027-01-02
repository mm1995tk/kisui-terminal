// 別のワークスペース・タブへ移る流れ：kisui serve の返事を待って移る。待つ間にしたことと行き違っても、人が最後に選んだ所にいる。
import { assert, describe, expect, it } from "vitest";

import { LOCAL } from "../src/features/sessions/native.ts";
import { moveTabTo } from "../src/features/workspaces/membership.ts";
import {
  browserKey,
  refKey,
  termKey,
} from "../src/features/workspaces/model.ts";
import { createTypeahead } from "../src/features/workspaces/typeahead.ts";
import {
  gate,
  joinPanes,
  leafOf,
  onLocal,
  openPage,
  settle,
  start,
} from "./support/features.ts";

const key = (ws: string) => termKey(LOCAL, ws);

/** ローカルに a・b・c があり a にいる。hold(id) は id へ移る返事を待たせ、答える関数を返す。 */
async function moving() {
  const focusWait = new Map<string, Promise<void>>();
  const x = await start({
    browser: true,
    serves: onLocal(["a", "b", "c"], { focusWait }),
  });
  const { f, ui } = x;
  const hold = (id: string) => {
    const g = gate();
    focusWait.set(id, g.passed);
    const answer = (how: () => void) => async () => {
      focusWait.delete(id);
      how();
      await settle();
    };
    return {
      reply: answer(g.open),
      refuse: answer(() => g.refuse("refused")),
    };
  };
  const page = async () => browserKey(await openPage(f));
  ui.length = 0;
  return {
    f,
    ui,
    hooks: x.hooks,
    serve: x.serve(LOCAL),
    hold,
    /** 内蔵ブラウザのタブを足して出す（キーは browserKey） */
    page,
    /** キーで n 番目（0 から）・次・前のワークスペースへ */
    nth: (arg: number) => f.commands.runCommand({ id: "workspace.nth", arg }),
    step: (arg: "next" | "prev") =>
      f.commands.runCommand({ id: "workspace.step", arg }),
    /** 使っているターミナルのタブ */
    at: () => f.workspaces.focus()?.id,
    /** 出しているタブ */
    shown: () => refKey(f.workspaces.shownContent()!),
    close: (page: string) =>
      f.tabs.closeContent({ kind: "browser", id: idOf(page) }),
  };
}
type Moving = Awaited<ReturnType<typeof moving>>;

/** browserKey のタブの id */
const idOf = (page: string) => page.slice(browserKey("").length);

describe("移る返事", () => {
  it("来るまでは前のワークスペースのまま。来たら移って、キーを向ける。直前のワークスペースへも戻れる", async () => {
    const { f, ui, serve, hold, nth, at } = await moving();
    const b = hold("b");
    nth(1);
    await settle();
    expect(at()).toBe("a");
    expect(f.workspaces.switchingTo()).toBe(key("b"));
    expect(ui).toStrictEqual([]);
    await b.reply();
    expect(at()).toBe("b");
    expect(serve.focus).toBe("b");
    expect(f.workspaces.switchingTo()).toBeUndefined();
    expect(ui).toStrictEqual(["focusTerminal"]);
    f.commands.runCommand({ id: "workspace.last" });
    await settle();
    expect(at()).toBe("a");
  });

  it("続けて選んだら、返事の順によらず、最後に選んだものに移る", async () => {
    for (const order of [
      ["c", "b"],
      ["b", "c"],
    ] as const) {
      const { f, ui, hold, nth, at } = await moving();
      const waits = { b: hold("b"), c: hold("c") };
      nth(1);
      nth(2);
      await settle();
      for (const id of order) await waits[id].reply();
      expect(at(), order.join()).toBe("c");
      expect(f.focusError()).toBeNull();
      expect(ui.filter((c) => c === "focusTerminal").length).toBe(1);
    }
  });

  it("前に選んだものの失敗は知らせない。最後に選んだものの失敗は知らせ、元の所に留まり、次の操作はできる", async () => {
    const { f, hold, nth, at } = await moving();
    const waits = { b: hold("b"), c: hold("c") };
    nth(1);
    nth(2);
    await settle();
    await waits.b.refuse();
    expect(f.focusError()).toBeNull();
    expect(f.workspaces.switchingTo()).toBe(key("c"));
    await waits.c.refuse();
    expect(f.focusError()).not.toBeNull();
    expect(f.workspaces.switchingTo()).toBeUndefined();
    expect(at()).toBe("a");
    nth(1);
    await settle();
    expect(at()).toBe("b");
    expect(f.focusError()).toBeNull();
  });

  it("移るのをやめたら（cancelSwitch）、kisui serve のフォーカスも戻す。返事が来ても移らず、失敗も知らせない", async () => {
    for (const answer of ["reply", "refuse"] as const) {
      const { f, serve, hold, nth, at } = await moving();
      const b = hold("b");
      nth(1);
      await settle();
      const asked = () =>
        serve.methods.filter((m) => m === "workspace.focus").length;
      const before = asked();
      f.workspaces.cancelSwitch();
      expect(f.workspaces.switchingTo()).toBeUndefined();
      await settle();
      expect(asked()).toBe(before + 1);
      expect(serve.focus).toBe("a");
      await b[answer]();
      expect(at(), answer).toBe("a");
      expect(f.focusError(), answer).toBeNull();
    }
  });
});

describe("キーで続けて移るときの起点", () => {
  it("向かっている先から数える。返事が済めば、今いる所から数える", async () => {
    const { hold, step, at } = await moving();
    const b = hold("b");
    step("next");
    step("next");
    await settle();
    expect(at()).toBe("c");
    await b.reply();
    expect(at()).toBe("c");
    step("prev");
    await settle();
    expect(at()).toBe("b");
  });

  it("押して移る途中でも、途中で別の所を押しても、最後に選んだ所から数える", async () => {
    const first = await moving();
    first.hold("b");
    first.nth(1);
    await settle();
    first.step("next");
    await settle();
    expect(first.at()).toBe("c");

    const second = await moving();
    second.hold("b");
    second.hold("c");
    second.step("next");
    await settle();
    second.nth(2);
    await settle();
    second.step("next");
    await settle();
    expect(second.at()).toBe("a");
    expect(second.f.workspaces.switchingTo()).toBeUndefined();
  });

  it("途中でターミナルの無いワークスペースに着いたら、次はそこから数える", async () => {
    const { f, hold, step, at } = await moving();
    const made = f.workspaces.createEmptyWorkspace("empty");
    assert("id" in made);
    const c = hold("c");
    for (let i = 0; i < 3; i++) {
      step("next");
      await settle();
    }
    expect(f.workspaces.currentId()).toBe(made.id);
    step("next");
    await settle();
    expect(at()).toBe("a");
    await c.reply();
    expect(at()).toBe("a");
  });
});

/** a のターミナルとページを並べた Tab を出し、ページにキーを向ける。並べた 2 つの Pane を返す */
async function mixed({ f, page }: Moving) {
  const home = f.workspaces.currentId()!;
  const web = await page();
  const term = leafOf("a");
  await joinPanes(f, home, term, web);
  expect(f.tabPanes.shown()?.active).toBe(web);
  return { web, term };
}

/** ターミナルのタブ a を上下の Pane に分け、上にキーを向ける。2 つの Pane を返す */
async function split({ f, serve }: Moving) {
  serve.workspaces = serve.workspaces.map((w) =>
    w.id === "a" ? { ...w, terms: ["t-a", "t-a2"] } : w,
  );
  serve.notify("workspace.changed", { updated: [serve.workspaces[0]] });
  await settle();
  const upper = leafOf("a");
  expect(f.tabPanes.activate(upper)).toBe(true);
  return { upper, lower: leafOf("a", "t-a2") };
}

describe("b へ移る返事を待つ間に", () => {
  /** 前もって用意をし、待つ間にすることを返す */
  type Case = [string, (x: Moving) => Promise<() => unknown>];

  it.each<Case>([
    [
      "ターミナルの無いワークスペースを選んだ",
      async ({ f, nth }) => {
        f.workspaces.createEmptyWorkspace("empty");
        return () => nth(3);
      },
    ],
    [
      "今いるワークスペースのページを選んだ",
      async ({ f, page }) => {
        const gid = f.workspaces.currentId()!;
        const web = await page();
        f.tabs.selectTab(gid, key("a"));
        return () => f.tabs.selectTab(gid, web);
      },
    ],
    ["新しいページを開いた", async ({ page }) => page],
    [
      "URL のページを開いた",
      async ({ f }) => {
        const g = f.workspaces.currentGws()!;
        return () => f.tabs.newBrowserTabAt(g, "https://example.com/");
      },
    ],
    [
      "並べた別の Pane を選んだ",
      async (x) => {
        const { term } = await mixed(x);
        return () => x.f.tabPanes.activate(term);
      },
    ],
    [
      "同じターミナルのタブの別の Pane を選んだ",
      async (x) => {
        const { lower } = await split(x);
        return () => x.f.tabPanes.activate(lower);
      },
    ],
  ])("人が%sら、返事が来ても、そこにいる", async (_, prepare) => {
    const x = await moving();
    const act = await prepare(x);
    await settle();
    const where = () => ({
      gws: x.f.workspaces.currentId(),
      tab: x.f.workspaces.shownContent(),
      pane: x.f.tabPanes.shown()?.active,
    });
    const before = where();
    const b = x.hold("b");
    x.nth(1);
    await settle();
    await act();
    await settle();
    const chosen = where();
    expect(chosen).not.toStrictEqual(before);
    expect(x.serve.focus).toBe("a");
    await b.reply();
    expect(where()).toStrictEqual(chosen);
  });

  it.each<Case>([
    [
      "出していたページのタブが閉じて、隣のページを出した",
      async ({ page, close }) => {
        await page();
        const last = await page();
        return () => close(last);
      },
    ],
    [
      "最後のページのタブが閉じて、ターミナルのタブを出した",
      async ({ page, close }) => {
        const only = await page();
        return () => close(only);
      },
    ],
    [
      "並べた Tab の、今の Pane にキーが向き直した",
      async (x) => {
        const { web } = await mixed(x);
        return () => x.f.tabPanes.activate(web);
      },
    ],
    [
      "分けたターミナルの、今の Pane にキーが向き直した",
      async (x) => {
        const { upper } = await split(x);
        return () => x.f.tabPanes.activate(upper);
      },
    ],
  ])("%sだけなら、頼んだ移動を続ける", async (_, prepare) => {
    const x = await moving();
    const home = x.f.workspaces.currentId();
    const act = await prepare(x);
    await settle();
    const b = x.hold("b");
    x.nth(1);
    await settle();
    await act();
    await settle();
    expect(x.f.workspaces.currentId()).toBe(home);
    expect(x.f.workspaces.switchingTo()).toBe(key("b"));
    await b.reply();
    expect(x.at()).toBe("b");
    expect(x.f.workspaces.currentId()).not.toBe(home);
  });
});

describe("ページと、ターミナルのタブの間", () => {
  it("移ったあとに、前のワークスペースで出していたページのタブが閉じても、今いる所に留まる", async () => {
    const { f, page, close, nth, at } = await moving();
    const home = f.workspaces.currentId();
    const web = await page();
    nth(1);
    await settle();
    expect(at()).toBe("b");
    close(web);
    await settle();
    expect(at()).toBe("b");
    expect(f.workspaces.currentId()).not.toBe(home);
  });

  it("ページから同じワークスペースのターミナルのタブへ移れなければ、元のページに戻る", async () => {
    const { f, hold, page, nth, at, shown } = await moving();
    const gid = f.workspaces.currentId()!;
    f.workspaces.setGws((s) => moveTabTo(s, key("b"), gid, null)!);
    const web = await page();

    const b = hold("b");
    f.tabs.selectTab(gid, key("b"));
    await settle();
    expect(shown()).toBe(key("a")); // 待つ間は、ページを隠しておく
    await b.refuse();
    expect(shown()).toBe(web);

    // 待つ間に別の所へ移り直して、それも断られたとき
    const waits = { b: hold("b"), c: hold("c") };
    f.tabs.selectTab(gid, key("b"));
    await settle();
    nth(2); // b を移したあとの空のワークスペースの次
    await settle();
    await waits.c.refuse();
    expect(shown()).toBe(web);
    await waits.b.reply();
    expect(at()).toBe("a");
    expect(shown()).toBe(web);
  });

  it("つながっていないマシンのターミナルのタブを選んでも、出していたページのまま", async () => {
    const { f, page, shown } = await moving();
    const gid = f.workspaces.currentId()!;
    const web = await page();
    await f.sessions.disconnect(LOCAL);
    await settle();
    f.tabs.selectTab(gid, key("a"));
    await settle();
    expect(f.focusError()).toBeTruthy();
    expect(shown()).toBe(web);
  });
});

describe("移っている間に打ったキー（typeahead.ts）", () => {
  it("行き先は、人が選んだ移動の返事を待つ間だけ、移る先になる", async () => {
    const { f, hold, nth, step } = await moving();
    const to = () => f.workspaces.typingTo();
    expect(to()).toBeUndefined();
    const waits = { b: hold("b"), c: hold("c") };
    step("next");
    expect(to()).toBe(key("b"));
    step("next");
    expect(to()).toBe(key("c"));
    await waits.b.reply();
    expect(to()).toBe(key("c"));
    await waits.c.refuse();
    expect(to()).toBeUndefined();
    const b = hold("b");
    nth(1);
    expect(to()).toBe(key("b"));
    await b.reply();
    expect(to()).toBeUndefined();
    // kisui のコマンドなどで移るときは、打ったキーを取らない
    const c = hold("c");
    void f.workspaces.moveFocus({ target: LOCAL, id: "c" }, "app");
    expect(f.workspaces.switchingTo()).toBe(key("c"));
    expect(to()).toBeUndefined();
    await c.reply();
  });

  it.each<
    [string, (x: Moving, b: ReturnType<Moving["hold"]>) => Promise<void>]
  >([
    ["断られた", (_, b) => b.refuse()],
    [
      "ページのタブを開いてやめた",
      async (x, b) => {
        x.f.commands.runCommand({ id: "browser.new" });
        await b.reply();
      },
    ],
    [
      "kisui のコマンドの移動に代わられた",
      async (x, b) => {
        await x.f.workspaces.moveFocus({ target: LOCAL, id: "c" }, "app");
        await b.reply();
      },
    ],
  ])(
    "前の移動が終わった（%s）あと、もう一度移ると、前に打ったキーは打たない",
    async (_, end) => {
      const x = await moving();
      const { f, hooks, hold, nth, at } = x;
      const typed: string[] = [];
      const t = createTypeahead<string>({
        movingTo: f.workspaces.typingTo,
        shown: () => {
          const r = f.workspaces.shownContent();
          return r?.kind === "term" ? termKey(r.target, r.ws) : undefined;
        },
        replay: (k) => typed.push(`${at()}:${k}`),
      });
      hooks.gaveUp = t.gaveUp;
      t.focusing();
      t.focused(true);
      const b = hold("b");
      nth(1);
      await settle();
      expect(t.take("x")).toBe(true);
      await end(x, b);
      expect(at()).not.toBe("b");
      const again = hold("b");
      nth(1);
      await settle();
      expect(t.take("y")).toBe(true);
      await again.reply();
      expect(at()).toBe("b");
      t.focusing();
      t.focused(true);
      expect(typed).toStrictEqual(["b:y"]);
    },
  );
});

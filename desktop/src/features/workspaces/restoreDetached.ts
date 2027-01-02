// 前の起動で Detached Window（タブを 1 つ表示する別の Window。#606）にあったタブを、次の起動で Detached Window に開き直す（#616）。
// 設計は docs/design の Detached Window の設計の「保存の形」。
// 覚えるのは native 側（detached_place.rs）：Detached Window にあるタブと、その Window の位置と大きさ。ここは、native 側が覚えていたタブ
// （位置と大きさは native 側が持ったまま）が戻ったら、ふつうの「移す」命令を呼ぶ。native 側は、その Window を前の位置と大きさで作る。
// - タブが戻るのを待つ：Terminal tab はマシンにつながって、そのマシンの kisui serve のワークスペースの一覧が届いてから。
//   Database tab はマシンにつながってから。Browser tab は覚えていたタブを読み終えて、ページを作ってから。
// - タブが無くなっていた・移せなかったら、native 側に捨てさせる（Detached Window は開かない）。つながらないマシンのタブは待ったまま
//   （native 側は、開き直していないタブも書くので、次の起動でまた待つ）。
// - 1 つの Tab に並べていた中身（#753）は、全部が戻るのを待って、1 つの Window に一緒に開き直す（どれを並べているかは、GUI のワークスペースの
//   記録が決める。native 側は中身を 1 つずつ覚えている）。どれか 1 つでも開き直せなければ、どれも開き直さない。
// 画面にも Tauri にも触らない。native 側とのやりとりは受け取った RestoreDetachedOs で行い、本物は infrastructure/tauri/restoreDetached.ts にある。
import { createEffect, createSignal, onMount, untrack } from "solid-js";

import type { TabRef } from "./model.ts";

/** 前の起動で Detached Window にあったタブ（native 側の SavedTab と同じ形。種類の名前は TabRef と同じ）。 */
export type SavedTab =
  | { kind: "browser"; id: string }
  | { kind: "term"; machine: string; workspace: string }
  | { kind: "db"; id: string };

/** native 側とのやりとり（本物は infrastructure/tauri/restoreDetached.ts）。 */
export interface RestoreDetachedOs {
  /** 前の起動で Detached Window にあって、まだ開き直していないタブ。 */
  saved(): Promise<SavedTab[]>;
  /** 開き直さないタブを捨てさせる（タブが無くなっていた・移せなかった）。 */
  drop(tab: SavedTab): Promise<void>;
}

/** 今の様子（どれも signal として読める）。 */
export interface RestoreView {
  /** GUI のワークスペースにあるタブ全部 */
  tabs: () => readonly TabRef[];
  /** tab と 1 つの Tab に並べている中身（tab も入る。並べていなければ tab だけ） */
  members: (tab: TabRef) => readonly TabRef[];
  /** 内蔵ブラウザのタブを使うか（設定の [gui.browser] enabled） */
  browser: boolean;
  /** 覚えていたブラウザのタブを読み終えたか */
  browserReady: () => boolean;
  /** ブラウザのタブ id の、開いている URL（無いタブは undefined。新しいタブのページは空の文字） */
  browserUrl: (id: string) => string | undefined;
  /** マシンにつながっているか */
  connected: (machine: string) => boolean;
  /** マシンの kisui serve のワークスペースの id（一覧がまだ届いていなければ undefined） */
  serveWorkspaces: (machine: string) => readonly string[] | undefined;
  /** タブを今持っている Detached Window のラベル（Main Window にあれば undefined） */
  holder: (tab: TabRef) => string | undefined;
}

/** 覚えていたタブを、今どうするか：待つ・捨てる・開き直す（そのタブ）。 */
export type RestoreStep =
  | { kind: "wait" }
  | { kind: "drop" }
  | { kind: "open"; tab: TabRef };

const WAIT: RestoreStep = { kind: "wait" };
const DROP: RestoreStep = { kind: "drop" };

/** タブを、native 側が覚える形にする。空のタブは、Detached Window に出せないので、覚えることが無い（空の並び）。 */
function savedOf(r: TabRef): SavedTab[] {
  if (r.kind === "empty") return [];
  return r.kind === "term"
    ? [{ kind: "term", machine: r.target, workspace: r.ws }]
    : [{ kind: r.kind, id: r.id }];
}

/** 覚えていたタブ saved を、今の様子 v で、どうするか決める。並べている中身があれば、全部が開き直せるようになるまで待つ。 */
export function restoreStep(saved: SavedTab, v: RestoreView): RestoreStep {
  const step = stepOne(saved, v);
  if (step.kind !== "open") return step;
  const rest = v
    .members(step.tab)
    .flatMap(savedOf)
    .map((s) => stepOne(s, v));
  return (
    rest.find((s) => s.kind === "drop") ??
    rest.find((s) => s.kind === "wait") ??
    step
  );
}

function stepOne(saved: SavedTab, v: RestoreView): RestoreStep {
  // Terminal tab は、kisui serve のワークスペースの一覧で決める（GUI のワークスペースの記録に無くても、一覧にあれば、
  // 記録に入れ直される。reconcile）。一覧が届くまでは待つ
  if (saved.kind === "term") {
    if (!v.connected(saved.machine)) return WAIT;
    const list = v.serveWorkspaces(saved.machine);
    if (list === undefined) return WAIT;
    if (!list.includes(saved.workspace)) return DROP;
  }
  const tab = v
    .tabs()
    .find((r) =>
      saved.kind === "term"
        ? r.kind === "term" &&
          r.target === saved.machine &&
          r.ws === saved.workspace
        : r.kind === saved.kind && r.id === saved.id,
    );
  if (!tab) {
    // Terminal tab は、GUI のワークスペースの記録に入るのを待つ。ほかのタブの記録は起動のときに読んであるので、無いタブは閉じたタブ
    return saved.kind === "term" ? WAIT : DROP;
  }
  // もう Detached Window にある（画面を読み込み直した・利用者が先に移した）
  if (v.holder(tab) !== undefined) return DROP;
  switch (tab.kind) {
    case "browser": {
      if (!v.browser) return DROP;
      if (!v.browserReady()) return WAIT;
      const url = v.browserUrl(tab.id);
      // ページの無い、新しいタブのページは移せない
      return url ? { kind: "open", tab } : DROP;
    }
    case "db":
      return v.connected(tab.target) ? { kind: "open", tab } : WAIT;
    case "empty":
      return DROP;
    case "term":
      // つながっていて、一覧にあることは上で確かめた
      return { kind: "open", tab };
  }
}

/** 覚えていたタブを見分ける字。 */
function savedKey(t: SavedTab): string {
  return t.kind === "term"
    ? `term\n${t.machine}\n${t.workspace}`
    : `${t.kind}\n${t.id}`;
}

/** DetachedRestorer が受け取るもの。 */
export interface RestorerDeps {
  os: RestoreDetachedOs;
  view: RestoreView;
  /** タブを Detached Window へ移す（native 側が、覚えていた位置と大きさで作る） */
  open: (tab: TabRef) => Promise<void>;
  /** まだ開き直していないタブが変わった（run を呼び直す） */
  onChange: () => void;
}

/** 覚えていたタブを開き直す手順（Solid に頼らない部分。createRestoreDetached がつなぐ）。 */
export class DetachedRestorer {
  /** まだ開き直していないタブ（native 側から聞いたもの。開き直した・捨てたら外す） */
  private pending: SavedTab[] = [];
  /** 開き直している途中のタブ（同じタブを 2 度移さない） */
  private readonly busy = new Set<string>();

  private readonly deps: RestorerDeps;

  constructor(deps: RestorerDeps) {
    this.deps = deps;
  }

  /** native 側に、覚えていたタブを聞く（起動のあとに 1 回）。 */
  async load(): Promise<void> {
    try {
      this.pending = await this.deps.os.saved();
    } catch (e) {
      console.warn("detached windows:", e);
      return;
    }
    this.deps.onChange();
  }

  /** 今の様子で、戻ったタブを開き直し、無くなったタブを捨てる。様子（view）が変わるたびに呼ぶ。 */
  run(): void {
    for (const saved of [...this.pending]) {
      if (this.busy.has(savedKey(saved))) continue;
      const step = restoreStep(saved, this.deps.view);
      if (step.kind === "wait") continue;
      if (step.kind === "drop") {
        this.drop(saved);
        continue;
      }
      // 並べている中身は、一緒に移る
      const together = this.deps.view.members(step.tab).flatMap(savedOf);
      for (const t of together) this.busy.add(savedKey(t));
      this.deps.open(step.tab).then(
        // native 側は、Window を作るときに覚えていたものを使い終えている
        () => together.forEach((t) => this.done(t)),
        (e: unknown) => {
          console.warn("detached windows:", e);
          together.forEach((t) => this.drop(t));
        },
      );
    }
  }

  private done(t: SavedTab): void {
    const key = savedKey(t);
    this.busy.delete(key);
    this.pending = this.pending.filter((x) => savedKey(x) !== key);
  }

  private drop(t: SavedTab): void {
    this.done(t);
    this.deps.os.drop(t).catch(() => {});
  }
}

/** 覚えていたタブを開き直すのを始める。Solid の所有者の中で、Main Window の画面で呼ぶ。 */
export function createRestoreDetached(deps: {
  os: RestoreDetachedOs;
  view: RestoreView;
  /** タブを Detached Window へ移す（native 側が、覚えていた位置と大きさで作る）。Browser tab は、先にページを作ってから移す */
  open: (tab: TabRef) => Promise<void>;
}): void {
  const [loaded, setLoaded] = createSignal(0);
  const restorer = new DetachedRestorer({
    os: deps.os,
    view: deps.view,
    open: (tab) => untrack(() => deps.open(tab)),
    onChange: () => setLoaded((n) => n + 1),
  });
  onMount(() => void restorer.load());
  // 様子（view の signal）が変わるたびに見直す。移す・捨てるのは、ここで読む signal に数えない
  createEffect(() => {
    loaded();
    restorer.run();
  });
}

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;

  const BROWSER: TabRef = { kind: "browser", id: "b1" };
  const TERM: TabRef = { kind: "term", target: "@local", ws: "1", title: "t" };
  const DB: TabRef = { kind: "db", id: "db1", target: "m", connection: "c" };

  const S_BROWSER: SavedTab = { kind: "browser", id: "b1" };
  const S_TERM: SavedTab = { kind: "term", machine: "@local", workspace: "1" };
  const S_DB: SavedTab = { kind: "db", id: "db1" };

  function view(over: Partial<RestoreView> = {}): RestoreView {
    return {
      tabs: () => [BROWSER, TERM, DB],
      members: (t) => [t],
      browser: true,
      browserReady: () => true,
      browserUrl: () => "https://example.com/",
      connected: () => true,
      serveWorkspaces: () => ["1"],
      holder: () => undefined,
      ...over,
    };
  }

  describe("前の起動で Detached Window にあったタブを開き直す（#616）", () => {
    it("タブが戻っていれば開き直す", () => {
      for (const [saved, tab] of [
        [S_BROWSER, BROWSER],
        [S_TERM, TERM],
        [S_DB, DB],
      ] as const)
        expect(restoreStep(saved, view())).toStrictEqual({ kind: "open", tab });
    });

    it("Terminal tab は、マシンにつながって、ワークスペースの一覧が届くまで待つ", () => {
      expect(restoreStep(S_TERM, view({ connected: () => false })).kind).toBe(
        "wait",
      );
      expect(
        restoreStep(S_TERM, view({ serveWorkspaces: () => undefined })).kind,
      ).toBe("wait");
      // 一覧にあるが、まだ GUI のワークスペースの記録に入っていない（reconcile を待つ）
      expect(restoreStep(S_TERM, view({ tabs: () => [] })).kind).toBe("wait");
    });

    it("Terminal tab のワークスペースが kisui serve の一覧に無ければ捨てる", () => {
      expect(
        restoreStep(S_TERM, view({ serveWorkspaces: () => ["2"] })).kind,
      ).toBe("drop");
    });

    it("Database tab は、マシンにつながるまで待つ", () => {
      expect(restoreStep(S_DB, view({ connected: () => false })).kind).toBe(
        "wait",
      );
    });

    it("Browser tab は、覚えていたタブを読み終えるまで待つ。新しいタブのページと、内蔵ブラウザを使わないときは捨てる", () => {
      expect(
        restoreStep(S_BROWSER, view({ browserReady: () => false })).kind,
      ).toBe("wait");
      expect(restoreStep(S_BROWSER, view({ browserUrl: () => "" })).kind).toBe(
        "drop",
      );
      expect(
        restoreStep(S_BROWSER, view({ browserUrl: () => undefined })).kind,
      ).toBe("drop");
      expect(restoreStep(S_BROWSER, view({ browser: false })).kind).toBe(
        "drop",
      );
    });

    it("無くなったタブと、もう Detached Window にあるタブは捨てる", () => {
      expect(restoreStep(S_DB, view({ tabs: () => [] })).kind).toBe("drop");
      expect(restoreStep(S_BROWSER, view({ tabs: () => [] })).kind).toBe(
        "drop",
      );
      expect(restoreStep(S_DB, view({ holder: () => "detached-1" })).kind).toBe(
        "drop",
      );
    });

    it("タブが戻ったら 1 度だけ移し、無くなったタブ・移せなかったタブは native 側に捨てさせる", async () => {
      const calls: string[] = [];
      let connected = false;
      const r = new DetachedRestorer({
        os: {
          saved: async () => [S_TERM, S_DB, { kind: "browser", id: "gone" }],
          drop: async (t) =>
            void calls.push(`drop ${t.kind === "term" ? t.workspace : t.id}`),
        },
        view: view({ connected: () => connected }),
        open: async (t) => {
          calls.push(`open ${t.kind}`);
          if (t.kind === "db") throw new Error("cannot");
        },
        onChange: () => {},
      });
      await r.load();
      r.run();
      // つながる前：無くなったタブだけ捨てる
      expect(calls).toStrictEqual(["drop gone"]);
      connected = true;
      r.run();
      // 移している途中に見直しても、2 度は移さない
      r.run();
      await new Promise((res) => setTimeout(res, 0));
      r.run();
      expect(calls).toStrictEqual([
        "drop gone",
        "open term",
        "open db",
        "drop db1",
      ]);
    });
  });

  describe("1 つの Tab に並べていた中身を、一緒に開き直す（#753）", () => {
    const members = () => [TERM, BROWSER];

    it("全部が開き直せるようになるまで待ち、1 つでも開き直せなければ、どれも開き直さない", () => {
      const step = (over: Partial<RestoreView>) =>
        restoreStep(S_BROWSER, view({ members, ...over })).kind;
      expect(step({})).toBe("open");
      expect(step({ serveWorkspaces: () => undefined })).toBe("wait");
      expect(step({ serveWorkspaces: () => [] })).toBe("drop");
    });

    it("中身ごとに覚えていても、移すのは 1 回だけ", async () => {
      const opened: TabRef[] = [];
      const dropped: SavedTab[] = [];
      const r = new DetachedRestorer({
        os: {
          saved: async () => [S_TERM, S_BROWSER],
          drop: async (t) => void dropped.push(t),
        },
        view: view({ members }),
        open: async (t) => void opened.push(t),
        onChange: () => r.run(),
      });
      await r.load();
      await new Promise((f) => setTimeout(f, 0));
      r.run();
      expect(opened).toStrictEqual([TERM]);
      expect(dropped).toStrictEqual([]);
    });
  });
}

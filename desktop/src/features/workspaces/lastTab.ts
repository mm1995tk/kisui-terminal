// 選んでいるタブを覚え、次に起動したとき、そのタブに戻る。
//
// 起動した直後に入る先は、つながったマシンの kisui serve のフォーカスから決まる（controller.ts の adoptServeFocus）。ssh の先のマシンは
// 「ローカル」より後につながるので、ssh の先のタブを選んでいても、先に「ローカル」のタブに入る。入ると、そのワークスペースで最後に
// 使ったターミナルのタブ（Gws.term）も書き換わり、選んでいたタブはどこにも残らない。そこで、選んでいたタブを別に覚えておき、
// そのマシンにつながって一覧に出てから、戻る。
// - 戻るのを待つ間にアプリが自分で入ったタブは、仮に出しているだけなので、覚えない（つながる前に終了しても、次の起動でまた待つ）。
// - 待つ間に、出ているタブを見て人が何か操作した・人が（`kisui` コマンドからでも）タブを選んだ・作ったら、もう戻らない（見ているものを、
//   後から替えない）。そのとき出しているタブを覚える。どのタブもまだ出ていない間に選んだときも同じ。
// - ページのタブ（ブラウザ・DB・空のタブ）を出している間は、そのページと、同じワークスペースのターミナルのタブを覚える。ページが
//   もう無ければ（シークレットのタブなど）、ターミナルのタブを出す。
// - ほかのワークスペースが出していたページのタブ（shownPages.ts）は、待つのが終わったときに戻す。待つ間に戻すと、仮に入ったワークスペースで
//   ページが出る。ページに打ったキーは touched に届かないので、操作している人を、つながったときに別のタブへ移してしまう。
//   仮に出していたタブを人が操作した・そこから人がほかへ移ったときは、そのワークスペースだけは、出していたタブのままにする。
import { batch, createEffect } from "solid-js";

import type { WorkspaceId } from "../../infrastructure/rpc/protocol.ts";
import type { KeyLike } from "../commands/guiKeys.ts";
import type { KeyValueStore } from "../keyValueStore.ts";
import type { Arrival } from "./controller.ts";
import { displayTabOf } from "./mixed.ts";
import {
  gwsOfTab,
  gwsOfTerm,
  refKey,
  type Gws,
  type GwsState,
  type PageRef,
  type TabRef,
} from "./model.ts";

/** ターミナルのタブ 1 つ（どのマシンの、どのワークスペースか）。 */
export interface LastTab {
  target: string;
  ws: WorkspaceId;
}

/** 覚えるもの。どちらも無ければ、選んでいるタブが無い。 */
export interface Remembered {
  /** 出しているターミナルのタブ。ページのタブを出しているなら、そのページの代わりに出せるもの */
  term?: LastTab;
  /** 出しているページのタブ（refKey）。ターミナルのタブを出していれば無し */
  page?: string;
}

/** localStorage に書く形（選んでいるタブが無ければ空の文字）。ターミナルのタブは、前の版と同じ欄に書く。 */
const encode = ({ term, page }: Remembered): string =>
  term || page !== undefined ? JSON.stringify({ ...term, page }) : "";

/** localStorage のキー。値は encode の文字。 */
export const LAST_TAB_KEY = "kisui-terminal.lastTab";

/** 記録を読む。無い・壊れている・読めないときは、空。 */
export function loadLastTab(store: KeyValueStore | undefined): Remembered {
  try {
    const raw = store?.getItem(LAST_TAB_KEY);
    if (!raw) return {};
    const v = JSON.parse(raw) as Partial<LastTab & Remembered> | null;
    return {
      ...(typeof v?.target === "string" && typeof v.ws === "string"
        ? { term: { target: v.target, ws: v.ws } }
        : {}),
      ...(typeof v?.page === "string" ? { page: v.page } : {}),
    };
  } catch {
    return {};
  }
}

function saveLastTab(store: KeyValueStore | undefined, value: string): void {
  try {
    store?.setItem(LAST_TAB_KEY, value);
  } catch {
    // 保存できなくても、今回は使える
  }
}

/**
 * ワークスペース g で shown を出しているとき、次の起動で戻るタブ。term は、shown がターミナルならそれ。ページなら、同じ Tab に並んでいる
 * ターミナル（mixed.ts）、無ければ、そのワークスペースで最後に使ったターミナル last。ターミナルが無いワークスペースなら無し。
 */
export function tabToRemember(
  g: Pick<Gws, "tabs" | "mixed">,
  shown: TabRef | undefined,
  last: LastTab | undefined,
): Remembered {
  if (!shown) return {};
  const beside = (displayTabOf(g, refKey(shown))?.refs ?? [shown]).filter(
    (r) => r.kind === "term",
  );
  const t =
    beside.find((r) => refKey(r) === refKey(shown)) ??
    beside.find((r) => r.target === last?.target && r.ws === last.ws) ??
    beside[0] ??
    last;
  return {
    ...(t ? { term: { target: t.target, ws: t.ws } } : {}),
    ...(shown.kind === "term" ? {} : { page: refKey(shown) }),
  };
}

/**
 * 打ったキー e が、kisui への操作か。修飾キーだけのキーと、アプリそのものを扱う Mac のキー（Cmd+Q 終了・Cmd+H 隠す・Cmd+M しまう）は、
 * 数えない（WebView は、OS のメニューより先にこれらを画面へ渡す。終了のキーで、覚えたタブを書き換えないように）。
 */
export function isOperationKey(e: KeyLike, mac: boolean): boolean {
  if (["Meta", "Control", "Alt", "Shift"].includes(e.key)) return false;
  return !(mac && e.metaKey && ["q", "h", "m"].includes(e.key.toLowerCase()));
}

/** createLastTab が返す持ち物。 */
export type LastTabKeeper = ReturnType<typeof createLastTab>;

/** 選んでいるタブを覚え、起動したときに、覚えていたタブに戻る。Solid の所有者の中で呼ぶ。 */
export function createLastTab(deps: {
  store: KeyValueStore | undefined;
  /** 記録にあるワークスペース。signal として読める（下の関数も、answering のほかはすべて） */
  gws: () => GwsState;
  /** 今いるワークスペース（起動した直後で、まだ無ければ undefined） */
  currentGws: () => Gws | undefined;
  /** 今いる所を最後に決めたのは、人か、アプリか（controller.ts の arrival。決めるたびに新しい値） */
  arrival: () => Arrival | undefined;
  /** 今出しているタブ（無ければ undefined） */
  shown: () => TabRef | undefined;
  /** 今いるワークスペースで最後に使ったターミナルのタブ */
  lastTerm: () => LastTab | undefined;
  /** マシン target につながっていれば、そのマシンのターミナルのタブ（kisui serve のワークスペース）の一覧。まだ分からなければ undefined */
  listOf: (target: string) => readonly WorkspaceId[] | undefined;
  /** マシン target が、起動してからつなぐマシンにあるか（つなぎ始めるまでは、いつも true） */
  known: (target: string) => boolean;
  /** 人が、つなぐための問い（ssh の質問・kisui を入れるか）に答えているところか */
  answering: () => boolean;
  /** 内蔵ブラウザのタブ id があるか。前の起動のタブをまだ読み終えていなければ undefined */
  hasBrowser: (id: string) => boolean | undefined;
  /** ワークスペース gid に入り、ページのタブ page を出す（省くと、ターミナルのタブ term） */
  show: (gid: string, term?: LastTab, page?: PageRef) => void;
  /** 前の起動で出していたページのタブを、それぞれのワークスペースで出す。except は、今出しているもののままにするワークスペース */
  restorePages: (except?: string) => void;
}) {
  const first = loadLastTab(deps.store);
  /** 覚えてある記録 */
  let saved = encode(first);
  /** 戻るのを待っているタブ（待っていなければ undefined） */
  let wanted = saved === "" ? undefined : first;
  /** 待つ間に、仮に出しているタブを指す字と、そのワークスペースの id（まだ何も出していなければ undefined） */
  let landed: { at: string; gid: string } | undefined;
  /** 仮に出しているタブに、アプリが入ったときの印（deps.arrival の値） */
  let landedBy: Arrival | undefined;

  const save = (t: Remembered) => {
    const next = encode(t);
    if (next === saved) return;
    saved = next;
    saveLastTab(deps.store, next);
  };

  /** 今出しているタブを指す字と、覚えるタブ。まだどのワークスペースにも入っていなければ undefined。 */
  const now = () => {
    const g = deps.currentGws();
    if (!g) return undefined;
    const shown = deps.shown();
    return {
      gid: g.id,
      at: `${g.id}\n${shown ? refKey(shown) : ""}`,
      tab: tabToRemember(g, shown, deps.lastTerm()),
    };
  };
  /** 待つのを終える。except は、前の起動で出していたページのタブに戻さないワークスペース */
  function stopWaiting(except?: string) {
    if (!wanted) return;
    wanted = undefined;
    deps.restorePages(except);
  }
  if (!wanted) deps.restorePages();
  /** 戻るのをやめ、今出しているタブを覚える。 */
  function settle(except?: string) {
    stopWaiting(except);
    const n = now();
    if (n) save(n.tab);
  }

  // 出しているタブが替わったら、覚える
  createEffect(() => {
    const n = now();
    const by = deps.arrival();
    // 人が選んだ。移り終えるのを待たない（返事を待つ間に ssh の先につながっても、戻らない）
    if (by?.by === "user") stopWaiting(landed?.gid);
    if (!n) return;
    if (wanted) {
      const arrived = encode(n.tab) === encode(wanted);
      // アプリが入った所を仮に出しているだけの間は、覚えない（アプリが入り直したら、そこが新しい仮の所）
      if (!arrived && (by !== landedBy || landed?.at === n.at)) {
        landed = { at: n.at, gid: n.gid };
        landedBy = by;
        return;
      }
      stopWaiting();
    }
    save(n.tab);
  });

  /** 待っているターミナルのタブ t のあるワークスペース。まだ分からなければ "wait"、もう無ければ undefined */
  const homeOf = (t: LastTab): Gws | "wait" | undefined => {
    const list = deps.listOf(t.target);
    // タブが閉じられていた・マシンが外されていた
    if (list ? !list.includes(t.ws) : !deps.known(t.target)) return undefined;
    return (list && gwsOfTerm(deps.gws(), t.target, t.ws)) ?? "wait";
  };
  /** 待っているページのタブ key と、そのワークスペース。返すものは homeOf と同じ */
  const pageOf = (
    key: string,
  ): { g: Gws; ref: PageRef } | "wait" | undefined => {
    const g = gwsOfTab(deps.gws(), key);
    const ref = g?.tabs.find((r) => refKey(r) === key);
    if (!g || !ref || ref.kind === "term") return undefined;
    const has = ref.kind !== "browser" || deps.hasBrowser(ref.id);
    return has === undefined ? "wait" : has ? { g, ref } : undefined;
  };
  // 待っているタブが出せるようになったら、戻る。ページも、ターミナルのタブのあるワークスペースなら、そのマシンにつながるのを待つ
  createEffect(() => {
    if (!wanted) return;
    const { term } = wanted;
    const home = term && homeOf(term);
    const page = wanted.page === undefined ? undefined : pageOf(wanted.page);
    if (home === "wait" || page === "wait") return;
    if (!home && !page) {
      settle();
      return;
    }
    // ページだけを別のワークスペースへ移していたら、ページのほうへ戻る
    const g = page?.g ?? home!;
    batch(() => {
      stopWaiting();
      deps.show(g.id, g.id === home?.id ? term : undefined, page?.ref);
    });
  });

  return {
    /** 人が何か操作した（キーを打った・画面を押した・スクロールした）。仮に出しているタブを見て操作したのなら、もう戻らない。 */
    touched(): void {
      if (wanted && landed && !deps.answering()) settle(landed.gid);
    },
  };
}

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;
  const { browserKey, termKey } = await import("./model.ts");

  const term = (target: string, ws: string): TabRef => ({
    kind: "term",
    target,
    ws,
    title: "",
  });
  const PAGE: TabRef = { kind: "browser", id: "t1" };

  describe("覚えるタブ（tabToRemember）", () => {
    const A = term("@local", "a");
    const D = term("dev", "d");
    const g = { tabs: [A, D, PAGE] };
    const last = { target: "@local", ws: "a" };

    it("ターミナルのタブを出していれば、それ", () => {
      expect(tabToRemember(g, D, last)).toStrictEqual({
        term: { target: "dev", ws: "d" },
      });
    });

    it("ページのタブなら、そのページと、最後に使ったターミナルのタブ。ターミナルが無ければ、ページだけ", () => {
      const page = browserKey("t1");
      expect(tabToRemember(g, PAGE, last)).toStrictEqual({ term: last, page });
      expect(tabToRemember({ tabs: [PAGE] }, PAGE, undefined)).toStrictEqual({
        page,
      });
      expect(tabToRemember({ tabs: [] }, undefined, undefined)).toStrictEqual(
        {},
      );
    });

    it("ターミナルと並べたページなら、最後に使ったものが別の Tab にあっても、並んでいるターミナル", () => {
      const mixed = {
        ...g,
        mixed: [
          {
            id: "m1",
            tree: {
              dir: "right" as const,
              ratio: 0.5,
              a: { pane: termKey("dev", "d") },
              b: { pane: browserKey("t1") },
            },
          },
        ],
      };
      expect(tabToRemember(mixed, PAGE, last)).toStrictEqual({
        term: { target: "dev", ws: "d" },
        page: browserKey("t1"),
      });
    });
  });

  describe("記録を読む（loadLastTab）", () => {
    const read = (v: string | null) =>
      loadLastTab({
        getItem: (k) => (k === LAST_TAB_KEY ? v : null),
        setItem: () => {},
      });

    it("無い・空・壊れている・形が違うなら、無い", () => {
      for (const v of [null, "", "{", "null", "[]", '{"target":"dev"}'])
        expect(read(v), String(v)).toStrictEqual({});
      expect(loadLastTab(undefined)).toStrictEqual({});
    });

    it("マシンとワークスペースと、ページを読む。前の版の、ページの無い記録も読める", () => {
      const term = { target: "dev", ws: "d" };
      expect(read('{"target":"dev","ws":"d","x":1}')).toStrictEqual({ term });
      expect(read('{"target":"dev","ws":"d","page":"p"}')).toStrictEqual({
        term,
        page: "p",
      });
      expect(read('{"page":"p"}')).toStrictEqual({ page: "p" });
    });
  });

  describe("操作に数えるキー（isOperationKey）", () => {
    const key = (k: string, metaKey = false) => ({
      key: k,
      metaKey,
      ctrlKey: false,
      altKey: false,
      shiftKey: false,
    });

    it("修飾キーだけのキーと、Mac の Cmd+Q・Cmd+H・Cmd+M は数えない", () => {
      for (const k of ["Meta", "Shift", "Control", "Alt"])
        expect(isOperationKey(key(k), true), k).toBe(false);
      for (const k of ["q", "Q", "h", "m"])
        expect(isOperationKey(key(k, true), true), k).toBe(false);
    });

    it("字・リーダー・Enter は数える", () => {
      expect(isOperationKey(key("q"), true)).toBe(true);
      expect(isOperationKey(key("Enter"), true)).toBe(true);
      expect(isOperationKey(key("k", true), true)).toBe(true);
    });
  });
}

// Detached Window の画面の、出している Tab の並びの持ち物（#753）。Main Window の画面が渡す並び（detachedTab.ts）を、Main Window と同じ形
// （ワークスペース 1 つの記録 Gws）にして持ち、Pane の操作（tabPanes.ts）を、そのまま使えるようにする。
// 並びを変えたら、Main Window の画面に渡す（書くのは Main Window の画面）。どの Pane にキーを向けているかは、この画面だけで持つ。
// 画面にも Tauri にも触らない。記録（KeyValueStore）には書かない。
import {
  batch,
  createEffect,
  createSignal,
  onCleanup,
  onMount,
  untrack,
} from "solid-js";

import { EMPTY_TABS, type TabsState } from "#apps/browser/features/tabs.ts";
import { NO_CONTEXT, type AppContext } from "../apps/context.ts";
import { Batcher } from "../batcher.ts";
import type { DetachedTabState, FromDetachedTab } from "./detachedTab.ts";
import { tidy } from "./mixed.ts";
import {
  EMPTY_GWS,
  refKey,
  setActiveTerm,
  shownTabKey,
  type Gws,
  type GwsState,
  type PageRef,
} from "./model.ts";

type Off = () => void;

/** Detached Window の画面が、出している Tab の並びについて、外（Tauri の殻）に頼むこと。 */
export interface DetachedTabOs {
  /** 操作を、Main Window の画面に渡してもらう。 */
  send(message: FromDetachedTab): Promise<void>;
  /** Main Window の画面が渡した並び。 */
  onState(h: (state: DetachedTabState) => void): Promise<Off>;
  /**
   * この Window で「閉じる」（macOS のメニュー。Cmd+W）が選ばれた。キーを向けているペインを閉じる（メニューが先に受けるので、
   * キーは画面に届かない）。
   */
  onClosePane(h: () => void): Promise<Off>;
}

/** この画面の中での、ワークスペースの id（Main Window のものとは関係ない）。 */
const HERE = "here";

/** createDetachedTab が返す持ち物。 */
export type DetachedTab = ReturnType<typeof createDetachedTab>;

/** この Window に出している Tab の並びを受け始める。Solid の所有者の中で呼ぶ。 */
export function createDetachedTab(deps: {
  os: DetachedTabOs;
  /** この画面を見分ける文字（テストで決めるためのもの。省くと作る） */
  client?: string;
}) {
  const me =
    deps.client ??
    `${Date.now().toString(36)}-${Math.random().toString(36).slice(2)}`;
  const [gws, setGwsState] = createSignal<GwsState>(EMPTY_GWS);
  const [tabs, setTabs] = createSignal<TabsState>(EMPTY_TABS);
  const [machines, setMachines] = createSignal<DetachedTabState["machines"]>(
    {},
  );
  const [context, setContext] = createSignal<AppContext>(NO_CONTEXT);
  const [arrived, setArrived] = createSignal(0);
  const currentGws = (): Gws | undefined => gws().list[0];
  /** 最後に送った tree の seq */
  let seq = 0;
  const out = new Batcher<FromDetachedTab>(async (messages) => {
    // 溜まった木は、最後のものだけでよい（前のものは、もう古い）
    const last = messages.filter((m) => m.kind === "tree").at(-1);
    for (const m of messages)
      if (m.kind !== "tree" || m === last) await deps.os.send(m);
  });

  /** 並びを変える。組の木が変わったら、Main Window の画面に渡す。 */
  function setGws(next: GwsState | ((g: GwsState) => GwsState)): void {
    const before = untrack(gws);
    const now = tidy(typeof next === "function" ? next(before) : next);
    if (now === before) return;
    setGwsState(now);
    const [was, is] = [before, now].map((s) => s.list[0]?.mixed?.[0]);
    if (!was || !is || was.id !== is.id || was.tree === is.tree) return;
    seq += 1;
    out.push({ kind: "tree", client: me, seq, id: is.id, tree: is.tree });
  }

  /**
   * Main Window の画面が渡した並びにする。キーを向けている Pane は、まだあればそのまま。Main Window で選んでいた中身が、この並びで
   * 移ってきたなら、それにする。
   */
  function receive(s: DetachedTabState): void {
    // 前の画面（読み込み直す前）宛て・自分の変えた分がまだ届いていない並びは捨てる（届いたら、もう一度返ってくる）
    if (s.client !== me || s.seq !== seq) return;
    const was = untrack(currentGws);
    const terms = s.tabs.flatMap((r) => (r.kind === "term" ? r : []));
    const pages = s.tabs.filter((r) => r.kind !== "term");
    const came = s.tabs.find(
      (r) =>
        refKey(r) === s.active &&
        !was?.tabs.some((x) => refKey(x) === s.active),
    );
    const term =
      terms.find((r) => r === came) ??
      terms.find(
        (r) => r.target === was?.term?.target && r.ws === was.term.ws,
      ) ??
      terms[0];
    batch(() => {
      if (came) setArrived((n) => n + 1);
      setMachines(s.machines);
      setContext(s.context);
      setGwsState(
        tidy({
          list: [
            {
              id: HERE,
              name: "",
              num: 1,
              tabs: s.tabs,
              ...(s.mixed ? { mixed: [s.mixed] } : {}),
              ...(term ? { term: { target: term.target, ws: term.ws } } : {}),
            },
          ],
        }),
      );
      setTabs((t): TabsState => {
        // 出しているページが閉じたら、ターミナル。ターミナルが無ければ、残っているページ
        const shown = !came
          ? t.views[HERE]
          : came.kind === "term"
            ? undefined
            : came.id;
        const view = pages.some((r) => r.id === shown)
          ? shown
          : terms.length === 0
            ? pages[0]?.id
            : undefined;
        return {
          tabs: pages.flatMap((r) =>
            r.kind === "browser"
              ? {
                  id: r.id,
                  target: "",
                  workspace: HERE,
                  url: "",
                  title: s.titles[r.id] ?? "",
                }
              : [],
          ),
          views: view === undefined ? EMPTY_TABS.views : { [HERE]: view },
        };
      });
    });
  }

  // キーを向けている中身が替わったら、Main Window の画面に知らせる（Main Window に戻したとき、続けてそこへキーを向ける）
  createEffect((was: string | undefined) => {
    const g = currentGws();
    const key =
      g &&
      shownTabKey(g, tabs().views[HERE], (id) =>
        tabs().tabs.some((t) => t.id === id),
      );
    if (key !== undefined && key !== was)
      out.push({ kind: "active", client: me, pane: key });
    return key;
  });

  const offs: Off[] = [];
  let disposed = false;
  onCleanup(() => {
    disposed = true;
    offs.forEach((f) => f());
  });
  onMount(() => {
    void (async () => {
      const off = await deps.os.onState(receive);
      if (disposed) {
        off();
        return;
      }
      offs.push(off);
      // 聞き始める前に届いた並びは受け取れないので、聞き始めたあとで頼む
      out.push({ kind: "hello", client: me });
    })().catch((e) => console.error("detached window: cannot listen", e));
  });

  return {
    /** Pane の操作（tabPanes.ts）に渡す、この Window のワークスペース */
    workspaces: {
      gws,
      setGws,
      currentGws,
      enter: (_gid: string, term?: Gws["term"]) => {
        if (term) setGws((s) => setActiveTerm(s, term.target, term.ws));
      },
    },
    browserTabs: { tabs, setTabs },
    /** 出している Tab の中身（まだ届いていなければ空） */
    refs: () => currentGws()?.tabs ?? [],
    /** Main Window で選んでいた中身が移ってきた回数（並べた中身は 1 つずつ移るので、選んでいたものが後から来ることがある） */
    arrived,
    /** Pane の上の端の帯に出す、target のマシン（マシンが「ローカル」だけなら undefined） */
    machineOf: (target: string) => machines()[target],
    /** この Tab のいるワークスペースのコンテキスト（App に渡す） */
    context,
    /** ページの Pane を閉じてもらう */
    closePage: (ref: PageRef) =>
      out.push({ kind: "close", client: me, pane: refKey(ref) }),
  };
}

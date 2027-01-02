// フォーカスしているワークスペースのターミナルのペイン（F1・F4）の持ち物と操作。
// マシンごと・ワークスペースごとのターミナル（TermGroups。作るのは features/sessions/controller.ts）のうち、フォーカスしているものを出す。
// フォーカスしているペインだけを出す（Ctrl+Shift+M）・ペインの中のコマンドの頼みでペインを出す・ペインを分けて足す、を受け持つ。
// 画面にも Tauri にも触らない。キーをターミナルに向けるのは、受け取った focusTerminal に頼む。
import { T } from "../../i18n/index.ts";
import { createEffect, createSignal, untrack, type Accessor } from "solid-js";

import type {
  ExtraPane,
  Requests,
  SplitDir,
  Workspace,
  WorkspaceId,
} from "../../infrastructure/rpc/protocol.ts";
import type { Session } from "../sessions/session.ts";
import { createAppPort } from "../apps/link.ts";
import type { AppPort, AppTerminalAct } from "../apps/port.ts";
import type { WorkspaceFocus } from "../workspaces/rows.ts";
import { createAppTerminal } from "./app_terminal.ts";
import type { TermGroup } from "./group.ts";
import type { TermGroups } from "./term_groups.ts";

/** createTerminals が返す持ち物。 */
export type Terminals = ReturnType<typeof createTerminals>;

/** ターミナルのペインの持ち物を作る。フォーカスしているワークスペースのペインの並びを出し、フォーカスしているペインだけを出す・ペインを分けて足すを受け持つ。 */
export function createTerminals(deps: {
  sessions: Accessor<Record<string, Session>>;
  workspaces: Accessor<Record<string, Workspace[]>>;
  /** マシンごとのターミナル（つないだときに features/sessions/controller.ts が入れる） */
  termGroups: Map<string, TermGroups>;
  /** 画面に出すターミナルのタブ（どのマシンの、どのワークスペースか）。ターミナルのタブを持たないワークスペースに居る間は null */
  focus: Accessor<WorkspaceFocus | null>;
  /** 今使っているペイン（ブラウザのタブを出していればそのページ）にキーを向ける */
  focusTerminal: () => void;
  /** Terminal tab（マシン target の、ワークスペース id）を、Detached Window に出しているか（#609）。渡さなければ、出していない */
  detached?: (target: string, id: WorkspaceId) => boolean;
  /**
   * 種類の違う Pane と 1 つの Tab に並んでいるタブなら、その Tab で 1 つの Pane だけを出しているか・出す（workspaces/tab_panes.ts）。
   * 並んでいなければ undefined。渡さなければ、並んでいない
   */
  mixedZoom?: (
    target: string,
    id: WorkspaceId,
  ) => { on: boolean; set(on: boolean): void } | undefined;
}) {
  const { sessions, workspaces, termGroups, focus, focusTerminal } = deps;
  // 並びが変わったら termVersion を進める（TermGroup は signal ではない）
  const [termVersion, setTermVersion] = createSignal(0);
  const termTarget = () => focus()?.target;
  /** マシン target のタブ id の、ペインの並び。つながっていなければ undefined */
  const groupOf = (target: string, id: WorkspaceId): TermGroup | undefined => {
    void termVersion();
    return sessions()[target] ? termGroups.get(target)?.get(id) : undefined;
  };
  const termGroup = (): TermGroup | undefined => {
    const f = focus();
    return f ? groupOf(f.target, f.id) : undefined;
  };
  const termList = () => termGroup()?.list ?? [];
  /** フォーカスしている Terminal tab を、Detached Window に出しているか（#609）。出している間、Main Window はそのタブのペインを描かない */
  const termDetached = () => {
    const f = focus();
    return !!f && (deps.detached?.(f.target, f.id) ?? false);
  };
  // フォーカスしているペインだけを出しているワークスペース（マシンとワークスペースの組）。GUI だけで持つ。隠した欄のターミナルは止めない。
  // 出すのは、その時々のキーを向けているペイン（TermGroup の active。ターミナルでも、ターミナルでないペインでも）。
  const [zoomedWs, setZoomedWs] = createSignal<
    ReadonlyMap<string, { target: string; id: WorkspaceId }>
  >(new Map());
  const wsKey = (target: string, id: WorkspaceId) =>
    JSON.stringify([target, id]);
  /** そのワークスペースに、隠せるペインがあるか（ペインが 2 つ以上）。ワークスペースが無ければ false */
  const canZoomWs = (target: string, id: WorkspaceId) => {
    if (deps.mixedZoom?.(target, id)) return true;
    const w = workspaces()[target]?.find((x) => x.id === id);
    const extras = w?.extras?.filter((x) => x.over === undefined) ?? [];
    return !!w && 1 + w.terms.length + extras.length > 1;
  };
  /** ワークスペース（target, id）が、フォーカスしているペインだけを出しているか */
  const isZoomed = (target: string, id: WorkspaceId) =>
    deps.mixedZoom?.(target, id)?.on ??
    (zoomedWs().has(wsKey(target, id)) && canZoomWs(target, id));
  const zoomed = () => {
    const f = focus();
    return !!f && isZoomed(f.target, f.id);
  };
  // ペインが 1 つになった・ワークスペースが閉じたら、隠している状態を忘れる（あとから足したペインが、隠れたまま始まらないように）
  createEffect(() => {
    void workspaces();
    const cur = untrack(zoomedWs);
    const keep = [...cur].filter(([, v]) => canZoomWs(v.target, v.id));
    if (keep.length !== cur.size) setZoomedWs(new Map(keep));
  });
  /**
   * ワークスペース（target, id）で、フォーカスしているペインだけを出す・全部を戻す。ペインが 1 つなら何もしない。
   * キーを向けているペインは変えない。そのワークスペースにフォーカスしているときだけ、キーを向け直す。
   */
  function zoomWs(
    target: string,
    id: WorkspaceId,
    on: boolean | "toggle",
  ): boolean {
    if (!canZoomWs(target, id)) return false;
    const k = wsKey(target, id);
    const was = isZoomed(target, id);
    const want = on === "toggle" ? !was : on;
    if (want === was) return want;
    const mixed = deps.mixedZoom?.(target, id);
    if (mixed) mixed.set(want);
    else {
      const next = new Map(zoomedWs());
      if (want) next.set(k, { target, id });
      else next.delete(k);
      setZoomedWs(next);
    }
    const f = untrack(focus);
    if (f && f.target === target && f.id === id) focusTerminal();
    return want;
  }
  /** フォーカスしているワークスペースで zoomWs する（Ctrl+Shift+M）。 */
  function setZoom(on: boolean | "toggle" = "toggle"): boolean {
    const f = focus();
    return f ? zoomWs(f.target, f.id, on) : false;
  }
  /** ペインの中のコマンド（`kisui pane split` など）が欄を出した。隠していれば戻し、その欄にキーを向ける。 */
  function paneShow(target: string, id: WorkspaceId, termId: string) {
    zoomWs(target, id, false);
    termGroups.get(target)?.get(id)?.activate(termId);
    const f = untrack(focus);
    if (f && f.target === target && f.id === id) focusTerminal();
  }
  const termActive = () => termGroup()?.active;
  const termExtras = () => termGroup()?.extras ?? [];
  const termLayout = () => termGroup()?.layout;
  const termActiveExtra = () => termGroup()?.activeExtra;
  /** 動画などの欄が出た（`kisui open`。#555）。隠していれば戻し、その欄にキーを向ける。 */
  function paneShowExtra(target: string, id: WorkspaceId, extraId: string) {
    zoomWs(target, id, false);
    termGroups.get(target)?.get(id)?.activateExtra(extraId);
    const f = untrack(focus);
    if (!f || f.target !== target || f.id !== id) return;
    focusTerminal();
  }
  // 隠している間（zoomed）はつまみが出ないので、Pane border も無いものとする
  const termBars = () => (zoomed() ? [] : (termGroup()?.bars ?? []));

  /** マシン target のタブ workspaceId の、ターミナルでない欄（動画）の中身を取る関数。 */
  function readExtra(
    target: string,
    workspaceId: WorkspaceId,
    pane: ExtraPane,
  ): (
    params: Pick<Requests["media.read"]["params"], "offset">,
  ) => Promise<Requests["media.read"]["result"]> {
    const s = sessions()[target];
    return async (p) => {
      if (!s) throw new Error(T("status.disconnected"));
      return s.request("media.read", { workspaceId, id: pane.id, ...p });
    };
  }

  /** マシン target のタブ workspaceId の、App のペインの App とやりとりする口。 */
  function appPort(
    target: string,
    workspaceId: WorkspaceId,
    pane: ExtraPane,
  ): AppPort {
    return createAppPort(sessions()[target], { workspaceId, id: pane.id });
  }

  /**
   * マシン at.target のタブ at.ws の欄 at.pane を、右・下・左・上に分けてターミナルを足し、キーを向ける（そのタブを出しているとき）。
   * 足せたら、足した欄の id。足せなければ（小さすぎる・つながっていない）undefined。opts は TermGroup.add と同じ。
   */
  async function splitPane(
    dir: SplitDir,
    at: { target: string; ws: WorkspaceId; pane: string },
    opts?: { proxy?: boolean; env?: Readonly<Record<string, string>> },
  ): Promise<string | undefined> {
    // 隠している欄があれば先に戻す（足した欄が見えないままになるため）
    zoomWs(at.target, at.ws, false);
    const g = groupOf(at.target, at.ws);
    // フォルダは kisui serve が決める（分けるペインのシェルの cwd。分からなければ start_dir）
    if (!g || !(await g.add(dir, at.pane, opts))) return undefined;
    focusTerminal();
    return g.activeId;
  }

  /** App のペイン（マシン・タブ・ペイン）ごとの、隣のターミナル（app_terminal.ts） */
  const appTerms = new Map<string, ReturnType<typeof createAppTerminal>>();
  /** マシン at.target のタブ at.ws の App のペイン at.pane が、隣のターミナルに頼むこと（views/modules/apps/view.ts の AppOutside）。at.pane は、ターミナルの場所に出している App なら、そのターミナル */
  function appTerminal(
    at: { target: string; ws: WorkspaceId; pane: string },
    act: AppTerminalAct,
    text: string,
    env?: Readonly<Record<string, string>>,
  ): Promise<void> {
    const { target, ws, pane } = at;
    const key = JSON.stringify([target, ws, pane]);
    let ask = appTerms.get(key);
    if (!ask) {
      ask = createAppTerminal({
        pane,
        group: () => groupOf(target, ws),
        zoomed: () => isZoomed(target, ws),
        zoom: () => void zoomWs(target, ws, true),
        show: (id) => paneShow(target, ws, id),
        split: (env) => splitPane("down", { target, ws, pane }, { env }),
      });
      appTerms.set(key, ask);
    }
    return ask(act, text, env);
  }

  /**
   * 今のペインを右に分けて、フォルダ startDir でだけ始めるターミナルを足し、キーを向ける（Workspace context のパスを、今のタブの
   * ペインで開く。#610）。フォーカスしているワークスペース（ターミナルのタブ）に属する。startDir は絶対パスか ~・~/…
   * （kisui serve がホームに直す）。フォルダでない・分けられない・ターミナルのタブが無いときは、足さずに、理由を付けて投げる。
   */
  async function openPaneIn(startDir: string): Promise<void> {
    const g = termGroup();
    if (!g) throw new Error(T("status.disconnected"));
    // 隠している欄があれば先に戻す（足した欄が見えないままになるため）
    setZoom(false);
    await g.addIn(startDir);
    focusTerminal();
  }

  return {
    /** ターミナルの並びが変わった（描き直す） */
    changed: () => setTermVersion((v) => v + 1),
    termTarget,
    groupOf,
    termGroup,
    termList,
    termDetached,
    termActive,
    termExtras,
    termLayout,
    termActiveExtra,
    termBars,
    zoomed,
    isZoomed,
    canZoomWs,
    zoomWs,
    setZoom,
    paneShow,
    paneShowExtra,
    readExtra,
    appPort,
    appTerminal,
    splitPane,
    openPaneIn,
  };
}

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;
  const { createRoot } = await import("solid-js");
  const { TermGroups } = await import("./term_groups.ts");
  const { appPane, fakeProgram, fakeTermPort, settle, videoPane } =
    await import("../../../tests/support/term_port.ts");

  const ws = (over: Partial<Workspace> = {}): Workspace => ({
    id: "w1",
    folder: "/repo",
    kind: "git",
    name: "repo",
    terms: ["t1", "t2"],
    ...over,
  });

  /** 「ローカル」のタブ w1 にフォーカスしている持ち物を作って、use に渡す。 */
  async function using(
    first: Workspace,
    use: (c: {
      terminals: Terminals;
      group: TermGroup;
      /** タブ w1 の中身を替える */
      show(w: Workspace): void;
    }) => void | Promise<void>,
  ) {
    const groups = new TermGroups(fakeTermPort().port, fakeProgram, () => {});
    groups.sync([first]);
    const [workspaces, setWorkspaces] = createSignal({ local: [first] });
    await createRoot(async (dispose) => {
      const terminals = createTerminals({
        sessions: () => ({ local: {} as Session }),
        workspaces,
        termGroups: new Map([["local", groups]]),
        focus: () => ({ target: "local", id: "w1" }),
        focusTerminal() {},
      });
      await use({
        terminals,
        group: groups.get("w1")!,
        show: (w) => setWorkspaces({ local: [w] }),
      });
      dispose();
    });
  }

  it("App のペインの隣のターミナルは、下に分けて足し、次からは同じものを使う。隠すと、App のペインだけを出す", () =>
    using(ws({ terms: ["t1"], extras: [appPane()] }), async (c) => {
      const at = { target: "local", ws: "w1", pane: "x1" };
      const ask = (act: AppTerminalAct) => c.terminals.appTerminal(at, act, "");
      await ask("run");
      await ask("paste");
      expect(c.group.paneIds).toStrictEqual(["t1", "t10", "x1"]);
      expect(c.group.activeId).toBe("t10");
      await ask("hide");
      expect([c.terminals.zoomed(), c.group.activeId]).toStrictEqual([
        true,
        "x1",
      ]);
      await ask("show");
      expect([c.terminals.zoomed(), c.group.activeId]).toStrictEqual([
        false,
        "t10",
      ]);
    }));

  describe("フォーカスしているペインだけを出す（#551）", () => {
    it("ほかのペインを隠しても、キーを向けているペインは変えない", () =>
      using(ws(), ({ terminals, group }) => {
        group.activate("t2");
        for (const on of [true, false]) {
          expect(terminals.setZoom()).toBe(on);
          expect(terminals.zoomed()).toBe(on);
          expect(group.activeId).toBe("t2");
        }
      }));

    it("ペインが 1 つなら何もしない。ターミナルでないペインも数える", async () => {
      await using(ws({ terms: [] }), ({ terminals }) => {
        expect(terminals.canZoomWs("local", "w1")).toBe(false);
        expect(terminals.setZoom()).toBe(false);
        expect(terminals.zoomed()).toBe(false);
      });
      await using(ws({ terms: [], extras: [videoPane()] }), ({ terminals }) =>
        expect(terminals.setZoom()).toBe(true),
      );
    });

    it("ペインが 1 つになったら、隠している状態を忘れる（あとから足したペインは出る）", () =>
      using(ws(), async ({ terminals, show }) => {
        terminals.setZoom(true);
        show(ws({ terms: [] }));
        await settle();
        show(ws());
        await settle();
        expect(terminals.zoomed()).toBe(false);
      }));

    it("ペインの中のコマンドがペインを出したら、隠していれば戻し、そのペインにキーを向ける", () =>
      using(ws({ extras: [videoPane()] }), ({ terminals, group }) => {
        terminals.setZoom(true);
        terminals.paneShow("local", "w1", "t2");
        expect(terminals.zoomed()).toBe(false);
        expect(group.activeId).toBe("t2");
        terminals.setZoom(true);
        terminals.paneShowExtra("local", "w1", "x1");
        expect(terminals.zoomed()).toBe(false);
        expect(group.activeId).toBe("x1");
      }));
  });
}

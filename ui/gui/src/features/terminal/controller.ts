// フォーカスしているワークスペースのターミナルのペイン（F1・F4）の持ち物と操作。
// マシンごと・ワークスペースごとのターミナル（TermGroups。作るのは features/sessions/controller.ts）のうち、フォーカスしているものを出す。
// フォーカスしているペインだけを出す（Ctrl+Shift+M）・shj の頼みでペインを出す・ペインを分けて足す、を受け持つ。
// 画面にも Tauri にも触らない。キーをターミナルに向けるのは、受け取った focusTerminal に頼む。
import { T } from "../../i18n/index.ts";
import { createEffect, createSignal, untrack, type Accessor } from "solid-js";

import type {
  ExtraPane,
  SplitDir,
  Workspace,
  WorkspaceId,
} from "../../infrastructure/rpc/protocol.ts";
import type { Session } from "../sessions/session.ts";
import type { TextPort } from "../text-view/port.ts";
import type { WorkspaceFocus } from "../workspaces/rows.ts";
import type { Direction } from "#base/panes/tree.ts";
import type { TermGroup, TermGroups } from "./group.ts";
import type { MediaFetch } from "./media.ts";
import { paneCells } from "./paneMap.ts";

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
}) {
  const { sessions, workspaces, termGroups, focus, focusTerminal } = deps;
  // 並びが変わったら termVersion を進める（TermGroup は signal ではない）
  const [termVersion, setTermVersion] = createSignal(0);
  const termTarget = () => focus()?.target;
  const termGroup = (): TermGroup | undefined => {
    void termVersion();
    const f = focus();
    return f && sessions()[f.target]
      ? termGroups.get(f.target)?.get(f.id)
      : undefined;
  };
  const termList = () => termGroup()?.list ?? [];
  /** フォーカスしている Terminal tab を、Detached Window に出しているか（#609）。出している間、Main Window はそのタブのペインを描かない */
  const termDetached = () => {
    const f = focus();
    return !!f && (deps.detached?.(f.target, f.id) ?? false);
  };
  // フォーカスしているペインだけを出しているワークスペース（マシンとワークスペースの組）。GUI だけで持つ。隠した欄のターミナルは止めない。
  // 出すのは、その時々のキーを向けているペイン（TermGroup の active。ターミナルでも、ターミナルでないペインでも）。
  // shj が動いているかには依らない（#551）
  const [zoomedWs, setZoomedWs] = createSignal<
    ReadonlyMap<string, { target: string; id: WorkspaceId }>
  >(new Map());
  const wsKey = (target: string, id: WorkspaceId) =>
    JSON.stringify([target, id]);
  /** そのワークスペースに、隠せるペインがあるか（ペインが 2 つ以上）。ワークスペースが無ければ false */
  const canZoomWs = (target: string, id: WorkspaceId) => {
    const w = workspaces()[target]?.find((x) => x.id === id);
    return !!w && 1 + w.terms.length + (w.extras?.length ?? 0) > 1;
  };
  /** ワークスペース（target, id）が、フォーカスしているペインだけを出しているか */
  const isZoomed = (target: string, id: WorkspaceId) =>
    zoomedWs().has(wsKey(target, id)) && canZoomWs(target, id);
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
    const was = zoomedWs().has(k);
    const want = on === "toggle" ? !was : on;
    if (want === was) return want;
    const next = new Map(zoomedWs());
    if (want) next.set(k, { target, id });
    else next.delete(k);
    setZoomedWs(next);
    const f = untrack(focus);
    if (f && f.target === target && f.id === id) focusTerminal();
    return want;
  }
  /** フォーカスしているワークスペースで zoomWs する（Ctrl+Shift+M）。 */
  function setZoom(on: boolean | "toggle" = "toggle"): boolean {
    const f = focus();
    return f ? zoomWs(f.target, f.id, on) : false;
  }
  /**
   * shj が端末のコマンドの欄を隠した（muxBackend の hide）。その shj のペイン（termId）にキーを向けて、
   * そのペインだけを出す（termId が無ければ、キーを向けているペインのまま）。
   */
  function paneHide(target: string, id: WorkspaceId, termId?: string) {
    const g = termGroups.get(target)?.get(id);
    if (g) {
      if (termId !== undefined && !g.activate(termId)) return; // そのペインはもう無い
    }
    const was = zoomedWs().has(wsKey(target, id));
    // 隠し始めたときは、zoomWs がキーを向け直す。すでに隠していた・隠せない（ペインが 1 つ）ときは、ここで向け直す
    if (zoomWs(target, id, true) && !was) return;
    const f = untrack(focus);
    if (f && f.target === target && f.id === id) focusTerminal();
  }
  /** shj が端末のコマンドで欄を出した（muxBackend の show・split）。隠していれば戻し、その欄にキーを向ける。 */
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
  // shj が動画などの欄を出した回数（ツリーで押したファイルの返事で、動画の欄から奪い返さないため）
  let extraShown = 0;
  /** shj が動画の欄を出した（#555）。隠していれば戻し、その欄にキーを向ける。 */
  function paneShowExtra(target: string, id: WorkspaceId, extraId: string) {
    extraShown++;
    zoomWs(target, id, false);
    termGroups.get(target)?.get(id)?.activateExtra(extraId);
    const f = untrack(focus);
    if (!f || f.target !== target || f.id !== id) return;
    focusTerminal();
  }
  // 隠している間（zoomed）はつまみが出ないので、Pane border も無いものとする
  const termBars = () => (zoomed() ? [] : (termGroup()?.bars ?? []));

  /** フォーカスしているワークスペースの、ターミナルでない欄（動画）の中身を取る関数。 */
  function readExtra(pane: ExtraPane): MediaFetch {
    const f = focus();
    const s = f ? sessions()[f.target] : undefined;
    const workspaceId = f?.id;
    return async (p) => {
      if (!s || workspaceId === undefined)
        throw new Error(T("status.disconnected"));
      return s.request("media.read", { workspaceId, id: pane.id, ...p });
    };
  }

  /** フォーカスしているワークスペースの、文字のペイン（試作）の行をもらう口。 */
  function textPort(pane: ExtraPane): TextPort {
    const f = focus();
    const s = f ? sessions()[f.target] : undefined;
    const workspaceId = f?.id;
    const ask = () => {
      if (!s || workspaceId === undefined)
        throw new Error(T("status.disconnected"));
      return { s, at: { workspaceId, id: pane.id } };
    };
    return {
      open: async () => {
        const { s, at } = ask();
        return s.request("text.open", at);
      },
      lines: async (from, to) => {
        const { s, at } = ask();
        return s.request("text.lines", { ...at, from, to });
      },
      onChanged: (handler) =>
        s?.onTextChanged((n) => {
          if (n.workspaceId === workspaceId && n.id === pane.id) handler();
        }) ?? (() => {}),
    };
  }

  /**
   * 欄 target（省くと今の欄）を右・下・左・上に分けてターミナルを足し、キーを向ける。フォーカスしているワークスペースに属する。
   * 足せたら、足した欄の id。足せなければ（小さすぎる・つながっていない）undefined。
   */
  async function splitPane(
    dir: SplitDir,
    target?: string,
  ): Promise<string | undefined> {
    // 隠している欄があれば先に戻す（足した欄が見えないままになるため）
    setZoom(false);
    const g = termGroup();
    // フォルダは kisui serve が決める（分けるペインのシェルの cwd。分からなければ start_dir）
    if (!g || !(await g.add(dir, target))) return undefined;
    focusTerminal();
    return g.activeId;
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

  /** 今の欄を右・下・左・上に分けてターミナルを足し、キーを向ける（Cmd+D・Ctrl+Shift+D など。F4）。 */
  function newTerminal(dir: SplitDir) {
    void splitPane(dir);
  }

  // ---- ターミナルのタブの Dialog（リーダーの a。#457）。Dialog で選んだ欄（id）に操作する ----

  /** Dialog に出す、今のターミナルのタブのペインの地図（paneMap.ts）。 */
  const panes = () => paneCells(termGroup(), zoomed());

  /** 欄 id から dir の向きの隣の欄の id（Dialog で選ぶ欄を動かす）。隣が無ければ undefined。 */
  const paneNeighbor = (id: string, dir: Direction): string | undefined =>
    termGroup()?.neighborOf(dir, id)?.to;

  /** 欄 id を、dir の向きの隣の欄と入れ替える。隣が無ければ false。 */
  const swapPane = (id: string, dir: Direction): boolean =>
    termGroup()?.swap(dir, id) ?? false;

  /** 欄 id を閉じる（どの欄も閉じられる。最後のターミナルなら、タブごと閉じる）。その欄が無ければ false。 */
  const closePane = (id: string): boolean =>
    termGroup()?.closePane(id) ?? false;

  /** 欄 id にキーを向ける。隠している欄なら、先に戻す。欄が無ければ false。 */
  function focusPane(id: string): boolean {
    const f = focus();
    const g = termGroup();
    if (!f || !g) return false;
    if (g.activeId !== id) zoomWs(f.target, f.id, false);
    if (!g.activatePane(id)) return false;
    focusTerminal();
    return true;
  }

  /** フォーカスしているペインだけを出せるか（フォーカスしているワークスペースに、ペインが 2 つ以上あるとき）。 */
  const canZoom = () => {
    const f = focus();
    return !!f && canZoomWs(f.target, f.id);
  };

  return {
    /** ターミナルの並びが変わった（描き直す） */
    changed: () => setTermVersion((v) => v + 1),
    termTarget,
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
    paneHide,
    paneShowExtra,
    /** shj が動画などのペインを出した回数（ツリーで押したファイルの返事で、動画のペインから奪い返さないため） */
    extraShown: () => extraShown,
    readExtra,
    textPort,
    newTerminal,
    splitPane,
    openPaneIn,
    panes,
    paneNeighbor,
    swapPane,
    closePane,
    focusPane,
    canZoom,
  };
}

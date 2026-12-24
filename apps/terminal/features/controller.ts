// フォーカスしているワークスペースのターミナルのペイン（F1・F4）の持ち物と操作。
// マシンごと・ワークスペースごとのターミナル（TermGroups。作るのは features/sessions/controller.ts）のうち、フォーカスしているものを出す。
// フォーカスしているペインだけを出す（Ctrl+Shift+M）・shj の頼みでペインを出す・ペインを分けて足す、を受け持つ。
// 画面にも Tauri にも触らない。キーをターミナルに向けるのは、受け取った focusTerminal に頼む。
import { T } from "#gui/i18n/index.ts";
import { createEffect, createSignal, untrack, type Accessor } from "solid-js";

import type {
  ExtraPane,
  Requests,
  SplitDir,
  TermId,
  Workspace,
  WorkspaceId,
} from "#gui/infrastructure/rpc/protocol.ts";
import type { Session } from "#gui/features/sessions/session.ts";
import { createAppPort } from "#gui/features/apps/link.ts";
import type { AppPort, AppTerminalAct } from "#gui/features/apps/port.ts";
import type { WorkspaceFocus } from "#gui/features/workspaces/rows.ts";
import type { TermGroup, TermGroups } from "./group.ts";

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
   * 種類の違う Pane と 1 つの Tab に並んでいるタブなら、その Tab で 1 つの Pane だけを出しているか・出す（workspaces/tabPanes.ts）。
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
  // shj が動いているかには依らない（#551）
  const [zoomedWs, setZoomedWs] = createSignal<
    ReadonlyMap<string, { target: string; id: WorkspaceId }>
  >(new Map());
  const wsKey = (target: string, id: WorkspaceId) =>
    JSON.stringify([target, id]);
  /** そのワークスペースに、隠せるペインがあるか（ペインが 2 つ以上）。ワークスペースが無ければ false */
  const canZoomWs = (target: string, id: WorkspaceId) => {
    if (deps.mixedZoom?.(target, id)) return true;
    const w = workspaces()[target]?.find((x) => x.id === id);
    return !!w && 1 + w.terms.length + (w.extras?.length ?? 0) > 1;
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
  /**
   * shj が端末のコマンドの欄を隠した（muxBackend の hide）。その shj のペイン（termId）にキーを向けて、
   * そのペインだけを出す（termId が無ければ、キーを向けているペインのまま）。
   */
  function paneHide(target: string, id: WorkspaceId, termId?: string) {
    const g = termGroups.get(target)?.get(id);
    if (g) {
      if (termId !== undefined && !g.activate(termId)) return; // そのペインはもう無い
    }
    const was = isZoomed(target, id);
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

  /**
   * App のペイン（マシン・タブ・ペイン）が足したターミナルの id。App のペイン 1 つに 1 つを、使い回す。Window を作り直したあとは、
   * App のペインを下に分けて足したターミナル（Workspace.places）を、それとみなす
   */
  const appTerms = new Map<string, TermId>();
  /** App のペインごとの、最後の頼み。足し終わる前に次の頼みが来ても、2 つ足さないように、順に行う */
  const appTermWork = new Map<string, Promise<void>>();
  /**
   * マシン at.target のタブ at.ws の App のペイン at.pane が、隣のターミナルに頼むこと（ui/modules/apps/view.ts の AppOutside）。
   * ターミナルが無ければ、App のペインを下に分けて、環境変数 env を渡して足す。隠すのは、App のペインだけを出すこと（ターミナルは止めない）。
   */
  function appTerminal(
    at: { target: string; ws: WorkspaceId; pane: string },
    act: AppTerminalAct,
    text: string,
    env?: Readonly<Record<string, string>>,
  ): Promise<void> {
    const key = JSON.stringify([at.target, at.ws, at.pane]);
    const work = (appTermWork.get(key) ?? Promise.resolve()).then(async () => {
      const g = groupOf(at.target, at.ws);
      if (!g) return;
      const find = (id: string | undefined) => g.list.find((l) => l.id === id);
      const places = () =>
        workspaces()[at.target]?.find((w) => w.id === at.ws)?.places;
      const link = () =>
        find(appTerms.get(key)) ??
        g.list.find((l) => {
          const p = places()?.[l.id];
          return p?.target === at.pane && p.dir === "down";
        });
      const used = link();
      const seen = !!used && !isZoomed(at.target, at.ws);
      if (act === "hide" || (act === "toggle" && seen)) {
        if (!seen) return;
        g.activateExtra(at.pane);
        zoomWs(at.target, at.ws, true);
        return;
      }
      if (used) paneShow(at.target, at.ws, used.id);
      else {
        const made = await splitPane("down", at, { env });
        if (made === undefined) return;
        appTerms.set(key, made);
      }
      if (act === "run" || act === "paste")
        link()?.input(
          new TextEncoder().encode(act === "run" ? `${text}\r` : text),
        );
    });
    appTermWork.set(
      key,
      work.catch(() => {}),
    );
    return work;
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
    paneHide,
    paneShowExtra,
    /** shj が動画などのペインを出した回数（ツリーで押したファイルの返事で、動画のペインから奪い返さないため） */
    extraShown: () => extraShown,
    readExtra,
    appPort,
    appTerminal,
    splitPane,
    openPaneIn,
  };
}

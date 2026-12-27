// プロキシのパネル（#409）の持ち物。キーを向けている Pane（ターミナルか、内蔵ブラウザのページ）の HTTP・HTTPS の通信を、
// kisui serve のプロキシ（proxy.*）に通し、一覧と、選んだ通信の中身を持つ。
// - 通すのは Pane 1 つずつ。1 つの Tab に Pane が並んでいても、通すと決めた Pane の通信だけが記録に出る。
// - パネルを開くと、その Pane を通し始める。
//   - ブラウザのページは、手元のマシンの kisui serve のプロキシに通す：タブに待ち受け口（BrowserTab.proxy）を書くと、画面
//     （pageViews）がその webview をプロキシ付きで作り直す（ページを読み直す）。
//   - ターミナルは、動いているシェルをあとから通せない（プロキシを環境変数で渡すため）。通すものとして作ったターミナルでなければ、
//     隣に、通すターミナルを足して、そのパネルを開く。
// - パネルは、1 つの Tab に 1 つだけ出す。同じ Tab の別の Pane で開くと、そちらに替わる。
// - パネルを閉じても、通したまま記録を続ける。通すのをやめるのは別の操作（stopCurrent）。
// - 傍受する通信の層（ui/gui/src/panes/layer.ts）ごとに、入れる・やめるを切り替えられる（toggleLayer）。今あるのは http だけ。
// - 通しているかは kisui serve が持つ。つなぎ直したら一覧（proxy.list）で合わせる（ターミナルは通したまま戻る。
//   kisui serve が作り直されていたら、ブラウザのタブはプロキシ無しで作り直す）。
// 画面にも Tauri にも触らない。キーを向けるのは、画面の側に頼む（focusPanel）。
import { T } from "../../i18n/index.ts";
import {
  batch,
  createEffect,
  createMemo,
  createSignal,
  onCleanup,
  untrack,
} from "solid-js";

import type { Layer } from "../../panes/layer.ts";
import { updateTab } from "#apps/browser/features/tabs.ts";
import type { BrowserTab } from "#apps/browser/features/tabs.ts";
import type { BrowserTabs } from "#apps/browser/features/tabsStore.ts";
import {
  hasCapability,
  type ProxyFlow,
  type ProxyFlowDetail,
  type ProxyScope,
  type Requests,
  type TermId,
  type WorkspaceId,
} from "../../infrastructure/rpc/protocol.ts";
import type { Problem, ReportProblem } from "../problem.ts";
import type { Sessions } from "../sessions/controller.ts";
import { LOCAL } from "../sessions/shell.ts";
import type { Workspaces } from "../workspaces/controller.ts";
import {
  displayTabOf,
  leafRef,
  paneKey,
  paneOfKey,
} from "../workspaces/mixed.ts";
import {
  browserKey,
  refKey,
  termKey,
  type TabRef,
} from "../workspaces/model.ts";
import type { TabPanes } from "../workspaces/tabPanes.ts";
import {
  applyFlow,
  browserScope,
  draftFrom,
  flowProgress,
  oldestHeld,
  paneScope,
  parseHeaders,
  scopeKey,
  stepSelection,
  type ProxyDraft,
} from "./model.ts";

/** 通す相手の Pane。 */
export type ProxySubject = {
  /** プロキシを動かすマシン（ターミナルはそのマシン、ブラウザのページは手元のマシン） */
  target: string;
  scope: string;
  /** Pane のキー（features/workspaces/mixed.ts の葉） */
  pane: string;
  /** Pane の属するタブを指すキー（features/workspaces/model.ts の refKey） */
  tab: string;
} & (
  | { kind: "term"; ws: WorkspaceId; term: TermId }
  | { kind: "browser"; browserTab: string }
);

/** 通している単位 1 つの、画面が持つ分。 */
export interface ProxyScopeState {
  target: string;
  scope: string;
  /** ターミナルの単位なら、そのターミナル */
  term?: TermId;
  /** 待ち受け口（そのマシンの 127.0.0.1 のポート） */
  port: number;
  /** 傍受している層。空なら、待ち受け口は中継だけをしている */
  layers: readonly Layer[];
  /** 記録した通信（id の順） */
  flows: readonly ProxyFlow[];
  /** 要求を行き先に送る前に止めるのを入れているか（#411） */
  holding: boolean;
}

/** 選んだ通信の中身。読んでいる間は detail も error も無い（前に読んだものがあれば、それを出したまま読み直す）。 */
export interface ProxyDetailState {
  id: number;
  detail?: ProxyFlowDetail;
  error?: string;
}

/** 中身の、出している側。 */
export type ProxySide = "request" | "response";

/** 書き換えている要求（#410）。 */
export interface ProxyEditState {
  draft: ProxyDraft;
  /** 止めている要求を書き換えている（#411）。送ると、送り直すのではなく、止めた要求を書き換えて流す */
  held: boolean;
  /** 送っている途中 */
  sending: boolean;
  /** 送れなかった理由（形が違う・kisui serve が断った） */
  error?: string;
}

/**
 * できなかったことの伝え先。キー操作は画面の右下の知らせ（setFocusError）に出し、CLI（`kisui proxy`。proxyCommands.ts）は
 * 頼んだコマンドに返す。
 */
export type ProxyFail = (p: Problem) => void;

/** パネルに出すもの。 */
export interface ProxyPanelState {
  subject: ProxySubject;
  scope: ProxyScopeState;
  /** 選んでいる通信の id */
  selected: number | undefined;
  detail: ProxyDetailState | undefined;
  side: ProxySide;
  /** 選んでいる通信の要求を書き換えている（#410）。書き換えている間は、中身の代わりに書き換える欄を出す */
  edit: ProxyEditState | undefined;
}

/** createProxy が返す持ち物。 */
export type Proxy = ReturnType<typeof createProxy>;

/** kisui serve の答え sc の、傍受している層（"proxy.pane" の無い kisui serve は recording だけを返す）。 */
const layersOf = (sc: Pick<ProxyScope, "layers" | "recording">) =>
  sc.layers ?? (sc.recording ? (["http"] as const) : []);

const message = (e: unknown) => (e instanceof Error ? e.message : String(e));

/** プロキシのパネルの持ち物を作る。 */
export function createProxy(deps: {
  sessions: Pick<Sessions, "sessions" | "states" | "workspaces" | "labelOf">;
  workspaces: Pick<Workspaces, "gws" | "cannot">;
  /** 今出している Tab（キーを向けている Pane） */
  tabPanes: Pick<TabPanes, "shown">;
  /** ターミナルのタブ（マシン target の ws）の、ターミナルの id と、フォーカスしている Pane の id。つながっていなければ undefined */
  terminalsOf: (
    target: string,
    ws: WorkspaceId,
  ) => { ids: readonly TermId[]; active: string | undefined } | undefined;
  /** ターミナル at を分けて、プロキシに通すターミナルを足す。今出している Tab なら、キーをそこに向ける。足せなければ undefined */
  addTerminal: (at: {
    target: string;
    ws: WorkspaceId;
    term: TermId;
  }) => Promise<TermId | undefined>;
  browserTabs: Pick<BrowserTabs, "tabs" | "setTabs">;
  /** ブラウザのタブが今出しているページの、localhost の指すマシン */
  machineOfPage: (tab: BrowserTab) => string;
  setFocusError: ReportProblem;
  /** 今使っているペイン（ブラウザのタブを出していればそのページ）にキーを向ける */
  focusTerminal: () => void;
  /** ページから押したときに覚えた「キーを戻す先」を捨てる */
  forgetPageReturn: () => void;
  /** パネルにキーを向ける（描かれたあとで） */
  focusPanel: () => void;
}) {
  const { cannot } = deps.workspaces;
  /** キー操作のときの伝え先（画面の右下の知らせ） */
  const notice: ProxyFail = (p) => deps.setFocusError(p);
  const { tabs, setTabs } = deps.browserTabs;
  // 通している単位（scopeKey → 画面が持つ分）
  const [scopes, setScopes] = createSignal<Record<string, ProxyScopeState>>({});
  // パネルを開いている Pane（1 つの Tab に 1 つまで。openOnly）
  const [open, setOpen] = createSignal<readonly ProxySubject[]>([]);
  // 単位ごとの、選んでいる通信と、その中身
  const [selected, setSelected] = createSignal<Record<string, number>>({});
  const [details, setDetails] = createSignal<Record<string, ProxyDetailState>>(
    {},
  );
  const [side, setSide] = createSignal<ProxySide>("request");
  // 単位ごとの、書き換えている要求（#410）
  const [edits, setEdits] = createSignal<Record<string, ProxyEditState>>({});
  /** 通し始めている途中の単位（2 回始めない・途中の単位を「使っていない」と見て止めない） */
  const starting = new Set<string>();
  /**
   * 記録を読んでいる途中の単位（scopeKey → その間に届いた知らせ）。kisui serve は、答えの一覧を作ったあとに変わった通信の
   * 知らせを、答えより先に送ることがある。読んでいる間の知らせはためておき、答えを入れたあとに当てる（mergeLate）
   */
  const arriving = new Map<string, ProxyFlow[]>();
  /** 読み終えた一覧 flows に、読んでいる間に届いた知らせを当てる（一覧より進んでいるものだけ）。 */
  function mergeLate(key: string, flows: readonly ProxyFlow[]) {
    const late = arriving.get(key) ?? [];
    arriving.delete(key);
    return late.reduce<readonly ProxyFlow[]>((out, f) => {
      const cur = out.find((x) => x.id === f.id);
      return !cur || flowProgress(f) >= flowProgress(cur)
        ? applyFlow(out, f)
        : out;
    }, flows);
  }

  /** ブラウザのタブ b を通す相手。 */
  const browserSubject = (b: {
    id: string;
    proxy?: { scope: string };
  }): ProxySubject => ({
    kind: "browser",
    target: LOCAL,
    // ページが開いた新しい Window のタブは、開いた元のタブと同じ単位
    scope: b.proxy?.scope ?? browserScope(b.id),
    pane: browserKey(b.id),
    tab: browserKey(b.id),
    browserTab: b.id,
  });
  /** ターミナル term（マシン target のワークスペース ws）を通す相手。 */
  const termSubject = (
    target: string,
    ws: WorkspaceId,
    term: TermId,
  ): ProxySubject => ({
    kind: "term",
    target,
    scope: paneScope(term),
    pane: paneKey(target, ws, term),
    tab: termKey(target, ws),
    ws,
    term,
  });

  /** Tab の中身 ref の、Pane leaf を通す相手。通せない Pane（DB・動画・画像・PDF）と、もう無いブラウザのタブは undefined。 */
  function subjectAt(
    ref: TabRef | undefined,
    leaf: string | undefined,
  ): ProxySubject | undefined {
    if (ref?.kind === "browser") {
      const b = tabs().tabs.find((t) => t.id === ref.id);
      return b && browserSubject(b);
    }
    if (ref?.kind !== "term" || leaf === undefined) return undefined;
    const pane = paneOfKey(leaf)?.pane;
    return pane !== undefined &&
      deps.terminalsOf(ref.target, ref.ws)?.ids.includes(pane)
      ? termSubject(ref.target, ref.ws, pane)
      : undefined;
  }

  /** キーを向けている Pane。通せる Pane（ターミナル・ブラウザのページ）でなければ undefined。 */
  const subject = createMemo<ProxySubject | undefined>(() => {
    const t = deps.tabPanes.shown();
    const leaf = t?.active;
    if (!t || leaf === undefined) return undefined;
    return subjectAt(
      t.refs.find((r) => refKey(r) === leafRef(leaf)),
      leaf,
    );
  });

  const stateIn = (s: ProxySubject) => scopes()[scopeKey(s.target, s.scope)];
  /** Pane s を通しているか（どれかの層を傍受しているか）。 */
  const isOn = (s: ProxySubject) => (stateIn(s)?.layers.length ?? 0) > 0;

  /**
   * Sidebar のタブ ref を通す相手（CLI がタブを指したとき）。ターミナルのタブに、パネルを開いているペイン・通しているペインがあればそれ
   * （続けて呼んでも、通すペインが増えないように。2 つ以上なら、最後に使ったペインを先に選ぶ）。無ければ、最後に使ったペイン。
   * 通せないタブ（Database tab）と、つながっていないターミナルのタブ・もう無いブラウザのタブは undefined。
   */
  function subjectOf(ref: TabRef): ProxySubject | undefined {
    return untrack(() => {
      if (ref.kind !== "term") return subjectAt(ref, undefined);
      const t = deps.terminalsOf(ref.target, ref.ws);
      const all = (t?.ids ?? []).map((id) =>
        termSubject(ref.target, ref.ws, id),
      );
      const active = all.find((s) => s.kind === "term" && s.term === t?.active);
      if (active && isOn(active)) return active;
      const opened = open();
      return (
        all.find((s) => opened.some((x) => x.pane === s.pane)) ??
        all.find(isOn) ??
        active ??
        all[0]
      );
    });
  }

  /** Tab の中身 refs に、Pane s が入っているか。 */
  const within = (refs: readonly TabRef[], s: ProxySubject) =>
    refs.some((r) => refKey(r) === s.tab);
  /** s が今出している Tab の Pane か（キーを動かすのは、出しているときだけ）。 */
  const isShown = (s: ProxySubject) =>
    within(untrack(deps.tabPanes.shown)?.refs ?? [], s);

  /** Pane s のパネルを開く。同じ Tab のほかの Pane のパネルは閉じる（1 つの Tab に 1 つだけ出す）。 */
  function openOnly(s: ProxySubject) {
    const refs =
      untrack(deps.workspaces.gws)
        .list.map((g) => displayTabOf(g, s.tab)?.refs)
        .find((r) => r !== undefined) ?? [];
    setOpen((all) => [
      ...all.filter((x) => x.pane !== s.pane && !within(refs, x)),
      s,
    ]);
  }
  const closeOpen = (pane: string) =>
    setOpen((all) => all.filter((x) => x.pane !== pane));

  /** 今出している Tab のパネル。開いていなければ undefined。 */
  const panel = createMemo<ProxyPanelState | undefined>(() => {
    const refs = deps.tabPanes.shown()?.refs ?? [];
    const s = open()
      .filter((x) => within(refs, x) && stateIn(x))
      .at(-1);
    const scope = s && stateIn(s);
    if (!s || !scope) return undefined;
    const key = scopeKey(s.target, s.scope);
    return {
      subject: s,
      scope,
      selected: selected()[key],
      detail: details()[key],
      side: side(),
      edit: edits()[key],
    };
  });

  /** やめる・止めるの相手：キーを向けている Pane を通していればそれ、通していなければ、出しているパネルの Pane。 */
  const current = () =>
    untrack(() => {
      const s = subject();
      return s && isOn(s) ? s : (panel()?.subject ?? s);
    });

  /** キーを向けている Pane を通しているか。 */
  const proxied = createMemo(() => {
    const s = subject();
    return !!s && isOn(s);
  });

  function without<V>(r: Record<string, V>, key: string): Record<string, V> {
    if (!(key in r)) return r;
    const next = { ...r };
    delete next[key];
    return next;
  }

  /** 単位を、画面の持ち物から外す。その単位に通していたブラウザのタブは、プロキシ無しに戻す（webview を作り直す）。 */
  function dropScope(target: string, scope: string) {
    const key = scopeKey(target, scope);
    batch(() => {
      setScopes((s) => without(s, key));
      setSelected((s) => without(s, key));
      setDetails((s) => without(s, key));
      setEdits((s) => without(s, key));
      setOpen((all) =>
        all.filter((s) => s.target !== target || s.scope !== scope),
      );
      if (target === LOCAL)
        for (const t of untrack(tabs).tabs)
          if (t.proxy?.scope === scope)
            setTabs((s) => updateTab(s, t.id, { proxy: undefined }));
    });
  }

  /** できなかった理由 error を fail に伝える（見出しは「プロキシを使えない」）。 */
  const cannotTo = (fail: ProxyFail, error: string) =>
    fail({ title: T("cannot.proxy.title"), error });

  /**
   * マシン target につながっていて、kisui serve がプロキシを持つなら、その接続。無ければ理由を fail に伝えて undefined
   * （quiet なら伝えない）。
   */
  function sessionFor(
    target: string,
    quiet = false,
    cap = "proxy",
    fail: ProxyFail = notice,
  ) {
    const session = untrack(deps.sessions.sessions)[target];
    const st = untrack(deps.sessions.states)[target];
    const machine = deps.sessions.labelOf(target);
    if (!session || st?.kind !== "connected") {
      if (!quiet) cannotTo(fail, T("cannot.proxy.disconnected", { machine }));
      return undefined;
    }
    if (!hasCapability(st.hello, cap)) {
      if (!quiet) cannotTo(fail, T("cannot.proxy.old", { machine }));
      return undefined;
    }
    return session;
  }

  /** ブラウザのタブ id の localhost が指すマシン。 */
  function machineOf(id: string): string {
    const t = untrack(tabs).tabs.find((x) => x.id === id);
    return t ? deps.machineOfPage(t) : LOCAL;
  }

  /**
   * ブラウザのページの単位 scope に、リモートのマシンの localhost のポート port が、手元の 127.0.0.1 の local に中継されて
   * いることを伝える（features/pages.ts の resolveFor）。伝えられなければ、理由で断る。
   */
  async function relayLoopback(scope: string, port: number, local: number) {
    const session = untrack(deps.sessions.sessions)[LOCAL];
    if (!session)
      throw new Error(
        T("cannot.proxy.disconnected", {
          machine: deps.sessions.labelOf(LOCAL),
        }),
      );
    await session.request("proxy.relay", { scope, port, local });
  }

  /** Pane s を通し始める。始められたら true。ターミナルは、通すものとして作ったものだけ。 */
  async function start(s: ProxySubject, fail: ProxyFail): Promise<boolean> {
    const key = scopeKey(s.target, s.scope);
    if (starting.has(key)) return false;
    const session = sessionFor(s.target, false, "proxy", fail);
    if (!session) return false;
    starting.add(key);
    arriving.set(key, []);
    try {
      const machine = s.kind === "term" ? s.target : machineOf(s.browserTab);
      const r = await session.request(
        "proxy.start",
        s.kind === "term"
          ? { termId: s.term }
          : {
              scope: s.scope,
              loopback: machine === LOCAL ? "local" : "remote",
            },
      );
      batch(() => {
        setScopes((all) => ({
          ...all,
          [key]: {
            target: s.target,
            scope: r.scope,
            ...(s.kind === "term" ? { term: s.term } : {}),
            port: r.port,
            layers: r.layers ?? ["http"],
            flows: mergeLate(key, r.flows),
            holding: r.holding ?? false,
          },
        }));
        if (s.kind === "browser")
          setTabs((t) =>
            updateTab(t, s.browserTab, {
              proxy: {
                scope: r.scope,
                port: r.port,
                ca: r.caCert,
                loopback: r.loopback,
                machine,
              },
            }),
          );
      });
      return true;
    } catch (e) {
      fail({ title: T("err.proxy.start"), error: message(e) });
      return false;
    } finally {
      starting.delete(key);
      arriving.delete(key);
    }
  }

  /** 通すターミナルを隣に足している途中の Pane のキー */
  const adding = new Set<string>();

  /** ターミナル s の隣に、通すターミナルを足す。足せたら、足したターミナル。 */
  async function addBeside(
    s: ProxySubject & { kind: "term" },
    fail: ProxyFail,
  ): Promise<ProxySubject | undefined> {
    if (!sessionFor(s.target, false, "proxy.pane", fail)) return undefined;
    // 続けて押しても、足すのは 1 つ
    if (adding.has(s.pane)) return undefined;
    adding.add(s.pane);
    const term = await deps.addTerminal(s).finally(() => adding.delete(s.pane));
    if (term !== undefined) return termSubject(s.target, s.ws, term);
    // キー操作では、足せなかった理由（小さすぎる、など）がもう右下に出ている
    if (fail !== notice)
      fail({ title: T("err.proxy.start"), error: T("err.proxy.addPane") });
    return undefined;
  }

  /**
   * キーを向けている Pane のパネルを開く（リーダーの `x p`）。まだ通していなければ、通し始める。もう開いていれば、キーを向けるだけ。
   */
  async function openPanel() {
    const s = untrack(subject);
    if (!s) {
      cannotTo(notice, T("cannot.proxy.noTab"));
      return;
    }
    await openPanelOf(s, notice);
  }

  /**
   * Pane s のパネルを開く（openPanel と、CLI の `kisui proxy panel`）。まだ通していなければ、通し始める。開けたら、パネルを開いた Pane。
   * s が、通すものとして作ったターミナルでなければ、隣に足したターミナルのパネルを開き、キーはそのターミナルに置く（すぐに打てるように）。
   * それ以外でキーをパネルに向けるのは、s が今出している Tab にあるときだけ。
   */
  async function openPanelOf(
    s: ProxySubject,
    fail: ProxyFail,
  ): Promise<ProxySubject | undefined> {
    const fresh = s.kind === "term" && !untrack(() => stateIn(s));
    const at = fresh ? await addBeside(s, fail) : s;
    if (!at) return undefined;
    if (!untrack(() => isOn(at)) && !(await start(at, fail))) return undefined;
    openOnly(at);
    // 始めている間にほかの Tab へ移っていたら、キーは動かさない（戻ったときにパネルは出ている）
    if (fresh || !isShown(at)) return at;
    deps.forgetPageReturn();
    deps.focusPanel();
    return at;
  }

  /**
   * 今出しているパネルを閉じる（リーダーの `x c`・パネルの `q`）。通したまま、記録は続ける。
   * 要求を止めるのを入れていたら、やめる（止めた要求を流す・捨てる場所が見えなくなるので。止めていた要求はそのまま流れる）。
   */
  function closePanel() {
    const p = untrack(panel);
    if (p) closePanelOf(p.subject);
  }

  /**
   * Pane s のパネルを閉じる（closePanel と、CLI の `kisui proxy close`）。開いていなければ何もせず false。
   * キーを Pane に戻すのは、s が今出している Tab にあるときだけ。
   */
  function closePanelOf(s: ProxySubject) {
    if (!untrack(open).some((x) => x.pane === s.pane)) return false;
    closeOpen(s.pane);
    const key = scopeKey(s.target, s.scope);
    if (untrack(scopes)[key]?.holding) void setHold(key, false, true);
    if (isShown(s)) deps.focusTerminal();
    return true;
  }

  /** キーを向けている Pane（通していなければ、出しているパネルの Pane）を通すのをやめる（リーダーの `x s`）。パネルも閉じる。 */
  async function stopCurrent() {
    const s = current();
    if (!s) {
      cannotTo(notice, T("cannot.proxy.notOn"));
      return;
    }
    await stopOf(s, notice);
  }

  /**
   * Pane s を通すのをやめる（stopCurrent と、CLI の `kisui proxy stop`）。パネルも閉じる。やめられたら true。
   * キーを Pane に戻すのは、s が今出している Tab にあるときだけ。
   */
  async function stopOf(s: ProxySubject, fail: ProxyFail) {
    const opened = untrack(open).some((x) => x.pane === s.pane);
    // ブラウザのページは、どの層も傍受していない間も、プロキシを使い続けている（やめると、プロキシ無しで読み直す）
    if (
      !untrack(() => stateIn(s) && (s.kind === "browser" || isOn(s) || opened))
    ) {
      cannotTo(fail, T("cannot.proxy.notOn"));
      return false;
    }
    const session = sessionFor(s.target, false, "proxy", fail);
    if (!session) return false;
    try {
      await session.request("proxy.stop", { scope: s.scope });
    } catch (e) {
      fail({ title: T("err.proxy.stop"), error: message(e) });
      return false;
    }
    batch(() => {
      const was = untrack(() => stateIn(s));
      dropScope(s.target, s.scope);
      // ターミナルの待ち受け口は残る（また通せるように、覚えておく）
      if (s.kind === "term" && was)
        setScopes((all) => ({
          ...all,
          [scopeKey(s.target, s.scope)]: {
            ...was,
            layers: [],
            flows: [],
            holding: false,
          },
        }));
    });
    if (isShown(s)) deps.focusTerminal();
    return true;
  }

  /**
   * 出しているパネルの Pane の、層 layer の傍受を切り替える（パネルの頭のボタンと `t`）。やめている間も、待ち受け口はそのままで、
   * 記録だけをしない（ページを読み直さず、ログインも残る）。
   */
  async function toggleLayer(layer: Layer) {
    const p = untrack(panel);
    if (!p) return;
    const key = scopeKey(p.scope.target, p.scope.scope);
    const session = sessionFor(p.scope.target, false, "proxy.pane");
    if (!session) return;
    const now = p.scope.layers;
    const layers = now.includes(layer)
      ? now.filter((l) => l !== layer)
      : [...now, layer];
    try {
      const r = await session.request("proxy.layers", {
        scope: p.scope.scope,
        layers,
      });
      setScopes((s) =>
        s[key]
          ? {
              ...s,
              [key]: { ...s[key]!, layers: r.layers, holding: r.holding },
            }
          : s,
      );
    } catch (e) {
      notice({ title: T("err.proxy.layers"), error: message(e) });
    }
  }

  /** 単位 key で選んでいる通信の中身を読む（読み直す）。 */
  async function loadDetail(key: string, id: number) {
    const st = untrack(scopes)[key];
    const session = st && sessionFor(st.target, true);
    if (!st || !session) return;
    // 同じ通信を読み直す間は、前に読んだ中身を出したままにする
    setDetails((d) => (d[key]?.id === id ? d : { ...d, [key]: { id } }));
    let next: ProxyDetailState;
    try {
      next = {
        id,
        detail: await session.request("proxy.detail", { scope: st.scope, id }),
      };
    } catch (e) {
      next = { id, error: message(e) };
    }
    // 読んでいる間に、ほかの通信を選んだ・単位が無くなった
    if (untrack(selected)[key] !== id || !untrack(scopes)[key]) return;
    setDetails((d) => ({ ...d, [key]: next }));
  }

  /** パネルで通信 id を選ぶ（中身を読む）。 */
  function select(id: number) {
    const p = untrack(panel);
    if (!p) return;
    const key = scopeKey(p.scope.target, p.scope.scope);
    // 書き換えている間は、ほかの通信を選ばない（書いたものを失わないよう、送るかやめるまで）
    if (untrack(selected)[key] === id || untrack(edits)[key]) return;
    setSelected((s) => ({ ...s, [key]: id }));
    void loadDetail(key, id);
  }

  /** パネルで選ぶ通信を動かす（`j` `k` `g` `G`）。 */
  function step(to: "next" | "prev" | "first" | "last") {
    const p = untrack(panel);
    if (!p) return;
    const id = stepSelection(p.scope.flows, p.selected, to);
    if (id !== undefined) select(id);
  }

  // ---- 書き換えて送り直す（#410）----

  /** 今のパネルの単位のキーと、書き換えている要求。書き換えていなければ undefined。 */
  function currentEdit() {
    const p = untrack(panel);
    if (!p) return undefined;
    const key = scopeKey(p.scope.target, p.scope.scope);
    const e = untrack(edits)[key];
    return e ? { p, key, e } : undefined;
  }

  /**
   * パネルで選んでいる通信の要求を書き換える欄を開く（パネルの `e`）。中身をまだ読んでいなければ読んでから開く。
   * kisui serve が送り直しを知らなければ（古い版）、その旨を知らせる。
   */
  async function startEdit() {
    const p = untrack(panel);
    if (!p) return;
    const key = scopeKey(p.scope.target, p.scope.scope);
    if (untrack(edits)[key]) return;
    const id = p.selected;
    if (id === undefined) {
      cannot(T("cannot.proxy.title"), T("cannot.proxy.noFlow"));
      return;
    }
    // 止めている要求は、書き換えて流す（#411）。ほかは、書き換えて送り直す
    const held = p.scope.flows.find((f) => f.id === id)?.state === "held";
    if (
      !sessionFor(p.scope.target, false, held ? "proxy.hold" : "proxy.resend")
    )
      return;
    const loaded = () => {
      const d = untrack(details)[key];
      return d?.id === id ? d.detail : undefined;
    };
    if (!loaded()) await loadDetail(key, id);
    const d = loaded();
    // 読めなかった（もう覚えていない）か、読んでいる間にほかの通信を選んだ・単位が無くなった
    if (!d || untrack(selected)[key] !== id || !untrack(scopes)[key]) {
      if (!d && untrack(selected)[key] === id)
        cannot(T("cannot.proxy.title"), T("cannot.proxy.noDetail"));
      return;
    }
    setEdits((all) => ({
      ...all,
      [key]: { draft: draftFrom(d), held, sending: false },
    }));
    deps.focusPanel();
  }

  /** 書き換えている要求を書き換える（欄に打ったもの）。 */
  function editDraft(patch: Partial<Omit<ProxyDraft, "from">>) {
    const c = currentEdit();
    if (!c) return;
    setEdits((all) => ({
      ...all,
      [c.key]: { ...c.e, draft: { ...c.e.draft, ...patch }, error: undefined },
    }));
  }

  /** 書き換えをやめて、中身に戻る（欄の Esc）。 */
  function cancelEdit() {
    const c = currentEdit();
    if (!c) return;
    setEdits((all) => without(all, c.key));
    deps.focusPanel();
  }

  /**
   * 書き換えた要求を送り直す（欄の Cmd+Enter・Ctrl+Enter）。送り始めたら欄を閉じ、送った通信を選んで、応答の側を出す
   * （応答は、届いたら知らせ（proxy.flow）で一覧と中身に入る）。送れなければ、欄に理由を出す。
   * 止めている要求を書き換えていたら（#411）、送り直すのではなく、止めた要求を書き換えて流す。
   */
  async function sendEdit() {
    const c = currentEdit();
    if (!c || c.e.sending) return;
    const { key, e, p } = c;
    const setError = (error: string) =>
      setEdits((all) =>
        all[key]
          ? { ...all, [key]: { ...all[key]!, sending: false, error } }
          : all,
      );
    const parsed = parseHeaders(e.draft.headers);
    if ("badLine" in parsed) {
      setError(T("proxy.edit.badHeader", { line: parsed.badLine }));
      return;
    }
    const session = sessionFor(
      p.scope.target,
      false,
      e.held ? "proxy.hold" : "proxy.resend",
    );
    if (!session) return;
    setEdits((all) => ({
      ...all,
      [key]: { ...e, sending: true, error: undefined },
    }));
    const request = {
      method: e.draft.method.trim(),
      url: e.draft.url.trim(),
      headers: parsed.headers,
      ...(e.draft.body.text === undefined ? {} : { body: e.draft.body.text }),
      ...(e.draft.connectTo?.trim()
        ? { connectTo: e.draft.connectTo.trim() }
        : {}),
    };
    const send = e.held ? forwardEdited : resendEdited;
    try {
      await send(session, key, p.scope.scope, e.draft.from, request);
    } catch (err) {
      setError(message(err));
    }
  }

  /** 書き換える欄から送る要求（proxy.resend と、proxy.release の edit で同じ形）。 */
  type EditedRequest = Pick<
    Requests["proxy.resend"]["params"],
    "method" | "url" | "headers" | "body" | "connectTo"
  >;

  /** 送っている間に、単位が無くなった・書き換えをやめた。 */
  const editGone = (key: string) =>
    !untrack(scopes)[key] || !untrack(edits)[key];

  /**
   * 書き換えた要求 request を、通信 from を送り直したものとして送る（#410）。送り始めたら欄を閉じ、送った通信を選んで、
   * 応答の側を出す。kisui serve が断ったら投げる。
   */
  async function resendEdited(
    session: NonNullable<ReturnType<typeof sessionFor>>,
    key: string,
    scope: string,
    from: number,
    request: EditedRequest,
  ) {
    const { flow } = await session.request("proxy.resend", {
      scope,
      from,
      ...request,
    });
    if (editGone(key)) return;
    batch(() => {
      setScopes((s) => {
        const st = s[key];
        return st
          ? { ...s, [key]: { ...st, flows: applyFlow(st.flows, flow) } }
          : s;
      });
      setEdits((all) => without(all, key));
      setSelected((s) => ({ ...s, [key]: flow.id }));
      setSide("response");
    });
    void loadDetail(key, flow.id);
    deps.focusPanel();
  }

  /**
   * 止めている要求 id を、書き換えた要求 request にして流す（#411）。流したら欄を閉じ、次の止めている要求を選ぶ
   * （afterRelease）。kisui serve が断ったら投げる（要求は止めたまま）。
   */
  async function forwardEdited(
    session: NonNullable<ReturnType<typeof sessionFor>>,
    key: string,
    scope: string,
    id: number,
    request: EditedRequest,
  ) {
    await session.request("proxy.release", {
      scope,
      id,
      action: "edit",
      ...request,
    });
    if (editGone(key)) return;
    setEdits((all) => without(all, key));
    afterRelease(key, id, true);
    deps.focusPanel();
  }

  // ---- 途中で止める（#411）----

  /**
   * 単位 key の、要求を止めるのを入れる・やめる。quiet なら、できなくても知らせない（パネルを閉じたときの後始末）。
   * 入れられた・やめられたら true。
   */
  async function setHold(
    key: string,
    on: boolean,
    quiet = false,
    fail: ProxyFail = notice,
  ) {
    const st = untrack(scopes)[key];
    const session = st && sessionFor(st.target, quiet, "proxy.hold", fail);
    if (!st || !session) return false;
    let holding: boolean;
    try {
      ({ holding } = await session.request("proxy.hold", {
        scope: st.scope,
        on,
      }));
    } catch (e) {
      if (!quiet) fail({ title: T("err.proxy.hold"), error: message(e) });
      return false;
    }
    setScopes((s) => (s[key] ? { ...s, [key]: { ...s[key]!, holding } } : s));
    return true;
  }

  /**
   * 要求を止めるのを切り替える（リーダーの `x i`・パネルの `i`）。相手は s（省くと、キーを向けている Pane。通していなければ、出しているパネルの
   * Pane）。通していなければ、できないと知らせる。入れたとき、パネルが閉じていれば開く（止めた要求を流す・捨てる場所なので）。
   */
  async function toggleHold(s: ProxySubject | undefined = current()) {
    if (!s) {
      cannotTo(notice, T("cannot.proxy.notOn"));
      return;
    }
    await holdOf(s, undefined, notice);
  }

  /**
   * Pane s の、要求を止めるのを入れる（on が true）・やめる（false）・切り替える（undefined）。toggleHold と、CLI の
   * `kisui proxy hold`。通していない Pane では、できないと fail に伝えて false。入れたとき、パネルが閉じていれば開く
   * （キーをパネルに向けるのは、s が今出している Tab にあるときだけ）。
   */
  async function holdOf(
    s: ProxySubject,
    on: boolean | undefined,
    fail: ProxyFail,
  ) {
    const key = scopeKey(s.target, s.scope);
    const st = untrack(scopes)[key];
    if (!st || !untrack(() => isOn(s))) {
      cannotTo(fail, T("cannot.proxy.notOn"));
      return false;
    }
    if (!(await setHold(key, on ?? !st.holding, false, fail))) return false;
    if (
      !untrack(scopes)[key]?.holding ||
      untrack(open).some((x) => x.pane === s.pane)
    )
      return true;
    openOnly(s);
    if (!isShown(s)) return true;
    deps.forgetPageReturn();
    deps.focusPanel();
    return true;
  }

  /**
   * 止めていた要求 id を流した・捨てたあとの、パネルの選び方。ほかに止めている要求があれば、いちばん古いものを選ぶ
   * （止めた順に 1 つずつ決めていけるように）。無ければ、そのままにして、流したものは応答の側を出す。
   */
  function afterRelease(key: string, id: number, forwarded: boolean) {
    const st = untrack(scopes)[key];
    if (!st) return;
    const next = oldestHeld(st.flows, id);
    if (next === undefined) {
      if (forwarded && untrack(selected)[key] === id) setSide("response");
      return;
    }
    setSelected((s) => ({ ...s, [key]: next }));
    void loadDetail(key, next);
  }

  /**
   * パネルで選んでいる、止めている要求を、そのまま流す（パネルの `f`）・捨てる（`d`）。止めている要求を選んでいなければ、
   * できないと知らせる。書き換えて流すのは、書き換える欄から（startEdit・sendEdit）。
   */
  async function releaseHeld(action: "forward" | "drop") {
    const p = untrack(panel);
    if (!p || p.edit) return;
    const key = scopeKey(p.scope.target, p.scope.scope);
    const id = p.selected;
    if (
      id === undefined ||
      p.scope.flows.find((f) => f.id === id)?.state !== "held"
    ) {
      cannot(T("cannot.proxy.title"), T("cannot.proxy.notHeld"));
      return;
    }
    const session = sessionFor(p.scope.target, false, "proxy.hold");
    if (!session) return;
    try {
      await session.request("proxy.release", {
        scope: p.scope.scope,
        id,
        action,
      });
    } catch (e) {
      deps.setFocusError({ title: T("err.proxy.release"), error: message(e) });
      return;
    }
    afterRelease(key, id, action === "forward");
  }

  // 接続ごとに、通信の知らせ（proxy.flow）を受ける
  const offs = new Map<string, () => void>();
  createEffect(() => {
    const all = deps.sessions.sessions();
    for (const [target, off] of [...offs])
      if (!all[target]) {
        off();
        offs.delete(target);
      }
    for (const [target, session] of Object.entries(all)) {
      if (offs.has(target)) continue;
      offs.set(
        target,
        session.onProxyFlow((n) => {
          const key = scopeKey(target, n.scope);
          arriving.get(key)?.push(n.flow);
          if (!untrack(scopes)[key]) return;
          setScopes((s) => {
            const st = s[key];
            return st
              ? { ...s, [key]: { ...st, flows: applyFlow(st.flows, n.flow) } }
              : s;
          });
          // 選んでいる通信が進んだら（応答が来た・終わった）、中身を読み直す
          const sel = untrack(selected)[key];
          if (sel === n.flow.id) void loadDetail(key, n.flow.id);
          else if (
            n.flow.state === "held" &&
            !untrack(edits)[key] &&
            untrack(scopes)[key]?.flows.find((f) => f.id === sel)?.state !==
              "held"
          ) {
            // 要求が止まった（#411）。止めている要求を選んでいなければ、これを選ぶ（すぐに流す・捨てるを決められるように）
            setSelected((s) => ({ ...s, [key]: n.flow.id }));
            void loadDetail(key, n.flow.id);
          }
        }),
      );
    }
  });
  onCleanup(() => {
    for (const off of offs.values()) off();
    offs.clear();
  });

  /**
   * マシン target の kisui serve が通している単位に、画面の持ち物を合わせる（つないだ・つなぎ直したとき）。
   * - ターミナルの単位：画面が知らなければ、記録を読んで持つ（Window を開き直しても、通したまま戻る）
   * - 画面が持つのに kisui serve に無い単位（kisui serve が作り直された）：外す
   * - どのタブも使っていないブラウザのページの単位（前の Window の残り）：止める
   * - ターミナルのタブごとに通す版の単位（"ws:"）：画面に出す場所が無いので、記録しているならやめさせる（待ち受け口は中継だけを続け、
   *   kisui serve がワークスペースと一緒に閉じる）
   */
  async function sync(target: string) {
    const session = sessionFor(target, true);
    if (!session) return;
    let list;
    try {
      list = (await session.request("proxy.list", {})).scopes;
    } catch {
      return;
    }
    const live = new Set(list.map((sc) => sc.scope));
    for (const st of Object.values(untrack(scopes)))
      if (
        st.target === target &&
        !live.has(st.scope) &&
        !starting.has(scopeKey(target, st.scope))
      )
        dropScope(target, st.scope);
    for (const sc of list) {
      const key = scopeKey(target, sc.scope);
      if (starting.has(key)) continue;
      if (sc.scope.startsWith("ws:") && layersOf(sc).length === 0) continue;
      const used =
        sc.termId !== undefined ||
        (target === LOCAL &&
          untrack(tabs).tabs.some((t) => t.proxy?.scope === sc.scope));
      if (!used) {
        void session.request("proxy.stop", { scope: sc.scope }).catch(() => {});
        continue;
      }
      arriving.set(key, []);
      try {
        const { flows } = await session.request("proxy.flows", {
          scope: sc.scope,
        });
        setScopes((s) => ({
          ...s,
          [key]: {
            target,
            scope: sc.scope,
            ...(sc.termId === undefined ? {} : { term: sc.termId }),
            port: sc.port,
            layers: layersOf(sc),
            flows: mergeLate(key, flows),
            holding: sc.holding ?? false,
          },
        }));
      } catch {
        // 読めなければ、次につないだときに合わせる
        arriving.delete(key);
      }
    }
  }
  const connected = new Set<string>();
  createEffect(() => {
    const states = deps.sessions.states();
    for (const [target, st] of Object.entries(states))
      if (st.kind === "connected" && !connected.has(target)) {
        connected.add(target);
        void untrack(() => sync(target));
      }
    // 切れた接続（切ったマシンは、一覧からも無くなる）
    for (const target of [...connected]) {
      if (states[target]?.kind === "connected") continue;
      connected.delete(target);
      if (target !== LOCAL) continue;
      // 手元の kisui serve との接続が切れた。プロキシが動いているか分からないので、通しているブラウザのタブを、
      // つなぎ直しを待たずにプロキシ無しに戻す。webview は、そのポートをプロキシにして、証明書を確かめない設定の
      // まま残る。kisui serve が落ちていると、空いたポートで別のプロセスが待ち受けられる
      untrack(() => {
        for (const st of Object.values(scopes()))
          if (st.target === LOCAL && st.term === undefined)
            dropScope(LOCAL, st.scope);
      });
    }
  });

  // 閉じたブラウザのタブの単位を止める（どのタブも使わなくなったら）
  createEffect(() => {
    const used = new Set(
      tabs()
        .tabs.map((t) => t.proxy?.scope)
        .filter((s) => s !== undefined),
    );
    for (const st of Object.values(untrack(scopes))) {
      if (st.target !== LOCAL || st.term !== undefined) continue;
      if (used.has(st.scope) || starting.has(scopeKey(LOCAL, st.scope)))
        continue;
      dropScope(LOCAL, st.scope);
      void sessionFor(LOCAL, true)
        ?.request("proxy.stop", { scope: st.scope })
        .catch(() => {});
    }
  });

  // 閉じたターミナルの単位を外す（待ち受け口は kisui serve が閉じる）
  createEffect(() => {
    const lists = deps.sessions.workspaces();
    for (const st of Object.values(untrack(scopes))) {
      const { term } = st;
      if (term === undefined) continue;
      const list = lists[st.target];
      // 一覧が分からない間（つながっていない）は、そのままにする
      if (
        !list ||
        untrack(deps.sessions.states)[st.target]?.kind !== "connected"
      )
        continue;
      if (!list.some((w) => w.terms.includes(term)))
        dropScope(st.target, st.scope);
    }
  });

  return {
    /** 今出している Tab のパネル（開いていなければ undefined） */
    panel,
    /** キーを向けている Pane を通しているか */
    proxied,
    /** ターミナルのタブ（マシン target のワークスペース ws）に、通しているペインがあるか（サイドバーのタブの行の札） */
    isProxiedTerm: (target: string, ws: WorkspaceId) =>
      (
        deps.sessions.workspaces()[target]?.find((w) => w.id === ws)?.terms ??
        []
      ).some((id) => isOn(termSubject(target, ws, id))),
    /** ターミナル term を通しているか（ペインの上の札） */
    isProxiedPane: (target: string, term: TermId) =>
      (scopes()[scopeKey(target, paneScope(term))]?.layers.length ?? 0) > 0,
    /** ブラウザのタブ tab を通しているか（URL バーの札） */
    isProxiedPage: (tab: string) => {
      // 通しているページが開いた新しいタブは、元のタブの scope を使う
      const b = tabs().tabs.find((t) => t.id === tab);
      return !!b && isOn(browserSubject(b));
    },
    openPanel,
    closePanel,
    stopCurrent,
    relayLoopback,
    subjectOf,
    openPanelOf,
    closePanelOf,
    stopOf,
    holdOf,
    /**
     * 単位を通しているか、要求を止めているか、止めたまま流す・捨てるを待っている要求の数（CLI の答えと、CLI が止めた要求を
     * 流さないための確かめ）。通していなければ undefined
     */
    stateOf(
      s: ProxySubject,
    ): { port: number; holding: boolean; held: number } | undefined {
      const st = untrack(() => (isOn(s) ? stateIn(s) : undefined));
      return (
        st && {
          port: st.port,
          holding: st.holding,
          held: st.flows.filter((f) => f.state === "held").length,
        }
      );
    },
    select,
    step,
    startEdit,
    editDraft,
    cancelEdit,
    sendEdit,
    toggleHold,
    toggleLayer,
    releaseHeld,
    /** 中身の「要求」と「応答」を切り替える（side を渡せばその側に） */
    toggleSide(to?: ProxySide) {
      setSide((s) => to ?? (s === "request" ? "response" : "request"));
    },
  };
}

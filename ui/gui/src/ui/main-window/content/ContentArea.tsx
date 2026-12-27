// 右のペイン。今の Tab の Pane（ターミナル・動画・画像・PDF・ブラウザのページ・DB）を、Pane の土台（ui/gui/src/panes/）で並べる。
// どの種類の App を知っているのもここだけで、土台には PaneContent の形で渡す。
// 別の Tab を出している間も、最近出したターミナルのタブのペイン（ターミナルと App）は外さずに隠しておく（戻ったときに、すぐ続きが見える。
// features/workspaces/recentTabs.ts）。
// 空のワークスペース（#307）を選んでいる間は、タブが無いことを伝える画面（EmptyWorkspace.tsx）で覆う。
// プロキシのパネル（#409）を開いているタブでは、場所を左右に分け、右にパネル（proxy/ProxyPanel.tsx）を出す（左の Pane は縮む）。
import {
  createEffect,
  createMemo,
  createSignal,
  mapArray,
  onCleanup,
  onMount,
  Show,
  type Accessor,
  type JSX,
} from "solid-js";
import { Dynamic } from "solid-js/web";

import type { PaneContent, PaneView } from "../../../panes/app.ts";
import type { SidebarHost } from "../../../panes/createPaneSides.ts";
import { PaneGrid, type PaneTab } from "../../../panes/PaneGrid.tsx";
import { renamePanes, type PaneLayout } from "../../../panes/tree.ts";
import type { Bookmarks } from "#apps/browser/features/bookmarksStore.ts";
import type { Pages } from "#apps/browser/features/pages.ts";
import type { BrowserTabs } from "#apps/browser/features/tabsStore.ts";
import type { DbTabs } from "#apps/db/features/controller.ts";
import {
  browserKey,
  dbKey,
  dbLabel,
  emptyKey,
  termKey,
  type TabRef,
} from "../../../features/workspaces/model.ts";
import { leafRef, paneKey } from "../../../features/workspaces/mixed.ts";
import type { WorkspaceFocus } from "../../../features/workspaces/rows.ts";
import {
  rememberTab,
  type RecentTabs,
} from "../../../features/workspaces/recentTabs.ts";
import type { EmptyTabs } from "../../../features/workspaces/emptyTabs.ts";
import type { TabPanes } from "../../../features/workspaces/tabPanes.ts";
import type { WorkspaceId } from "../../../infrastructure/rpc/protocol.ts";
import {
  interceptKeys,
  leaderKeyName,
} from "../../../features/commands/commands.ts";
import { IS_MAC } from "../../../features/commands/guiKeys.ts";
import type { ReportProblem } from "../../../features/problem.ts";
import type { PaneMachine } from "../../../features/sessions/paneMachine.ts";
import type { Proxy } from "../../../features/proxy/controller.ts";
import type { Terminals } from "#apps/terminal/features/controller.ts";
import { T } from "../../../i18n/index.ts";
import type { FocusUi } from "../focus.ts";
import { askClipboardRead } from "../../../features/clipboard/clipboardPrompt.ts";
import { askTransfer } from "../../../features/file-transfer/transferPrompt.ts";
import { usePorts } from "../../ports.ts";
import { copiedNotice } from "../notifications/CopiedToast.tsx";
import { reportTermCellWidth } from "../termCell.ts";
// CSS を持つ部品の import は、この順（ブラウザ → リーダーの案内 → ターミナル → 空のワークスペース → 空のタブ → DB のタブ → プロキシのパネル）を変えない（理由は page.tsx）
import { BrowserPane } from "#apps/browser/ui/BrowserPane.tsx";
import { createPageViews } from "#apps/browser/ui/pageViews.ts";
import { leaderPath } from "../commands/LeaderMenu.tsx";
import { othersText, terminalPanes } from "#apps/terminal/ui/terminalPanes.tsx";
import { TerminalEnvContext, type TerminalEnv } from "#apps/terminal/ui/env.ts";
import { FileView } from "#apps/media/ui/FileView.tsx";
import { VideoView } from "#apps/media/ui/VideoView.tsx";
import { AppPane } from "../../modules/apps/AppPane.tsx";
import type { AppOutside, AppViews } from "../../modules/apps/view.ts";
import type { WindowEls } from "../els.ts";
import { EmptyWorkspace } from "./EmptyWorkspace.tsx";
import { EmptyTab } from "./EmptyTab.tsx";
import { DbTabView } from "#apps/db/ui/DbTabView.tsx";
import { DbSide } from "#apps/db/ui/tree/DbSide.tsx";
import { openKeyList } from "../../modules/commands/KeyListDialog.tsx";
import { ProxyPanel } from "./proxy/ProxyPanel.tsx";

/** 右のペイン。今の Tab の Pane を並べる。 */
export function ContentArea(props: {
  /** ペインの要素を受け取る */
  ref: (el: HTMLDivElement) => void;
  /** 内蔵ブラウザのページを、画面の並びが変わるより先に動かす関数を受け取る */
  movePagesRef: (move: NonNullable<WindowEls["movePagesAhead"]>) => void;
  /** 内蔵ブラウザのタブを使うか（設定の [gui.browser] enabled。#202） */
  browser: boolean;
  /** 空のワークスペース（タブが 1 つも無い。#307）を選んでいるか。タブが無いことを伝える画面を出す */
  empty: boolean;
  terminals: Terminals;
  /** 今出している Tab の Pane */
  tabPanes: TabPanes;
  /** 空のタブに Pane を作る操作 */
  emptyTabs: EmptyTabs;
  /** タブを Detached Window に出しているか */
  detached: (ref: TabRef) => boolean;
  /** App のペインを描く部品（App の名前 → 部品） */
  appViews: AppViews;
  /** 保存していないものを捨てて閉じてよいかを、聞いている間か */
  discardAsked: boolean;
  /** 今いるワークスペースで最後に使ったターミナルのタブ（無ければ null） */
  focus: Accessor<WorkspaceFocus | null>;
  browserTabs: BrowserTabs;
  pages: Pages;
  db: DbTabs;
  /** プロキシのパネル（#409） */
  proxy: Proxy;
  /** マシンにつながっているか */
  connected: (target: string) => boolean;
  /** マシンの名前 */
  labelOf: (target: string) => string;
  /** Pane の上の端の帯に出すマシン（マシンが「ローカル」だけなら undefined） */
  machineOf: (target: string) => PaneMachine | undefined;
  bookmarks: Bookmarks;
  focusUi: FocusUi;
  /** Pane の中身がサイドバーに出すものの置き場 */
  sidebar: SidebarHost;
  /** リサイズモードで選んでいる、ペインどうしの Pane border */
  litSplit: string | undefined;
  /** 画面全体の大きさ（webview の zoom） */
  scale: () => number;
  /** Window の地の要素（modules/window-ground/） */
  ground: () => HTMLElement | undefined;
  setFocusError: ReportProblem;
}): JSX.Element {
  // 部品は作り直さないので、持ち物は 1 回だけ取り出す
  const { terminals, tabPanes, emptyTabs, pages, db } = props;
  const { groupOf, termDetached, readExtra, appPort, appTerminal } = terminals;
  const { focusTerminal } = props.focusUi;
  // ターミナルのペインが、この画面に頼むこと（Main Window では、OS のクリップボード・ファイル転送・OS の通知と、人に聞く Dialog が使える）
  const ports = usePorts();
  const terminalEnv: TerminalEnv = {
    clipboard: ports.clipboard,
    askClipboardRead,
    transfer: ports.transfer,
    askTransfer,
    notify: ports.notify,
    copied: () => copiedNotice.show(),
    cellWidth: reportTermCellWidth,
  };
  /** マシン target のタブ ws の App のペイン pane（ターミナルの場所に出していれば、そのターミナル）が、この画面に頼むこと */
  const outsideOf = (
    target: string,
    ws: WorkspaceId,
    pane: string,
  ): AppOutside => ({
    copy: (text) =>
      void ports.clipboard.write({ kind: "text", text }).catch(() => {}),
    copied: () => copiedNotice.show(),
    openUrl: async (url, by) =>
      by === "app"
        ? pages.openUrlChecked(target, url, ws)
        : pages.openUrlFor(target, url, ws),
    terminal: (act, text, env) =>
      appTerminal({ target, ws, pane }, act, text, env),
    store: ports.store,
  });
  /** 今の Tab に並んでいる、ページのタブの id */
  const shownIds = (kind: "browser" | "db" | "empty") =>
    (tabPanes.shown()?.refs ?? []).flatMap((r) =>
      r.kind === kind ? r.id : [],
    );
  const tabOf = (id: string) =>
    props.browserTabs.tabs().tabs.find((t) => t.id === id);
  /** 今の Tab に出しているブラウザのタブ（ページ）。1 つの Pane だけを出している間は、それだけ */
  const visiblePages = createMemo(() => {
    const t = tabPanes.shown();
    return shownIds("browser")
      .filter((id) => !t?.zoomed || t.active === browserKey(id))
      .flatMap((id) => tabOf(id) ?? []);
  });
  const pageViews = props.browser
    ? createPageViews({
        os: ports.browser,
        tabs: () => props.browserTabs.tabs().tabs,
        shown: visiblePages,
        active: () => pages.shownBrowserTab()?.id,
        onPageFocus: (id) => void tabPanes.activate(browserKey(id)),
        zoom: () => props.scale(),
        keys: () => interceptKeys(IS_MAC),
        resolve: pages.resolveFor,
        onError: (title, error) => props.setFocusError({ title, error }),
        onOpened: pages.pageOpened,
        onFailed: pages.pageFailed,
        leaderOpen: () => leaderPath() !== null,
        prepare: pages.preparing,
        ground: () => props.ground(),
      })
    : undefined;
  if (pageViews)
    props.movePagesRef((preview, change) => {
      void pageViews.moveAhead(preview, change);
    });

  // ---- Pane の中身（App ごとの描き方）----
  const pageContents = createMemo(
    mapArray(
      () => (props.browser ? shownIds("browser") : []),
      (id): PaneContent => ({
        id: browserKey(id),
        layers: ["http"],
        render: (view) => (
          <Show when={tabOf(id)}>
            {(tab) => (
              <BrowserPane
                tab={tab()}
                view={view}
                pages={pages}
                views={pageViews!}
                bookmarks={props.bookmarks}
                proxied={props.proxy.isProxiedPage(id)}
                machine={props.machineOf(tab().target)}
                focusUi={props.focusUi}
              />
            )}
          </Show>
        ),
      }),
    ),
  );
  const dbContents = createMemo(
    mapArray(
      () => shownIds("db"),
      (id): PaneContent => ({
        id: dbKey(id),
        render: (view) => (
          <Show
            when={!db.detachedOf(id)}
            fallback={<NotePane view={view} text={T("db.detached")} />}
          >
            <DbPane
              id={id}
              view={view}
              db={db}
              machineOf={props.machineOf}
              onLeaveSide={focusTerminal}
            />
          </Show>
        ),
      }),
    ),
  );
  /** 空のタブに出す画面（まだ中身が無いので、中に作る Pane の種類を選ばせる） */
  const emptyContents = createMemo(
    mapArray(
      () => shownIds("empty"),
      (id): PaneContent => ({
        id: emptyKey(id),
        render: (view) => (
          <EmptyTab
            view={view}
            kinds={emptyTabs.kinds}
            machines={emptyTabs.machines()}
            machine={emptyTabs.machineOf(id)}
            onMachine={(target) => emptyTabs.setMachine(id, target)}
            onMake={(kind) => void emptyTabs.fill(id, kind)}
            onClose={() => emptyTabs.close(id)}
            onHelp={() => openKeyList("emptyTab")}
          />
        ),
      }),
    ),
  );
  /** ターミナルのタブ 1 つ（マシン target の ws）の Pane。同じタブには、いつも同じものを使う（土台が Pane を作り直さないように） */
  const madePanes = new Map<string, () => PaneContent[]>();
  function terminalsOf(target: string, ws: WorkspaceId): PaneContent[] {
    const key = termKey(target, ws);
    let made = madePanes.get(key);
    if (!made) {
      const group = () => groupOf(target, ws);
      const contents = terminalPanes({
        keyOf: (id) => paneKey(target, ws, id),
        machine: () => props.machineOf(target),
        titleOf: (id) => group()?.titles[id],
        proxied: (id) => props.proxy.isProxiedPane(target, id),
        coverOf: (id) => group()?.coverOf(id),
        onUrl: pages.openUrl,
        renderExtra: ({ pane, view, onClose, onLeave }) =>
          pane.kind === "app" ? (
            <AppPane
              pane={pane}
              port={appPort(target, ws, pane)}
              views={props.appViews}
              view={view}
              machine={props.machineOf(target)}
              outside={outsideOf(target, ws, pane.over ?? pane.id)}
              discardAsked={props.discardAsked}
              onClose={onClose}
              closeRef={(close) => group()?.setCloser(pane.id, close)}
            />
          ) : (
            <Dynamic
              component={pane.kind === "video" ? VideoView : FileView}
              pane={pane}
              read={readExtra(target, ws, pane)}
              active={view.active()}
              hidden={view.hidden()}
              place={view.place()}
              onFocus={view.onFocus}
              onClose={onClose}
              onLeave={onLeave}
              focusRef={view.focusRef}
            />
          ),
        onCloseExtra: (id) => group()?.closeExtra(id),
        onLeaveExtra: () => focusTerminal(),
      });
      made = () => contents(group()?.list ?? [], group()?.extras ?? []);
      madePanes.set(key, made);
    }
    return made();
  }
  // Detached Window に出している Terminal tab は、Main Window では描かない（#609）。同じターミナルを 2 つの画面が描くと、大きさと、
  // 出力を書き終えた知らせ（term.ack）を取り合う。ペインの部品を外し（シェルは止まらない）、代わりに 1 行だけ出す
  const DETACHED: PaneContent = {
    id: "detached",
    render: (view) => <NotePane view={view} text={T("terminal.detached")} />,
  };
  const DETACHED_TAB: PaneTab = {
    panes: [DETACHED],
    layout: undefined,
    active: DETACHED.id,
    zoomed: false,
  };
  /** ターミナルのタブだけの Tab */
  const terminalTab = createMemo((): PaneTab => {
    const f = props.focus();
    if (!f) return { ...DETACHED_TAB, panes: [] };
    if (termDetached()) return DETACHED_TAB;
    const key = (id: string) => paneKey(f.target, f.id, id);
    const g = groupOf(f.target, f.id);
    return {
      panes: terminalsOf(f.target, f.id),
      layout: g?.layout && renamePanes(g.layout, key),
      active: g?.activeId === undefined ? undefined : key(g.activeId),
      zoomed: terminals.zoomed(),
    };
  });
  /** つながっていないマシンのターミナルのタブの代わりに出す Pane（種類の違う Pane と並べているときだけ） */
  const offline = createMemo(
    mapArray(
      () =>
        (tabPanes.shown()?.refs ?? []).flatMap((r) =>
          r.kind === "term" && !groupOf(r.target, r.ws)
            ? JSON.stringify([r.target, r.ws])
            : [],
        ),
      (at): PaneContent => {
        const [target, ws] = JSON.parse(at) as [string, WorkspaceId];
        return {
          id: termKey(target, ws),
          render: (view) => (
            <NotePane
              view={view}
              text={T("terminal.offline", { machine: props.labelOf(target) })}
            />
          ),
        };
      },
    ),
  );
  /** ターミナルのタブだけの Tab でないもの（ブラウザのタブ・DB のタブ・空のタブ・種類の違う Pane を並べた Tab）。ターミナルのタブを出していれば undefined */
  const otherTab = createMemo((): PaneTab | undefined => {
    const t = tabPanes.shown();
    if (!t || (!t.mixed && t.refs[0].kind === "term")) return undefined;
    // Detached Window に出している Tab（種類の違う Pane を並べたもの）は、Pane ごとではなく、まとめて 1 行だけ出す
    if (t.mixed && t.refs.some(props.detached)) return DETACHED_TAB;
    const panes = [
      ...t.refs.flatMap((r) =>
        r.kind === "term" ? terminalsOf(r.target, r.ws) : [],
      ),
      ...pageContents(),
      ...dbContents(),
      ...emptyContents(),
      ...offline(),
    ];
    return {
      panes,
      layout: withOffline(
        t.tree,
        offline().map((p) => p.id),
      ),
      active: panes.some((p) => p.id === t.active)
        ? t.active
        : panes.find((p) => t.active && p.id === leafRef(t.active))?.id,
      zoomed: t.zoomed,
    };
  });
  /** 出している Tab の裏で、描いたまま残す、今いるワークスペースで最後に使ったターミナルのタブ（出している Tab に並んでいれば、残すものは無い） */
  const lastTerminal = createMemo((): PaneTab | undefined => {
    const t = otherTab() && tabPanes.shown();
    const f = props.focus();
    return t &&
      f &&
      !t.refs.some(
        (r) => r.kind === "term" && r.target === f.target && r.ws === f.id,
      )
      ? terminalTab()
      : undefined;
  });
  /** 最近出したターミナルのタブ */
  const [recent, setRecent] = createSignal<RecentTabs>([]);
  createEffect(() => {
    const shown = tabPanes.shown()?.refs.find((r) => r.kind === "term");
    const keep = (t: RecentTabs[number]) =>
      props.connected(t.target) && groupOf(t.target, t.ws) !== undefined;
    setRecent((was) => rememberTab(was, shown, keep));
  });
  /**
   * 出している Tab の裏で、描いたまま残す Tab：lastTerminal と、最近出したターミナルのタブ。後のほうは、最初の画面が出るまで時間のかかる
   * Pane（ターミナルと App）だけを残す：動画は、別の Tab へ移ったら止める。
   */
  const behind = createMemo((): PaneTab[] => {
    const last = lastTerminal();
    const kept = recent().flatMap((r): PaneTab[] => {
      const t = tabPanes.tabWith(r.target, r.ws);
      if (!t || t.key === tabPanes.shown()?.key || t.refs.some(props.detached))
        return [];
      return [
        {
          panes: t.refs.flatMap((x) =>
            x.kind === "term"
              ? terminalsOf(x.target, x.ws).filter((p) => p.drawsLater)
              : [],
          ),
          layout: t.tree,
          active: t.active,
          zoomed: t.zoomed,
        },
      ];
    });
    return last ? [last, ...kept] : kept;
  });
  /** 今の Tab の Pane id の、傍受できる通信の層 */
  const layersOf = (id: string) =>
    (otherTab() ?? terminalTab()).panes.find((p) => p.id === id)?.layers ?? [];
  return (
    <div
      class="main"
      ref={props.ref}
      onMouseDown={(e) => {
        // すき間を押しても、キーの行き先を外さず、今のペインに向ける
        if (e.target !== e.currentTarget) return;
        e.preventDefault();
        focusTerminal();
      }}
      data-proxy-panel={props.proxy.panel() ? "" : undefined}
    >
      <TerminalEnvContext.Provider value={terminalEnv}>
        <PaneGrid
          label={T("terminal.label")}
          tab={otherTab() ?? terminalTab()}
          behind={behind()}
          othersText={othersText}
          onBorder={tabPanes.setBorder}
          litBorder={props.litSplit}
          onActivate={(id) => void tabPanes.activate(id)}
          focusRef={(f) => props.focusUi.setPaneFocus(f)}
          sidebar={props.sidebar}
        />
      </TerminalEnvContext.Provider>
      <Show when={props.proxy.panel()}>
        {(panel) => (
          <ProxyPanel
            panel={panel()}
            machine={props.labelOf(panel().scope.target)}
            layers={layersOf(panel().subject.pane)}
            onLayer={(l) => void props.proxy.toggleLayer(l)}
            onSelect={props.proxy.select}
            onStep={props.proxy.step}
            onSide={props.proxy.toggleSide}
            onBack={() => focusTerminal()}
            onClose={() => props.proxy.closePanel()}
            onHelp={() => openKeyList("proxy")}
            mac={IS_MAC}
            onEdit={() => void props.proxy.startEdit()}
            onDraft={props.proxy.editDraft}
            onSend={() => void props.proxy.sendEdit()}
            onCancelEdit={props.proxy.cancelEdit}
            onHold={() => void props.proxy.toggleHold(panel().subject)}
            onRelease={(action) => void props.proxy.releaseHeld(action)}
            focusRef={(f) => props.focusUi.setProxyFocus(f)}
          />
        )}
      </Show>
      <Show when={props.empty}>
        <EmptyWorkspace
          leader={leaderKeyName(IS_MAC)}
          focusRef={(f) => props.focusUi.setEmptyFocus(f)}
        />
      </Show>
    </div>
  );
}

/** 木 tree の、つながっていないターミナルのタブ（offline は、その termKey）の Pane を、1 つの Pane にまとめたもの。 */
function withOffline(
  tree: PaneLayout | undefined,
  offline: readonly string[],
): PaneLayout | undefined {
  if (!tree || offline.length === 0) return tree;
  // まとめる Pane は、そのタブの最初の Pane の場所に出す（ほかは、PaneGrid が重なりとして外す）
  return renamePanes(tree, (leaf) => {
    const key = leafRef(leaf);
    return offline.includes(key) ? key : leaf;
  });
}

/** DB のタブ 1 つの Pane（#347）。 */
function DbPane(props: {
  id: string;
  view: PaneView;
  db: DbTabs;
  /** 帯に出すマシン（ContentArea の machineOf） */
  machineOf: (target: string) => PaneMachine | undefined;
  /** サイドバーの木で Esc を押した（キーを SQL の入力欄に戻す） */
  onLeaveSide: () => void;
}): JSX.Element {
  // Pane が出ている間、タブは同じ
  const { id, db, view } = props;
  const ref = () => db.refOf(id);
  return (
    <div
      class="pane db-pane"
      style={view.place()}
      hidden={view.hidden()}
      data-active={view.active() ? "" : undefined}
      onFocusIn={view.onFocus}
      onMouseDown={view.onFocus}
    >
      <DbTabView
        connection={dbLabel(ref()?.connection ?? "", ref()?.variant)}
        machine={props.machineOf(ref()?.target ?? "")}
        mac={IS_MAC}
        sql={db.draftOf(id)}
        onSql={(sql) => db.setDraft(id, sql)}
        run={db.runOf(id)}
        onRun={(text, from, to, into) =>
          void db.runSelection(id, text, from, to, into)
        }
        onPage={(step) => void db.stepPage(id, step)}
        onSort={(column) => void db.sortBy(id, column)}
        onCancel={() => db.cancel(id)}
        onCopyCells={db.copyCells}
        onResult={(tab) => db.showResult(id, tab)}
        onStepResult={(step) => db.stepResultTab(id, step)}
        onCloseResult={(tab) => void db.closeResult(id, tab)}
        onKeepResult={(tab) => db.keepResult(id, tab)}
        elevated={db.elevatedOf(id)}
        completion={{
          dialect: db.catalogOf(id).kind ?? "postgres",
          catalog: db.catalogOf(id).catalog,
          defaultSchema:
            db.defaultSchemaOf(id) ?? db.catalogOf(id).catalog?.defaultSchema,
        }}
        structure={db.structureOf(id)}
        onView={(v) => void db.showView(id, v)}
        focusRef={view.focusRef}
      />
      <Show when={view.sidebar}>
        {(sidebar) => (
          <DbSide
            sidebar={sidebar()}
            tree={{
              get catalog() {
                return db.catalogOf(id);
              },
              get expanded() {
                return db.expandedOf(id);
              },
              onToggle: (node, open) => db.toggleNode(id, node, open),
              onPreview: (schema, table) => db.previewTable(id, schema, table),
              get chosenSchema() {
                return db.defaultSchemaOf(id);
              },
              onSchema: (option) => db.setDefaultSchema(id, option),
              onReload: () => void db.reloadCatalog(id),
              onLeave: () => props.onLeaveSide(),
            }}
          />
        )}
      </Show>
    </div>
  );
}

/**
 * 中身の代わりに 1 行だけ出す Pane（Detached Window に出しているタブ。#609・#611。同じタブを 2 つの Window に描かない）。
 * キーはここに置く（リーダーなどが効くように）。
 */
function NotePane(props: { view: PaneView; text: string }): JSX.Element {
  let el!: HTMLDivElement;
  const { view } = props;
  onMount(() => view.focusRef(() => el.focus()));
  onCleanup(() => view.focusRef(undefined));
  return (
    <div
      class="pane note-pane"
      ref={el}
      tabindex="-1"
      style={view.place()}
      data-active={view.active() ? "" : undefined}
    >
      <p role="status">{props.text}</p>
    </div>
  );
}

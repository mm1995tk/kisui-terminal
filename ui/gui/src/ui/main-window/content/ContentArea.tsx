// 右のペイン。今の Tab の Pane（ターミナル・動画・画像・PDF・ブラウザのページ・DB）を、Pane の土台（base/panes/）で並べる。
// どの種類の App を知っているのもここだけで、土台には PaneContent の形で渡す。
// ブラウザのタブ・DB のタブを出している間も、ターミナルのペインは外さずに隠しておく（戻ったときに、すぐ続きが見える）。
// 空のワークスペース（#307）を選んでいる間は、タブが無いことを伝える画面（EmptyWorkspace.tsx）で覆う。
// プロキシのパネル（#409）を開いているタブでは、場所を左右に分け、右にパネル（proxy/ProxyPanel.tsx）を出す（左の Pane は縮む）。
import {
  createMemo,
  mapArray,
  onCleanup,
  onMount,
  Show,
  type JSX,
} from "solid-js";
import { Dynamic } from "solid-js/web";

import type { PaneContent, PaneView } from "#base/panes/app.ts";
import { PaneGrid, type PaneTab } from "#base/panes/PaneGrid.tsx";
import type { Bookmarks } from "../../../features/browser/bookmarksStore.ts";
import type { Pages } from "../../../features/browser/pages.ts";
import type { BrowserTabs } from "../../../features/browser/tabsStore.ts";
import type { DbTabs } from "../../../features/db/controller.ts";
import {
  browserKey,
  dbKey,
  dbLabel,
} from "../../../features/workspaces/model.ts";
import {
  interceptKeys,
  leaderKeyName,
} from "../../../features/commands/commands.ts";
import { IS_MAC } from "../../../features/commands/guiKeys.ts";
import type { ReportProblem } from "../../../features/problem.ts";
import type { Proxy } from "../../../features/proxy/controller.ts";
import type { Terminals } from "../../../features/terminal/controller.ts";
import { T } from "../../../i18n/index.ts";
import type { FocusUi } from "../focus.ts";
import { askClipboardRead } from "../../../features/clipboard/clipboardPrompt.ts";
import { askTransfer } from "../../../features/file-transfer/transferPrompt.ts";
import { usePorts } from "../../ports.ts";
import { copiedNotice } from "../notifications/CopiedToast.tsx";
import { reportTermCellWidth } from "../termCell.ts";
// CSS を持つ部品の import は、この順（ブラウザ → リーダーの案内 → ターミナル → 空のワークスペース → DB のタブ → プロキシのパネル）を変えない（理由は page.tsx）
import { BrowserPane } from "./browser/BrowserPane.tsx";
import { createPageViews } from "./browser/pageViews.ts";
import { leaderPath } from "../commands/LeaderMenu.tsx";
import {
  othersText,
  terminalPanes,
} from "../../modules/terminal/terminalPanes.tsx";
import {
  TerminalEnvContext,
  type TerminalEnv,
} from "../../modules/terminal/env.ts";
import { FileView } from "./media/FileView.tsx";
import { VideoView } from "./media/VideoView.tsx";
import { TextView } from "./text/TextView.tsx";
import { EmptyWorkspace } from "./EmptyWorkspace.tsx";
import { DbTabView } from "../../modules/db/DbTabView.tsx";
import { openKeyList } from "../commands/KeyListDialog.tsx";
import { ProxyPanel } from "./proxy/ProxyPanel.tsx";

/** 右のペイン。今の Tab の Pane を並べる。 */
export function ContentArea(props: {
  /** ペインの要素を受け取る */
  ref: (el: HTMLDivElement) => void;
  /** 内蔵ブラウザのタブを使うか（設定の [gui.browser] enabled。#202） */
  browser: boolean;
  /** 空のワークスペース（タブが 1 つも無い。#307）を選んでいるか。タブが無いことを伝える画面を出す */
  empty: boolean;
  terminals: Terminals;
  browserTabs: BrowserTabs;
  pages: Pages;
  db: DbTabs;
  /** プロキシのパネル（#409） */
  proxy: Proxy;
  /** マシンの名前 */
  labelOf: (target: string) => string;
  bookmarks: Bookmarks;
  focusUi: FocusUi;
  /** リサイズモードで選んでいる、ペインどうしの Pane border */
  litSplit: string | undefined;
  /** 画面全体の大きさ（webview の zoom） */
  scale: () => number;
  setFocusError: ReportProblem;
}): JSX.Element {
  // 部品は作り直さないので、持ち物は 1 回だけ取り出す
  const { terminals, pages, db } = props;
  const { termGroup, termDetached, readExtra, textPort } = terminals;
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
  let ground: HTMLDivElement | undefined;
  /** 今の Tab に出しているブラウザのタブ（ページ） */
  const shownPages = () => {
    const t = props.browser ? pages.shownBrowserTab() : undefined;
    return t ? [t] : [];
  };
  const pageViews = props.browser
    ? createPageViews({
        os: ports.browser,
        tabs: () => props.browserTabs.tabs().tabs,
        shown: shownPages,
        active: () => pages.shownBrowserTab()?.id,
        zoom: () => props.scale(),
        keys: () => interceptKeys(IS_MAC),
        resolve: pages.resolveFor,
        onError: (title, error) => props.setFocusError({ title, error }),
        onOpened: pages.pageOpened,
        onFailed: pages.pageFailed,
        leaderOpen: () => leaderPath() !== null,
        prepare: pages.preparing,
        ground: () => ground,
      })
    : undefined;
  const tabOf = (id: string) =>
    props.browserTabs.tabs().tabs.find((t) => t.id === id);

  // ---- Pane の中身（App ごとの描き方）----
  const pageContents = createMemo(
    mapArray(
      () => shownPages().map((t) => t.id),
      (id): PaneContent => ({
        id: browserKey(id),
        render: (view) => (
          <Show when={tabOf(id)}>
            {(tab) => (
              <BrowserPane
                tab={tab()}
                view={view}
                pages={pages}
                views={pageViews!}
                bookmarks={props.bookmarks}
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
      () => [db.shownDbTab()?.id].flatMap((id) => id ?? []),
      (id): PaneContent => ({
        id: dbKey(id),
        render: (view) => (
          <Show
            when={!db.detachedOf(id)}
            fallback={<NotePane view={view} text={T("db.detached")} />}
          >
            <DbPane id={id} view={view} db={db} labelOf={props.labelOf} />
          </Show>
        ),
      }),
    ),
  );
  const terminalContents = terminalPanes({
    titleOf: (id) => termGroup()?.titles[id],
    onUrl: pages.openUrl,
    renderExtra: ({ pane, view, onClose, onLeave }) =>
      pane.kind === "text" ? (
        <TextView
          pane={pane}
          port={textPort(pane)}
          active={view.active()}
          hidden={view.hidden()}
          place={view.place()}
          onFocus={view.onFocus}
          onClose={onClose}
          focusRef={view.focusRef}
        />
      ) : (
        <Dynamic
          component={pane.kind === "video" ? VideoView : FileView}
          pane={pane}
          read={readExtra(pane)}
          active={view.active()}
          hidden={view.hidden()}
          place={view.place()}
          onFocus={view.onFocus}
          onClose={onClose}
          onLeave={onLeave}
          focusRef={view.focusRef}
        />
      ),
    onCloseExtra: (id) => termGroup()?.closeExtra(id),
    onLeaveExtra: () => focusTerminal(),
  });
  // Detached Window に出している Terminal tab は、Main Window では描かない（#609）。同じターミナルを 2 つの画面が描くと、大きさと、
  // 出力を書き終えた知らせ（term.ack）を取り合う。ペインの部品を外し（シェルは止まらない）、代わりに 1 行だけ出す
  const DETACHED: PaneContent = {
    id: "detached",
    render: (view) => <NotePane view={view} text={T("terminal.detached")} />,
  };
  const terminalTab = createMemo((): PaneTab => ({
    panes: termDetached()
      ? [DETACHED]
      : terminalContents(terminals.termList(), terminals.termExtras()),
    layout: terminals.termLayout(),
    active: termDetached() ? DETACHED.id : termGroup()?.activeId,
    zoomed: terminals.zoomed(),
  }));
  /** ブラウザのタブ・DB のタブ（中身が 1 つの Tab）。ターミナルのタブを出していれば undefined */
  const pageTab = createMemo((): PaneTab | undefined => {
    const panes = [...pageContents(), ...dbContents()];
    return panes.length === 0
      ? undefined
      : { panes, layout: undefined, active: panes[0]?.id, zoomed: false };
  });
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
      <div class="page-ground" ref={ground} />
      <TerminalEnvContext.Provider value={terminalEnv}>
        <PaneGrid
          label={T("terminal.label")}
          tab={pageTab() ?? terminalTab()}
          behind={pageTab() ? terminalTab() : undefined}
          othersText={othersText}
          onBorder={(k, r) => termGroup()?.setBorder(k, r)}
          litBorder={props.litSplit}
          onActivate={(id) => {
            if (!pageTab()) termGroup()?.activatePane(id);
          }}
          focusRef={(f) => props.focusUi.setPaneFocus(f)}
        />
      </TerminalEnvContext.Provider>
      <Show when={props.proxy.panel()}>
        {(panel) => (
          <ProxyPanel
            panel={panel()}
            machine={props.labelOf(panel().scope.target)}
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
            onHold={() => void props.proxy.toggleHold()}
            onRelease={(action) => void props.proxy.releaseHeld(action)}
            focusRef={(f) => props.focusUi.setProxyFocus(f)}
          />
        )}
      </Show>
      <Show when={props.empty}>
        <EmptyWorkspace
          leader={leaderKeyName(IS_MAC)}
          browser={props.browser}
          focusRef={(f) => props.focusUi.setEmptyFocus(f)}
        />
      </Show>
    </div>
  );
}

/** DB のタブ 1 つの Pane（#347）。 */
function DbPane(props: {
  id: string;
  view: PaneView;
  db: DbTabs;
  /** マシンの名前 */
  labelOf: (target: string) => string;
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
        machine={props.labelOf(ref()?.target ?? "")}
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

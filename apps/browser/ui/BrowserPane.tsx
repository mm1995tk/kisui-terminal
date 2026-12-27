// 内蔵ブラウザのタブ 1 つの Pane（#202）。枠・URL バー・新しいタブのページ・ページ内検索の欄・案内の文を描く。
// ページそのものは、この枠の四角に、子の webview を重ねて出す（pageViews.ts）。ここに見えるのは、ページを開いている途中・
// 隠している間の案内だけ。
import { onCleanup, onMount, Show, type JSX } from "solid-js";

import type { PaneView } from "#base/panes/app.ts";
import type { Bookmarks } from "../features/bookmarksStore.ts";
import { isCertReason, reasonKey } from "../features/loadError.ts";
import { isLoopback } from "../features/loopback.ts";
import { isNewTab } from "../features/newTab.ts";
import type { Pages } from "../features/pages.ts";
import type { BrowserTab } from "../features/tabs.ts";
import type { PaneMachine } from "#gui/features/sessions/paneMachine.ts";
import { T } from "#gui/i18n/index.ts";
import { Button } from "#gui/ui/components/Button.tsx";
import { FindBar } from "./FindBar.tsx";
import { NewTabPage } from "./NewTabPage.tsx";
import { PageAskBar } from "./PageAskBar.tsx";
import { PageGround } from "./PageGround.tsx";
import type { PageViews } from "./pageViews.ts";
import { UrlBar } from "./UrlBar.tsx";
import "#base/panes/pane.css";
import "./browser.css";

/** ブラウザのタブ 1 つの Pane。 */
export function BrowserPane(props: {
  tab: BrowserTab;
  view: PaneView;
  pages: Pages;
  views: PageViews;
  bookmarks: Bookmarks;
  /** このページの通信を記録しているか（プロキシに通している） */
  proxied: boolean;
  /** タブのマシン（見分ける相手がいなければ undefined）。localhost 系の URL を出している間だけ、URL バーに出す */
  machine: PaneMachine | undefined;
  /** キーの行き先（Main Window の画面の focus.ts） */
  focusUi: {
    focusTerminal: () => void;
    setUrlBarFocus: (id: string, focus: (() => void) | undefined) => void;
    setFindFocus: (focus: () => void) => void;
  };
}): JSX.Element {
  let el!: HTMLDivElement;
  // Pane が出ている間、タブは同じ（1 ページ = 1 Pane）
  const id = props.tab.id;
  const { pages, views, focusUi, view } = props;
  const newTab = () => isNewTab(props.tab);
  const status = () => views.statusOf(id);
  /** 新しいタブのページの検索欄にキーを向ける関数 */
  let focusSearch: (() => void) | undefined;
  onMount(() => {
    views.setArea(id, el);
    view.focusRef(() => {
      if (newTab()) focusSearch?.();
      else {
        // 問いを出しているページは、問いにキーを向ける（ページは、答えるまで動かない）
        pages.focusAsk(id);
        views.focusPage(id);
      }
    });
  });
  onCleanup(() => {
    views.setArea(id, undefined);
    view.focusRef(undefined);
    focusUi.setUrlBarFocus(id, undefined);
  });
  const note = () => {
    if (props.tab.detached) return T("browser.detached");
    const s = status();
    if (s.view === "opening")
      return T("browser.opening", { url: props.tab.url });
    if (s.view === "failed") return T("browser.failed", { url: props.tab.url });
    return s.hiddenBy === "covered" ? T("browser.hidden") : "";
  };
  /** ページの後ろに塗る、ページの地の色。ここに案内を出している間は塗らない */
  const ground = () =>
    newTab() || props.tab.detached || props.tab.loadError
      ? undefined
      : status().ground;
  return (
    <div
      class="pane browser-area"
      ref={el}
      style={view.place()}
      hidden={view.hidden()}
      data-active={view.active() ? "" : undefined}
      onFocusIn={view.onFocus}
      onMouseDown={(e) => {
        view.onFocus();
        // ページのまわり（枠の中の、ページの外）を押しても、キーの行き先を外さず、ページに向ける
        if (e.target !== e.currentTarget) return;
        e.preventDefault();
        focusUi.focusTerminal();
      }}
    >
      <PageGround color={ground()} bar />
      <Show
        when={props.tab.loadError}
        fallback={
          <p class="browser-note" role="status">
            {note()}
          </p>
        }
      >
        {(e) => (
          // 読み込みが、ページが出る前に失敗した（#432）。ページ（子の webview）は隠してあり、開こうとした URL と理由を出す。
          // 文字は、そのまま文字として出す（URL・OS の説明に、ページが選んだ文字が入ることがあるため）
          <div class="browser-load-error" role="alert">
            <h2>{T("browser.loadFailed.title")}</h2>
            <p class="browser-load-error-url">{e().url}</p>
            <p>{T(reasonKey(e().reason))}</p>
            <Show when={isCertReason(e().reason)}>
              <p class="browser-note">{T("browser.loadFailed.certNote")}</p>
            </Show>
            <Show when={e().detail}>
              <p class="browser-note">{e().detail}</p>
            </Show>
            <Button
              variant="primary"
              onClick={() => pages.navPage(id, "reload")}
            >
              {T("browser.loadFailed.retry")}
            </Button>
          </div>
        )}
      </Show>
      <Show
        when={newTab()}
        fallback={
          <UrlBar
            url={props.tab.url}
            onSubmit={(url) => pages.submitUrlBar(id, url)}
            onCancel={() => focusUi.focusTerminal()}
            onNav={(action) => {
              pages.navPage(id, action);
              focusUi.focusTerminal();
            }}
            canGoBack={props.tab.history?.back ?? false}
            canGoForward={props.tab.history?.forward ?? false}
            loading={props.tab.loading?.progress}
            onStop={() => {
              pages.stopPage(id);
              focusUi.focusTerminal();
            }}
            proxied={props.proxied}
            machine={isLoopback(props.tab.url) ? props.machine : undefined}
            tooLow={status().hiddenBy === "low"}
            focusRef={(f) => focusUi.setUrlBarFocus(id, f)}
          />
        }
      >
        <NewTabPage
          incognito={!!props.tab.incognito}
          own={props.bookmarks.bookmarks()}
          firefox={props.bookmarks.firefoxBookmarks()}
          failed={props.bookmarks.failed()}
          onOpen={(url) => pages.submitUrlBar(id, url)}
          focusRef={(f) => {
            focusSearch = f;
            focusUi.setUrlBarFocus(id, f);
          }}
        />
      </Show>
      <Show when={!props.tab.detached && props.tab.ask} keyed>
        {(ask) => (
          <PageAskBar
            ask={ask}
            bar
            onAnswer={(a) => pages.answerAsk(id, a)}
            onGone={() => focusUi.focusTerminal()}
            focusRef={(f) => pages.setAskFocus(id, f)}
          />
        )}
      </Show>
      <Show when={pages.findTab() === id}>
        <FindBar
          tab={id}
          onClose={pages.closeFind}
          focusRef={(f) => focusUi.setFindFocus(f)}
        />
      </Show>
    </div>
  );
}

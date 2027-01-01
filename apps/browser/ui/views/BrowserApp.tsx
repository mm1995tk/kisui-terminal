// Main Window の Tab に置く内蔵ブラウザの App（#202）。Pane の上の端の帯に URL バーを、帯の下に、新しいタブのページ・ページ内検索の欄・
// 案内の文を描く。ページそのものは、帯の下の四角に、子の webview を重ねて出す（pageViews.ts）。ここに見えるのは、ページを開いている途中・
// 隠している間の案内だけ。
import {
  createRenderEffect,
  onCleanup,
  onMount,
  Show,
  type JSX,
} from "solid-js";

import type { TabAppProps } from "#desktop/views/modules/apps/tabApp.ts";
import type { Bookmarks } from "../features/bookmarksStore.ts";
import { isCertReason, reasonKey } from "../features/loadError.ts";
import { isNewTab } from "../features/newTab.ts";
import type { Pages } from "../features/pages.ts";
import type { BrowserTab } from "../features/tabs.ts";
import { T } from "../i18n/index.ts";
import { Button } from "#ui-kit/components/button/Button.tsx";
import type { BrowserOs } from "../features/os.ts";
import { FindBar } from "./FindBar.tsx";
import { NewTabPage } from "./NewTabPage.tsx";
import { PageAskBar } from "./PageAskBar.tsx";
import { PageGround } from "./PageGround.tsx";
import { createPageViews, type PageViews } from "./pageViews.ts";
import { UrlBar } from "./UrlBar.tsx";
import "./browser.css";

/** Window が持っている、ブラウザの持ち物。どのタブの Pane にも同じものを渡す。 */
interface Shared {
  pages: Pages;
  bookmarks: Bookmarks;
  /** キーの行き先（Main Window の画面の focus.ts） */
  focusUi: {
    focusTerminal: () => void;
    /** 出しているタブを Detached Window に出していれば、その Window を前に出す */
    passToDetached: () => void;
    setUrlBarFocus: (id: string, focus: (() => void) | undefined) => void;
    setFindFocus: (focus: () => void) => void;
  };
  /** ページの中の字を探す（native 側への頼み） */
  findInTab: BrowserOs["findInTab"];
}

/**
 * 内蔵ブラウザの App と、その Window のページの置き場（pageViews.ts）を作る。Solid の所有者の中で 1 回だけ呼ぶ。
 * views の口は createPageViews と同じ。
 */
export function createBrowserApp(
  deps: Shared & {
    views: Parameters<typeof createPageViews>[0];
  },
) {
  const views = createPageViews(deps.views);
  const tabOf = (id: string) => deps.views.tabs().find((t) => t.id === id);
  return {
    view: (props: TabAppProps): JSX.Element => (
      <Show when={tabOf(props.id)}>
        {(tab) => (
          <BrowserTabView {...props} {...deps} views={views} tab={tab()} />
        )}
      </Show>
    ),
    /** ページを、画面の並びが変わるより先に動かす（pageViews.ts） */
    moveAhead: views.moveAhead,
  };
}

/** ブラウザのタブ 1 つ。 */
function BrowserTabView(
  props: Pick<TabAppProps, "bar" | "useBar" | "focusRef"> &
    Shared & {
      tab: BrowserTab;
      views: PageViews;
    },
): JSX.Element {
  let el!: HTMLDivElement;
  let noteEl: HTMLParagraphElement | undefined;
  // Pane が出ている間、タブは同じ（1 ページ = 1 Pane）
  const id = props.tab.id;
  const { pages, views, focusUi } = props;
  const newTab = () => isNewTab(props.tab);
  const status = () => views.statusOf(id);
  /** 新しいタブのページの検索欄にキーを向ける関数 */
  let focusSearch: (() => void) | undefined;
  // 新しいタブのページは、入力欄をページの中に出すので、帯を使わない
  createRenderEffect(() => props.useBar(!newTab()));
  onMount(() => {
    views.setArea(id, el);
    props.focusRef(() => {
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
    props.focusRef(undefined);
    focusUi.setUrlBarFocus(id, undefined);
  });
  const note = () => {
    if (props.tab.detached) return T("browser.detached");
    const s = status();
    if (s.view === "opening")
      return T("browser.opening", { url: props.tab.url });
    if (s.view === "failed") return T("browser.failed", { url: props.tab.url });
    if (s.hiddenBy === "under") return T("browser.underFloat");
    return s.hiddenBy === "covered" ? T("browser.hidden") : "";
  };
  /** ページの後ろに塗る、ページの地の色。ここに案内を出している間は塗らない */
  const ground = () =>
    newTab() || props.tab.detached || props.tab.loadError
      ? undefined
      : status().ground;
  return (
    <div
      class="browser-area"
      ref={el}
      onMouseDown={(e) => {
        // ページのまわり（ページの外）を押しても、キーの行き先を外さず、ページに向ける
        if (e.target !== e.currentTarget) return;
        e.preventDefault();
        focusUi.focusTerminal();
      }}
      onClick={(e) => {
        // ページは Detached Window にある。ここを押したら、その Window を前に出す（URL バーなどは、この Window で使う）
        if (
          props.tab.detached &&
          (e.target === e.currentTarget || e.target === noteEl)
        )
          focusUi.passToDetached();
      }}
    >
      <PageGround color={ground()} bar />
      <Show
        when={props.tab.loadError}
        fallback={
          <p class="browser-note" role="status" ref={noteEl}>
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
            bar={props.bar}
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
            onAnswer={(a) => pages.answerAsk(id, a)}
            onGone={() => focusUi.focusTerminal()}
            focusRef={(f) => pages.setAskFocus(id, f)}
          />
        )}
      </Show>
      <Show when={pages.findTab() === id}>
        <FindBar
          findInTab={props.findInTab}
          tab={id}
          onClose={pages.closeFind}
          focusRef={(f) => focusUi.setFindFocus(f)}
        />
      </Show>
    </div>
  );
}

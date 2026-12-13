// Detached Window の画面（#606）。Main Window から移したタブを 1 つ表示する、別の Window の中身。
// 設計は docs/design/detached-window.md。Window を作る・閉じる・前に出すのは Tauri の側（detached_window.rs）。
//
// 出せるのは、内蔵ブラウザのタブのページ（#608）と、Terminal tab（#609）と、Database tab（#611）。
// - ページそのものは、殻がこの Window に移した子の webview で、画面（DOM）の上に重なる。この画面は、ページを出す四角
//   （画面いっぱい）を測って殻に渡し、キーをページに向けるだけ。URL バーなどの部品は、まだ無い。
// - Terminal tab は、ターミナルのペインを Window いっぱいに描く（TerminalTab.tsx）。
// - Database tab は、DB のタブの画面を Window いっぱいに描く（DbTab.tsx）。中身は Main Window の画面が持つ。
// この Window での操作（リーダー。#614）：Main Window と同じキーで入り、ワークスペースやタブの切り替え（Main Window を前に出して
// そこで行う）・タブを Main Window へ戻す・Terminal tab のペインの操作（Actions for this tab）をする（keys.ts・DetachedLeaderMenu.tsx）。
// タブを持っていない Window では、何も出さない（地の色だけ）。
//
// 中身を足すときの決まり：
// - ワークスペースとタブの状態の持ち主は Main Window の画面。この画面は状態を書かない（webview の記録＝localStorage は
//   同じ origin の画面で共有されるので、2 か所から書くと壊れる）。記録の受け口（KeyValueStore）を、この画面に渡さない。
// - `kisui serve` への接続も Main Window の画面が持つ。この画面は Main Window に中継してもらう。
// - 人に聞く Dialog や知らせ（ssh の質問・OS の通知の答え・「閉じる」の頼みなど）は、Main Window の画面だけが受けて処理する。
// - メインウィンドウ（ui/main-window/）と常駐ツール（ui/utilities/）の部品を直に読まない。共に使う部品は ui/modules・ui/components に置く。
import {
  createEffect,
  createSignal,
  on,
  onCleanup,
  onMount,
  Show,
  type JSX,
} from "solid-js";

import {
  pagePlacement,
  type DetachedPageOs,
} from "../../features/browser/detachedPage.ts";
import { samePlace } from "../../features/browser/placement.ts";
import type { Placement } from "../../features/browser/os.ts";
import type { DetachedTermOs } from "../../features/terminal/detachedRelay.ts";
import type { DetachedDbOs } from "../../features/db/detachedRelay.ts";
import { IS_MAC } from "../../features/commands/guiKeys.ts";
import type { DetachedRequest } from "../../features/workspaces/detach.ts";
import { DbTab } from "./DbTab.tsx";
import {
  DETACHED_MENU_HEIGHT,
  DetachedLeaderMenu,
} from "./DetachedLeaderMenu.tsx";
import { createDetachedKeys } from "./keys.ts";
import { pickControl, type TabControl } from "./tabControl.ts";
import { TerminalTab } from "./TerminalTab.tsx";

/**
 * ページを、画面の四角 area いっぱいに置き、area と Window の大きさが変わるたびに置き直す。
 * place は置き直す関数（again なら、同じ場所でも殻に送り直す）、stop は大きさを見るのをやめる関数。
 */
function keepPageIn(
  area: HTMLElement,
  os: DetachedPageOs,
): { place: (again?: boolean) => void; stop: () => void } {
  /** 殻に渡した場所（同じ場所は送り直さない）。まだ置けていなければ null */
  let placed: Placement | null = null;
  const place = (again = false) => {
    const r = area.getBoundingClientRect();
    const b = pagePlacement(
      { x: r.left, y: r.top, w: r.width, h: r.height },
      { w: window.innerWidth, h: window.innerHeight },
    );
    if (!again && samePlace(placed, b)) return;
    placed = b;
    os.placePage(b).catch(() => {
      // この Window にページが無い（まだ移っていない・タブを持っていない）。置かれた知らせ（onPageHeld）で置き直す
      if (placed === b) placed = null;
    });
  };
  // Window の大きさが変わったら置き直す（macOS は殻が自分で追従させるが、測り直した場所も送る。ほかの OS は、これで追従する）
  const resized = new ResizeObserver(() => place());
  resized.observe(area);
  const onResize = () => place();
  window.addEventListener("resize", onResize);
  return {
    place,
    stop: () => {
      resized.disconnect();
      window.removeEventListener("resize", onResize);
    },
  };
}

/**
 * Detached Window の中身。内蔵ブラウザのタブのページ（殻が重ねる子の webview）を、画面いっぱいに置く。Terminal tab を
 * 持っていれば、そのペインを描く。
 * page は、ページについて殻に頼むこと（Tauri の無い所では渡さない。何も出さない）。
 * term は、Terminal tab について殻に頼むこと（渡さなければ、Terminal tab は描かない。ターミナルの部品を読み込めなかったときも）。
 * db は、Database tab について殻に頼むこと（渡さなければ、Database tab は描かない）。
 */
export function DetachedWindowPage(props: {
  page?: DetachedPageOs;
  term?: DetachedTermOs;
  db?: DetachedDbOs;
  /** Main Window に頼む（リーダーの操作。渡さなければ、リーダーは受けない） */
  request?: (op: DetachedRequest) => Promise<void>;
}): JSX.Element {
  let area!: HTMLElement;
  // この Window のタブの中身（Terminal tab・Database tab）が渡す、キーの処理に要る状態
  const [termControl, bindTerm] = createSignal<TabControl | undefined>();
  const [dbControl, bindDb] = createSignal<TabControl | undefined>();
  // Browser tab のページを持っているときの、キーの処理に渡すもの（リーダーを出たら、キーをページに戻す）
  const [pageControl, setPageControl] = createSignal<TabControl | undefined>();
  const either = () =>
    pickControl({ term: termControl(), db: dbControl(), page: pageControl() });
  // 何かのタブを持っているか。ページ（Browser tab）か、Terminal tab・Database tab
  const hasTab = () => either() !== undefined;
  const keys = createDetachedKeys({
    mac: IS_MAC,
    hasTab: () => !!props.request && hasTab(),
    control: either,
    request: (op) => void props.request?.(op).catch(() => {}),
  });
  // ページの上に案内を重ねられるか（macOS。殻の detached_browser_layer）。重ねられる OS は、ページを縮めない。
  // 重ねられない OS は、Main Window と同じく、案内の行の分だけページの下の端を上げて避ける（ページは画面に重なる子の webview で、
  // 案内が隠れてしまうため）。答えが来るまでは、重ねられるものとして縮めない
  const [canFloat, setCanFloat] = createSignal(true);
  const reserved = () =>
    keys.leader() !== null && pageControl() !== undefined && !canFloat()
      ? DETACHED_MENU_HEIGHT
      : 0;

  onMount(() => {
    const os = props.page;
    if (!os) return;
    let disposed = false;
    const offs: (() => void)[] = [];
    const page = keepPageIn(area, os);
    /** キーをページに向ける。 */
    const toPage = () => void os.focusPage().catch(() => {});
    /** 案内をページの上に重ねている間（macOS）に、ページを前に戻す。戻したら、キーをページに向ける。 */
    const back = () =>
      void os
        .layerPage(false)
        .then(() => {
          delete document.documentElement.dataset.pageOverlay;
        })
        .catch(() => {})
        .finally(toPage);
    // リーダーを開いた間、画面をページより前に出して、案内をページの上に重ねる（ページの大きさと場所は変えない）。
    // 閉じたら、ページを前に戻す。ページを持っていない間は何もしない
    createEffect(
      on(
        () => keys.leader() !== null,
        (open) => {
          if (pageControl() === undefined) return;
          if (!open) {
            if (canFloat()) back();
            return;
          }
          if (!canFloat()) return;
          void os
            .layerPage(true)
            .then((ok) => {
              if (ok) document.documentElement.dataset.pageOverlay = "";
              else setCanFloat(false);
            })
            .catch(() => {});
        },
        { defer: true },
      ),
    );

    // Window が前に出て、画面にキーが来たら、ページに渡す（リーダーを開いている間は、案内の操作のために画面にキーを残す）
    const onFocus = () => {
      if (keys.leader() === null) toPage();
    };
    window.addEventListener("focus", onFocus);
    onCleanup(() => {
      disposed = true;
      page.stop();
      window.removeEventListener("focus", onFocus);
      offs.forEach((f) => f());
    });

    void (async () => {
      const listening = [
        // ページがこの Window に置かれた。場所を測って置き、キーを向ける
        await os.onPageHeld(() => {
          // 重ねている間（macOS）は、リーダーを出たときに back がキーを戻す
          setPageControl({ refocus: () => canFloat() || toPage() });
          page.place(true);
          // リーダーを開いている間にページが作り直された（プロキシが替わった。#614）なら、キーは画面に残し、
          // macOS では前に来た新しいページの上に、画面を出し直す
          if (keys.leader() !== null) {
            if (canFloat()) {
              void os
                .layerPage(true)
                .then((ok) => {
                  if (ok) document.documentElement.dataset.pageOverlay = "";
                  else setCanFloat(false);
                })
                .catch(() => {});
            }
            return;
          }
          toPage();
        }),
        // ページで、リーダーか Shortcut が押された。殻は、キーをこの画面に移してから知らせる。リーダーの処理に渡す。
        // リーダーに入った（入ったまま）なら、次のキーもこの画面で受けるので、キーをページに戻すのは出たあと
        await os.onPageKey((e) => {
          if (!keys.handle(e) && keys.leader() === null) toPage();
        }),
      ];
      if (disposed) listening.forEach((f) => f());
      else offs.push(...listening);
      // 聞き始めたあとで置く（画面が動き出す前にページが置かれていたら、置かれた知らせは届いていない）
      page.place(true);
      toPage();
    })().catch((e) => console.error("detached window: cannot listen", e));
  });

  // ページを出す四角。画面いっぱい（中身が無いので、大きさは置き方で決める）
  return (
    <>
      <main
        data-screen="detached-window"
        ref={area}
        style={{
          position: "fixed",
          inset: `0 0 ${reserved()}px 0`,
        }}
      />
      <DetachedLeaderMenu path={keys.leader()} tree={keys.tree()} />
      <Show when={props.term} keyed>
        {(os) => (
          <TerminalTab
            os={os}
            onAttach={() => void props.request?.("attach").catch(() => {})}
            bind={bindTerm}
          />
        )}
      </Show>
      <Show when={props.db} keyed>
        {(os) => <DbTab os={os} bind={bindDb} />}
      </Show>
    </>
  );
}

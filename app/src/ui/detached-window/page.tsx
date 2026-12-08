// Detached Window の画面（#606）。Main Window から移したタブを 1 つ表示する、別の Window の中身。
// 設計は docs/design/detached-window.md。Window を作る・閉じる・前に出すのは Tauri の側（detached_window.rs）。
//
// 出せるのは、内蔵ブラウザのタブのページ（#608）と、Terminal tab（#609）と、Database tab（#611）。
// - ページそのものは、殻がこの Window に移した子の webview で、画面（DOM）の上に重なる。この画面は、ページを出す四角
//   （画面いっぱい）を測って殻に渡し、キーをページに向けるだけ。URL バーなどの部品は、まだ無い。
// - Terminal tab は、ターミナルのペインを Window いっぱいに描く（TerminalTab.tsx）。
// - Database tab は、DB のタブの画面を Window いっぱいに描く（DbTab.tsx）。中身は Main Window の画面が持つ。
// この Window での操作（リーダー）は、まだ無い（利用者に見える操作と一緒に足す）。
// タブを持っていない Window では、何も出さない（地の色だけ）。
//
// 中身を足すときの決まり：
// - ワークスペースとタブの状態の持ち主は Main Window の画面。この画面は状態を書かない（webview の記録＝localStorage は
//   同じ origin の画面で共有されるので、2 か所から書くと壊れる）。記録の受け口（KeyValueStore）を、この画面に渡さない。
// - `kisui serve` への接続も Main Window の画面が持つ。この画面は Main Window に中継してもらう。
// - 人に聞く Dialog や知らせ（ssh の質問・OS の通知の答え・「閉じる」の頼みなど）は、Main Window の画面だけが受けて処理する。
// - メインウィンドウ（ui/main-window/）と常駐ツール（ui/utilities/）の部品を直に読まない。共に使う部品は ui/modules・ui/components に置く。
import { onCleanup, onMount, Show, type JSX } from "solid-js";

import {
  pagePlacement,
  type DetachedPageOs,
} from "../../features/browser/detachedPage.ts";
import { samePlace } from "../../features/browser/placement.ts";
import type { Placement } from "../../features/browser/os.ts";
import type { DetachedTermOs } from "../../features/terminal/detachedRelay.ts";
import type { DetachedDbOs } from "../../features/db/detachedRelay.ts";
import { DbTab } from "./DbTab.tsx";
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
}): JSX.Element {
  let area!: HTMLElement;

  onMount(() => {
    const os = props.page;
    if (!os) return;
    let disposed = false;
    const offs: (() => void)[] = [];
    const page = keepPageIn(area, os);
    /** キーをページに向ける（この Window には、キーを受ける部品がまだ無い）。 */
    const toPage = () => void os.focusPage().catch(() => {});

    // Window が前に出て、画面にキーが来たら、ページに渡す
    window.addEventListener("focus", toPage);
    onCleanup(() => {
      disposed = true;
      page.stop();
      window.removeEventListener("focus", toPage);
      offs.forEach((f) => f());
    });

    void (async () => {
      const listening = [
        // ページがこの Window に置かれた。場所を測って置き、キーを向ける
        await os.onPageHeld(() => {
          page.place(true);
          toPage();
        }),
        // ページで、リーダーか Shortcut が押された。殻は、キーをこの画面に移してから知らせる。この Window での操作は
        // まだ無いので、何も動かさず、キーをページに戻す
        await os.onPageKey(() => toPage()),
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
        style={{ position: "fixed", inset: "0" }}
      />
      <Show when={props.term} keyed>
        {(os) => <TerminalTab os={os} />}
      </Show>
      <Show when={props.db} keyed>
        {(os) => <DbTab os={os} />}
      </Show>
    </>
  );
}

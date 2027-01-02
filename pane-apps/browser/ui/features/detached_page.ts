// Detached Window（タブを 1 つ表示する別の Window。設計は docs/design/ の Detached Window の文書）に置いた、内蔵ブラウザのタブのページ（#608）。
// その Window の画面が、外（Tauri の native 側。pane-apps/browser/native/src/browser.rs）に頼むこと。DOM も Tauri も使わない。本物は
// pane-apps/browser/ui/infrastructure/detached_page.ts にあり、registry/os.ts が渡す。
//
// native 側は、頼んだ画面の Window が今持っているタブのページだけを動かす（ほかの Window のタブを指しても断る）。タブを移す・戻すのは
// Main Window の画面だけで、ここには無い。

import type { KeyLike } from "#desktop/features/commands/gui_keys.ts";
import type { Placement } from "./os.ts";
import type { PageAnswer, PageAskEvent } from "./page_ask.ts";

/** 知らせを聞くのをやめる関数。 */
type Off = () => void;

/** Detached Window の画面が、自分の Window にあるページについて、外（Tauri の native 側）に頼むこと。tab は内蔵ブラウザのタブの id。 */
export interface DetachedPageOs {
  /**
   * ページを b に置いて見せる。この Window にページが無ければ（タブを持っていない・まだ移っていない）失敗する。
   * Window の形が変わったときは、native 側（macOS）が、次にこれを呼ぶまで、自分でページを追従させる。
   */
  placePage(tab: string, b: Placement): Promise<void>;
  /** ページを隠す（placePage で、また見せる）。 */
  hidePage(tab: string): Promise<void>;
  /**
   * 浮かべるもの（リーダーの案内・右クリックのメニュー・知らせ）を、ページを縮めずにページの上に重ねる・やめる（#614）。overlay なら画面をどのページよりも前に出し、そうでなければ
   * ページを前に出す。重ねられる OS（macOS）では true、ほかは何もせず false（画面は、ページの下の端を上げて避ける）。
   */
  layerPages(overlay: boolean): Promise<boolean>;
  /** ページにキーを向ける。ページが問いの答えを待っている間は、画面に向き、問いがまた届く（BrowserOs の focusTab と同じ）。 */
  focusPage(tab: string): Promise<void>;
  /** ページの問いに答える（BrowserOs の answerTab と同じ）。 */
  answerPage(tab: string, id: number, answer: PageAnswer): Promise<void>;
  /** この Window にあるページが問いを出した・無くなった（BrowserOs の onTabAsk と同じ）。 */
  onPageAsk(h: (e: PageAskEvent) => void): Promise<Off>;
  /** この Window にページが置かれた（native 側が、ページを移し終えた・作り直した）。画面は、場所を測って置く。 */
  onPageHeld(h: () => void): Promise<Off>;
  /** ページ tab の地の色（BrowserOs の onTabGround と同じ）。 */
  onPageGround(h: (tab: string, color: string) => void): Promise<Off>;
  /** ページ tab にキーが来た（ページを押した）。 */
  onPageFocus(h: (tab: string) => void): Promise<Off>;
  /**
   * ページにキーがあるときに、リーダーか Shortcut が押された（native 側がキーをこの Window の画面に移してから届く）。
   * Main Window の画面には届かない（native 側は、そのタブを今持っている Window の画面にだけ送る）。
   */
  onPageKey(h: (e: KeyLike) => void): Promise<Off>;
}

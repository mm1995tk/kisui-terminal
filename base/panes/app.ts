// Pane に入れるもの（App）と、Pane の土台（PaneGrid.tsx）の間の取り決め。設計書 docs/design/panes.md。
//
// - 土台は、中身が何か（ターミナル・動画・ブラウザのページ…）を知らない。この形でだけ触る。
// - App は、Pane の並び・フォーカス・枠・ほかの App を知らない。置かれた四角の中を描き、PaneView で土台とやりとりする。
// - 中身が別のプロセスにあってもよい（ターミナルは kisui serve、ブラウザのページは OS の WebView が描く）。
//   render が返すのは、その Pane の四角の要素だけで、中身をどこから取るかは App が決める。

import type { JSX } from "solid-js";

import type { Layer } from "./layer.ts";

/** Pane に入れるもの 1 つ。同じ Pane には、いつも同じオブジェクトを渡す（別のオブジェクトを渡すと、作り直す）。 */
export interface PaneContent {
  /** Tab の中で重ならない id。分割の木（tree.ts）の葉と同じ */
  readonly id: string;
  /**
   * Pane の要素を描く。呼ばれるのは、Pane が画面に出るときに 1 回。返す要素には、クラス pane（pane.css）と、
   * view.place() の場所を付ける。変わるもの（active など）は、JSX の中で関数を呼んで読む
   */
  render(view: PaneView): JSX.Element;
  /**
   * 最初の画面が出るまで時間がかかるか。真なら、Tab を切り替えたとき、view.onDrawn が呼ばれるまで、
   * 前の Tab の Pane のうち真のものを、前の場所に残す（空の Pane を見せない）
   */
  readonly drawsLater?: boolean;
  /** 傍受できる、この Pane の通信の層。省くと、傍受できる通信は無い */
  readonly layers?: readonly Layer[];
}

/** 土台が、Pane の中身に渡すもの。 */
export interface PaneView {
  /** キーを向けている Pane か。要素に data-active を付けると、並べている間は枠が青くなる */
  active(): boolean;
  /** 隠すか（1 つの Pane だけを出している間の、ほかの Pane）。隠しても、中身は動かし続ける */
  hidden(): boolean;
  /** 前の Tab の Pane を残しているところか（drawsLater）。残している間は、押せなくする */
  leaving(): boolean;
  /** 場所（絶対位置の left・top・width・height か、inset） */
  place(): Record<string, string>;
  /** Pane を押した・Pane がフォーカスを受けた */
  onFocus(): void;
  /** この Pane にキーを向ける関数を渡す（Pane が無くなるとき undefined を渡す） */
  focusRef(focus: (() => void) | undefined): void;
  /** 最初の画面が出た（drawsLater の Pane だけが呼ぶ） */
  onDrawn(): void;
}

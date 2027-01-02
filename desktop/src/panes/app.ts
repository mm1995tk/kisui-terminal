// Pane に入れるもの（App）と、Pane の土台（pane_grid.tsx）の間の取り決め。設計書 docs/design/panes.md。
//
// - 土台は、中身が何か（ターミナル・動画・ブラウザのページ…）を知らない。この形でだけ触る。
// - App は、Pane の並び・フォーカス・枠・ほかの App を知らない。置かれた四角の中を描き、PaneView で土台とやりとりする。
// - 中身が別のプロセスにあってもよい（ターミナルは kisui serve、ブラウザのページは OS の WebView が描く）。
//   render が返すのは、その Pane の四角の要素だけで、中身をどこから取るかは App が決める。

import type { JSX } from "solid-js";

import type { Layer } from "./layer.ts";

/** 最初の画面が出るのをこれ以上待たずに、Pane を見せる時間（ms）。中身が答えないまま、前の Tab の Pane を残し続けないように、onDrawn を呼ぶ側が使う。 */
export const DRAWN_TIMEOUT_MS = 1000;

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
   * 前の Tab の Pane のうち真のものを、前の場所に残す（空の Pane を見せない）。真なら、返す要素に data-later を付け、
   * view.leaving() の間は data-leaving も付ける（pane_grid.css）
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
  /**
   * 別の Tab を出している間、見せずに描いたまま残しているところか（PaneGrid の behind）。place() は visibility: hidden になる。
   * 重い仕事（大きさに合わせ直すなど）は、偽に戻ったときにすればよい
   */
  behind(): boolean;
  /** 前の Tab の Pane を残しているところか（drawsLater）。残している間は、押せなくする */
  leaving(): boolean;
  /** 出している Tab の Pane（drawsLater のもの）が、全部、最初の画面を出したか。見えないものの用意は、これが真になってから始める */
  settled(): boolean;
  /** 場所（絶対位置の left・top・width・height か、inset） */
  place(): Record<string, string>;
  /** Pane を押した・Pane がフォーカスを受けた */
  onFocus(): void;
  /** この Pane にキーを向ける関数を渡す（Pane が無くなるとき undefined を渡す） */
  focusRef(focus: (() => void) | undefined): void;
  /** 最初の画面が出た（drawsLater の Pane だけが呼ぶ） */
  onDrawn(): void;
  /**
   * 並びの上に浮かせている間だけある、その操作。Tab を切り替えて残している間・見せずに描いておく間もある（帯が消えて中身の
   * 大きさが変わらないように。押しても何もしない）。ある間は、要素に data-float を付け、上の端に、つかんで動かす帯と隠すボタンを出す
   * （views/modules/pane_head/pane_head.tsx）。浮かせない画面では渡さない
   */
  float?(): PaneFloat | undefined;
  /** サイドバーに出す口。サイドバーの無い画面では undefined（App は、同じものを Pane の中に描く） */
  readonly sidebar?: PaneSidebar;
}

/** 浮かせた Pane の操作。 */
export interface PaneFloat {
  /** 帯を押した（pointerdown）。帯の中のボタンや入力欄を押したときは、つかまない */
  grab(e: PointerEvent): void;
  /** 右端に隠す */
  hide(): void;
}

/**
 * Pane の中身が、サイドバーのタブの一覧の下に、自分のもの（ファイルの木など）を出す口。
 * サイドバーに出るのは 1 つの Pane のもので、キーを向けている Pane のものを先にする（create_pane_sides.ts）。何を出すかも、中のキーと押したときの動きも、App が決める。
 */
export interface PaneSidebar {
  /** 出すものがある間は、それを渡す。無くなったら（Pane が無くなるときも）undefined を渡す */
  offer(side: PaneSide | undefined): void;
  /**
   * 描く場所の要素。出している間（この Pane のものを出す番で、サイドバーが開いている間）だけある。
   * App は、ここに自分の部品を描く（Solid の Portal）。要素の中のスクロールは、App が受け持つ。
   * 地の色も App が決める：要素は場所いっぱいに広がるので、自分の色を敷けばそれが、敷かなければ後ろのリキッドグラスが見える
   */
  place(): HTMLElement | undefined;
  /**
   * サイドバーを閉じているか（どの Pane のものを出す番かには依らない）。閉じている間は、中のものにキーを残さない。中の要素が
   * フォーカスを持っていれば、閉じるときに kisui が Pane へ戻す。キーの行き先を App が自分で持つなら、これを見て Pane の中へ移す
   */
  closed(): boolean;
  /** 閉じているサイドバーを開く（App のキーで、サイドバーの中へ移ったとき） */
  open(): void;
  /** サイドバーの中のものから、今の Pane へキーを戻す（出しているものの Pane とは限らない） */
  leave(): void;
}

/** App がサイドバーに出しているもの。 */
export interface PaneSide {
  /**
   * 何を出しているか（開いているフォルダ・接続の名前）。同じ Tab のほかの Pane も出すものを持つとき、見出しに出す。変わるなら signal を読む。
   * まだ分からない・名前が無いなら空
   */
  name(): string;
  /** キーを、サイドバーに出しているものに向ける。サイドバーが開いてから呼ぶ */
  focus(): void;
}

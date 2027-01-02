// エディタの画面の部品どうしで分け合うもの。EditorView が作って配る。
import { createContext, useContext, type Accessor } from "solid-js";

import type { Shares } from "../features/borders.ts";
import type { Typed } from "../features/field-parts.ts";
import type { FieldLink } from "../features/field_link.ts";
import type { Box, Cell } from "../features/geometry.ts";
import type { EditorStore } from "../features/store.ts";
import type { SavedScroll } from "../features/text_scroll.ts";
import type { Border, Hint, ToEditor } from "../../schema/wire.ts";
import type { CaretField } from "./create_caret.ts";
import type { SpanMaker } from "./spans.ts";
import type { TextSurface } from "./text_surface.ts";

/** 置いてある文章 1 つ。 */
export interface PlacedText {
  surface: TextSurface;
  /** 画面の左上（EditorUi.root）からの、文章の場所（px） */
  box(): Box;
}

export interface EditorUi {
  store: EditorStore;
  /** 字 1 つの大きさ（px） */
  cell: Cell;
  send(m: ToEditor): void;
  /** 選んだ文字をクリップボードに入れる */
  copy(text: string): void;
  /** 打ったキーを受け直す（ポップアップの中の文字を選んだ後など） */
  focus(): void;
  /** かな漢字変換の打ちかけの字を確定して送る */
  settle(): void;
  /** 人が押したリンクを開く */
  openUrl(url: string): void;
  /** 色と、文字の並びの作り方。テーマが替わると変わる */
  spans: Accessor<SpanMaker>;
  /** 画面の全体の要素（ポップアップを置く所） */
  root(): HTMLElement;
  /** 部品の場所が変わりうるたびに増える数。場所を測り直すきっかけにする */
  layout: Accessor<number>;
  /** 部品の大きさが変わった */
  moved(): void;
  /** 境目の位置（前の部分の割合）。動かしていないものは無い */
  shares: Accessor<Shares>;
  setShare(b: Border, share: number | undefined): void;
  /** 置いてある文章（key ごと）。増減すると変わる */
  text(key: string): PlacedText | undefined;
  place(key: string, t: PlacedText): () => void;
  /** 今いる文章。差分では、左右のうちカーソルのある側 */
  activeText: Accessor<PlacedText | undefined>;
  /** 文章 key の、前に出していた位置 */
  lastPosition(key: string): SavedScroll | undefined;
  /** ポップアップを置ける場所（状態行を除く） */
  room: Accessor<Box>;
  /** 今いる区画の中身の場所（帯を除く） */
  region: Accessor<Box>;
  /** 今いる区画の端に寄せて出すものの場所。欄では room と同じ */
  corner: Accessor<Box>;
  setRegion(el: HTMLElement): void;
  /** 今いる区画の上に、重ねた箱の分だけ空けている高さ（px） */
  headRoom: Accessor<number>;
  /** 今いる区画の上に重ねた箱の、下の端まで（px）。閉じたら 0 */
  setHeadBox(px: number): void;
  /** 画像が届くたびに変わる数 */
  imagesRev: Accessor<number>;
  /** 木 key の項目が変わるたびに変わる数 */
  nodesRev(key: string): number;
  /** 木 key の、前に出していた位置（px）。場所を移して作り直しても、続きを出すため */
  treeTops: Map<string, number>;
  /** かな漢字変換の、打ちかけの字。確定した字を shj が出すまで続く */
  typed: Accessor<Typed | undefined>;
  /** 打ったキーが、この画面に入るか。別の Pane やほかのアプリへ移っている間は偽 */
  hasKeys: Accessor<boolean>;
  /** キーを受けている入力欄（打ちかけの字と IME の窓を出す所） */
  setCaret(field: CaretField, on: boolean): void;
  /** ほかの App の中の欄として描いているなら、その欄。エディタの画面では undefined */
  field: FieldMode | undefined;
}

/** エディタの画面を、ほかの App の中の欄として描くときの違い（editor_field.tsx）。 */
export interface FieldMode {
  label: string;
  /** 空のときに薄く出す字。出さない間は空 */
  placeholder: Accessor<string>;
  /** 使う App が受けるキー */
  keys: Accessor<readonly Hint[]>;
  /** 重ねて出すものが、はみ出してよい要素 */
  within: Accessor<HTMLElement>;
  /** 押したキーを先に受ける。受けたら true */
  onKey(e: KeyboardEvent): boolean;
  /** shj とのやりとりを作る */
  link(send: (m: ToEditor) => void): FieldLink;
}

export const EditorUiContext = createContext<EditorUi>();

/** この中の部品を、kisui のサイドバーに、その見た目で描いているか。 */
export const InSidebar = createContext(false);

/** 今のエディタの画面の EditorUi。 */
export function useEditorUi(): EditorUi {
  const ui = useContext(EditorUiContext);
  if (!ui) throw new Error("EditorUiContext.Provider is missing");
  return ui;
}

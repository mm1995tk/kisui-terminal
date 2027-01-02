// App が、別の App の画面を、自分の中の入力欄として使うときの取り決め（docs/design/panes.md の「App の中の欄」）。
// 登録表（registry/）が、欄を描く部品を、使う App に渡す。App どうしは、互いを知らない。

import type { Component } from "solid-js";

import type { AppPort } from "../../../features/apps/port.ts";
import type {
  TextFieldHandle,
  TextFieldOffer,
} from "../../../features/apps/text_field.ts";

/** 欄を描く部品に渡すもの。部品は、置かれた要素いっぱいに描く。 */
export interface TextFieldProps {
  /** 欄の App とのやりとり。start するたびに、新しい App が始まる */
  port: AppPort;
  /** 欄の字。持つのは使う App で、変えると欄も替わる */
  value: string;
  onInput: (text: string) => void;
  /** 読み上げの名前 */
  label: string;
  /** 空のときに薄く出す字 */
  placeholder: string;
  /** 効くキーのうち、使う App が受けるもの（下の行に、欄のキーと並べて出す） */
  keys: readonly { key: string; name: string }[];
  /** 字 text の at の所の補完の候補。explicit は、人が一覧を頼んだか */
  complete: (
    text: string,
    at: number,
    explicit: boolean,
  ) => TextFieldOffer | null;
  /** 押したキーを、欄より先に受ける。受けたら true（欄には渡らない） */
  onKey: (e: KeyboardEvent) => boolean;
  /** 欄の中に、閉じるものもやめるものも無いときに Esc を押した */
  onEscape: () => void;
  /** クリップボードに書く */
  onCopy: (text: string) => void;
  /** この PC のクリップボードの文字を読む。読めなければ、理由を持って失敗する */
  readClipboard: () => Promise<string>;
  /** 補完の一覧などが、欄からはみ出してよい要素 */
  within: () => HTMLElement;
  /** 欄にすることを受け取る（部品が無くなるとき undefined を渡す） */
  ref: (field: TextFieldHandle | undefined) => void;
}

/** 欄を描く部品。 */
export type TextField = Component<TextFieldProps>;

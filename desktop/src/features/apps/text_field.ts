// App の中の欄（views/modules/apps/text_field.ts）と、使う App の間でやりとりするもの。

/** 補完の候補 1 つ。 */
export interface TextFieldItem {
  /** 一覧に出す字 */
  label: string;
  /** 右に添える字 */
  detail: string;
  /** 決めたときに入れる字 */
  insert: string;
}

/** 補完の答え。from からカーソルまでの字を、選んだ候補に置き換える。候補は、この並びのまま出す */
export interface TextFieldOffer {
  from: number;
  items: readonly TextFieldItem[];
}

/** 欄の字と、選んだ範囲（選んでいなければ、どちらもカーソルの位置）。位置は UTF-16 で数える */
export interface TextFieldPicked {
  text: string;
  from: number;
  to: number;
}

/** 使う App が、欄にすること。 */
export interface TextFieldHandle {
  /** キーを向ける */
  focus(): void;
  /** 今の字と、選んだ範囲を聞く。欄の App が動いていなければ undefined */
  picked(): Promise<TextFieldPicked | undefined>;
}

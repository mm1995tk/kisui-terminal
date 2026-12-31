// shj（apps/editor/ui/gui/backend）とやりとりするメッセージの型。元は隣の wire.go で、同じ形をここに書き写す。
// 意味と順番は apps/editor/docs/design/gui-screen.md。
//
// 位置と幅は、どれも表示の行と桁（半角 1 文字の幅）。文は訳した後の文字列。

/** メッセージの版。違う版の shj とは話さない。 */
export const VERSION = 1;

/** Go の slice。空のとき null で届くことがある。 */
export type Slice<T> = readonly T[] | null;

/** テーマの色の名前（internal/core/internal/color/style の Style）か、"#rrggbb"。 */
export type Color = string;

// ---- 形 ----

/** 同じ見た目の文字の並び。 */
export interface Span {
  s: string;
  /** s の幅（桁）。画面の数え方（widths.json）と違うときだけ来る */
  w?: number;
  fg?: Color;
  bg?: Color;
  b?: boolean;
  i?: boolean;
  u?: boolean;
  x?: boolean;
  /** 押すと開く URL */
  url?: string;
  /** 押すと送る操作の名前（do） */
  do?: string;
}

/** 入りきらないときの、右端のものの減らし方。 */
export type Give = "" | "cut" | "hide";

/** 1 行の帯。幅が足りないときの減らし方は internal/core/internal/screen/view の Bar のコメント。 */
export interface Bar {
  left: Slice<Span>;
  short?: Slice<Span>;
  tail?: Slice<Span>;
  right?: Slice<Span>;
  bg: Color;
  shrink: number;
  give?: Give;
  /** right がキーの案内なら、それを分けたもの */
  keys?: Slice<Hint>;
  /** right が、押すと切り替わる印なら、それを分けたもの */
  choice?: Choice;
}

/** キーと、それがすること。 */
export interface Hint {
  key?: string;
  name: string;
}

/** names のうち、on 番目を選んでいる。どれを押しても、送る操作は do。 */
export interface Choice {
  names: readonly string[];
  on: number;
  do: string;
}

/** 差分のどちら側か。 */
export type DiffSide = "" | "old" | "new" | "unified";

/** 変更の種類。スクロールバーの印は、このうち added・deleted・modified。 */
export type MarkKind =
  | ""
  | "added"
  | "deleted"
  | "modified"
  | "diag"
  | "thread"
  | "note";

export interface Place {
  row: number;
  col: number;
}

/** 文字 1 つ。w はその幅。 */
export interface Cell extends Place {
  w: number;
}

/** from から to の手前まで。 */
export interface Area {
  from: Place;
  to: Place;
}

/** 行番号とカーソルのある文章が、行のほかに持つもの。 */
export interface Edit {
  /** カーソルの行の表示の行。無ければ -1 */
  row: number;
  /** その行の番号。相対の行番号の基準 */
  no: number;
  /** その行を明るくするか */
  lit: boolean;
  /** カーソルを描くか */
  focused: boolean;
  relative?: boolean;
  /** 行番号の一番大きい数。行番号の幅を決める */
  numbers: number;
  color: Color;
  /** 先頭が主のカーソル */
  cursors: Slice<Cell>;
  selected?: Slice<Area>;
}

/** スクロールバーの、変更のある行の範囲 [from, to)。 */
export interface Stripe {
  from: number;
  to: number;
  kind: MarkKind;
}

export interface Scroll {
  marks?: Slice<Stripe>;
  dim?: boolean;
}

/** 行の上に置く画像。w・h は元の大きさ（px）。 */
export interface Image {
  row: number;
  rows: number;
  col: number;
  blob: string;
  w: number;
  h: number;
}

export interface Sign {
  s: string;
  fg: Color;
}

/** 桁 [from, to) の色。 */
export interface Mark {
  from: number;
  to: number;
  c: Color;
}

/** 文章の行 1 つ。 */
export interface Line {
  /** 行の番号（0 始まり）。番号の無い行では -1 */
  no: number;
  /** 文字の幅（桁） */
  w: number;
  t?: Slice<Span>;
  bg?: Color;
  sign?: Sign;
  /** インデントの線の桁 */
  g?: Slice<number>;
  /** そのうち、カーソルのあるブロックのもの */
  gb?: Slice<number>;
  /** 文字の後ろの地。先頭が下 */
  m?: Slice<Mark>;
  /** 下線 */
  ul?: Slice<Mark>;
  /** 行末の後ろに出す文 */
  after?: Span;
  right?: Slice<Span>;
  rule?: boolean;
  note?: string;
  cut?: boolean;
  /** 相対の行番号のときも、番号をそのまま出す（1 つにまとめた差分の、消えた行） */
  fixed?: boolean;
}

/**
 * 文章。区画の中の行は lines で別に届き、ポップアップの中（key が無い）の行はここにある（total 行のうち、top から）。
 */
export interface TextView {
  kind: "text";
  key?: string;
  id: string;
  head?: Bar;
  edit?: Edit;
  side?: DiffSide;
  dim?: boolean;
  bar?: Scroll;
  top?: number;
  total?: number;
  lines?: Slice<Line>;
  images?: Slice<Image>;
  /** ポップアップの中の文章の幅（桁）。無ければ、行の一番長いものに合わせる */
  cols?: number;
  /** ファイルを開く前の画面。行（lines）と同じことを、分けたもの */
  start?: Start;
}

/** ファイルを開く前の画面：名前と、始めるためのキー。 */
export interface Start {
  title: string;
  keys: Slice<Hint>;
}

export type Fold = "" | "open" | "closed";

/** 入れ子の項目。項目は nodes で別に届く。 */
export interface TreeView {
  kind: "tree";
  key: string;
  head?: Bar;
  focused: boolean;
  guides?: boolean;
  glyphs?: boolean;
  give?: Give;
  empty?: string;
  /** 項目がファイルとフォルダで、nodeDo を使える */
  menu?: boolean;
}

export interface TreeNode {
  depth: number;
  fold?: Fold;
  mark?: Span;
  icon?: Span;
  label: Span;
  right?: Slice<Span>;
  selected?: boolean;
  current?: boolean;
  /** どの項目か（メニューのある木だけ）。行がずれても変わらない。nodeDo で返す */
  id?: string;
}

/** 境目の名前。動かした位置を、この名前ごとに覚える。 */
export type Border =
  | "side"
  | "tree"
  | "panes"
  | "preview"
  | "diff"
  /** 動かせない */
  | "search";

/** 2 つに分けた場所。 */
export interface SplitView {
  kind: "split";
  head?: Bar;
  border: Border;
  /** 上下に分ける */
  down?: boolean;
  first: View;
  second: View;
  /** 今いる側（0 か 1） */
  active: number;
}

/** 項目の並べ方：縦・縦横・1 行。 */
export type Flow = "" | "grid" | "line";
export type Toggle = "" | "on" | "off";

export interface ListItem {
  key?: string;
  mark?: string;
  label: Slice<Span>;
  detail?: Slice<Span>;
  kind?: string;
  /** 次のキーを待つグループ */
  group?: boolean;
  toggle?: Toggle;
  about?: About;
}

/** 診断の重さ。 */
export type Grave = "" | "error" | "warning" | "info" | "hint";

/** 項目の指すもの。項目の label と detail は、これを 1 行の文にしたもの。 */
export interface About {
  /** ファイル */
  path?: string;
  /** その中の行（1 から） */
  line?: number;
  /** 記号の種類（補完の kind と同じ名前） */
  kind?: string;
  grave?: Grave;
  /** label の先頭の、場所を言う文字（コードポイント）の数 */
  lead?: number;
  /** 名前の隣に出すもの：フォルダ、囲んでいる型、行の中身 */
  in?: string;
  /** detail がキー */
  keys?: boolean;
  /** label がコード（ヤンクした文章）か。path と line は、それを取った所 */
  code?: boolean;
  /** いつのものか */
  when?: string;
}

/** 項目の並び（ポップアップの中だけ）。items は、全部の total 個のうち top から。active は items の中の位置（無ければ -1）。 */
export interface ListView {
  kind: "list";
  items: Slice<ListItem>;
  active: number;
  top: number;
  total: number;
  flow?: Flow;
  empty?: string;
}

export type View = TextView | TreeView | SplitView | ListView;

export type PopupName =
  | "find"
  | "point"
  | "completion"
  | "hover"
  | "signature"
  | "card"
  | "composer"
  | "menu"
  | "palette"
  | "search"
  | "context"
  | "proposal"
  | "keys"
  | "trust"
  | "cmdline"
  | "confirm";

/** 文章 key の、行 row から rows 行、桁 col の所。 */
export interface AtText {
  kind: "text";
  key: string;
  row: number;
  rows: number;
  col: number;
  above?: boolean;
}

export type PlaceName =
  | "top"
  | "full"
  | "head"
  | "middle"
  | "bottom"
  | "corner"
  | "foot";

/** 画面の決まった場所。 */
export interface AtPlace {
  kind: "place";
  place: PlaceName;
}

export type Anchor = AtText | AtPlace;

/** 入力欄。cursor は、その前の文字（コードポイント）の数。 */
export interface Field {
  label?: string;
  text: string;
  cursor: number;
  placeholder?: string;
  focused?: boolean;
  rows: number;
  /** 幅（桁）。無ければ、置いた場所の幅 */
  cols?: number;
}

export interface Popup {
  name: PopupName;
  at: Anchor;
  title?: string;
  fields?: Slice<Field>;
  body?: Slice<View>;
  hint?: string;
  /** title の後ろに出すもの */
  more?: string;
  /** 効くキー。hint がキーの案内なら、それを分けたもの */
  keys?: Slice<Hint>;
  /** 一覧のキーの前に打ったキーと、それが開いたもの（キーの案内） */
  from?: Hint;
  /** ホバーの文章を、折り返さずに分けたもの */
  sections?: Slice<Section>;
}

/** ホバーの 1 つの部分。 */
export interface Section {
  title: string;
  /** 見出しの隣に出すもの（診断の重さ） */
  tag?: Span;
  /** キーが効く部分か */
  current?: boolean;
  /** 今コピーした */
  copied?: boolean;
  /** キーが効く部分にする操作と、コピーする操作（do） */
  focus: string;
  copy: string;
  blocks: Slice<Block>;
}

/** コードの行か、1 つの段落。 */
export interface Block {
  code?: boolean;
  lines: readonly Slice<Span>[];
}

/** 画面の下に出すもの。bars は、同じことを帯にしたもの。keys は差分モードのキーの行。古い shj は bars だけを送る。 */
export interface Foot {
  bars: Slice<Bar>;
  keys?: Slice<Hint>;
  status?: Status;
}

/** 状態行。そこで聞く問いは、ポップアップの confirm で届く。 */
export interface Status {
  mode?: string;
  /** モードの色 */
  color?: Color;
  /** 打ちかけのキー */
  pending?: string;
  tour?: string;
  /** フォルダと、今いる区画のこと */
  marks?: Slice<string>;
  branch?: string;
  errors?: number;
  warnings?: number;
  msg?: string;
  /** msg が、うまくいかなかったこと */
  err?: boolean;
  /** msg の代わりに出すキーの案内 */
  keys?: Slice<Hint>;
  /** 右端に出すもの */
  facts?: Slice<string>;
}

// ---- 画面に届くもの ----

export interface LinesMsg {
  t: "lines";
  key: string;
  id: string;
  total: number;
  wide: number;
  from: number;
  parts: Slice<LinePart>;
}

/** 新しい行（lines）か、もう持っている行（前に行 row だった所から n 行。番号は shift を足す）。 */
export interface LinePart {
  lines?: Slice<Line>;
  row?: number;
  n?: number;
  shift?: number;
}

export interface NodesMsg {
  t: "nodes";
  key: string;
  parts: Slice<NodePart>;
}

export interface NodePart {
  nodes?: Slice<TreeNode>;
  row?: number;
  n?: number;
}

export interface ScrollMsg {
  t: "scroll";
  key: string;
  top: number;
  left: number;
  /** 送った順の番号（1 から）。view に付けて返す */
  n?: number;
}

export interface TitleMsg {
  t: "title";
  path: string;
  dirty: boolean;
  /** ファイルツリーのフォルダの名前。足す前の shj は送らない */
  folder?: string;
}

export interface ImageMsg {
  t: "image";
  blob: string;
  /** PNG の base64。無ければ空 */
  data: string;
}

/** cd では、text が移る先の絶対パス。できなければ terminalFailed を返す */
export type TerminalDo = "toggle" | "show" | "hide" | "run" | "paste" | "cd";

export interface TerminalMsg {
  t: "terminal";
  do: TerminalDo;
  text?: string;
  /** 新しく作るターミナルに渡す環境変数（"名前=値"） */
  env?: readonly string[];
}

/** shj から画面へ。 */
export type FromEditor =
  | { t: "hello"; v: number }
  | { t: "colors"; colors: Readonly<Record<string, string>> }
  | { t: "head"; bars: Slice<Bar> }
  | ({ t: "foot" } & Foot)
  | { t: "side"; view: View | null }
  | { t: "main"; view: View | null }
  | { t: "popups"; popups: Slice<Popup> }
  | LinesMsg
  | NodesMsg
  | ScrollMsg
  | { t: "copy"; text: string }
  | { t: "openUrl"; text: string }
  /** この PC のクリップボードの文字を聞いている。同じ n の clipboard で答える */
  | { t: "readClipboard"; n: number }
  | TitleMsg
  | ImageMsg
  | TerminalMsg
  /** 境目を動かす。割合が 0 のものは、画面が決めた所に戻す */
  | { t: "borders"; borders: Partial<Record<Border, number>> }
  /** 選んだ文字をコピーした（文字は copy で別に来る） */
  | { t: "copied" }
  /** 利用者が、キーをサイドバーの中へ移した。見えなくしていれば、見せる */
  | { t: "showSide" }
  /** close を受けて、保存していないものをどうするか、利用者に聞いている */
  | { t: "asking" }
  | FromField;

/** ほかの App の中の欄（ui/EditorField.tsx）として動く shj から届くもの。位置は UTF-16 で数える */
export type FromField =
  /** 欄の字が変わった。n は、この字の元になった fieldStart か fieldSet の n */
  | { t: "fieldText"; n: number; text: string }
  /** text の at の所で打てるものを聞いている。同じ n の fieldOffer で答える */
  | {
      t: "fieldComplete";
      n: number;
      text: string;
      at: number;
      explicit?: boolean;
    }
  /** 同じ n の fieldPick への答え */
  | { t: "fieldPicked"; n: number; text: string; from: number; to: number }
  /** 閉じるものもやめるものも無いときに Esc を押した */
  | { t: "fieldEscaped" };

// ---- 画面から送るもの ----

export interface Extent {
  cols: number;
  rows: number;
}

export type Mod = "shift" | "alt" | "ctrl" | "meta" | "super";

/** 押したキー。code は文字か、名前のあるキーの名前（internal/core/internal/keys/names.go）。 */
export interface KeyPress {
  code: string;
  shifted: string;
  base: string;
  text: string;
  mods: readonly Mod[];
  repeat: boolean;
}

/** 文章 key の上のポインタ。 */
interface Pointer {
  key: string;
  row: number;
  col: number;
}

/** 木の項目のメニューですること。 */
export type NodeAct =
  | "copyName"
  | "copyRel"
  | "copyAbs"
  | "newFile"
  | "newDir"
  | "rename"
  | "delete"
  | "cd";

/** 画面から shj へ。 */
export type ToEditor =
  | { t: "attach" }
  | {
      t: "size";
      cols: number;
      rows: number;
      main: Extent;
      side: Extent;
      borders: Partial<Record<Border, number>>;
      /** 文字 1 桁の幅と、行の高さ（px）。画像が占める行の数を決めるのに使う */
      cellW: number;
      cellH: number;
    }
  | { t: "hold"; key: string; from: number; to: number }
  /** n は、最後に受け取った scroll の n（無ければ 0） */
  | { t: "view"; key: string; top: number; left: number; n: number }
  | { t: "key"; press: KeyPress }
  | { t: "keyup"; press: KeyPress }
  /** Ctrl だけを、しばらく押したままにしたか。離したら on が偽 */
  | { t: "ctrlHeld"; on: boolean }
  | { t: "text"; text: string }
  | { t: "paste"; text: string }
  /** right は、桁の右半分を押したか */
  | ({ t: "press"; right: boolean; clicks: number } & Pointer)
  | ({ t: "drag" } & Pointer)
  | ({ t: "release" } & Pointer)
  | ({ t: "rest" } & Pointer)
  | { t: "leave" }
  /** row が -1 なら、項目の無い所 */
  | { t: "node"; key: string; row: number; clicks: number }
  | { t: "nodeDo"; key: string; row: number; id: string; do: NodeAct }
  /** list は、ポップアップの中の何番目の並びか（上から数えて 0 始まり）。row は全部の項目の中の位置 */
  | { t: "item"; name: PopupName; list: number; row: number; clicks: number }
  | { t: "dismiss"; name: PopupName }
  | { t: "popupScroll"; name: PopupName; by: number }
  | { t: "do"; do: string }
  | { t: "blob"; blob: string }
  | { t: "focus"; on: boolean }
  /** side を見せているか（見えなくしていれば、キーを side に残せない） */
  | { t: "sideOpen"; on: boolean }
  /** 変更を捨てて閉じてよいかを、kisui が利用者に聞いている間か（その間、shj は自動で保存しない） */
  | { t: "discardAsked"; on: boolean }
  | { t: "opened"; error: string }
  /** readClipboard への答え。渡さないときは、error に、人に見せる理由を入れる */
  | { t: "clipboard"; n: number; text: string; error: string }
  | { t: "terminalFailed"; error: string }
  | { t: "close" }
  /** 欄を、字 text で始める。n は、画面が渡した字の番号 */
  | { t: "fieldStart"; n: number; text: string }
  /** 欄の字を text に替える（取り消せる 1 つの変更になる） */
  | { t: "fieldSet"; n: number; text: string }
  /** 欄の字と、選んだ範囲を聞く */
  | { t: "fieldPick"; n: number }
  /** fieldComplete への答え：from からカーソルまでを置き換える候補 */
  | {
      t: "fieldOffer";
      n: number;
      from: number;
      items: readonly { label: string; detail: string; insert: string }[];
    };

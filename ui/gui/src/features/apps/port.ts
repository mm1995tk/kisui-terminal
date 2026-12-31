// App のペイン（kisui serve が別のプロセスで動かす App。docs/design/gui-protocol.md の「App のペイン」）を描くコードが、
// App とやりとりする口。メッセージの形は App が決め、ここは運ぶだけ。

/** App が終わったこと。普通に終わったら code は 0 で、kisui serve がペインを閉じる */
export interface AppEnd {
  code: number;
  /** 終わった・始められなかった理由（標準エラー出力の終わりのほう）。無ければ "" */
  error: string;
}

export interface AppHandlers {
  /**
   * App とつながった（始めた・動いているものにつないだ・つなぎ直した・App が自分を新しい版で始め直した）。つながっていない間に App が送ったものは届かないので、
   * 呼ばれるたびに、App に全部をもらい直す
   */
  onUp(): void;
  /** App が送ったメッセージ。送った順に、まとまって届く */
  onMessages(messages: readonly unknown[]): void;
  /** 接続が切れた・App が自分を始め直している。つなぎ直したら、また onUp が呼ばれる */
  onDown(): void;
  /** App が終わった・始められなかった。このあとは何も呼ばれない（もう一度始めるには start し直す） */
  onExit(end: AppEnd): void;
}

/** ペイン 1 つの App とのやりとり。 */
export interface AppPort {
  /** App につなぐ（動いていなければ始める）。返す関数で、見るのをやめる（App は動き続ける） */
  start(handlers: AppHandlers): () => void;
  /**
   * App に送る。App には、送った順に届く。つながる前・切れている間に送ったものは、つながってから届く
   * （切れている間に App が終わっていたら捨てる）。送ってすぐ見るのをやめても届く。ただし、つながって
   * いない間と、つなぎ直している間（次の onUp まで）にやめたら、どこまで届いたかが分からないので、まだのものは捨てる
   */
  send(messages: readonly unknown[]): void;
}

/**
 * ペインを閉じる頼みを受けた、App を描く部品の答え。
 * - "asked"：App に頼んだ。閉じてよければ App が終わり、kisui serve がペインを閉じる
 * - "unready"：まだ App とつながっていないので、頼めない。保存していないものがあるかは分からない
 * - "silent"：頼んだのに、App から返事が無い（止まっている）。確かめられないので、すぐに閉じてよい
 */
export type CloseAnswer = "asked" | "unready" | "silent";

/**
 * App が、隣のターミナルに頼むこと：出してキーを向ける・隠す（toggle は、出ていれば隠す）、行を走らせる・貼る、シェルをフォルダへ移す（cd）。
 * run と paste は、人が決めた行をそのまま打つ。cd は、シェルのほかのプログラムが前面にいれば断られ、打ちかけの行は消える
 */
export type AppTerminalAct =
  | "toggle"
  | "show"
  | "hide"
  | "run"
  | "paste"
  | "cd";

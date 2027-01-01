// ほかの App の中の欄（ui/EditorField.tsx）としての、shj とのやりとり。字は欄を使う App が持ち、shj は、つながるたびにもらい直す。
// DOM にも Solid にも触らない。

import type {
  TextFieldOffer,
  TextFieldPicked,
} from "#desktop/features/apps/textField.ts";
import { never } from "./never.ts";
import { type FromField, type ToEditor } from "../../schema/wire.ts";

/** 欄を使う App の側。 */
export interface FieldOwner {
  /** 今の字 */
  value(): string;
  onInput(text: string): void;
  complete(text: string, at: number, explicit: boolean): TextFieldOffer | null;
  onEscape(): void;
}

type FieldKind = FromField["t"];

const KINDS: ReadonlySet<unknown> = new Set<FieldKind>([
  "fieldText",
  "fieldComplete",
  "fieldPicked",
  "fieldEscaped",
]);

const isFromField = (m: unknown): m is FromField =>
  typeof m === "object" && m !== null && "t" in m && KINDS.has(m.t);

export class FieldLink {
  private readonly owner: FieldOwner;
  private readonly send: (m: ToEditor) => void;
  /** shj に渡した字の番号 */
  private n = 0;
  /** shj が持っている字。始めていなければ undefined */
  private text: string | undefined;
  private asked = 0;
  private readonly asks = new Map<
    number,
    (p: TextFieldPicked | undefined) => void
  >();

  constructor(owner: FieldOwner, send: (m: ToEditor) => void) {
    this.owner = owner;
    this.send = send;
  }

  /** つながった。今の字で始める。 */
  start(): void {
    this.text = this.owner.value();
    this.send({ t: "fieldStart", n: ++this.n, text: this.text });
  }

  /** 切れた。 */
  stop(): void {
    this.text = undefined;
    for (const answer of this.asks.values()) answer(undefined);
    this.asks.clear();
  }

  /** 使う App の字が value になった。欄で打ったものが戻ってきただけなら、何もしない。 */
  set(value: string): void {
    if (this.text === undefined || value === this.text) return;
    this.text = value;
    this.send({ t: "fieldSet", n: ++this.n, text: value });
  }

  picked(): Promise<TextFieldPicked | undefined> {
    if (this.text === undefined) return Promise.resolve(undefined);
    const n = ++this.asked;
    return new Promise((answer) => {
      this.asks.set(n, answer);
      this.send({ t: "fieldPick", n });
    });
  }

  /**
   * 届いたもののうち、欄のものを受けて、ほかを返す。描画を待たずに呼ぶ：待っている間に画面が外れると、打った字が失われる。
   */
  arrived(ms: readonly unknown[]): unknown[] {
    return ms.filter((m) => {
      if (!isFromField(m)) return true;
      this.take(m);
      return false;
    });
  }

  private take(m: FromField): void {
    switch (m.t) {
      case "fieldText":
        // 番号が古いものは、こちらから替える前の字
        if (this.text === undefined || m.n < this.n) return;
        this.text = m.text;
        this.owner.onInput(m.text);
        return;
      case "fieldComplete": {
        const offer = this.owner.complete(m.text, m.at, m.explicit ?? false);
        this.send({
          t: "fieldOffer",
          n: m.n,
          from: offer?.from ?? m.at,
          items: offer?.items ?? [],
        });
        return;
      }
      case "fieldPicked":
        this.asks.get(m.n)?.({ text: m.text, from: m.from, to: m.to });
        this.asks.delete(m.n);
        return;
      case "fieldEscaped":
        return this.owner.onEscape();
      default:
        return never(m);
    }
  }
}

// ほかの App の中の欄（ui/editor_field.tsx）としての、shj とのやりとり。字は欄を使う App が持ち、shj は、つながるたびにもらい直す。
// DOM にも Solid にも触らない。

import type {
  TextFieldOffer,
  TextFieldPicked,
} from "#desktop/features/apps/text_field.ts";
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

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;

  function setup(value: string) {
    const sent: ToEditor[] = [];
    const typed: string[] = [];
    let escaped = 0;
    const link = new FieldLink(
      {
        value: () => value,
        onInput: (text) => typed.push(text),
        complete: (text, at, explicit) =>
          text === "none"
            ? null
            : {
                from: at - 1,
                items: [{ label: text, detail: `${explicit}`, insert: "x" }],
              },
        onEscape: () => escaped++,
      },
      (m) => sent.push(m),
    );
    return { link, sent, typed, escaped: () => escaped };
  }

  describe("FieldLink", () => {
    it("つながるたびに、今の字で始める", () => {
      const { link, sent } = setup("select 1");
      link.set("捨てる");
      link.start();
      link.stop();
      link.start();
      expect(sent).toStrictEqual([
        { t: "fieldStart", n: 1, text: "select 1" },
        { t: "fieldStart", n: 2, text: "select 1" },
      ]);
    });

    it("欄で打った字は渡し、戻ってきた同じ字は送り返さない", () => {
      const { link, sent, typed } = setup("");
      link.start();
      link.arrived([{ t: "fieldText", n: 1, text: "a" }]);
      link.set("a");
      expect(typed).toStrictEqual(["a"]);
      expect(sent.length).toBe(1);
    });

    it("外から字を替えたら、その前に打った字が後から届いても捨てる", () => {
      const { link, sent, typed } = setup("");
      link.start();
      link.set("履歴の SQL");
      expect(sent.at(-1)).toStrictEqual({
        t: "fieldSet",
        n: 2,
        text: "履歴の SQL",
      });
      link.arrived([{ t: "fieldText", n: 1, text: "a" }]);
      expect(typed).toStrictEqual([]);
      link.arrived([{ t: "fieldText", n: 2, text: "履歴の SQL;" }]);
      expect(typed).toStrictEqual(["履歴の SQL;"]);
    });

    it("欄のものだけを受けて、ほかは返す", () => {
      const { link, typed } = setup("");
      link.start();
      const hello = { t: "hello", v: 1 };
      const rest = link.arrived([hello, { t: "fieldText", n: 1, text: "a" }]);
      expect(rest).toStrictEqual([hello]);
      expect(typed).toStrictEqual(["a"]);
    });

    it("選んだ範囲は、同じ番号の答えを待つ。切れたら undefined", async () => {
      const { link, sent } = setup("abc");
      expect(await link.picked()).toBeUndefined();
      link.start();
      const [a, b] = [link.picked(), link.picked()];
      expect(sent.slice(1)).toStrictEqual([
        { t: "fieldPick", n: 1 },
        { t: "fieldPick", n: 2 },
      ]);
      link.arrived([{ t: "fieldPicked", n: 2, text: "abc", from: 1, to: 2 }]);
      expect(await b).toStrictEqual({ text: "abc", from: 1, to: 2 });
      link.stop();
      expect(await a).toBeUndefined();
    });

    it("補完は、聞かれた番号で答える。候補が無ければ空で答える", () => {
      const { link, sent, escaped } = setup("");
      link.start();
      link.arrived([{ t: "fieldComplete", n: 5, text: "or", at: 2 }]);
      link.arrived([
        {
          t: "fieldComplete",
          n: 6,
          text: "none",
          at: 4,
          explicit: true,
        },
      ]);
      link.arrived([{ t: "fieldEscaped" }]);
      expect(sent.slice(1)).toStrictEqual([
        {
          t: "fieldOffer",
          n: 5,
          from: 1,
          items: [{ label: "or", detail: "false", insert: "x" }],
        },
        { t: "fieldOffer", n: 6, from: 4, items: [] },
      ]);
      expect(escaped()).toBe(1);
    });
  });
}

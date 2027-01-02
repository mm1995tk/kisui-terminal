// shj から届いたメッセージを当てて、画面に出すものを持つ。画面（../views/）は、apply が返す「変わったもの」だけを
// 描き直す。DOM にも Solid にも触らない。

import { applyParts, type Held } from "./held.ts";
import { keysOf } from "./view_tree.ts";
import {
  VERSION,
  type Bar,
  type Border,
  type Foot,
  type FromEditor,
  type Line,
  type LinesMsg,
  type NodesMsg,
  type Popup,
  type TerminalDo,
  type TreeNode,
  type View,
} from "../../schema/wire.ts";

/** 持っている行 1 つ。line は届いたままの中身で、番号だけがずれても同じもの。描いたものを使い回す手がかりにする。 */
export interface Row {
  readonly line: Line;
  /** 今の行の番号。無ければ -1 */
  readonly no: number;
}

/** 文章 1 つの行。 */
export interface HeldText extends Held<Row> {
  readonly id: string;
  readonly total: number;
  /** 一番長い行の桁 */
  readonly wide: number;
}

/** 画面の形。 */
export interface Shapes {
  readonly colors: Readonly<Record<string, string>>;
  readonly head: readonly Bar[];
  readonly foot: Foot;
  readonly side: View | null;
  readonly main: View | null;
  readonly popups: readonly Popup[];
}

/** 画面の外に頼むこと。 */
export type Outside =
  | { do: "copy"; text: string }
  | { do: "openUrl"; url: string }
  | { do: "readClipboard"; n: number }
  | {
      do: "terminal";
      act: TerminalDo;
      text: string;
      env: Readonly<Record<string, string>>;
    }
  | { do: "title"; path: string; dirty: boolean; folder: string }
  | { do: "borders"; shares: Partial<Record<Border, number>> }
  | { do: "copied" }
  | { do: "showSide" };

/** shj からの、スクロールの頼み。n は、view に付けて返す番号。 */
export interface ScrollAsk {
  readonly top: number;
  readonly left: number;
  readonly n: number;
}

/** apply で変わったもの。 */
export interface Changes {
  /** 形の、変わったところ */
  shapes: Partial<Shapes>;
  /** 行の変わった文章の key。値は、別の文章に替わったか */
  texts: Map<string, boolean>;
  /** 項目の変わった木の key */
  trees: Set<string>;
  /** スクロールしてほしい文章の key と、行・桁 */
  scrolls: Map<string, ScrollAsk>;
  /** 届いた画像の blob */
  images: Set<string>;
  /** 画面の外に頼むこと（届いた順） */
  outside: Outside[];
  /** 始まりの hello が届いた。前に持っていた行は捨てた */
  fresh: boolean;
  /** 使い回すはずの行を持っていない。もう一度 attach を送る */
  lost: boolean;
}

const NO_NODES: Held<TreeNode> = { from: 0, rows: [] };

export class EditorStore {
  private readonly texts = new Map<string, HeldText>();
  private readonly trees = new Map<string, Held<TreeNode>>();
  private readonly images = new Map<string, string>();
  private readonly askedImages = new Set<string>();
  private side: View | null = null;
  private main: View | null = null;
  /** 始まりの hello で届いた版。届くまで undefined */
  version: number | undefined;

  /** 話せる版の shj とつながっているか。 */
  get ready(): boolean {
    return this.version === VERSION;
  }

  text(key: string): HeldText | undefined {
    return this.texts.get(key);
  }

  nodes(key: string): readonly TreeNode[] {
    return (this.trees.get(key) ?? NO_NODES).rows;
  }

  /** 画像 blob の URL。空は、読めなかった画像。まだ届いていなければ undefined。 */
  image(blob: string): string | undefined {
    return this.images.get(blob);
  }

  /** 画像 blob を、これから頼むか。1 度だけ真を返す。 */
  wantsImage(blob: string): boolean {
    if (this.images.has(blob) || this.askedImages.has(blob)) return false;
    this.askedImages.add(blob);
    return true;
  }

  /** 届いたメッセージを順に当てる。 */
  apply(ms: readonly unknown[]): Changes {
    const ch: Changes = {
      shapes: {},
      texts: new Map(),
      trees: new Set(),
      scrolls: new Map(),
      images: new Set(),
      outside: [],
      fresh: false,
      lost: false,
    };
    for (const m of ms as readonly FromEditor[]) {
      if (m.t === "hello") {
        this.version = m.v;
        this.texts.clear();
        this.trees.clear();
        this.askedImages.clear();
        this.side = this.main = null;
        ch.fresh = true;
      } else if (this.ready) this.one(m, ch);
    }
    return ch;
  }

  private one(m: Exclude<FromEditor, { t: "hello" }>, ch: Changes): void {
    const shapes = ch.shapes as { -readonly [K in keyof Shapes]?: Shapes[K] };
    switch (m.t) {
      case "colors":
        shapes.colors = m.colors;
        return;
      case "head":
        shapes.head = m.bars ?? [];
        return;
      case "foot":
        shapes.foot = m;
        return;
      case "side":
        shapes.side = this.side = m.view;
        return this.forget();
      case "main":
        shapes.main = this.main = m.view;
        return this.forget();
      case "popups":
        shapes.popups = m.popups ?? [];
        return;
      case "lines":
        return this.lines(m, ch);
      case "nodes":
        return this.setNodes(m, ch);
      case "scroll":
        ch.scrolls.set(m.key, { top: m.top, left: m.left, n: m.n ?? 0 });
        return;
      case "copy":
        ch.outside.push({ do: "copy", text: m.text });
        return;
      case "openUrl":
        ch.outside.push({ do: "openUrl", url: m.text });
        return;
      case "readClipboard":
        ch.outside.push({ do: "readClipboard", n: m.n });
        return;
      case "title":
        ch.outside.push({
          do: "title",
          path: m.path,
          dirty: m.dirty,
          folder: m.folder ?? "",
        });
        return;
      case "terminal":
        ch.outside.push({
          do: "terminal",
          act: m.do,
          text: m.text ?? "",
          env: Object.fromEntries(
            (m.env ?? []).map((kv) => {
              const at = kv.indexOf("=");
              return [kv.slice(0, at), kv.slice(at + 1)];
            }),
          ),
        });
        return;
      case "borders":
        ch.outside.push({ do: "borders", shares: m.borders });
        return;
      case "copied":
        ch.outside.push({ do: "copied" });
        return;
      case "showSide":
        ch.outside.push({ do: "showSide" });
        return;
      case "fieldText":
      case "fieldComplete":
      case "fieldPicked":
      case "fieldEscaped":
        // ここには来ない（field_link.ts が先に受ける）
        return;
      case "asking":
        return; // 届いたことだけに意味がある（close_ask.ts）
      case "image":
        this.images.set(m.blob, m.data && `data:image/png;base64,${m.data}`);
        ch.images.add(m.blob);
        return;
      default:
        // 新しい shj が足した種類は読み飛ばす
        m satisfies never;
    }
  }

  /** 画面から消えた文章と木を忘れる（shj も忘れていて、また出すときは全部を送る）。 */
  private forget(): void {
    const keys = new Set([...keysOf(this.side), ...keysOf(this.main)]);
    for (const held of [this.texts, this.trees])
      for (const key of held.keys()) if (!keys.has(key)) held.delete(key);
  }

  private lines(m: LinesMsg, ch: Changes): void {
    const was = this.texts.get(m.key);
    const parts = (m.parts ?? []).map((p) => ({
      ...p,
      fresh: p.lines?.map((line): Row => ({ line, no: line.no })),
    }));
    const held = applyParts<Row, (typeof parts)[number]>(
      was ?? { from: 0, rows: [] },
      m.from,
      parts,
      (row, p) =>
        p.shift && row.no >= 0 ? { line: row.line, no: row.no + p.shift } : row,
    );
    if (!held) {
      ch.lost = true;
      return;
    }
    const { id, total, wide } = m;
    this.texts.set(m.key, { ...held, id, total, wide });
    const other = was?.id !== id;
    ch.texts.set(m.key, other || ch.texts.get(m.key) === true);
  }

  private setNodes(m: NodesMsg, ch: Changes): void {
    const held = applyParts(
      this.trees.get(m.key) ?? NO_NODES,
      0,
      (m.parts ?? []).map((p) => ({ ...p, fresh: p.nodes })),
    );
    if (!held) {
      ch.lost = true;
      return;
    }
    this.trees.set(m.key, held);
    ch.trees.add(m.key);
  }
}

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;
  const hello = { t: "hello", v: 1 };
  const text = (key: string): View => ({ kind: "text", key, id: key });
  const main = (view: View) => ({ t: "main", view });
  const row = (no: number) => ({ no, w: 1, t: [{ s: "x" }] });
  /** 文章 k の行。id は、どの文章か */
  const lines = (id: string, ...parts: unknown[]) => ({
    t: "lines",
    key: "k",
    id,
    total: 9,
    wide: 3,
    from: 0,
    parts,
  });
  /** つながって、ms を当てたもの。 */
  const store = (...ms: unknown[]) => {
    const s = new EditorStore();
    return { s, ch: s.apply([hello, ...ms]) };
  };

  describe("EditorStore", () => {
    it("形は、変わったものだけを知らせる。空の slice は空の並びにし、知らない種類は読み飛ばす", () => {
      const { ch } = store(
        { t: "head", bars: null },
        main(text("k")),
        { t: "popups", popups: null },
        { t: "いつか足す種類" },
      );
      expect(ch.shapes).toStrictEqual({
        head: [],
        main: text("k"),
        popups: [],
      });
      expect(ch.fresh).toBe(true);
    });

    it("違う版の shj のメッセージは当てない", () => {
      const s = new EditorStore();
      const ch = s.apply([
        { t: "hello", v: 2 },
        { t: "head", bars: null },
      ]);
      expect(s.ready).toBe(false);
      expect(ch.shapes).toStrictEqual({});
    });

    it("使い回した行は、番号がずれても中身は同じもの。別の文章に替わったら知らせる", () => {
      const { s } = store(lines("a", { lines: [row(0), row(-1), row(1)] }));
      const was = s.text("k")!.rows;
      const ch = s.apply([
        lines("a", { lines: [row(0)] }, { row: 0, n: 3, shift: 1 }),
      ]);
      const now = s.text("k")!.rows;
      expect(now.map((r) => r.no)).toStrictEqual([0, 1, -1, 2]);
      expect(now[1]!.line).toBe(was[0]!.line);
      expect(now[2]).toBe(was[1]);
      expect([...ch.texts]).toStrictEqual([["k", false]]);
      expect([
        ...s.apply([lines("b", { lines: [row(0)] })]).texts,
      ]).toStrictEqual([["k", true]]);
    });

    it("画面から消えた文章は忘れ、残った文章は持ったまま。もう一度始まったら、全部忘れる。忘れた行を使い回せと言われたら lost", () => {
      const { s } = store(
        main(text("k")),
        lines("a", { lines: [row(0), row(1)] }),
      );
      const kept = lines("a", { row: 0, n: 2 });
      s.apply([
        main({
          kind: "split",
          border: "panes",
          first: text("k"),
          second: text("n"),
          active: 0,
        } as View),
      ]);
      expect(s.apply([kept]).lost).toBe(false);
      for (const forget of [main(text("n")), hello]) {
        s.apply([main(text("k")), lines("a", { lines: [row(0), row(1)] })]);
        s.apply([forget]);
        expect(s.text("k")).toBeUndefined();
        expect(s.apply([kept]).lost).toBe(true);
      }
    });

    it("木の項目も、使い回す", () => {
      const nodes = (...parts: unknown[]) => ({
        t: "nodes",
        key: "files",
        parts,
      });
      const node = (n: string) => ({ depth: 0, label: { s: n } });
      const { s } = store(
        nodes({ nodes: [node("a"), node("b")] }),
        nodes({ row: 1, n: 1 }, { nodes: [node("c")] }),
      );
      expect(s.nodes("files").map((n) => n.label.s)).toStrictEqual(["b", "c"]);
    });

    it("外への頼みは、届いた順に渡す", () => {
      const { s, ch } = store(
        { t: "copy", text: "a" },
        { t: "terminal", do: "toggle", env: ["SOCKET=/a=b"] },
        { t: "title", path: "x.go", dirty: true, folder: "work" },
        { t: "title", path: "", dirty: false },
        { t: "scroll", key: "k", top: 3, left: 0, n: 7 },
        { t: "readClipboard", n: 2 },
        { t: "copied" },
        { t: "borders", borders: { side: 0.3, tree: 0 } },
        { t: "image", blob: "b", data: "AA" },
      );
      expect(ch.outside).toStrictEqual([
        { do: "copy", text: "a" },
        { do: "terminal", act: "toggle", text: "", env: { SOCKET: "/a=b" } },
        { do: "title", path: "x.go", dirty: true, folder: "work" },
        { do: "title", path: "", dirty: false, folder: "" },
        { do: "readClipboard", n: 2 },
        { do: "copied" },
        { do: "borders", shares: { side: 0.3, tree: 0 } },
      ]);
      expect([...ch.scrolls]).toStrictEqual([["k", { top: 3, left: 0, n: 7 }]]);
      expect([...ch.images]).toStrictEqual(["b"]);
      expect(s.image("b")).toBe("data:image/png;base64,AA");
    });
  });
}

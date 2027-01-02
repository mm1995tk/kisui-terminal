// shj から届いたメッセージを当てて、画面に出すものを持つ。画面（../views/）は、apply が返す「変わったもの」だけを
// 描き直す。DOM にも Solid にも触らない。

import { applyParts, type Held } from "./held.ts";
import { never } from "./never.ts";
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
  type TextView,
  type TreeNode,
  type View,
} from "../../schema/wire.ts";
import type { Edit } from "../../schema/wire.ts";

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
        // ここには来ない（fieldLink.ts が先に受ける）
        return;
      case "asking":
        return; // 届いたことだけに意味がある（closeAsk.ts）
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

/** v の中の、文章と木の key。 */
function keysOf(v: View | null): string[] {
  switch (v?.kind) {
    case "text":
    case "tree":
      return v.key === undefined ? [] : [v.key];
    case "split":
      return [...keysOf(v.first), ...keysOf(v.second)];
    case "list":
    case undefined:
      return [];
    default:
      return never(v);
  }
}

/** v の中の、最初の木の key。 */
export function firstTree(v: View | null): string | undefined {
  if (v?.kind === "split") return firstTree(v.first) ?? firstTree(v.second);
  return v?.kind === "tree" ? v.key : undefined;
}

/** 今いる区画（panes で分けていれば active の側）の形。 */
export function activePane(main: View | null): View | null {
  if (main?.kind !== "split" || main.border !== "panes") return main;
  return main.active === 1 ? main.second : main.first;
}

/** v の中の、今いる文章。差分では、左右のうちカーソルのある側。 */
export function activeText(v: View | null): TextView | undefined {
  if (v?.kind !== "split") return v?.kind === "text" ? v : undefined;
  const [here, other] =
    v.active === 1 ? [v.second, v.first] : [v.first, v.second];
  return activeText(here) ?? activeText(other);
}

/** v の中の、キーを受けている文章（カーソルを描くもの）。 */
export function focusedText(v: View | null): TextView | undefined {
  if (!v) return undefined;
  switch (v.kind) {
    case "text":
      return v.edit?.focused ? v : undefined;
    case "split":
      return focusedText(v.first) ?? focusedText(v.second);
    case "tree":
    case "list":
      return undefined;
    default:
      return never(v);
  }
}

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;

  const edit: Edit = {
    row: 0,
    no: 0,
    lit: true,
    focused: true,
    numbers: 9,
    color: "mode.normal",
    cursors: [{ row: 0, col: 0, w: 1 }],
  };
  const text = (key: string, e?: Edit): View => ({
    kind: "text",
    key,
    id: key,
    edit: e,
  });
  const hello = { t: "hello", v: 1 };
  const lines = (id: string, parts: unknown[], from = 0) => ({
    t: "lines",
    key: "k",
    id,
    total: 9,
    wide: 3,
    from,
    parts,
  });
  const row = (no: number) => ({ no, w: 1, t: [{ s: "x" }] });

  describe("EditorStore", () => {
    it("形は、変わったものだけを知らせる。空の slice は空の並びにする", () => {
      const s = new EditorStore();
      const ch = s.apply([
        hello,
        { t: "head", bars: null },
        { t: "main", view: text("k") },
        { t: "popups", popups: null },
        { t: "いつか足す種類" },
      ]);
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
      const s = new EditorStore();
      s.apply([hello, lines("a", [{ lines: [row(0), row(-1), row(1)] }])]);
      const was = s.text("k")!.rows;
      const ch = s.apply([
        lines("a", [{ lines: [row(0)] }, { row: 0, n: 3, shift: 1 }]),
      ]);
      const now = s.text("k")!.rows;
      expect(now.map((r) => r.no)).toStrictEqual([0, 1, -1, 2]);
      expect(now[1]!.line).toBe(was[0]!.line);
      expect(now[2]).toBe(was[1]);
      expect([...ch.texts]).toStrictEqual([["k", false]]);
      expect([
        ...s.apply([lines("b", [{ lines: [row(0)] }])]).texts,
      ]).toStrictEqual([["k", true]]);
    });

    it("持っていない行を使い回すと言われたら、lost。もう一度始まったら、前の行は捨てる", () => {
      const s = new EditorStore();
      s.apply([hello, lines("a", [{ lines: [row(0)] }])]);
      expect(s.apply([lines("a", [{ row: 5, n: 1 }])]).lost).toBe(true);
      s.apply([hello]);
      expect(s.text("k")).toBeUndefined();
    });

    it("外への頼みは、届いた順に渡す", () => {
      const s = new EditorStore();
      const { outside, scrolls, images } = s.apply([
        hello,
        { t: "copy", text: "a" },
        { t: "terminal", do: "toggle", env: ["SOCKET=/a=b"] },
        { t: "title", path: "x.go", dirty: true, folder: "work" },
        { t: "title", path: "", dirty: false },
        { t: "scroll", key: "k", top: 3, left: 0, n: 7 },
        { t: "readClipboard", n: 2 },
        { t: "copied" },
        { t: "borders", borders: { side: 0.3, tree: 0 } },
        { t: "image", blob: "b", data: "AA" },
      ]);
      expect(outside).toStrictEqual([
        { do: "copy", text: "a" },
        {
          do: "terminal",
          act: "toggle",
          text: "",
          env: { SOCKET: "/a=b" },
        },
        { do: "title", path: "x.go", dirty: true, folder: "work" },
        { do: "title", path: "", dirty: false, folder: "" },
        { do: "readClipboard", n: 2 },
        { do: "copied" },
        { do: "borders", shares: { side: 0.3, tree: 0 } },
      ]);
      expect([...scrolls]).toStrictEqual([["k", { top: 3, left: 0, n: 7 }]]);
      expect([...images]).toStrictEqual(["b"]);
      expect(s.image("b")).toBe("data:image/png;base64,AA");
    });

    it("画面から消えた文章は忘れる。残った文章は、持ったまま", () => {
      const s = new EditorStore();
      const main = (view: View) => ({ t: "main", view });
      s.apply([
        hello,
        main(text("k")),
        lines("a", [{ lines: [row(0), row(1)] }]),
      ]);
      s.apply([
        main({
          kind: "split",
          border: "panes",
          first: text("k"),
          second: text("n"),
          active: 0,
        } as View),
      ]);
      expect(s.text("k")?.rows.length).toBe(2);
      s.apply([main(text("n"))]);
      expect(s.text("k")).toBeUndefined();
      // 忘れた行を使い回す頼みは当てられないので、もう一度もらう
      expect(s.apply([lines("a", [{ row: 0, n: 2 }])]).lost).toBe(true);
    });

    it("木の項目も、使い回す", () => {
      const s = new EditorStore();
      const node = (n: string) => ({ depth: 0, label: { s: n } });
      s.apply([
        hello,
        {
          t: "nodes",
          key: "files",
          parts: [{ nodes: [node("a"), node("b")] }],
        },
        {
          t: "nodes",
          key: "files",
          parts: [{ row: 1, n: 1 }, { nodes: [node("c")] }],
        },
      ]);
      expect(s.nodes("files").map((n) => n.label.s)).toStrictEqual(["b", "c"]);
    });
  });

  it("今いる区画と、カーソルのある文章を引く", () => {
    const diff: View = {
      kind: "split",
      border: "diff",
      first: text("old", { ...edit, focused: false }),
      second: text("new", edit),
      active: 1,
    };
    const main: View = {
      kind: "split",
      border: "panes",
      first: text("a", { ...edit, focused: false }),
      second: diff,
      active: 1,
    };
    expect(activePane(main)).toBe(diff);
    expect(activePane(diff)).toBe(diff);
    expect(focusedText(main)?.key).toBe("new");
    expect(focusedText(text("p"))).toBeUndefined();
  });

  it("今いる文章を引く。差分では、カーソルのある側", () => {
    const text = (key: string): View => ({ kind: "text", key, id: key });
    const split = (border: "diff" | "panes", active: number, ...v: View[]) =>
      ({ kind: "split", border, first: v[0]!, second: v[1]!, active }) as View;
    const diff = (active: number) =>
      split("diff", active, text("0.base"), text("0.text"));
    expect(activeText(diff(0))?.key).toBe("0.base");
    expect(activeText(diff(1))?.key).toBe("0.text");
    expect(activeText(split("panes", 1, diff(0), text("1.text")))?.key).toBe(
      "1.text",
    );
    expect(activeText(split("panes", 0, diff(0), text("1.text")))?.key).toBe(
      "0.base",
    );
    expect(activeText(text("k"))?.key).toBe("k");
    expect(activeText(null)).toBeUndefined();
  });
}

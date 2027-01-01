// エディタの画面の見本（stories と、スクロールの計測）で使う、shj の代わり。決まった画面を出し、行は頼まれた分だけを、少し遅れて返す。
// カーソルを動かす・字を足すなどの、画面の動きを見るのに要る分だけを持つ。

import type { AppPort } from "#desktop/features/apps/port.ts";
import { spansWidth, widthOf } from "../features/cells.ts";
import type {
  FromEditor,
  Hint,
  Line,
  LinePart,
  Popup,
  Span,
  Status,
  TextView,
  ToEditor,
  TreeNode,
  View,
} from "../../schema/wire.ts";

/** GitHub Dark の色（internal/core/internal/color/theme の GithubDark）。 */
export const COLORS: Readonly<Record<string, string>> = {
  "syntax.text": "#c9d1d9",
  "syntax.comment": "#8b949e",
  "syntax.keyword": "#ff7b72",
  "syntax.namespace": "#ff7b72",
  "syntax.type": "#ffa657",
  "syntax.name": "#c9d1d9",
  "syntax.function": "#d2a8ff",
  "syntax.const": "#79c0ff",
  "syntax.string": "#a5d6ff",
  "syntax.number": "#79c0ff",
  "diag.error": "#f85149",
  "diag.warn": "#d29922",
  "diag.info": "#58a6ff",
  "diag.hint": "#58a6ff",
  "editor.bg": "#0d1117",
  "editor.fg": "#c9d1d9",
  lineno: "#6e7681",
  "lineno.current": "#c9d1d9",
  curline: "#161b22",
  selection: "#264466",
  match: "#5a4a10",
  "match.now": "#9e6a03",
  "indent.guide": "#30363d",
  "indent.guide.cur": "#6e7681",
  cursor: "#58a6ff",
  "cursor.fg": "#0d1117",
  border: "#30363d",
  accent: "#1f6feb",
  dirty: "#e3b341",
  error: "#ff7b72",
  strong: "#f0f6fc",
  dim: "#6e7681",
  heading: "#79c0ff",
  "side.bg": "#010409",
  "side.fg": "#c9d1d9",
  "side.title": "#8b949e",
  "tab.bg": "#010409",
  "tab.inactive": "#161b22",
  "tab.inactive.fg": "#8b949e",
  "palette.bg": "#161b22",
  "palette.hi": "#58a6ff",
  "list.selected": "#1f3a5f",
  "list.selected.unfocused": "#21262d",
  "list.selected.sub": "#b1bac4",
  "status.fg": "#ffffff",
  "status.error.bg": "#da3633",
  "mode.normal": "#58a6ff",
  "mode.insert": "#3fb950",
  "mode.select": "#e3b341",
  "git.added": "#3fb950",
  "git.deleted": "#f85149",
  "git.renamed": "#d2a8ff",
  "hover.code.bg": "#010409",
  "hover.inline": "#a5d6ff",
  "hover.head": "#79c0ff",
  "md.h1": "#4fc1ff",
  "md.h2": "#569cd6",
  "md.code": "#ce9178",
  "md.code.bg": "#2d2d2d",
  "md.link": "#4fc1ff",
  "md.list.mark": "#9cdcfe",
  "diff.add.bg": "#1a3b2a",
  "diff.del.bg": "#2d1214",
  "diff.add.sign": "#3fb950",
  "diff.del.sign": "#f85149",
  "diff.mod.sign": "#58a6ff",
  "diff.add.word.bg": "#287140",
  "diff.del.word.bg": "#6e2027",
  "diff.hunk.fg": "#79c0ff",
  "diff.hunk.bg": "#121d2f",
  "diff.bar.view": "#30363d",
  point: "#d29922",
  "point.bg": "#3f3210",
  mark: "#bc8cff",
  "mark.bg": "#271d3d",
};

const TOKENS: readonly [RegExp, string][] = [
  [/^\/\/.*/, "syntax.comment"],
  [/^"[^"]*"?/, "syntax.string"],
  [
    /^(?:func|return|if|for|range|package|import|type|struct|var|const|switch|case|else|nil)\b/,
    "syntax.keyword",
  ],
  [/^(?:int|string|error|bool|[A-Z]\w*)\b/, "syntax.type"],
  [/^\w+(?=\()/, "syntax.function"],
  [/^\d+\b/, "syntax.number"],
  [/^(?:\w+|\s+|.)/u, ""],
];

/** 1 行の文字に、Go らしい色を付ける。 */
export function code(text: string, no = -1, more: Partial<Line> = {}): Line {
  const t: Span[] = [];
  for (let rest = text; rest;) {
    for (const [re, fg] of TOKENS) {
      const m = re.exec(rest)?.[0];
      if (!m) continue;
      const last = t.at(-1);
      if (last && (last.fg ?? "") === fg) last.s += m;
      else t.push(fg ? { s: m, fg } : { s: m });
      rest = rest.slice(m.length);
      break;
    }
  }
  const indent = /^ */.exec(text)![0].length;
  const g = Array.from({ length: Math.ceil(indent / 4) }, (_, i) => i * 4);
  return { no, w: widthOf(text), t, ...(g.length ? { g } : {}), ...more };
}

/** 読むだけの文章の行。 */
export const plain = (no: number, ...t: Span[]): Line => ({
  no,
  w: spansWidth(t),
  t,
});

const BLOCK = [
  "// load reads the settings of the workspace. 設定を読み、無ければ既定の値を返す。",
  "func load(path string, retries int) (Config, error) {",
  "    for i := range retries {",
  '        data, err := os.ReadFile(path + "/config.toml")',
  "        if err != nil {",
  '            log("読めない設定ファイル", err, i)',
  "            continue",
  "        }",
  "        return parse(data, Options{Strict: true, Limit: 4096})",
  "    }",
  '    return Config{}, fmt.Errorf("gave up after %d tries ✅", retries)',
  "}",
  "",
];

/** n 行の、Go らしいファイル。 */
export const goFile = (n: number): string[] =>
  Array.from({ length: n }, (_, i) => BLOCK[i % BLOCK.length]!);

/** 文章 1 つの中身。 */
export interface FakeText {
  id: string;
  lines: Line[];
}

/** 見本の画面。 */
export interface Scene {
  main: View;
  side?: View;
  head?: FromEditor & { t: "head" };
  texts: Record<string, FakeText>;
  nodes?: Record<string, TreeNode[]>;
  popups?: Popup[];
  images?: Record<string, string>;
  /** 開いているフォルダの名前 */
  folder?: string;
  /** 差分モードの、下の行のキー */
  keys?: Hint[];
  /** 状態行の、いつもと違う所。null なら、分けたものを送らない古い shj のように、帯だけを送る */
  status?: Partial<Status> | null;
}

const STATUS: Status = {
  mode: "NORMAL",
  color: "mode.normal",
  branch: "main",
  errors: 1,
  facts: ["12:18", "Tab", "go", "0.9.0"],
};

const HELD_AT_FIRST = 120;

/**
 * scene を出す shj の代わり。返事は delay ms 遅れる。key "main" の文章だけは、キー（矢印・Ctrl+D・字）でカーソルと中身が動く。
 * log に、届いたメッセージを足す。
 */
export function fakeEditor(
  scene: Scene,
  o: { delay?: number; log?: (m: ToEditor) => void } = {},
): AppPort {
  let up: ((ms: readonly FromEditor[]) => void) | undefined;
  const held = new Map<string, { from: number; rows: Line[] }>();
  const doc = scene.texts["main"];
  let size = { rows: 40 };
  let top = 0;
  const cur = { row: 0, col: 0 };
  /** 番号だけがずれた行の、元の行 */
  const origin = new WeakMap<Line, Line>();
  const root = (l: Line) => origin.get(l) ?? l;

  const later = (f: () => void) => {
    const to = up;
    setTimeout(() => to === up && f(), o.delay ?? 0);
  };
  const say = (...ms: FromEditor[]) => later(() => up?.(ms));

  /** 文章 key の行 [from, to) を持たせる。前に持たせた行は使い回す。 */
  const lines = (key: string, from: number, to: number): FromEditor => {
    const { id, lines: all } = scene.texts[key]!;
    const was = held.get(key);
    const rows = all.slice(from, to);
    const at = new Map(
      was?.rows.map((l, i) => [root(l), { row: was.from + i, no: l.no }]),
    );
    const parts: LinePart[] = [];
    for (const l of rows) {
      const old = at.get(root(l));
      const last = parts.at(-1);
      const shift = l.no - (old?.no ?? 0);
      if (!old) {
        if (last?.lines) (last.lines as Line[]).push(l);
        else parts.push({ lines: [l] });
      } else if (
        last?.n &&
        last.row! + last.n === old.row &&
        last.shift === shift
      )
        last.n++;
      else parts.push({ row: old.row, n: 1, shift });
    }
    held.set(key, { from, rows });
    const wide = Math.max(0, ...all.slice(0, 2000).map((l) => l.w));
    return { t: "lines", key, id, total: all.length, wide, from, parts };
  };

  /** 本文の形に、今のカーソルを入れる。 */
  const mainView = (): View => {
    const put = (v: View): View => {
      if (v.kind === "split")
        return { ...v, first: put(v.first), second: put(v.second) };
      if (v.kind !== "text" || v.key !== "main" || !v.edit || moved === 0)
        return v;
      const cursors = [{ ...cur, w: 1 }];
      const edit = { ...v.edit, ...cur, no: cur.row, cursors, selected: [] };
      return { ...v, edit };
    };
    return put(scene.main);
  };
  let moved = 0;

  const all = () => {
    held.clear();
    say(
      { t: "hello", v: 1 },
      { t: "colors", colors: COLORS },
      {
        t: "title",
        path: "core/config.go",
        dirty: false,
        folder: scene.folder ?? "",
      },
      scene.head ?? { t: "head", bars: null },
      {
        t: "foot",
        bars: [
          {
            left: [
              { s: " NORMAL ", fg: "cursor.fg", bg: "mode.normal", b: true },
              { s: "  core/config.go", fg: "strong" },
            ],
            right: [{ s: "12:18  Go  UTF-8 ", fg: "side.title" }],
            bg: "palette.bg",
            shrink: 1,
          },
        ],
        ...(scene.status !== null && {
          keys: scene.keys,
          status: { ...STATUS, ...scene.status },
        }),
      },
      { t: "side", view: scene.side ?? null },
      { t: "main", view: mainView() },
      { t: "popups", popups: scene.popups ?? null },
      ...Object.entries(scene.nodes ?? {}).map(([key, nodes]): FromEditor => ({
        t: "nodes",
        key,
        parts: [{ nodes }],
      })),
      ...Object.keys(scene.texts).map((key) =>
        lines(key, 0, Math.min(HELD_AT_FIRST, scene.texts[key]!.lines.length)),
      ),
    );
  };

  /** カーソルを動かし、見えるところまでスクロールを頼む。 */
  const go = (row: number, col: number, by = 0) => {
    if (!doc) return;
    moved++;
    cur.row = Math.max(0, Math.min(row, doc.lines.length - 1));
    cur.col = Math.max(0, Math.min(col, doc.lines[cur.row]!.w));
    const was = top;
    top = Math.max(0, Math.min(top + by, doc.lines.length - size.rows));
    if (cur.row < top + 3) top = Math.max(0, cur.row - 3);
    if (cur.row > top + size.rows - 4) top = cur.row - size.rows + 4;
    const ms: FromEditor[] = [{ t: "main", view: mainView() }];
    if (top !== was) ms.push({ t: "scroll", key: "main", top, left: 0 });
    say(...ms);
  };

  /** カーソルの所に s を入れる。"\n" は行を分ける。 */
  const insert = (s: string) => {
    const h = held.get("main");
    if (!doc || !h) return;
    const text = (doc.lines[cur.row]!.t ?? []).map((x) => x.s).join("");
    const parts = (text.slice(0, cur.col) + s + text.slice(cur.col)).split(
      "\n",
    );
    doc.lines = [
      ...doc.lines.slice(0, cur.row),
      ...parts.map((p, i) => code(p, cur.row + i)),
      ...(parts.length > 1
        ? doc.lines.slice(cur.row + 1).map((l) => {
            const moved = { ...l, no: l.no + parts.length - 1 };
            origin.set(moved, root(l));
            return moved;
          })
        : doc.lines.slice(cur.row + 1)),
    ];
    const to = h.from + h.rows.length + parts.length - 1;
    say(lines("main", h.from, Math.min(to, doc.lines.length)));
    go(cur.row + parts.length - 1, parts.length > 1 ? 0 : cur.col + widthOf(s));
  };

  const key = (code: string, text: string, ctrl: boolean) => {
    const half = Math.floor(size.rows / 2);
    if (code === "down") return go(cur.row + 1, cur.col);
    if (code === "up") return go(cur.row - 1, cur.col);
    if (code === "left") return go(cur.row, cur.col - 1);
    if (code === "right") return go(cur.row, cur.col + 1);
    if (code === "end" && ctrl) return go(1e9, 0);
    if (code === "home" && ctrl) return go(0, 0);
    if (ctrl && code === "d") return go(cur.row + half, cur.col, half);
    if (ctrl && code === "u") return go(cur.row - half, cur.col, -half);
    if (code === "enter") return insert("\n");
    if (text) insert(text);
  };

  /** 閉じたフォルダの中身 */
  const folded = new WeakMap<TreeNode, TreeNode[]>();
  /** 木 key の項目を選ぶ。フォルダなら、開くか閉じる。 */
  const pressNode = (key: string, row: number) => {
    const all = scene.nodes?.[key];
    const old = all?.[row];
    if (!all || !old) return;
    const node: TreeNode = { ...old, selected: true };
    const next = all.map((n) => (n.selected ? { ...n, selected: false } : n));
    let end = row + 1;
    while (end < all.length && all[end]!.depth > old.depth) end++;
    if (old.fold === "open") {
      node.fold = "closed";
      folded.set(node, next.slice(row + 1, end));
      next.splice(row, end - row, node);
    } else {
      const inside = folded.get(old) ?? [];
      if (old.fold === "closed" && inside.length > 0) node.fold = "open";
      else if (old.fold) folded.set(node, inside);
      next.splice(row, 1, node, ...(node.fold === "open" ? inside : []));
    }
    scene.nodes = { ...scene.nodes, [key]: next };
    say({ t: "nodes", key, parts: [{ nodes: next }] });
  };

  const receive = (m: ToEditor) => {
    o.log?.(m);
    switch (m.t) {
      case "attach":
        return all();
      case "size":
        size = m.main;
        return;
      case "hold":
        // 行をそろえるのは、本物では別のプロセス。計測に入らないよう、受け取った回とは分ける
        return later(() => {
          const got = lines(m.key, m.from, m.to);
          setTimeout(() => up?.([got]), 0);
        });
      case "view":
        if (m.key === "main") top = m.top;
        return;
      case "key":
        return key(m.press.code, m.press.text, m.press.mods.includes("ctrl"));
      case "text":
      case "paste":
        return insert(m.text);
      case "press":
        if (m.key === "main") go(m.row, m.col);
        return;
      case "node":
        return pressNode(m.key, m.row);
      case "blob":
        return say({
          t: "image",
          blob: m.blob,
          data: scene.images?.[m.blob] ?? "",
        });
      default:
        // 見本では、ほかの操作は記録するだけ
        return;
    }
  };

  return {
    start(h) {
      up = h.onMessages;
      queueMicrotask(() => h.onUp());
      return () => {
        up = undefined;
      };
    },
    send(ms) {
      for (const m of ms as readonly ToEditor[]) receive(m);
    },
  };
}

/** 本文の形。 */
export function editView(o: Partial<TextView> & { key: string }): TextView {
  return {
    kind: "text",
    id: o.key,
    bar: {},
    ...o,
    edit: {
      row: 11,
      no: 11,
      lit: true,
      focused: true,
      numbers: 10_000,
      color: "mode.normal",
      cursors: [{ row: 11, col: 0, w: 1 }],
      ...o.edit,
    },
  };
}

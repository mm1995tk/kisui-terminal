// エディタの画面の見本（EditorView.stories.tsx）。

import type {
  Bar,
  Line,
  ListItem,
  PlaceName,
  Popup,
  Span,
  SplitView,
  TreeNode,
  View,
} from "../features/wire.ts";
import { widthOf } from "../features/cells.ts";
import { code, editView, goFile, plain, type Scene } from "./fakeEditor.ts";

/** ファイル名の前の、コピーの印（core の GlyphCopy と同じ字）。 */
const COPY: Span = { s: " \u{F0137}", fg: "dim", do: "copypath" };

const title = (name: string, active = true): Bar => ({
  left: [
    COPY,
    active
      ? { s: ` ${name}  `, fg: "strong", bg: "editor.bg", do: "copypath" }
      : {
          s: ` ${name}  `,
          fg: "tab.inactive.fg",
          bg: "tab.inactive",
          do: "copypath",
        },
  ],
  bg: "tab.bg",
  shrink: 1,
});

/** goFile の行を、番号付きの行にする。 */
export const numbered = (n: number): Line[] =>
  goFile(n).map((s, i) => code(s, i));

const FILES: [number, string, "" | "open" | "closed", Partial<TreeNode>?][] = [
  [0, "apps", "open"],
  [1, "editor", "open"],
  [2, "core", "closed"],
  [2, "ui", "open"],
  [
    3,
    "wire.go",
    "",
    { right: [{ s: " M", fg: "dirty" }], label: { s: "wire.go", fg: "dirty" } },
  ],
  [
    3,
    "日本語の名前の長いファイル.md",
    "",
    { right: [{ s: " U", fg: "git.added" }] },
  ],
  [0, "docs", "closed"],
  [0, "config.go", "", { selected: true, current: true }],
  [0, "go.mod", ""],
];
const fileNodes: TreeNode[] = FILES.map(([depth, name, fold, more]) => ({
  depth,
  fold,
  icon: fold
    ? { s: fold === "open" ? "\ue5fe " : "\ue5ff ", fg: "#519aba" }
    : { s: "\ue627 ", fg: "#519aba" },
  label: { s: name },
  ...more,
}));
const changeNodes: TreeNode[] = [
  {
    depth: 0,
    fold: "open",
    label: { s: "apps/editor", fg: "list.selected.sub" },
  },
  ...["wire.go", "session_with_a_very_long_name_of_a_file.go"].map(
    (s, i): TreeNode => ({
      depth: 1,
      mark: i === 0 ? { s: "✓", fg: "diff.add.sign" } : undefined,
      icon: { s: "M ", fg: "dirty" },
      label: { s },
      right: [
        { s: ` +${i * 40 + 12}`, fg: "diff.add.sign" },
        { s: " -3 ", fg: "diff.del.sign" },
      ],
      selected: i === 0,
    }),
  ),
];
const files = (focused = false): View => ({
  kind: "tree",
  key: "files",
  head: {
    left: [{ s: " EXPLORER: KISUI-TERMINAL", fg: "side.title", b: true }],
    bg: "side.bg",
    shrink: 0,
  },
  focused,
  guides: true,
  glyphs: true,
});
const changes: View = {
  kind: "tree",
  key: "changes",
  head: {
    left: [{ s: " CHANGES (2)", fg: "side.title", b: true }],
    right: [{ s: "main ", fg: "accent", b: true }],
    bg: "side.bg",
    shrink: 0,
  },
  focused: false,
  give: "cut",
};
const nodes = { files: fileNodes, changes: changeNodes };

/** 本文：色・全角・インデントの線・診断・選択・複数のカーソル・印・検索に合った所。 */
export function editing(n = 400): Scene {
  const lines = numbered(n);
  const at = (i: number, more: Partial<Line>) => {
    lines[i] = { ...lines[i]!, ...more };
  };
  at(3, {
    sign: { s: "●", fg: "diag.error" },
    ul: [{ from: 21, to: 32, c: "diag.error" }],
    after: { s: "   ● undefined: os (missing import)", fg: "diag.error" },
  });
  at(5, { m: [{ from: 17, to: 37, c: "match" }] });
  at(14, { sign: { s: "◆", fg: "mark" } });
  lines.splice(15, 0, {
    no: 14,
    w: 0,
    note: "ここの再試行の回数を、設定から読むようにする",
  });
  at(17, { bg: "point.bg", sign: { s: "▌", fg: "point" } });
  for (const i of [2, 3, 4, 5]) at(i, { gb: [4] });
  return {
    side: files(),
    nodes,
    main: editView({
      key: "main",
      head: title("core/config.go ●"),
      edit: {
        row: 9,
        no: 9,
        lit: true,
        focused: true,
        numbers: n,
        color: "mode.select",
        cursors: [
          { row: 9, col: 5, w: 1 },
          { row: 0, col: 48, w: 2 },
          { row: 12, col: 0, w: 1 },
        ],
        selected: [
          { from: { row: 7, col: 8 }, to: { row: 9, col: 5 } },
          { from: { row: 0, col: 44 }, to: { row: 0, col: 50 } },
        ],
      },
    }),
    texts: { main: { id: "config.go", lines } },
  };
}

/** 10,000 行のファイル。スクロールのなめらかさを測る。 */
export function long(n = 10_000): Scene {
  return {
    side: files(),
    nodes,
    main: editView({ key: "main", head: title("core/config.go") }),
    texts: { main: { id: "config.go", lines: numbered(n) } },
  };
}

/** 区画を 2 つに分けたもの。相対の行番号。 */
export function panes(): Scene {
  const other = editView({ key: "other", head: title("ui/wire.go", false) });
  return {
    main: {
      kind: "split",
      border: "panes",
      first: editView({
        key: "main",
        head: title("core/config.go"),
        edit: { ...other.edit!, relative: true, numbers: 400 },
      }),
      second: {
        ...other,
        edit: { ...other.edit!, focused: false, numbers: 60 },
      },
      active: 0,
    },
    texts: {
      main: { id: "a", lines: lit(numbered(400), "retries", 3) },
      other: { id: "b", lines: numbered(60) },
    },
    popups: [find],
  };
}

const HEAD: Bar = {
  left: [
    { s: " " },
    { s: " PR #755 ", fg: "cursor.fg", bg: "git.renamed", b: true },
    { s: " App を Pane に入れる共通の形", fg: "strong", b: true },
    { s: "  main ← worktree", fg: "dim" },
  ],
  right: [
    { s: "Space g q:", fg: "dim" },
    { s: "close", fg: "strong", b: true },
    { s: " " },
  ],
  bg: "tab.bg",
  shrink: 2,
  give: "hide",
};
const diffBar: Bar = {
  left: [
    COPY,
    { s: " core/config.go", fg: "strong", b: true, do: "copypath" },
    { s: "  +12", fg: "diff.add.sign" },
    { s: " -4", fg: "diff.del.sign" },
  ],
  right: [{ s: " [split ⇄ unified]", fg: "dim", do: "split" }],
  bg: "tab.bg",
  shrink: 1,
};

/** 差分の行。左右に分けたものと、1 つにまとめたもの。 */
function diffLines(n: number) {
  const old: Line[] = [];
  const now: Line[] = [];
  const unified: Line[] = [];
  const blank: Line = { no: -1, w: 0, bg: "side.bg" };
  numbered(n).forEach((l, i) => {
    if (i % 40 === 8) {
      const from = code("        return parse(data)", i, {
        bg: "diff.del.bg",
        m: [{ from: 21, to: 25, c: "diff.del.word.bg" }],
      });
      const to = {
        ...l,
        bg: "diff.add.bg",
        m: [{ from: 21, to: 63, c: "diff.add.word.bg" }],
      };
      old.push(from, blank);
      now.push(to, code("        // 増えた行", i, { bg: "diff.add.bg" }));
      unified.push({ ...from, sign: { s: "-", fg: "diff.del.sign" } }, to);
    } else {
      old.push(l);
      now.push(l);
      unified.push(l);
    }
  });
  return { old, now, unified };
}
const stripes = Array.from({ length: 10 }, (_, i) => ({
  from: i * 41 + 8,
  to: i * 41 + 10,
  kind: (["modified", "added", "deleted"] as const)[i % 3]!,
}));

export function diff(unified: boolean): Scene {
  const l = diffLines(400);
  const edit = editView({ key: "main" }).edit!;
  const side: View = {
    kind: "split",
    border: "tree",
    down: true,
    first: files(),
    second: changes,
    active: 1,
  };
  if (unified)
    return {
      side,
      nodes,
      head: { t: "head", bars: [HEAD] },
      main: editView({
        key: "main",
        head: diffBar,
        side: "unified",
        bar: { marks: stripes },
        edit: { ...edit, row: 9, no: 8, cursors: [{ row: 9, col: 21, w: 1 }] },
      }),
      texts: { main: { id: "u", lines: l.unified } },
    };
  return {
    side,
    nodes,
    head: { t: "head", bars: [HEAD] },
    main: {
      kind: "split",
      border: "diff",
      head: diffBar,
      first: editView({
        key: "old",
        side: "old",
        bar: undefined,
        edit: { ...edit, lit: false, focused: false },
      }),
      second: editView({ key: "main", side: "new", bar: { marks: stripes } }),
      active: 1,
    },
    texts: {
      old: { id: "old", lines: l.old },
      main: { id: "new", lines: l.now },
    },
  };
}

/** 見本の画像（160×90 の PNG）を作る。 */
function picture(): string {
  const c = document.createElement("canvas");
  [c.width, c.height] = [160, 90];
  const g = c.getContext("2d")!;
  const fill = g.createLinearGradient(0, 0, 160, 90);
  fill.addColorStop(0, "#1f6feb");
  fill.addColorStop(1, "#bc8cff");
  g.fillStyle = fill;
  g.fillRect(0, 0, 160, 90);
  return c.toDataURL("image/png").split(",")[1]!;
}

/** 本文と、Markdown のプレビュー（画像つき）。 */
export function preview(): Scene {
  const md: Line[] = [
    plain(0, { s: "kisui-terminal", fg: "md.h1", b: true }),
    plain(1),
    plain(
      2,
      { s: "ターミナルを中心にした作業場。" },
      { s: "太字", b: true },
      { s: "と" },
      { s: "斜体", i: true },
      { s: "と" },
      { s: "取り消し", x: true },
    ),
    plain(
      3,
      { s: "• ", fg: "md.list.mark" },
      { s: "docs を読む", fg: "md.link", u: true, url: "https://example.com/" },
    ),
    plain(
      4,
      { s: "• ", fg: "md.list.mark" },
      { s: " npm ci ", fg: "md.code", bg: "md.code.bg" },
    ),
    ...Array.from({ length: 9 }, (_, i) => plain(5 + i)),
    plain(14, { s: "使い方", fg: "md.h2", b: true }),
    ...Array.from({ length: 60 }, (_, i) =>
      plain(15 + i, { s: `段落 ${i + 1}` }),
    ),
  ];
  return {
    main: {
      kind: "split",
      border: "preview",
      head: title("README.ja.md"),
      first: editView({ key: "main" }),
      second: {
        kind: "text",
        key: "preview",
        id: "p",
        bar: {},
        images: [{ row: 6, rows: 7, col: 2, blob: "img", w: 160, h: 90 }],
      },
      active: 0,
    },
    texts: {
      main: { id: "README", lines: numbered(200) },
      preview: { id: "p", lines: md },
    },
    images: { img: picture() },
  };
}

// ---- ポップアップ ----

const label = (s: string, hit = ""): Span[] => {
  const at = hit ? s.indexOf(hit) : -1;
  if (at < 0) return [{ s }];
  return [
    { s: s.slice(0, at) },
    { s: hit, fg: "palette.hi", b: true },
    { s: s.slice(at + hit.length) },
  ];
};
const at = (row: number, col: number, above = false) =>
  ({ kind: "text", key: "main", row, rows: 1, col, above }) as const;
const place = (p: PlaceName) => ({ kind: "place", place: p }) as const;

const completion: Popup = {
  name: "completion",
  at: at(11, 4),
  body: [
    {
      kind: "list",
      active: 2,
      top: 0,
      total: 40,
      items: [
        "ReadAll",
        "ReadDir",
        "ReadFile",
        "Rename",
        "Remove",
        "RemoveAll",
        "Readlink",
        "Root",
      ].map((s, i): ListItem => ({
        label: [{ s }],
        detail: [{ s: "func(name string) error" }],
        kind: i % 3 ? "func" : "var",
      })),
    },
  ],
};

const hover: Popup = {
  name: "hover",
  at: at(8, 15),
  body: [
    {
      kind: "text",
      id: "",
      top: 0,
      total: 24,
      cols: 64,
      lines: [
        {
          ...plain(
            0,
            { s: "● ", fg: "accent", do: "hover:0" },
            { s: "Diagnostic", b: true },
            { s: "  " },
            { s: "Error", fg: "diag.error" },
          ),
          right: [{ s: "copy", do: "copy:0" }],
        },
        plain(1, { s: "undefined: parse" }),
        { no: 2, w: 0, rule: true },
        {
          ...plain(
            3,
            { s: "○ ", fg: "dim", do: "hover:1" },
            { s: "Documentation", fg: "dim" },
          ),
          right: [{ s: "copy", fg: "dim", do: "copy:1" }],
        },
        code("func parse(data string, o Options) (Config, error)", 4),
        plain(5),
        plain(
          6,
          { s: "parse は設定の文章を読む。" },
          { s: "Options", fg: "hover.inline", bg: "hover.code.bg" },
          { s: " を見よ。" },
        ),
        plain(7, {
          s: "https://example.com/",
          fg: "md.link",
          u: true,
          url: "https://example.com/",
        }),
      ],
    },
  ],
  hint: "next: tab  copy: y  scroll: ^D/^U  zoom: z",
};

const signature: Popup = {
  name: "signature",
  at: at(8, 21, true),
  body: [
    {
      kind: "text",
      id: "",
      total: 1,
      lines: [
        plain(
          0,
          { s: "parse(data string, " },
          { s: "o Options", fg: "palette.hi", b: true },
          { s: ") (Config, error)" },
        ),
      ],
    },
  ],
};

const palette: Popup = {
  name: "palette",
  at: place("top"),
  fields: [{ label: "> ", text: "save", cursor: 4, focused: true, rows: 1 }],
  body: [
    {
      kind: "list",
      active: 1,
      top: 0,
      total: 6,
      items: [
        "Save",
        "Save as…",
        "Save all",
        "Copy the path to save",
        "設定を保存 save",
        "Toggle auto save",
      ].map((s, i) => ({
        label: label(s, i < 3 ? "Save" : "save"),
        detail: [
          {
            s: i ? `Space b ${i}` : "Ctrl+S / Space b s",
            fg: i === 1 ? "list.selected.sub" : "lineno",
          },
        ],
      })),
    },
  ],
};

const found = (i: number): ListItem => ({
  mark: i === 1 ? ">" : i === 3 ? "x" : "",
  label: [
    {
      s: `apps/editor/core/internal/feature/config${i}.go:${i * 13}`,
      fg: i === 1 ? "list.selected.sub" : "lineno",
    },
  ],
  detail: [
    { s: "return " },
    { s: "parse", bg: "match" },
    { s: "(data, Options{Strict: true})" },
  ],
});
const search: Popup = {
  name: "search",
  at: place("full"),
  title: " SEARCH ",
  fields: [
    { label: "Search", text: "parse", cursor: 5, focused: true, rows: 1 },
    {
      label: "Replace",
      text: "",
      cursor: 0,
      placeholder: "replace with",
      rows: 1,
    },
    {
      label: "Files to include",
      text: "",
      cursor: 0,
      placeholder: "*.go, core/**",
      rows: 1,
    },
    { label: "Files to exclude", text: "vendor", cursor: 6, rows: 1 },
  ],
  body: [
    {
      kind: "list",
      active: -1,
      top: 0,
      total: 3,
      flow: "line",
      items: [
        { key: "Alt+C", label: [{ s: "[Aa] Match case" }], toggle: "on" },
        { key: "Alt+W", label: [{ s: "[ab] Whole word" }], toggle: "off" },
        { key: "Alt+R", label: [{ s: "[.*] Regex" }], toggle: "off" },
      ],
    },
    {
      kind: "text",
      id: "",
      total: 1,
      lines: [plain(0, { s: " 12 files, 34 lines" })],
    },
    {
      kind: "split",
      border: "search",
      active: 0,
      first: {
        kind: "list",
        active: 1,
        top: 0,
        total: 34,
        items: Array.from({ length: 24 }, (_, i) => found(i)),
      },
      second: {
        kind: "text",
        id: "x",
        head: {
          left: [{ s: " core/config1.go:9", fg: "heading", b: true }],
          bg: "palette.bg",
          shrink: 0,
        },
        edit: {
          row: 8,
          no: 8,
          lit: false,
          focused: false,
          numbers: 400,
          color: "",
          cursors: null,
        },
        total: 400,
        lines: [
          ...numbered(8),
          code("        return parse(data)", 8, {
            m: undefined,
            bg: "diff.del.bg",
          }),
          code("        return read(data)", 8, { bg: "diff.add.bg" }),
          ...numbered(20).slice(9),
        ],
      },
    },
    {
      kind: "list",
      active: -1,
      top: 0,
      total: 3,
      flow: "line",
      items: [
        { key: "Enter", label: [{ s: "open" }] },
        { key: "Tab", label: [{ s: "next field" }] },
        { key: "Esc", label: [{ s: "close" }] },
      ],
    },
  ],
};

/** ファイル内検索。大文字と小文字を分けて、retries の 3 番目の一致にいる。 */
const find: Popup = {
  name: "find",
  at: place("head"),
  fields: [
    { label: " Search: ", text: "retries", cursor: 7, focused: true, rows: 1 },
  ],
  body: [
    { kind: "text", id: "", total: 1, lines: [plain(0, { s: "3 / 93" })] },
    {
      kind: "list",
      active: -1,
      top: 0,
      total: 3,
      flow: "line",
      items: [
        { key: "Alt+C", label: [{ s: "[Aa]" }], toggle: "on" },
        { key: "Alt+W", label: [{ s: "[ab]" }], toggle: "off" },
        { key: "Alt+R", label: [{ s: "[.*]" }], toggle: "off" },
      ],
    },
    {
      kind: "list",
      active: -1,
      top: 0,
      total: 2,
      flow: "line",
      items: [
        { key: "Enter", label: [{ s: "Go" }] },
        { key: "Esc", label: [{ s: "Close" }] },
      ],
    },
    {
      kind: "list",
      active: -1,
      top: 0,
      total: 2,
      flow: "line",
      items: [
        { key: "↓", label: [] },
        { key: "↑", label: [] },
      ],
    },
  ],
};

/** lines の、word に合う所に色を付ける。now は、今いる一致が何番目か。 */
function lit(lines: Line[], word: string, now: number): Line[] {
  let n = 0;
  return lines.map((l) => {
    const text = (l.t ?? []).map((s) => s.s).join("");
    const m = [...text.matchAll(new RegExp(word, "g"))].map((hit) => {
      const from = widthOf(text.slice(0, hit.index));
      const c = ++n === now ? "match.now" : "match";
      return { from, to: from + widthOf(word), c };
    });
    return m.length ? { ...l, m } : l;
  });
}

const KEYS =
  "f files,s search,g git…,d diagnostics,h hover,r rename,a code action,w save,q quit,b buffer…,o options…,t terminal,p pull request…".split(
    ",",
  );
const keys: Popup = {
  name: "menu",
  at: place("corner"),
  title: " Space",
  body: [
    {
      kind: "list",
      active: -1,
      top: 0,
      total: KEYS.length,
      flow: "grid",
      items: KEYS.map((s) => ({
        key: s[0]!,
        label: [{ s: s.slice(2).replace("…", "") }],
        group: s.endsWith("…"),
      })),
    },
  ],
};

const confirm: Popup = {
  name: "confirm",
  at: place("foot"),
  title: "Discard the unsaved changes of config.go and close it? (y/n)",
  body: [
    {
      kind: "list",
      active: -1,
      top: 0,
      total: 2,
      flow: "line",
      items: [
        { key: "y", label: [{ s: "Discard and close" }] },
        { key: "n", label: [{ s: "Keep editing" }] },
      ],
    },
  ],
};
const cmdline: Popup = {
  name: "cmdline",
  at: place("foot"),
  fields: [{ label: ":", text: "goto 120", cursor: 5, focused: true, rows: 1 }],
};
const trust: Popup = {
  name: "trust",
  at: place("top"),
  title: "このフォルダを信頼しますか",
  body: [
    {
      kind: "text",
      id: "",
      total: 3,
      lines: [
        "信頼すると、このフォルダにある次の設定を使います。",
        "  ・.shijimi-editor/ の設定",
        "信頼しないと、それらを使わずに開きます。",
      ].map((s, i) => plain(i, i === 2 ? { s, fg: "lineno" } : { s })),
    },
    {
      kind: "list",
      active: 1,
      top: 0,
      total: 2,
      items: [{ label: [{ s: "Trust" }] }, { label: [{ s: "Don't trust" }] }],
    },
  ],
  hint: "↑↓ select   Enter choose   Esc Don't trust",
};
const proposal: Popup = {
  name: "proposal",
  at: place("top"),
  title: "config.go の変更（y: apply / n: reject）",
  body: [
    {
      kind: "text",
      id: "config.go",
      side: "unified",
      total: 40,
      lines: [
        plain(-1, { s: "@@ -8,3 +8,3 @@", fg: "lineno" }),
        plain(0, { s: "        }" }),
        {
          ...plain(1, { s: "        return parse(data)" }),
          bg: "diff.del.bg",
          sign: { s: "-", fg: "diff.del.sign" },
        },
        {
          ...plain(1, { s: "        return parse(data, Options{})" }),
          bg: "diff.add.bg",
          sign: { s: "+", fg: "diff.add.sign" },
        },
        plain(2, { s: "    }" }),
      ],
    },
  ],
};
const composer: Popup = {
  name: "composer",
  at: place("bottom"),
  title: "Comment on config.go:9",
  fields: [
    {
      text: "ここは **再試行の回数** を設定から読むのがよさそう。\n\n理由：",
      cursor: 34,
      focused: true,
      rows: 4,
      cols: 60,
    },
  ],
  hint: " ^S send   esc cancel",
  body: [
    {
      kind: "text",
      id: "",
      cols: 60,
      total: 3,
      head: {
        left: [{ s: "Preview", fg: "lineno" }],
        bg: "editor.bg",
        shrink: 0,
      },
      lines: [
        plain(
          0,
          { s: "ここは " },
          { s: "再試行の回数", b: true },
          { s: " を設定から読むのがよさそう。" },
        ),
        plain(1),
        plain(2, { s: "理由：" }),
      ],
    },
  ],
};
const card: Popup = {
  name: "card",
  at: at(4, 12),
  body: [
    {
      kind: "text",
      id: "t",
      cols: 56,
      total: 4,
      lines: [
        plain(
          0,
          { s: "mm1995tk", fg: "strong", b: true },
          { s: "  3 時間前", fg: "dim" },
        ),
        plain(1),
        plain(2, { s: "この err は、包んでから返した方が原因を追いやすい。" }),
        plain(3),
      ],
    },
  ],
  hint: "r reply  R resolve",
};
const point: Popup = {
  name: "point",
  at: at(3, 0),
  title: " Tour 2/5 ",
  hint: " n: next ",
  body: [
    {
      kind: "text",
      id: "",
      total: 2,
      lines: [
        plain(0, { s: "ここで設定ファイルを読む。" }),
        plain(1, { s: "読めなければ、次の回に進む。" }),
      ],
    },
  ],
};

export const POPUPS = {
  completion,
  hover,
  signature,
  palette,
  find,
  search,
  keys,
  confirm,
  cmdline,
  trust,
  proposal,
  composer,
  card,
  point,
} satisfies Record<string, Popup>;

/** 差分の左側（変更前）で、ファイル内検索をしているもの。 */
export function findInDiff(): Scene {
  const scene = diff(false);
  const old = scene.texts["old"]!;
  old.lines = lit(old.lines, "retries", 3);
  return {
    ...scene,
    main: { ...(scene.main as SplitView), active: 0 },
    popups: [find],
  };
}

/** 本文の上に、ポップアップを 1 つ出したもの。 */
export function withPopup(name: keyof typeof POPUPS): Scene {
  const scene = long(400);
  const popup = POPUPS[name];
  const text = scene.texts["main"]!;
  if (name === "find") text.lines = lit(text.lines, "retries", 3);
  if (name === "point")
    text.lines.splice(
      4,
      0,
      ...Array.from({ length: 4 }, (): Line => ({ no: -1, w: 0 })),
    );
  return { ...scene, popups: [popup] };
}

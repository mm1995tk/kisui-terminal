// ほかの App の中の欄（editor_field.tsx）の見本で使う、shj の代わり。1 行目から打つ・補完を出して決める・モードを切り替えるだけを持つ。

import type { AppPort } from "#desktop/features/apps/port.ts";
import { widthOf } from "../features/cells.ts";
import type { FromEditor, Line, Span, ToEditor } from "../../schema/wire.ts";
import { COLORS, editView } from "./fake_editor.ts";

type Items = Extract<ToEditor, { t: "fieldOffer" }>["items"];

const SQL: readonly [RegExp, string][] = [
  [/^(?:--.*|\/\*.*?\*\/)/, "syntax.comment"],
  [/^'[^']*'?/, "syntax.string"],
  [
    /^(?:select|from|join|on|where|and|as|is|null|true|like|group|by|order|desc|limit)\b/i,
    "syntax.keyword",
  ],
  [/^(?:numeric|interval)\b/i, "syntax.type"],
  [/^\d+/, "syntax.number"],
  [/^(?:\w+|\s+|.)/u, ""],
];

function sqlLine(text: string, no: number): Line {
  const t: Span[] = [];
  for (let rest = text; rest;) {
    const [re, fg] = SQL.find(([re]) => re.test(rest))!;
    const s = re.exec(rest)![0];
    t.push(fg ? { s, fg } : { s });
    rest = rest.slice(s.length);
  }
  return { no, w: widthOf(text), t };
}

/** 欄の見本の shj。カーソルは at（無ければ字の末尾）で始まる。insert なら、打つモードで始まる。 */
export function fakeField(o: { at?: number; insert?: boolean } = {}): AppPort {
  let tell: ((ms: readonly FromEditor[]) => void) | undefined;
  let text = "";
  let n = 0;
  let at = 0;
  let insert = false;
  let asked = 0;
  let list: { from: number; items: Items; row: number } | undefined;

  const show = (...more: FromEditor[]) => {
    const rows = text.split("\n");
    const before = text.slice(0, at).split("\n");
    const row = before.length - 1;
    const here = { row, col: widthOf(before[row]!) };
    const color = insert ? "mode.insert" : "mode.normal";
    const typed = list ? at - list.from : 0;
    tell?.([
      ...more,
      {
        t: "foot",
        bars: null,
        status: { mode: insert ? "INS" : "NOR", color, msg: "" },
      } as FromEditor,
      {
        t: "main",
        view: editView({
          key: "main",
          edit: {
            ...here,
            no: row,
            lit: true,
            focused: true,
            numbers: rows.length,
            color,
            cursors: [{ ...here, w: 1 }],
          },
        }),
      },
      {
        t: "lines",
        key: "main",
        id: "main",
        total: rows.length,
        wide: Math.max(...rows.map(widthOf)),
        from: 0,
        parts: [{ lines: rows.map(sqlLine) }],
      },
      {
        t: "popups",
        popups: list
          ? [
              {
                name: "completion",
                at: {
                  kind: "text",
                  key: "main",
                  row,
                  rows: 1,
                  col: here.col - typed,
                },
                body: [
                  {
                    kind: "list",
                    active: list.row,
                    top: 0,
                    total: list.items.length,
                    items: list.items.slice(0, 8).map((it) => ({
                      label: [
                        { s: it.label.slice(0, typed), fg: "palette.hi" },
                        { s: it.label.slice(typed) },
                      ],
                      detail: [{ s: it.detail }],
                    })),
                  },
                ],
              },
            ]
          : null,
      } as FromEditor,
    ]);
  };
  const ask = (explicit = false) =>
    tell?.([{ t: "fieldComplete", n: ++asked, text, at, explicit }]);
  /** from からカーソルまでを s に替える。 */
  const put = (from: number, s: string) => {
    text = text.slice(0, from) + s + text.slice(at);
    at = from + s.length;
    list = undefined;
    show({ t: "fieldText", n, text });
  };
  const key = (code: string, typed: string) => {
    if (list && code === "esc") {
      list = undefined;
      return show();
    }
    if (list && (code === "down" || code === "up")) {
      const most = list.items.length;
      list.row = (list.row + (code === "down" ? 1 : most - 1)) % most;
      return show();
    }
    if (code === "esc") {
      if (!insert) return tell?.([{ t: "fieldEscaped" }]);
      insert = false;
      return show();
    }
    if (!insert) {
      insert = code === "i";
      return show();
    }
    if (list && code === "tab")
      return put(list.from, list.items[list.row]!.insert);
    if (code === "enter") return put(at, "\n");
    if (code === "backspace") return put(Math.max(0, at - 1), "");
    if (!typed) return;
    put(at, typed);
    ask();
  };

  const receive = (m: ToEditor) => {
    switch (m.t) {
      case "fieldStart":
        [n, text, at] = [m.n, m.text, o.at ?? m.text.length];
        insert = o.insert ?? m.text === "";
        return;
      case "fieldSet":
        [n, text, at, list] = [m.n, m.text, m.text.length, undefined];
        return show();
      case "attach":
        show({ t: "hello", v: 1 }, { t: "colors", colors: COLORS });
        if (o.insert) ask(true);
        return;
      case "fieldPick":
        tell?.([{ t: "fieldPicked", n: m.n, text, from: at, to: at }]);
        return;
      case "fieldOffer":
        if (m.n !== asked) return;
        list = m.items.length > 0 ? { ...m, row: 0 } : undefined;
        return show();
      case "key":
        return key(m.press.code, m.press.text);
      case "text":
      case "paste":
        return put(at, m.text);
      default:
        return;
    }
  };
  return {
    start(h) {
      tell = (ms) => void setTimeout(() => h.onMessages(ms), 0);
      queueMicrotask(() => h.onUp());
      return () => {
        tell = undefined;
      };
    },
    send(ms) {
      for (const m of ms as readonly ToEditor[]) receive(m);
    },
  };
}

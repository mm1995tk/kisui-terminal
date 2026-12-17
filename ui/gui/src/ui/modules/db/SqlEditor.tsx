// DB のタブの SQL の入力欄（#682）。CodeMirror 6 のエディタを Solid の部品に包む。DbTabView.tsx だけが使う。
// - 色付け：予約語・文字列・数・コメント・型の名前（色は tokens.css の --syntax-*）。方言は接続の種類に合わせる（PostgreSQL / MySQL）。
// - 補完：打つと、カーソルの下に候補の一覧が自動で出る。候補を決めるのは features/db/sqlCompletion.ts。
//   Tab で決める・↑ ↓ で選ぶ・Esc で一覧だけを閉じる（features/db/keys.ts の dbCompletionKey）。Enter はいつも改行。
//   一覧の下に、効くキー（Tab select・Esc close）を出す。
// - 実行のキー（Cmd+Enter など）は、呼ぶ側の onKeyDown が受ける（Completion list のキーの後）。
// 枠・背景・等幅の字・高さ（縦に大きさを変えられる）は、元の textarea と同じ（DbTabView.module.css の .sql）。
import {
  autocompletion,
  acceptCompletion,
  closeCompletion,
  completionStatus,
  moveCompletionSelection,
  startCompletion,
  type Completion,
  type CompletionContext,
  type CompletionResult,
} from "@codemirror/autocomplete";
import {
  defaultKeymap,
  history,
  historyKeymap,
  insertNewline,
} from "@codemirror/commands";
import { MySQL, PostgreSQL, sql as sqlLanguage } from "@codemirror/lang-sql";
import { HighlightStyle, syntaxHighlighting } from "@codemirror/language";
import { Compartment, EditorState, Prec } from "@codemirror/state";
import {
  drawSelection,
  EditorView,
  keymap,
  placeholder as placeholderExt,
} from "@codemirror/view";
import { tags } from "@lezer/highlight";
import { createEffect, on, onCleanup, onMount, type JSX } from "solid-js";
import { render } from "solid-js/web";

import { T } from "../../../i18n/index.ts";
import { dbCompletionKey } from "../../../features/db/keys.ts";
import {
  sqlCompletion,
  type SqlCompletionSource,
} from "../../../features/db/sqlCompletion.ts";
import { KeyHints } from "../../components/KeyHints.tsx";

/** 色付けの色（tokens.css の --syntax-*。docs/design/design-system.md）。 */
const highlight = HighlightStyle.define([
  { tag: tags.keyword, color: "var(--syntax-keyword)" },
  { tag: [tags.bool, tags.null], color: "var(--syntax-keyword)" },
  { tag: tags.string, color: "var(--syntax-string)" },
  // 引用符で囲んだ名前（"Mood"）は文字列ではない
  { tag: tags.special(tags.string), color: "inherit" },
  { tag: tags.number, color: "var(--syntax-number)" },
  {
    tag: [tags.lineComment, tags.blockComment],
    color: "var(--syntax-comment)",
    fontStyle: "italic",
  },
  { tag: tags.typeName, color: "var(--syntax-type)" },
]);

/** エディタの中の見た目（枠と高さは包む要素の .sql が持つ）。 */
const theme = EditorView.theme({
  "&": {
    height: "100%",
    color: "var(--color-text)",
    backgroundColor: "transparent",
    fontSize: "var(--text-input)",
  },
  "&.cm-focused": { outline: "none" },
  ".cm-scroller": {
    fontFamily: "var(--font-mono)",
    lineHeight: "var(--leading-text)",
    overflow: "auto",
  },
  ".cm-content": {
    padding: "var(--space-8) 0",
    caretColor: "var(--color-text)",
  },
  ".cm-line": { padding: "0 var(--space-8)" },
  ".cm-placeholder": { color: "var(--color-text-dim)" },
  "&.cm-focused .cm-cursor": { borderLeftColor: "var(--color-text)" },
  "&.cm-focused > .cm-scroller > .cm-selectionLayer .cm-selectionBackground, .cm-selectionBackground":
    { background: "var(--syntax-selection)" },
  // 候補の一覧
  ".cm-tooltip.cm-tooltip-autocomplete": {
    border: "1px solid var(--color-border)",
    borderRadius: "var(--radius-6)",
    background: "var(--color-surface)",
    boxShadow: "var(--shadow-raised)",
    overflow: "hidden",
  },
  ".cm-tooltip.cm-tooltip-autocomplete > ul": {
    fontFamily: "var(--font-mono)",
    fontSize: "var(--text-caption)",
    maxHeight: "12em",
  },
  ".cm-tooltip.cm-tooltip-autocomplete > ul > li": {
    display: "flex",
    alignItems: "baseline",
    gap: "var(--space-12)",
    padding: "var(--space-2) var(--space-8)",
    color: "var(--color-text-strong)",
  },
  ".cm-tooltip-autocomplete ul li[aria-selected]": {
    background: "var(--state-selected-bg)",
    color: "var(--color-text-strong)",
  },
  ".cm-completionLabel": { flex: "1" },
  ".cm-completionMatchedText": {
    textDecoration: "none",
    color: "var(--syntax-match)",
    fontWeight: "var(--weight-strong)",
  },
  ".cm-completionDetail": {
    marginLeft: "auto",
    fontStyle: "normal",
    color: "var(--color-text-dim)",
  },
  ".cm-completionIcon": { display: "none" },
  ".sql-complete-foot": {
    padding: "var(--space-4) var(--space-8)",
    borderTop: "1px solid var(--color-border)",
  },
});

/** 候補の種類の字（候補の右に出す）。 */
function kindText(kind: "table" | "column" | "keyword"): string {
  switch (kind) {
    case "table":
      return T("db.complete.kind.table");
    case "column":
      return T("db.complete.kind.column");
    case "keyword":
      return T("db.complete.kind.keyword");
  }
}

/** SQL の入力欄。 */
export function SqlEditor(props: {
  class: string;
  /** 包む要素の高さ（px。つまみで変えたもの。渡さなければ CSS の高さ） */
  height?: number;
  value: string;
  onInput: (sql: string) => void;
  /** 補完の材料（方言・スキーマの一覧・既定のスキーマ） */
  source: SqlCompletionSource;
  ariaLabel: string;
  placeholder: string;
  /** Completion list のキーの後に、入力欄で押したキーを受ける（実行のキーなど） */
  onKeyDown: (e: KeyboardEvent) => void;
  /** エディタを受け取る（消えるときは undefined） */
  ref: (view: EditorView | undefined) => void;
}): JSX.Element {
  let host!: HTMLDivElement;
  const language = new Compartment();
  const languageFor = (d: SqlCompletionSource["dialect"]) =>
    sqlLanguage({ dialect: d === "mysql" ? MySQL : PostgreSQL });

  function complete(ctx: CompletionContext): CompletionResult | null {
    const doc = ctx.state.doc.toString();
    const r = sqlCompletion(doc, ctx.pos, props.source, ctx.explicit);
    if (!r) return null;
    const typed = ctx.pos - r.from;
    return {
      from: r.from,
      // 候補は sqlCompletion が、打った字で始まるものだけを並べた順で出す（あいまいな絞り込みはしない）
      filter: false,
      getMatch: () => (typed > 0 ? [0, typed] : []),
      options: r.options.map(
        (o): Completion => ({
          label: o.label,
          detail: kindText(o.kind),
          // 引用符で囲まないと使えない名前は、囲んで入れる
          ...(o.apply !== undefined ? { apply: o.apply } : {}),
        }),
      ),
    };
  }

  /** 一覧の下に足したキーの案内と、その片付け（一覧が消えたら片付ける） */
  const feet = new Map<Element, () => void>();
  function sweepFeet(all = false) {
    for (const [el, dispose] of feet)
      if (all || !el.isConnected) {
        dispose();
        feet.delete(el);
      }
  }
  /** Completion list の下に、効くキーを出す（一覧が出るたびに足す）。 */
  function addFoot(tooltip: Element) {
    if (tooltip.querySelector(".sql-complete-foot")) return;
    const foot = document.createElement("div");
    foot.className = "sql-complete-foot";
    tooltip.appendChild(foot);
    const dispose = render(
      () => (
        <KeyHints
          items={[
            { keys: ["Tab"], label: T("db.complete.keys.select") },
            { keys: ["Esc"], label: T("db.complete.keys.close") },
          ]}
        />
      ),
      foot,
    );
    feet.set(foot, dispose);
  }

  onMount(() => {
    const view = new EditorView({
      parent: host,
      state: EditorState.create({
        doc: props.value,
        extensions: [
          history(),
          drawSelection(),
          EditorState.allowMultipleSelections.of(false),
          language.of(languageFor(props.source.dialect)),
          syntaxHighlighting(highlight),
          theme,
          placeholderExt(props.placeholder),
          EditorView.contentAttributes.of({
            "aria-label": props.ariaLabel,
            spellcheck: "false",
            autocapitalize: "off",
            autocorrect: "off",
          }),
          autocompletion({
            override: [complete],
            activateOnTyping: true,
            defaultKeymap: false,
            icons: false,
            interactionDelay: 0,
            closeOnBlur: true,
          }),
          // Completion list のキー → 呼ぶ側のキー（実行など）→ Enter の改行 → ほかの編集のキー
          Prec.highest(
            EditorView.domEventHandlers({
              keydown(e, v) {
                if (completionStatus(v.state) === "active") {
                  const a = dbCompletionKey(e);
                  if (a) {
                    if (a === "next") moveCompletionSelection(true)(v);
                    else if (a === "prev") moveCompletionSelection(false)(v);
                    else if (a === "accept") acceptCompletion(v);
                    else closeCompletion(v);
                    e.preventDefault();
                    e.stopPropagation();
                    return true;
                  }
                }
                props.onKeyDown(e);
                return e.defaultPrevented;
              },
            }),
          ),
          keymap.of([
            { key: "Enter", run: insertNewline },
            // Tab は今までの入力欄と同じく、ほかの欄へキーを移す（エディタでは受けない）
            ...defaultKeymap.filter(
              (b) =>
                b.key !== "Tab" &&
                b.key !== "Shift-Tab" &&
                b.key !== "Mod-Enter",
            ),
            ...historyKeymap,
          ]),
          EditorView.updateListener.of((u) => {
            if (u.docChanged) props.onInput(u.state.doc.toString());
          }),
        ],
      }),
    });
    // 一覧（.cm-tooltip-autocomplete）はエディタの要素の中に足される
    const observer = new MutationObserver(() => {
      sweepFeet();
      const t = view.dom.querySelector(".cm-tooltip-autocomplete");
      if (t) addFoot(t);
    });
    observer.observe(view.dom, { childList: true, subtree: true });
    props.ref(view);

    // 外から SQL が変わった（履歴から入れた・Detached Window の画面と合わせた）ら、エディタの字を置き換える
    createEffect(
      on(
        () => props.value,
        (value) => {
          const cur = view.state.doc.toString();
          if (value === cur) return;
          view.dispatch({
            changes: { from: 0, to: cur.length, insert: value },
          });
        },
        { defer: true },
      ),
    );
    createEffect(
      on(
        () => props.source.dialect,
        (d) => view.dispatch({ effects: language.reconfigure(languageFor(d)) }),
        { defer: true },
      ),
    );

    onCleanup(() => {
      observer.disconnect();
      sweepFeet(true);
      props.ref(undefined);
      view.destroy();
    });
  });

  return (
    <div
      ref={host}
      class={props.class}
      style={
        props.height === undefined ? undefined : { height: `${props.height}px` }
      }
    />
  );
}

/** Completion list を開く（Storybook の見本が、一覧の出ている姿を見せるのに使う）。 */
export function openCompletion(view: EditorView): void {
  view.focus();
  startCompletion(view);
}

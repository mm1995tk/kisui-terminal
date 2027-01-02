// Workspace context の一覧の Dialog（workspace_context_dialog.tsx。#607）の Key footer（共通フッタ）に出す、今効く操作。
// 「選んでいる項目」の行（Enter p o w e y d のうち、選んでいる項目に今できるもの）と、選んでいる行の区画（「このワークスペース」か「Global context」）に足す行（a m）。
// メモ（#612）の中身を一覧の中に出している間は、そのメモを書く e だけ。
// 効かない操作（cannotDo が理由を返すもの）は出さない：パスは OS のブラウザでは開けず、マシンがつながっていない・
// 古い kisui serve のマシンのパスは、開く操作を出さない。今のタブのペインで開く操作（p。#610）は、今出している Terminal tab と
// 同じマシンのパスにだけ出す（違うマシンのパス・URL・Terminal tab を出していないときは出さない）。
// 消すかを聞いている間は、y と n だけ（confirm-footer.ts）。
// 選ぶ・Esc・`?` は、どの Dialog でも同じキーなので出さない。Enter は、項目の種類で開き方が変わる（URL は Browser tab、
// パスは Terminal tab）、この Dialog だけの意味なので出す。
// キーと probes は `?` の一覧の表（place_keys.ts の workspaceContext）から引く（placeItem）。このファイルのテストが、
// 出す操作を contextKey が受けることを確かめる。
import { confirmFooter } from "../../../modules/commands/confirm-footer.ts";
import {
  placeItem,
  type FooterItem,
  type FooterRow,
} from "../../../../features/commands/place_keys.ts";
import type { ContextAction } from "../../../../features/workspace_context/actions.ts";
import type {
  ContextItem,
  ContextScope,
} from "../../../../features/workspace_context/items.ts";
import { T } from "../../../../i18n/index.ts";

/** 選んでいる項目への操作の、表の行の書き方と、名前（i18n のキー）。出す順。 */
const SELECTED: readonly [ContextAction, string, Parameters<typeof T>[0]][] = [
  ["open", "Enter", "workspaceContext.keys.open"],
  ["pane", "p", "workspaceContext.keys.pane"],
  ["external", "o", "workspaceContext.keys.external"],
  ["window", "w", "workspaceContext.keys.window"],
  ["edit", "e", "workspaceContext.keys.edit"],
  ["copy", "y", "workspaceContext.keys.copy"],
  ["remove", "d", "workspaceContext.keys.remove"],
];

/**
 * Dialog の Key footer。
 * - mode：list は一覧にキーがある間、adding は足す入力欄に打っている間、editing は直す入力欄に、editingMemo はメモの題を直す入力欄に打っている間、addingMemo はメモの題を打っている間（#612）、
 *   confirming は消してよいかを聞いている間（y と n）、viewing はメモの中身を出している間（#612）
 * - selected：選んでいる項目（無ければ undefined。「選んでいる項目」の行は見出しだけ）
 * - cannotDo：選んでいる項目に、その操作が今できないなら理由（できるなら null）
 */
export function contextDialogFooter(s: {
  mode:
    | "list"
    | "adding"
    | "editing"
    | "editingMemo"
    | "addingMemo"
    | "confirming"
    | "viewing";
  selected: ContextItem | undefined;
  /** 足す先の区画：一覧では選んでいる行の区画、足す入力欄（adding・addingMemo）では打っているものを足す先 */
  scope?: ContextScope;
  cannotDo: (item: ContextItem, action: ContextAction) => string | null;
}): FooterRow[] {
  if (s.mode === "adding")
    return [
      {
        title: T(
          s.scope === "global"
            ? "workspaceContext.foot.addingGlobal"
            : "workspaceContext.foot.adding",
        ),
        items: [],
      },
    ];
  if (s.mode === "editing")
    return [{ title: T("workspaceContext.foot.editing"), items: [] }];
  if (s.mode === "editingMemo")
    return [{ title: T("workspaceContext.foot.editingMemo"), items: [] }];
  if (s.mode === "confirming") return confirmFooter(T("confirm.keys.delete"));
  if (s.mode === "addingMemo")
    return [
      {
        title: T(
          s.scope === "global"
            ? "workspaceContext.foot.addingGlobalMemo"
            : "workspaceContext.foot.addingMemo",
        ),
        items: [],
      },
    ];
  if (s.mode === "viewing")
    return [
      {
        title: T("workspaceContext.foot.viewing"),
        items: [
          placeItem("workspaceContext", "e", T("workspaceContext.keys.edit")),
        ],
      },
    ];
  const item = s.selected;
  const items: FooterItem[] = item
    ? SELECTED.filter(([a]) => s.cannotDo(item, a) === null).map(
        ([, keys, label]) => placeItem("workspaceContext", keys, T(label)),
      )
    : [];
  return [
    { title: T("workspaceContext.foot.selected"), items },
    {
      title: T(
        s.scope === "global"
          ? "workspaceContext.foot.global"
          : "workspaceContext.foot.workspace",
      ),
      items: [
        placeItem("workspaceContext", "a", T("workspaceContext.keys.add")),
        placeItem("workspaceContext", "m", T("workspaceContext.keys.addMemo")),
      ],
    },
  ];
}

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;
  const { confirmKey } =
    await import("#support/ui/components/confirm/confirm-key.ts");
  const { COMMON_KEYS, placeKeys } =
    await import("../../../../features/commands/place_keys.ts");
  const { contextKey } =
    await import("../../../../features/workspace_context/keys.ts");
  const { footerKeys, footerProbes, press } =
    await import("../../../../../tests/support/keys.ts");

  const item: ContextItem = {
    kind: "url",
    url: "https://a.example/",
    title: "",
  };
  type State = Parameters<typeof contextDialogFooter>[0];
  /** cant は、選んでいる項目に今できない操作 */
  const footer = (s: Partial<State>, cant: readonly ContextAction[] = []) =>
    contextDialogFooter({
      mode: "list",
      selected: item,
      cannotDo: (_, action) => (cant.includes(action) ? "理由" : null),
      ...s,
    });

  describe("Workspace context の一覧の Key footer", () => {
    it("選んでいる項目の行には、今できる操作だけを出す。項目が無ければ見出しだけ", () => {
      const add = ["This workspace", ["a", "m"]];
      expect(footerKeys(footer({}))).toStrictEqual([
        ["Selected item", ["Enter", "p", "o", "w", "e", "y", "d"]],
        add,
      ]);
      expect(footerKeys(footer({}, ["open", "window"]))).toStrictEqual([
        ["Selected item", ["p", "o", "e", "y", "d"]],
        add,
      ]);
      expect(footerKeys(footer({ selected: undefined }))).toStrictEqual([
        ["Selected item", []],
        add,
      ]);
    });

    it("Global context の行を選んでいれば、足す先は Global context", () => {
      expect(footerKeys(footer({ scope: "global" }))[1]).toStrictEqual([
        "Global context",
        ["a", "m"],
      ]);
    });

    it("メモの中身を出している間は e だけ（#612）、消すかを聞いている間は y と n だけ", () => {
      expect(footerKeys(footer({ mode: "viewing" }))).toStrictEqual([
        ["Text of the memo", ["e"]],
      ]);
      expect(footerKeys(footer({ mode: "confirming" }))).toStrictEqual([
        ["Asking", ["y", "n"]],
      ]);
    });

    it("足す・直す入力欄に打っている間は、見出しだけ。Global context に足すときは、見出しで分かる", () => {
      for (const mode of [
        "adding",
        "editing",
        "editingMemo",
        "addingMemo",
      ] as const)
        expect(footerKeys(footer({ mode })), mode).toStrictEqual([
          [expect.any(String), []],
        ]);
      for (const mode of ["adding", "addingMemo"] as const)
        expect(footer({ mode, scope: "global" })[0]!.title).toMatch(
          /Global context/,
        );
    });

    it("出すキーは、どれも判定（contextKey・confirmKey）が受ける。`?` の一覧の表の操作は、どの Dialog でも同じキーを除き、どれも出る", () => {
      const list = footerProbes(footer({}));
      for (const p of list) expect(contextKey(press(p)), p).not.toBeNull();
      for (const p of footerProbes(footer({ mode: "confirming" })))
        expect(confirmKey(press(p)), p).not.toBeNull();
      const own = (ps: readonly string[]) =>
        new Set(ps.filter((p) => !COMMON_KEYS.has(p)));
      const table = placeKeys().workspaceContext.rows;
      expect(own(list)).toStrictEqual(own(table.flatMap((r) => r.probes)));
    });
  });
}

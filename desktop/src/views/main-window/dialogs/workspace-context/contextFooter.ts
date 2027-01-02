// Workspace context の一覧の Dialog（WorkspaceContextDialog.tsx。#607）の Key footer（共通フッタ）に出す、今効く操作。
// 「選んでいる項目」の行（Enter p o w e y d のうち、選んでいる項目に今できるもの）と、選んでいる行の区画（「このワークスペース」か「Global context」）に足す行（a m）。
// メモ（#612）の中身を一覧の中に出している間は、そのメモを書く e だけ。
// 効かない操作（cannotDo が理由を返すもの）は出さない：パスは OS のブラウザでは開けず、マシンがつながっていない・
// 古い kisui serve のマシンのパスは、開く操作を出さない。今のタブのペインで開く操作（p。#610）は、今出している Terminal tab と
// 同じマシンのパスにだけ出す（違うマシンのパス・URL・Terminal tab を出していないときは出さない）。
// 消すかを聞いている間は、y と n だけ（confirmFooter.ts）。
// 選ぶ・Esc・`?` は、どの Dialog でも同じキーなので出さない。Enter は、項目の種類で開き方が変わる（URL は Browser tab、
// パスは Terminal tab）、この Dialog だけの意味なので出す。
// キーと probes は `?` の一覧の表（placeKeys.ts の workspaceContext）から引く（placeItem）。このファイルのテストが、
// 出す操作を contextKey が受けることを確かめる。
import { confirmFooter } from "../../../modules/commands/confirmFooter.ts";
import {
  placeItem,
  type FooterItem,
  type FooterRow,
} from "../../../../features/commands/placeKeys.ts";
import type {
  ContextAction,
  ContextItem,
  ContextScope,
} from "../../../../features/workspace-context/items.ts";
import { T } from "../../../../i18n/index.ts";
import type { KeyLike } from "../../../../features/commands/guiKeys.ts";
import type { ContextMachine } from "../../../../features/workspace-context/items.ts";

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
    await import("#ui-kit/components/confirm/confirmKey.ts");
  const { COMMON_KEYS, placeKeys } =
    await import("../../../../features/commands/placeKeys.ts");
  const { cannotDo, contextKey } =
    await import("../../../../features/workspace-context/items.ts");

  const key = (k: string): KeyLike => ({
    key: k,
    ctrlKey: false,
    shiftKey: false,
    altKey: false,
    metaKey: false,
  });

  const up: ContextMachine = {
    label: "dev",
    connected: true,
    canOpenDir: true,
    canOpenPane: true,
  };
  const machines: Record<string, ContextMachine> = {
    dev: up,
    other: { ...up, label: "other" },
    old: { ...up, label: "old", canOpenDir: false, canOpenPane: false },
    // フォルダを決めたタブは作れるが、フォルダを決めたペインは足せない kisui serve（#607 と #610 の間の版）
    noPane: { ...up, label: "noPane", canOpenPane: false },
  };
  type Action = Parameters<typeof cannotDo>[1];
  /** 今出している Terminal tab が、マシン dev のもの。 */
  const can = (item: ContextItem, action: Action) =>
    cannotDo(item, action, (t) => machines[t], "dev");

  const url: ContextItem = {
    kind: "url",
    url: "https://a.example/",
    title: "",
  };
  const dir = (machine: string): ContextItem => ({
    kind: "path",
    machine,
    path: "~/work",
    title: "",
  });

  const memo: ContextItem = {
    kind: "memo",
    id: "m0123456789abcdef",
    title: "",
  };

  const shown = (rows: FooterRow[]) =>
    rows.map((r) => [r.title, r.items.map((i) => i.keys.join(" "))]);
  const footer = (
    selected: ContextItem | undefined,
    cannot: (item: ContextItem, action: Action) => string | null = can,
  ) => contextDialogFooter({ mode: "list", selected, cannotDo: cannot });

  describe("contextDialogFooter（Workspace context の一覧の Key footer の今効く操作。#607）", () => {
    it("URL には Enter o w e y d を、このワークスペースの行に a m を出す。Global context の行を選んでいれば、足す先は Global context", () => {
      expect(shown(footer(url))).toStrictEqual([
        ["Selected item", ["Enter", "o", "w", "e", "y", "d"]],
        ["This workspace", ["a", "m"]],
      ]);
      expect(
        shown(
          contextDialogFooter({
            mode: "list",
            selected: url,
            scope: "global",
            cannotDo: can,
          }),
        )[1],
      ).toStrictEqual(["Global context", ["a", "m"]]);
    });

    it("パスには o（OS のブラウザで開く）を出さない。今出している Terminal tab と同じマシンのパスには p（ペインで開く）を出す", () => {
      expect(shown(footer(dir("dev")))[0]).toStrictEqual([
        "Selected item",
        ["Enter", "p", "e", "y", "d"],
      ]);
    });

    it("違うマシンのパスには、p（ペインで開く）を出さない（#610）。Enter（新しいタブ）は出す", () => {
      expect(shown(footer(dir("other")))[0]).toStrictEqual([
        "Selected item",
        ["Enter", "e", "y", "d"],
      ]);
    });

    it("Terminal tab を出していない間・ペインを足せない古い kisui serve のマシンのパスには、p を出さない", () => {
      const noTab = (item: ContextItem, action: Action) =>
        cannotDo(item, action, (t) => machines[t], undefined);
      expect(shown(footer(dir("dev"), noTab))[0]).toStrictEqual([
        "Selected item",
        ["Enter", "e", "y", "d"],
      ]);
      const onNoPane = (item: ContextItem, action: Action) =>
        cannotDo(item, action, (t) => machines[t], "noPane");
      expect(shown(footer(dir("noPane"), onNoPane))[0]).toStrictEqual([
        "Selected item",
        ["Enter", "e", "y", "d"],
      ]);
    });

    it("古い kisui serve のマシン・一覧に無いマシンのパスには、開く操作（Enter）を出さない。直す（e）は出す", () => {
      for (const m of ["old", "gone"])
        expect(shown(footer(dir(m)))[0]).toStrictEqual([
          "Selected item",
          ["e", "y", "d"],
        ]);
    });

    it("項目が無ければ、選んでいる項目の行は見出しだけ。a と m は出す", () => {
      expect(shown(footer(undefined))).toStrictEqual([
        ["Selected item", []],
        ["This workspace", ["a", "m"]],
      ]);
    });

    it("メモには Enter（プレビュー）e（書く）d を出す（#612）", () => {
      expect(shown(footer(memo))[0]).toStrictEqual([
        "Selected item",
        ["Enter", "e", "d"],
      ]);
    });

    it("メモの中身を出している間は e だけ（#612）", () => {
      expect(
        shown(
          contextDialogFooter({
            mode: "viewing",
            selected: memo,
            cannotDo: can,
          }),
        ),
      ).toStrictEqual([["Text of the memo", ["e"]]]);
    });

    it("消すかを聞いている間は y と n だけで、どちらも問いの判定（confirmKey）が受ける", () => {
      const rows = contextDialogFooter({
        mode: "confirming",
        selected: memo,
        cannotDo: can,
      });
      expect(shown(rows)).toStrictEqual([["Asking", ["y", "n"]]]);
      for (const i of rows[0]!.items)
        for (const p of i.probes)
          expect(confirmKey(key(p)), `${i.label}: ${p}`).not.toBeNull();
    });

    it("足す・直す入力欄に打っている間は、見出しだけ", () => {
      for (const mode of [
        "adding",
        "editing",
        "editingMemo",
        "addingMemo",
      ] as const) {
        const rows = contextDialogFooter({
          mode,
          selected: url,
          cannotDo: can,
        });
        expect(rows.length).toBe(1);
        expect(rows[0]!.items).toStrictEqual([]);
      }
      // Global context に足すときは、見出しで分かる
      for (const mode of ["adding", "addingMemo"] as const)
        expect(
          contextDialogFooter({
            mode,
            selected: url,
            scope: "global",
            cannotDo: can,
          })[0]!.title,
        ).toMatch(/Global context/);
    });

    it("出す操作は、どれも一覧の判定（contextKey）が受ける", () => {
      for (const r of [...footer(url), ...footer(dir("dev")), ...footer(memo)])
        for (const i of r.items)
          for (const p of i.probes)
            expect(contextKey(key(p)), `${i.label}: ${p}`).not.toBeNull();
    });

    it("`?` の一覧の表の操作は、どの Dialog でも同じキーを除き、どれも Key footer に出る", () => {
      // URL に効く操作と、パスに効く操作と、メモに効く操作を合わせたもの（o・w は URL だけ、p はパスだけ）
      const rows = [...footer(url), ...footer(dir("dev")), ...footer(memo)];
      const out = new Set(rows.flatMap((r) => r.items.map((i) => i.label)));
      const inFooter = new Set(
        rows.flatMap((r) => r.items.flatMap((i) => i.probes)),
      );
      for (const r of placeKeys().workspaceContext.rows)
        for (const p of r.probes)
          if (!COMMON_KEYS.has(p))
            expect(inFooter.has(p), `${r.keys}: ${p}`).toBeTruthy();
      expect(out.size).toBe(9);
    });
  });
}

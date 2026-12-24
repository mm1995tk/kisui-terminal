// Workspace context の一覧の Dialog（WorkspaceContextDialog.tsx。#607）の Key footer（共通フッタ）に出す、今効く操作。
// 「選んでいる項目」の行（Enter p o w e y d のうち、選んでいる項目に今できるもの）、「このワークスペース」の行（a m）、
// 「Global context」の行（A M。#736）。
// メモ（#612）の中身を一覧の中に出している間は、そのメモを書く e だけ。
// 効かない操作（cannotDo が理由を返すもの）は出さない：パスは OS のブラウザでは開けず、マシンがつながっていない・
// 古い kisui serve のマシンのパスは、開く操作を出さない。今のタブのペインで開く操作（p。#610）は、今出している Terminal tab と
// 同じマシンのパスにだけ出す（違うマシンのパス・URL・Terminal tab を出していないときは出さない）。
// 消すかを聞いている間は、y（消す）と n（やめる）だけ。この 2 つは `?` の一覧の表に無い（聞いている間だけのキー）ので、
// probes は contextConfirmKey が受けるキーをそのまま書く。
// 選ぶ・Esc・`?` は、どの Dialog でも同じキーなので出さない。Enter は、項目の種類で開き方が変わる（URL は Browser tab、
// パスは Terminal tab）、この Dialog だけの意味なので出す。
// キーと probes は `?` の一覧の表（placeKeys.ts の workspaceContext）から引く（placeItem）。contextFooter.test.ts が、
// 出す操作を contextKey が受けることを確かめる。
import {
  placeItem,
  type FooterItem,
  type FooterRow,
} from "../../../features/commands/placeKeys.ts";
import type {
  ContextAction,
  ContextItem,
  ContextScope,
} from "../../../features/workspace-context/items.ts";
import { T } from "../../../i18n/index.ts";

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
  /** 足す入力欄（adding・addingMemo）に打っているものを、どこに足すか */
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
  if (s.mode === "confirming")
    return [
      {
        title: T("workspaceContext.foot.confirming"),
        items: [
          {
            keys: ["y"],
            label: T("workspaceContext.keys.confirmYes"),
            probes: ["y"],
          },
          {
            keys: ["n"],
            label: T("workspaceContext.keys.confirmNo"),
            probes: ["n"],
          },
        ],
      },
    ];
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
      title: T("workspaceContext.foot.workspace"),
      items: [
        placeItem("workspaceContext", "a", T("workspaceContext.keys.add")),
        placeItem("workspaceContext", "m", T("workspaceContext.keys.addMemo")),
      ],
    },
    {
      title: T("workspaceContext.foot.global"),
      items: [
        placeItem("workspaceContext", "A", T("workspaceContext.keys.add")),
        placeItem("workspaceContext", "M", T("workspaceContext.keys.addMemo")),
      ],
    },
  ];
}

// ペインの中のコマンド（`kisui tab`・`kisui workspace`・`kisui pane` など）の頼みを、Window が受けて動くテストの、頼まれる側の見本。
//
// マシンは、手元の PC（LOCAL）・dev-vm（名前は dev。build への `--machine` を許している）・build（何も許していない）。
import {
  gwsOfTab,
  type Gws,
  type GwsState,
} from "../../src/features/workspaces/model.ts";
import { gwsRows, type Row } from "../../src/features/workspaces/rows.ts";
import {
  createWindowRun,
  type WindowCommandTable,
} from "../../src/features/commands/window_run.ts";
import type { Sessions } from "../../src/features/sessions/controller.ts";
import type { Machine } from "../../src/features/sessions/machines.ts";
import { LOCAL } from "../../src/features/sessions/native.ts";
import { key, tab, workspaces } from "./workspaces.ts";

export const machines: Machine[] = [
  { target: "dev-vm", name: "dev", allowPaneTo: ["build"] },
  { target: "build" },
];

export const labelOf = (target: string): string =>
  target === LOCAL ? "Local" : target;

export const WS1 = "gaaaaaaaaaa";
export const REVIEW = "gbbbbbbbbbb";
export const EMPTY = "gcccccccccc";
export const DEVONLY = "gdddddddddd";

/** ターミナルのタブの名前（手元の PC と dev に、同じ名前のものがある） */
const TITLES: Record<string, string> = {
  wlocal: "repo",
  wdev: "repo",
  wdev2: "logs",
  wbuild: "ci",
};

/** ワークスペースは、ws1（手元の PC・dev・ページの Docs）・review（build と DB の main）・empty（タブが無い）・devonly（dev だけ）。 */
export const state: GwsState = {
  list: workspaces(
    {
      [WS1]: [`${LOCAL}:wlocal`, "dev-vm:wdev", "page:tpage"],
      [REVIEW]: ["build:wbuild", "db:dbmain"],
      [EMPTY]: [],
      [DEVONLY]: ["dev-vm:wdev2"],
    },
    {
      [REVIEW]: { name: "review" },
      [EMPTY]: { name: "empty" },
      [DEVONLY]: { name: "devonly" },
    },
  ).list.map((g): Gws => ({
    ...g,
    tabs: g.tabs.map((r) =>
      r.kind === "term" ? { ...r, title: TITLES[r.ws] } : r,
    ),
  })),
};

/** サイドバーの行。keysOn は、人のキーが今向いているタブ（短い字。workspaces.ts）か、今いるワークスペースの id。 */
export function rowsWith(keysOn: string = `${LOCAL}:wlocal`): Row[] {
  const at = state.list.find((g) => g.id === keysOn);
  const here = at ?? gwsOfTab(state, key(keysOn))!;
  const ref = at ? undefined : tab(keysOn);
  return gwsRows(state, {
    groups: [],
    workspaces: {},
    focus: ref?.kind === "term" ? { target: ref.target, id: ref.ws } : null,
    current: here.id,
    browser: new Map([
      [
        "tpage",
        {
          id: "tpage",
          target: LOCAL,
          workspace: "",
          url: "https://docs/",
          title: "Docs",
        },
      ],
    ]),
    pageNameOf: (t) => t.title,
    views: ref && ref.kind !== "term" ? { [here.id]: ref.id } : {},
    labelOf,
    colorOf: () => "",
    healthOf: () => "up",
    appTitleOf: () => "main",
  });
}

/** 接続の見本。down のマシンだけが切れている。 */
export const sessionsWith = (
  down?: string,
): Pick<Sessions, "states" | "machines" | "labelOf"> => ({
  states: () =>
    Object.fromEntries(
      [LOCAL, "dev-vm", "build"].map((t) => [
        t,
        { kind: t === down ? "disconnected" : "connected" },
      ]),
    ) as never,
  machines: () => machines,
  labelOf,
});

/** 受け持ちの表 table に、マシン from のペイン（ターミナルのタブ ws の中）から頼んで、答えを受け取る関数を作る。 */
export function askerOf(table: WindowCommandTable) {
  const window = createWindowRun([table]);
  return (
    command: string,
    args: Record<string, unknown> = {},
    from: string = LOCAL,
    ws = from === LOCAL ? "wlocal" : "wdev",
  ) => window.run(from, { id: "x1", pane: "t1", tab: ws, command, args });
}

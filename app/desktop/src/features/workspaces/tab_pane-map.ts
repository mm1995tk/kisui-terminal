// 今出している Tab の Pane の地図（どこに何があるか）を、ペインの Dialog（app/desktop/src/views/modules/panes_dialog/panes_dialog.tsx）に
// 渡す形にする。Pane の並びと操作は tab_panes.ts。画面にも Tauri にも触らない。
import type { WorkspaceId } from "../../infrastructure/rpc/protocol.ts";
import { layoutRects } from "../../panes/tree.ts";
import type { PageTab } from "../apps/page_tabs.ts";
import type { TermGroup } from "../serve_panes/group.ts";
import {
  paneCells,
  type PaneCell,
  type PaneMapPort,
} from "../serve_panes/pane_map.ts";
import { paneKey } from "./mixed.ts";
import { refKey } from "./refs.ts";
import type { ShownTab, TabPanes } from "./tab_panes.ts";

/** 今出している Tab の Pane の地図。Tab が無い・出せる Pane が無い・空のタブなら空。 */
export function cellsOf(
  t: ShownTab | undefined,
  deps: {
    pageTabs: { list(): readonly Pick<PageTab, "id" | "title">[] };
    groupOf: (target: string, ws: WorkspaceId) => TermGroup | undefined;
    labelOf: (target: string) => string;
    appTitleOf: (key: string) => string;
  },
): PaneCell[] {
  // 空のタブには、まだ Pane が無い
  if (!t?.tree || t.refs[0]?.kind === "empty") return [];
  const rects = layoutRects(t.tree);
  const f = t.float;
  if (f) rects.set(f.leaf, f.rect);
  const known = new Map(
    t.refs.flatMap(
      (
        r,
      ): [
        string,
        Pick<PaneCell, "kind" | "app" | "title" | "file" | "machine">,
      ][] => {
        if (r.kind === "empty") return [];
        if (r.kind === "term")
          return paneCells(deps.groupOf(r.target, r.ws), false).map((c) => [
            paneKey(r.target, r.ws, c.id),
            {
              kind: c.kind,
              app: c.app,
              title: c.title,
              file: c.file,
              machine: deps.labelOf(r.target),
            },
          ]);
        const title =
          r.name ??
          (r.kind === "db"
            ? deps.appTitleOf(refKey(r))
            : deps.pageTabs.list().find((b) => b.id === r.id)?.title);
        return [
          [
            refKey(r),
            {
              kind: r.kind,
              title: title || undefined,
              ...(r.kind === "db" ? { machine: deps.labelOf(r.target) } : {}),
            },
          ],
        ];
      },
    ),
  );
  return [...rects].map(([id, rect]) => ({
    id,
    ...(known.get(id) ?? { kind: "terminal" as const }),
    rect,
    active: id === t.active,
    hidden: (t.zoomed && id !== t.active) || (id === f?.leaf && f.hidden),
    ...(id === f?.leaf ? { floating: true } : {}),
  }));
}

/** 今出している Tab の Pane の操作を、ペインの Dialog（app/desktop/src/views/modules/panes_dialog/panes_dialog.tsx）に渡す形にしたもの。 */
export function paneMapOf(t: TabPanes): Omit<PaneMapPort, "beside"> {
  return {
    panes: t.cells,
    paneNeighbor: t.neighborOf,
    splitPane: (dir, id) => t.split(dir, id),
    swapPane: (id, dir) => t.swap(dir, id),
    closePane: t.close,
    setZoom: () => t.setZoom(),
    canZoom: t.canZoom,
  };
}

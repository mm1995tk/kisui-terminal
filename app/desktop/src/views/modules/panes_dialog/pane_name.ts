import type { PaneCell } from "../../../features/serve_panes/pane_map.ts";
import { T } from "../../../i18n/index.ts";

/** ペインの種類の名前。 */
export function kindLabel({ kind, app }: Pick<PaneCell, "kind" | "app">) {
  switch (kind) {
    case "terminal":
      return T("termWindow.kind.terminal");
    case "video":
      return T("termWindow.kind.video");
    case "image":
      return T("termWindow.kind.image");
    case "pdf":
      return T("termWindow.kind.pdf");
    case "app":
      return T("termWindow.kind.app", { app: app ?? "" });
    case "browser":
      return T("termWindow.kind.browser");
    case "db":
      return T("termWindow.kind.db");
  }
}

/** ペインを指す名前：付けた名前か題、無ければファイルの名前、それも無ければ種類。 */
export const paneName = (
  c: Pick<PaneCell, "title" | "file" | "kind" | "app">,
): string => c.title ?? c.file ?? kindLabel(c);

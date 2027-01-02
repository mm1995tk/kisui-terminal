// App の登録表のうち、Detached Window に出す、Tab に置く App（内蔵ブラウザのページ・DB のタブ）。
// 持ち物は Main Window の画面が持ち、ここは、この Window にある分を描く。

import { mapArray, type Accessor } from "solid-js";

import type { DetachedPageOs } from "#pane-apps/browser/ui/features/detached_page.ts";
import { PagePane } from "#pane-apps/browser/ui/views/detached/page_pane.tsx";
import { createDetachedPages } from "#pane-apps/browser/ui/views/detached/pages.ts";
import { pageTookKeys } from "#pane-apps/browser/ui/views/page-keys.ts";
import type { DetachedDbOs } from "#pane-apps/db-client/ui/features/detached_relay-client.ts";
import { DetachedDbApp } from "#pane-apps/db-client/ui/views/detached_db_app.tsx";
import { EditorField } from "#pane-apps/editor/gui/frontend/views/editor_field.tsx";
import type { AppContext } from "../features/apps/context.ts";
import type { AppStates } from "../features/apps/states.ts";
import type { KeyLike } from "../features/commands/gui_keys.ts";
import type { PaneMachine } from "../features/sessions/pane_machine.ts";
import {
  browserKey,
  dbKey,
  type TabRef,
} from "../features/workspaces/model.ts";
import type { PaneContent } from "../panes/app.ts";
import { TabAppPane } from "../views/modules/apps/app_pane.tsx";

/** Tab に置く App が、Detached Window で、外（Tauri の native 側）に頼むこと。 */
export interface DetachedTabAppsOs {
  /** 内蔵ブラウザのページ */
  page: DetachedPageOs;
  /** Database tab の中継 */
  db: (tab: string) => DetachedDbOs;
}

/** この Window に出す、Tab に置く App を作る。Solid の所有者の中で 1 回だけ呼ぶ。 */
export function createDetachedTabApps(deps: {
  os: DetachedTabAppsOs;
  /** この Window にある中身 */
  refs: Accessor<readonly TabRef[]>;
  machineOf: (target: string) => PaneMachine | undefined;
  /** App に渡す、ワークスペースのコンテキスト */
  context: Accessor<AppContext>;
  tell: AppStates["tell"];
  /** この Window には、ページ 1 つだけか */
  pageOnly: () => boolean;
  /** ページの上に重ねるもの（リーダーかリサイズモードの案内）が出ているか */
  floating: Accessor<boolean>;
  /** Window の地を描く要素 */
  ground: () => HTMLElement | undefined;
  /** ページを前に戻した（キーを、向けている Pane に戻す） */
  onBack: () => void;
}) {
  const { os, refs, tell } = deps;
  const pages = createDetachedPages({
    os: os.page,
    floating: deps.floating,
    ground: deps.ground,
    onBack: deps.onBack,
  });
  const idsOf = (kind: "browser" | "db") => () =>
    refs().flatMap((r) => (r.kind === kind ? r.id : []));
  const pagePanes = mapArray(idsOf("browser"), (id): PaneContent => ({
    id: browserKey(id),
    render: (view) => (
      <PagePane id={id} view={view} pages={pages} alone={deps.pageOnly} />
    ),
  }));
  /** DB のタブ id の接続のマシン */
  const dbMachine = (id: string) =>
    refs().flatMap((r) =>
      r.kind === "db" && r.id === id ? (deps.machineOf(r.target) ?? []) : [],
    )[0];
  const dbPanes = mapArray(idsOf("db"), (id): PaneContent => ({
    id: dbKey(id),
    render: (view) => (
      <TabAppPane
        app={(p) => (
          <DetachedDbApp
            {...p}
            os={os.db(id)}
            field={EditorField}
            tell={(m) => tell(dbKey(id), m)}
          />
        )}
        kind="db"
        id={id}
        view={view}
        context={deps.context}
        machine={dbMachine(id)}
      />
    ),
  }));
  return {
    /** この Window にある App の Pane */
    panes: () => [...pagePanes(), ...dbPanes()],
    /** ページを 1 つ以上置いているか */
    anyPage: pages.any,
    /** 案内を、ページを縮めずにページの上に重ねられるか */
    canFloat: pages.canFloat,
    /** ページを押した（キーは、もうページにある）。h は、その Pane の id を受け取り、キーをその Pane に向けないなら false を返す */
    onPageFocus: (h: (leaf: string) => boolean) =>
      os.page.onPageFocus((id) => {
        if (!pageTookKeys() || !h(browserKey(id))) return;
        // 問いの答えを待っているページは動かないので、キーは問いに向ける
        if (pages.ask(id)) pages.focus(id);
      }),
    /** ページで、リーダーか Shortcut が押された。native 側は、キーをこの画面に移してから知らせる */
    onPageKey: (h: (e: KeyLike) => void) => os.page.onPageKey(h),
  };
}

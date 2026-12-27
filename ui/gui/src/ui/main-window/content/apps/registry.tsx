// App を描く部品の登録。

import { EditorView } from "#apps/editor/window/ui/EditorView.tsx";
import type { DbTabs } from "#apps/db/features/controller.ts";
import { DbApp } from "#apps/db/ui/DbApp.tsx";
import type { TabApps } from "../../../modules/apps/tabApp.ts";
import type { AppViews } from "../../../modules/apps/view.ts";

/** 別のプロセスで動く App。名前は、cmd/kisui/main.go の apps と同じにする */
export const APP_VIEWS: AppViews = { editor: EditorView };

/** Tab に置く App。持ち物（書きかけや結果）は Window が持つので、受け取って部品に渡す */
export const tabAppsOf = (deps: { db: DbTabs }): TabApps => ({
  db: (props) => <DbApp {...props} db={deps.db} />,
});

// App を描く部品の登録。

import { EditorView } from "#apps/editor/window/ui/EditorView.tsx";
import type { DbTabs } from "#apps/db/features/controller.ts";
import { DbApp } from "#apps/db/ui/DbApp.tsx";
import { FileView } from "#apps/media/ui/FileView.tsx";
import { VideoView } from "#apps/media/ui/VideoView.tsx";
import type { FileApps } from "../../../modules/apps/fileApp.ts";
import type { TabApps } from "../../../modules/apps/tabApp.ts";
import type { AppViews } from "../../../modules/apps/view.ts";

/** 別のプロセスで動く App。名前は、cmd/kisui/main.go の apps と同じにする */
export const APP_VIEWS: AppViews = { editor: EditorView };

/** ファイルのペインを描く部品。種類は、kisui serve が覚えているペインの kind */
export const FILE_APPS: FileApps = {
  video: VideoView,
  image: FileView,
  pdf: FileView,
};

/** Tab に置く App。持ち物（書きかけや結果）は Window が持つので、受け取って部品に渡す */
export const tabAppsOf = (deps: { db: DbTabs }): TabApps => ({
  db: (props) => <DbApp {...props} db={deps.db} />,
});

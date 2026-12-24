// App を描く部品の登録。App の名前は、cmd/kisui/main.go の apps と同じにする。

import { EditorView } from "#apps/editor/window/ui/EditorView.tsx";
import type { AppViews } from "../../../modules/apps/view.ts";

export const APP_VIEWS: AppViews = { editor: EditorView };

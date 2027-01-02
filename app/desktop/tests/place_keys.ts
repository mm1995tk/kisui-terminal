// `?` の一覧の表（place_keys.ts）と、その場所のキーの判定が合っていること：表に書いたキーを、その場所が受ける。
import { expect, it } from "vitest";

import {
  dbHistoryKey,
  dbResultKey,
  dbResultTabKey,
  dbTreeKey,
} from "#pane-apps/db-client/ui/features/keys.ts";
import { dbPickerKey } from "#pane-apps/db-client/ui/features/picker-keys.ts";
import { videoKey } from "#pane-apps/media-viewer/ui/features/media.ts";
import { imageKey } from "#pane-apps/media-viewer/ui/views/image_view.ts";
import { historyKey } from "../src/features/clipboard/history.ts";
import type { KeyLike } from "../src/features/commands/gui_keys.ts";
import { placeKeys, type Place } from "../src/features/commands/place_keys.ts";
import { proxyEditKey, proxyPanelKey } from "../src/features/proxy/keys.ts";
import {
  machineKey,
  pickerKey,
} from "../src/features/sessions/machine_list.ts";
import { settingsKey, shortcutsKey } from "../src/features/settings/keys.ts";
import { contextKey } from "../src/features/workspace_context/keys.ts";
import { press } from "./support/keys.ts";

/** ここでは確かめない場所 */
type Elsewhere =
  // 判定のファイルのテストが、Key footer と一緒に確かめる
  | "switcher"
  | "switcherTabs"
  | "emptyTab"
  | "termWindow"
  | "dbWindow"
  | "browserWindow"
  | "bookmarks"
  // 修飾キーの付いたキーだけで、表に probes が無い（list の判定は listStep、db の判定は dbEditorKey）
  | "list"
  | "db";

/** 場所ごとの、キーの判定。絞り込みのある一覧は、絞り込みが空のとき。受けないキーには null を返す */
const JUDGES: Record<
  Exclude<Place, Elsewhere>,
  (e: KeyLike, mac: boolean) => unknown
> = {
  video: videoKey,
  image: imageKey,
  machines: machineKey,
  settings: settingsKey,
  shortcuts: shortcutsKey,
  workspaceContext: contextKey,
  picker: pickerKey,
  dbPicker: dbPickerKey,
  history: (e) => historyKey(e, true),
  dbHistory: (e) => dbHistoryKey(e, true),
  dbResult: (e, mac) =>
    dbResultKey(e, mac) ?? (dbResultTabKey(e, false) || null),
  dbTree: dbTreeKey,
  proxy: proxyPanelKey,
  proxyEdit: proxyEditKey,
};

it.each(Object.entries(JUDGES))(
  "%s：表のキーは、どれも判定が受ける",
  (place, judge) => {
    const probes = placeKeys()[place as Place].rows.flatMap((r) => r.probes);
    expect(probes).not.toStrictEqual([]);
    for (const p of probes)
      for (const mac of [true, false])
        expect(judge(press(p), mac), p).not.toBeNull();
  },
);

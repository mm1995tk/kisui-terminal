// 選んだ行を見える所までスクロールする共通の処理の見張り（#600）。
import assert from "node:assert/strict";
import { readdirSync, readFileSync } from "node:fs";
import { describe, it } from "node:test";

import { appFiles } from "#apps/testFiles.ts";
import { scrollSelectedIntoView } from "./scrollSelected.ts";

describe("scrollSelectedIntoView", () => {
  it("行を block: nearest で見える所へ動かす", () => {
    const calls: unknown[] = [];
    scrollSelectedIntoView({ scrollIntoView: (a) => calls.push(a) });
    assert.deepEqual(calls, [{ block: "nearest" }]);
  });

  it("行が無くても、scrollIntoView が無くても、何もしない", () => {
    scrollSelectedIntoView(undefined);
    scrollSelectedIntoView(null);
    scrollSelectedIntoView({});
  });
});

// 各 Dialog が scrollIntoView を自分で書かない。共通の処理（scrollSelected.ts）を呼ぶ。
// 一覧の Dialog の選択は、aria-activedescendant でだけ示すと、ブラウザはスクロールしない。
describe("一覧の Dialog のスクロール", () => {
  const ui = new URL("../../ui/gui/src/ui/", import.meta.url);
  const sources = (dir: URL, base = ""): Record<string, string> => {
    const out: Record<string, string> = {};
    for (const e of readdirSync(dir, { withFileTypes: true })) {
      const name = base + e.name;
      if (e.isDirectory())
        Object.assign(out, sources(new URL(`${e.name}/`, dir), `${name}/`));
      else if (/\.tsx?$/.test(e.name) && !e.name.endsWith(".test.ts"))
        out[name] = readFileSync(new URL(e.name, dir), "utf8");
    }
    return out;
  };
  const files = sources(ui);
  for (const [f, url] of appFiles(/\.tsx$/))
    files[f] = readFileSync(url, "utf8");

  it("Dialog の一覧は createScrollSelected を呼ぶ", () => {
    const need = [
      "apps/browser/ui/BrowserWindow.tsx",
      "apps/db/ui/DbWindow.tsx",
      "main-window/sessions/AddMachine.tsx",
      "main-window/sessions/MachinePicker.tsx",
      "main-window/sessions/MachineDialog.tsx",
      "main-window/workspaces/TabMovePicker.tsx",
      "main-window/sidebar/switcher/createSwitcher.ts",
      "apps/db/ui/DbConnectionPicker.tsx",
      "apps/db/ui/DbHistoryDialog.tsx",
      "main-window/mascot/MascotDialog.tsx",
      "apps/browser/ui/BookmarkDialog.tsx",
      "main-window/workspace-context/WorkspaceContextDialog.tsx",
      "apps/db/ui/tree/DbSchemaPicker.tsx",
      "modules/clipboard-history/HistoryPanel.tsx",
    ];
    for (const f of need) {
      assert.ok(files[f], `${f} が無い`);
      assert.match(
        files[f]!,
        /createScrollSelected\(/,
        `${f} が createScrollSelected を呼んでいない`,
      );
      assert.doesNotMatch(
        files[f]!,
        /scrollIntoView/,
        `${f} が scrollIntoView を自分で書いている`,
      );
    }
  });
});

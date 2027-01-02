// 打ったキーをプログラムに渡すだけの、見えない入力欄の印（data-keys-only）。無いと、右クリックで WebView のメニューが出て
// （support/ui/behaviors/web_menu.ts）、起動の前に打ったキーも届かない（app/desktop/src/views/main_window/replay_key.ts）。
import { expect, it } from "vitest";

import { read } from "./files.ts";

it("ターミナルとエディタの見えない入力欄に、data-keys-only が付いている", () => {
  const source = (file: string) => read(file).replace(/\s+/g, " ");
  expect(source("pane-apps/terminal/ui/views/terminal_view.tsx")).toMatch(
    /class="terminal-host"[^>]*data-keys-only/,
  );
  expect(source("pane-apps/editor/gui/frontend/views/field.tsx")).toMatch(
    /class="ed-typing" data-keys-only/,
  );
});

// 打ったキーをプログラムに渡すだけの、見えない入力欄の印（data-keys-only）。無いと、右クリックで WebView のメニューが出て
// （ui-kit/behaviors/webMenu.ts）、起動の前に打ったキーも届かない（desktop/src/views/main-window/replayKey.ts）。
import { expect, it } from "vitest";

import { read } from "./files.ts";

it("ターミナルとエディタの見えない入力欄に、data-keys-only が付いている", () => {
  const source = (file: string) => read(file).replace(/\s+/g, " ");
  expect(source("apps/terminal/ui/views/TerminalView.tsx")).toMatch(
    /class="terminal-host"[^>]*data-keys-only/,
  );
  expect(source("apps/editor/gui/frontend/views/TypingField.tsx")).toMatch(
    /class="ed-typing" data-keys-only/,
  );
});

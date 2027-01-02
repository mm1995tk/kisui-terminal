// 操作（リーダー・Shortcut・メニュー）→ 画面の側。Dialog を出す・サイドバーの開閉は CommandUi に頼み、できないことは知らせに出す。
import { expect, it } from "vitest";

import { onLocal, start } from "./support/features.ts";

it.each([
  [{ id: "machine.dialog" }, "openMachines"],
  [{ id: "workspace.switch" }, "openWorkspaceSwitcher ws"],
  [{ id: "workspace.switch", arg: "tab" }, "openWorkspaceSwitcher tab"],
  [{ id: "sidebar.toggle" }, "toggleSidebar"],
  [{ id: "sidebar.resize" }, "toggleSidebarResize"],
  [{ id: "pane.resize" }, "toggleResizeMode"],
  [{ id: "help.keys" }, "openKeyList"],
] as const)("%o は、画面の側に頼む", async (command, asked) => {
  const { f, ui } = await start({ serves: onLocal(["a"]) });
  ui.length = 0;
  f.commands.runCommand(command);
  expect(ui).toStrictEqual([asked]);
});

it("ブラウザのタブを出していないときのブラウザの操作は、できないと知らせる", async () => {
  const { f } = await start({ serves: onLocal(["a"]) });
  f.commands.runCommand({ id: "browser.reload" });
  expect(f.focusError()).not.toBeNull();
});

// ファイルツリーの絵（vscode_icons.gen.ts）は、1 つの画面に何種類も並ぶ。絵の中の id（グラデーションなど）が重なると、ほかの絵の色で出るので、
// 作るとき（scripts/gen-vscode_icons.ts）に絵の名前を前に付ける。
import { expect, it } from "vitest";

import { VSCODE_ICONS } from "#pane-apps/editor/gui/frontend/views/vscode_icons.gen.ts";

it("絵の中の id は、その絵の名前で始まる", () => {
  const ids = Object.entries(VSCODE_ICONS).flatMap(([name, { body }]) =>
    [...body.matchAll(/\sid="([^"]+)"/g)].map((m) => ({ name, id: m[1]! })),
  );
  expect(ids.length).toBeGreaterThan(0);
  expect(
    ids.filter(({ name, id }) => !id.startsWith(`vsi-${name}-`)),
  ).toStrictEqual([]);
});

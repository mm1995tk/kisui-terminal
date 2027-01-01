import assert from "node:assert/strict";
import { it } from "node:test";

import type { Popup, ToEditor } from "../../schema/wire.ts";
import { pressed } from "./press.ts";

const FIND: Popup = { name: "find", at: { kind: "place", place: "head" } };

/** selectors の中の所を押して、したことを順に返す。 */
function press(...selectors: string[]): string[] {
  const did: string[] = [];
  const target = {
    closest: (selector: string) => (selectors.includes(selector) ? {} : null),
  };
  pressed({ target } as unknown as PointerEvent, [FIND], {
    settle: () => did.push("settle"),
    focus: () => did.push("focus"),
    send: (m: ToEditor) => did.push(m.t),
  });
  return did;
}

it("変換している字を確定して送ってから、ポップアップを閉じる", () => {
  assert.deepEqual(press(), ["settle", "focus", "dismiss"]);
  assert.deepEqual(press(".ed-popup"), ["settle", "focus"]);
  // 中の文章は、WebView の選択で選べるように、フォーカスを受け直さない
  assert.deepEqual(press(".ed-popup", ".ed-selectable"), ["settle"]);
});

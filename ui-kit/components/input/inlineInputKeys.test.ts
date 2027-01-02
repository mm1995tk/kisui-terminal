import { expect, test } from "vitest";

import { inlineKeyAction } from "./inlineInputKeys.ts";

test("Enter で決め、Esc でやめる", () => {
  expect(inlineKeyAction({ key: "Enter" })).toBe("submit");
  expect(inlineKeyAction({ key: "Escape" })).toBe("cancel");
});

test("変換の途中の Enter・Esc は何もしない", () => {
  expect(inlineKeyAction({ key: "Enter", isComposing: true })).toBeNull();
  expect(inlineKeyAction({ key: "Escape", isComposing: true })).toBeNull();
});

test("ほかのキーは何もしない", () => {
  expect(inlineKeyAction({ key: "a" })).toBeNull();
  expect(inlineKeyAction({ key: "Tab" })).toBeNull();
});

test("変換を確定する Enter が keyCode 229・Process で来ても、決めない", () => {
  expect(inlineKeyAction({ key: "Enter", keyCode: 229 })).toBeNull();
  expect(inlineKeyAction({ key: "Process", keyCode: 13 })).toBeNull();
  expect(inlineKeyAction({ key: "Enter", keyCode: 13 })).toBe("submit");
});

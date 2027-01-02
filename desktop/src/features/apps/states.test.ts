import { expect, test } from "vitest";

const { createEffect, createRoot } = await import("solid-js");
const { createAppStates } = await import("./states.ts");

const SQL = { name: "unexecuted SQL", what: "まだ実行していない SQL" };

test("知らせていない App は、名前も失うものも無い", () => {
  const s = createAppStates();
  expect(s.titleOf("a")).toBe("");
  expect(s.lossOf("a")).toBeUndefined();
});

test("App ごとに、最後の知らせを覚える", () => {
  const s = createAppStates();
  s.tell("a", { type: "title", title: "shop" });
  s.tell("a", { type: "holds", holds: [SQL] });
  s.tell("b", { type: "title", title: "main" });
  expect(s.titleOf("a")).toBe("shop");
  expect(s.lossOf("a")).toStrictEqual(SQL);
  expect(s.titleOf("b")).toBe("main");
  expect(s.lossOf("b")).toBeUndefined();
  s.tell("a", { type: "holds", holds: [] });
  expect(s.lossOf("a")).toBeUndefined();
  expect(s.titleOf("a")).toBe("shop");
});

test("無くなった App の知らせは忘れる", () => {
  const s = createAppStates();
  s.tell("a", { type: "holds", holds: [SQL] });
  s.tell("b", { type: "holds", holds: [SQL] });
  s.keep(new Set(["b"]));
  expect(s.lossOf("a")).toBeUndefined();
  expect(s.lossOf("b")).toStrictEqual(SQL);
});

test("同じ知らせがまた来ても、画面を描き直さない", () => {
  createRoot((dispose) => {
    const s = createAppStates();
    let runs = 0;
    createEffect(() => {
      s.lossOf("a");
      runs++;
    });
    queueMicrotask(() => {
      s.tell("a", { type: "holds", holds: [SQL] });
      s.tell("a", { type: "holds", holds: [{ ...SQL }] });
      s.keep(new Set(["a"]));
      expect(runs).toBe(2);
      dispose();
    });
  });
});

import assert from "node:assert/strict";
import { registerHooks } from "node:module";
import { test } from "node:test";

// node では solid-js がサーバー用（反応しない作り）に解決されるので、ブラウザー用に向け直す
registerHooks({
  resolve: (specifier, context, nextResolve) =>
    nextResolve(
      specifier === "solid-js" ? "solid-js/dist/solid.js" : specifier,
      context,
    ),
});
const { createEffect, createRoot } = await import("solid-js");
const { createAppStates } = await import("./states.ts");

const SQL = { name: "unexecuted SQL", what: "まだ実行していない SQL" };

test("知らせていない App は、名前も失うものも無い", () => {
  const s = createAppStates();
  assert.equal(s.titleOf("a"), "");
  assert.equal(s.lossOf("a"), undefined);
});

test("App ごとに、最後の知らせを覚える", () => {
  const s = createAppStates();
  s.tell("a", { type: "title", title: "shop" });
  s.tell("a", { type: "holds", holds: [SQL] });
  s.tell("b", { type: "title", title: "main" });
  assert.equal(s.titleOf("a"), "shop");
  assert.deepEqual(s.lossOf("a"), SQL);
  assert.equal(s.titleOf("b"), "main");
  assert.equal(s.lossOf("b"), undefined);
  s.tell("a", { type: "holds", holds: [] });
  assert.equal(s.lossOf("a"), undefined);
  assert.equal(s.titleOf("a"), "shop");
});

test("無くなった App の知らせは忘れる", () => {
  const s = createAppStates();
  s.tell("a", { type: "holds", holds: [SQL] });
  s.tell("b", { type: "holds", holds: [SQL] });
  s.keep(new Set(["b"]));
  assert.equal(s.lossOf("a"), undefined);
  assert.deepEqual(s.lossOf("b"), SQL);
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
      assert.equal(runs, 2);
      dispose();
    });
  });
});

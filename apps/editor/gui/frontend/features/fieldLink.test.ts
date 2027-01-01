import assert from "node:assert/strict";
import { describe, it } from "node:test";

import { FieldLink } from "./fieldLink.ts";
import type { ToEditor } from "../../schema/wire.ts";

function setup(value: string) {
  const sent: ToEditor[] = [];
  const typed: string[] = [];
  let escaped = 0;
  const link = new FieldLink(
    {
      value: () => value,
      onInput: (text) => typed.push(text),
      complete: (text, at, explicit) =>
        text === "none"
          ? null
          : {
              from: at - 1,
              items: [{ label: text, detail: `${explicit}`, insert: "x" }],
            },
      onEscape: () => escaped++,
    },
    (m) => sent.push(m),
  );
  return { link, sent, typed, escaped: () => escaped };
}

describe("FieldLink", () => {
  it("つながるたびに、今の字で始める", () => {
    const { link, sent } = setup("select 1");
    link.set("捨てる");
    link.start();
    link.stop();
    link.start();
    assert.deepEqual(sent, [
      { t: "fieldStart", n: 1, text: "select 1" },
      { t: "fieldStart", n: 2, text: "select 1" },
    ]);
  });

  it("欄で打った字は渡し、戻ってきた同じ字は送り返さない", () => {
    const { link, sent, typed } = setup("");
    link.start();
    link.arrived([{ t: "fieldText", n: 1, text: "a" }]);
    link.set("a");
    assert.deepEqual(typed, ["a"]);
    assert.equal(sent.length, 1);
  });

  it("外から字を替えたら、その前に打った字が後から届いても捨てる", () => {
    const { link, sent, typed } = setup("");
    link.start();
    link.set("履歴の SQL");
    assert.deepEqual(sent.at(-1), { t: "fieldSet", n: 2, text: "履歴の SQL" });
    link.arrived([{ t: "fieldText", n: 1, text: "a" }]);
    assert.deepEqual(typed, []);
    link.arrived([{ t: "fieldText", n: 2, text: "履歴の SQL;" }]);
    assert.deepEqual(typed, ["履歴の SQL;"]);
  });

  it("欄のものだけを受けて、ほかは返す", () => {
    const { link, typed } = setup("");
    link.start();
    const hello = { t: "hello", v: 1 };
    const rest = link.arrived([hello, { t: "fieldText", n: 1, text: "a" }]);
    assert.deepEqual(rest, [hello]);
    assert.deepEqual(typed, ["a"]);
  });

  it("選んだ範囲は、同じ番号の答えを待つ。切れたら undefined", async () => {
    const { link, sent } = setup("abc");
    assert.equal(await link.picked(), undefined);
    link.start();
    const [a, b] = [link.picked(), link.picked()];
    assert.deepEqual(sent.slice(1), [
      { t: "fieldPick", n: 1 },
      { t: "fieldPick", n: 2 },
    ]);
    link.arrived([{ t: "fieldPicked", n: 2, text: "abc", from: 1, to: 2 }]);
    assert.deepEqual(await b, { text: "abc", from: 1, to: 2 });
    link.stop();
    assert.equal(await a, undefined);
  });

  it("補完は、聞かれた番号で答える。候補が無ければ空で答える", () => {
    const { link, sent, escaped } = setup("");
    link.start();
    link.arrived([{ t: "fieldComplete", n: 5, text: "or", at: 2 }]);
    link.arrived([
      {
        t: "fieldComplete",
        n: 6,
        text: "none",
        at: 4,
        explicit: true,
      },
    ]);
    link.arrived([{ t: "fieldEscaped" }]);
    assert.deepEqual(sent.slice(1), [
      {
        t: "fieldOffer",
        n: 5,
        from: 1,
        items: [{ label: "or", detail: "false", insert: "x" }],
      },
      { t: "fieldOffer", n: 6, from: 4, items: [] },
    ]);
    assert.equal(escaped(), 1);
  });
});

import { describe, expect, it } from "vitest";

import { createTypeahead } from "./typeahead.ts";

/** a にいて、キーも a に届いている所から始める。 */
function start() {
  const at = { movingTo: undefined as string | undefined, shown: "a" };
  const typed: string[] = [];
  const t = createTypeahead<string>({
    movingTo: () => at.movingTo,
    shown: () => at.shown,
    replay: (k) => typed.push(`${at.shown}:${k}`),
  });
  t.focusing();
  t.focused(true);
  /** 返事が来て、id へ移り、キーを向け始めた */
  const arrive = (id: string) => {
    at.movingTo = undefined;
    at.shown = id;
    t.focusing();
  };
  return { at, t, typed, arrive };
}

describe("移っている間に打ったキー", () => {
  it("移っていなければ取らない", () => {
    const { t, typed } = start();
    expect(t.take("x")).toBe(false);
    t.focusing();
    expect(t.take("y")).toBe(false);
    t.focused(true);
    expect(typed).toStrictEqual([]);
  });

  it("返事を待つ間と、キーが届くまでの間に打ったものを、打った順に、移った先に打つ", () => {
    const { at, t, typed, arrive } = start();
    at.movingTo = "b";
    expect(t.take("1")).toBe(true);
    arrive("b");
    expect(t.take("2")).toBe(true);
    expect(typed).toStrictEqual([]);
    t.focused(true);
    expect(typed).toStrictEqual(["b:1", "b:2"]);
    expect(t.take("3")).toBe(false);
  });

  it("続けて移ったら、最後の行き先のために打ったものだけを、そこに打つ", () => {
    const { at, t, typed, arrive } = start();
    at.movingTo = "b";
    arrive("b");
    at.movingTo = "c"; // b にキーが届く前に、もう 1 つ先へ
    expect(t.take("x")).toBe(true);
    t.focused(true);
    expect(typed).toStrictEqual([]);
    arrive("c");
    t.focused(true);
    expect(typed).toStrictEqual(["c:x"]);
  });

  it("移れなかったら捨てる。あとで同じ所へ移っても打たない", () => {
    const { at, t, typed, arrive } = start();
    at.movingTo = "b";
    t.take("x");
    at.movingTo = undefined; // 断られた
    expect(t.take("y")).toBe(false);
    at.movingTo = "b";
    arrive("b");
    t.focused(true);
    expect(typed).toStrictEqual([]);
  });

  it("移らないまま終わったら、続けて何も打たなくても捨てる", () => {
    const { at, t, typed, arrive } = start();
    at.movingTo = "b";
    t.take("x");
    t.gaveUp();
    at.movingTo = "b";
    t.take("y");
    arrive("b");
    t.focused(true);
    expect(typed).toStrictEqual(["b:y"]);
  });

  it("着いた先にキーが届くのを待つ間に、次の移動が終わっても、着いた先のために打ったものは残す", () => {
    const { at, t, typed, arrive } = start();
    at.movingTo = "b";
    t.take("x");
    arrive("b");
    t.gaveUp();
    t.focused(true);
    expect(typed).toStrictEqual(["b:x"]);
  });

  it("待つ間にほかの所へ移ったら捨てる", () => {
    const { at, t, typed, arrive } = start();
    at.movingTo = "b";
    t.take("x");
    arrive("c");
    t.focused(true);
    expect(typed).toStrictEqual([]);
  });

  it("キーが届かなかったら、打たずに捨てる", () => {
    const { at, t, typed, arrive } = start();
    at.movingTo = "b";
    t.take("x");
    arrive("b");
    t.focused(false);
    expect(typed).toStrictEqual([]);
    expect(t.take("y")).toBe(false);
  });

  it("出しているターミナルのために取ったキーがある間は、待っている", () => {
    const { at, t, arrive } = start();
    expect(t.waiting()).toBe(false);
    at.movingTo = "b";
    t.take("x");
    expect(t.waiting()).toBe(false);
    arrive("b");
    expect(t.waiting()).toBe(true);
    t.focused(true);
    expect(t.waiting()).toBe(false);
  });
});

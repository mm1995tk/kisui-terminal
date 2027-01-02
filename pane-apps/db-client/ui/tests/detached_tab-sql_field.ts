// Detached Window に置いた Database tab の、SQL の入力欄のエディタ（#611）：Detached Window の画面（DetachedDbClient）の入力欄を、
// Main Window の画面（DbRelay）が kisui serve につなぐ。2 つの画面を、native 側の代わりに直につないで確かめる。
import { expect, it } from "vitest";

import { DetachedDbClient } from "../features/detached_relay-client.ts";
import { DbRelay } from "../features/detached_relay-main_window.ts";
import type { ToDetachedDb } from "../features/detached_relay-messages.ts";
import { fakeRelayTabs, settle } from "./support/relay_tabs.ts";

/** タブ d1 を Detached Window の w に置き、2 つの画面をつなぐ。got は、入力欄に届いたもの。 */
async function connect() {
  const f = fakeRelayTabs("d1");
  let receive: (m: ToDetachedDb[]) => void = () => {};
  let held = () => {};
  const relay = new DbRelay({
    os: {
      deliver: async (_label, _tab, messages) => receive(messages),
      release: async () => {},
    },
    tabs: f.tabs,
  });
  relay.moved({ tab: "d1", label: "w" });
  const client = new DetachedDbClient({
    send: async (messages) => {
      relay.fromDetached("w", "d1", messages);
      return [];
    },
    onMessages: async (h) => {
      receive = h;
      return () => {};
    },
    onHeld: async (h) => {
      held = h;
      return () => {};
    },
  });
  await client.start();
  const got: unknown[] = [];
  /** 入力欄のエディタを始める。終える関数を返す */
  const start = () =>
    client.fieldPort.start({
      onUp: () => got.push("up"),
      onDown: () => got.push("down"),
      onMessages: (ms) => got.push(...ms),
      onExit: (end) => got.push(end),
    });
  return {
    ...f,
    relay,
    port: client.fieldPort,
    got,
    start,
    held: () => held(),
  };
}

it("Main Window の画面が動かし、届いたものを順に渡す", async () => {
  const c = await connect();
  const stop = c.start();
  c.port.send(["a", "b"]);
  await settle();
  c.fields[0]!.onUp();
  c.fields[0]!.onMessages(["x"]);
  c.fields[0]!.onMessages(["y"]);
  c.fields[0]!.onExit({ code: 1, error: "e" });
  await settle();
  expect(c.got).toStrictEqual(["up", "x", "y", { code: 1, error: "e" }]);
  stop();
  await settle();
  expect(c.calls).toStrictEqual([
    ["fieldStart"],
    ["fieldSend", "a", "b"],
    ["fieldStop"],
  ]);
});

it("前に始めたものから遅れて届いたものは捨てる", async () => {
  const c = await connect();
  c.start()();
  c.start();
  await settle();
  c.fields[0]!.onMessages(["古い"]);
  c.fields[1]!.onMessages(["新しい"]);
  await settle();
  expect(c.got).toStrictEqual(["新しい"]);
});

it("状態を頼み直したら、始め直す", async () => {
  const c = await connect();
  c.start();
  await settle();
  c.held();
  await settle();
  expect(c.got).toStrictEqual(["down"]);
  expect(c.calls).toStrictEqual([
    ["fieldStart"],
    ["fieldStop"],
    ["fieldStart"],
  ]);
});

it("タブが Main Window に戻ったら終える", async () => {
  const c = await connect();
  c.start();
  await settle();
  c.relay.moved({ tab: "d1", label: null });
  expect(c.calls).toStrictEqual([["fieldStart"], ["fieldStop"]]);
});

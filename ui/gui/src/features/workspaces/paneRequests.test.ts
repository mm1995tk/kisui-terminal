// ペインの中のコマンドの頼みの読み方（paneRequests.ts）のテスト
import assert from "node:assert/strict";
import { describe, it } from "node:test";

import {
  parseDbPropose,
  parsePaneOpen,
  parsePaneRelay,
  parseWindowRun,
} from "./paneRequests.ts";

describe("pane.relay の中身", () => {
  it("形が合えば、知っている項目だけを取り出す", () => {
    assert.deepEqual(
      parsePaneRelay({
        id: "r1",
        machine: "dev",
        request: { cmd: "send", to: "foo", text: "hi", other: 1 },
      }),
      {
        id: "r1",
        machine: "dev",
        request: { cmd: "send", to: "foo", text: "hi" },
      },
    );
    assert.deepEqual(
      parsePaneRelay({
        id: "r2",
        machine: "dev",
        request: {
          cmd: "open-tab",
          workspace: "w",
          new: true,
          name: "n",
          argv: ["/bin/sh"],
        },
      })?.request,
      {
        cmd: "open-tab",
        workspace: "w",
        new: true,
        name: "n",
        argv: ["/bin/sh"],
      },
    );
  });

  it("形が違えば undefined", () => {
    for (const n of [
      null,
      { machine: "dev", request: { cmd: "list" } },
      { id: "r", request: { cmd: "list" } },
      { id: "r", machine: "dev" },
      { id: "r", machine: "dev", request: { to: "x" } },
      { id: "r", machine: "dev", request: { cmd: "keys", keys: [1] } },
      { id: "r", machine: "dev", request: { cmd: "read", lines: "3" } },
    ])
      assert.equal(parsePaneRelay(n), undefined, JSON.stringify(n));
  });
});

describe("pane.relay・pane.open の、頼んだペインと系譜", () => {
  it("頼んだペインの id と、形の合う系譜だけを取り出す", () => {
    const got = parsePaneRelay({
      id: "r1",
      machine: "dev",
      pane: "t4",
      ancestry: [
        { server: "sid", pane: "t1" },
        { pane: "t4" },
        { server: 1, pane: "t5" },
        { server: "sid" },
        "x",
      ],
      request: { cmd: "open-tab", workspace: "w", name: "n" },
    });
    assert.equal(got?.pane, "t4");
    assert.deepEqual(got?.ancestry, [
      { server: "sid", pane: "t1" },
      { pane: "t4" },
      { pane: "t5" },
    ]);
    const old = parsePaneRelay({
      id: "r2",
      machine: "dev",
      request: { cmd: "list" },
    });
    assert.equal(old?.pane, undefined);
    assert.equal(old?.ancestry, undefined);
  });
});

describe("window.run の中身", () => {
  it("形が合えば、知っている項目だけを取り出す。違えば undefined", () => {
    assert.deepEqual(
      parseWindowRun({
        id: "x1",
        pane: "t1",
        tab: "w1",
        command: "tab.rename",
        args: { tab: "a" },
        extra: 1,
      }),
      {
        id: "x1",
        pane: "t1",
        tab: "w1",
        command: "tab.rename",
        args: { tab: "a" },
      },
    );
    // pane と tab は、無ければ空
    assert.deepEqual(
      parseWindowRun({ id: "x1", command: "tab.list", args: {} }),
      {
        id: "x1",
        pane: "",
        tab: "",
        command: "tab.list",
        args: {},
      },
    );
    for (const bad of [
      null,
      { command: "tab.list", args: {} },
      { id: "x1", args: {} },
      { id: "x1", command: "tab.list" },
      { id: "x1", command: "tab.list", args: [] },
      { id: "x1", command: "tab.list", args: "a" },
    ])
      assert.equal(parseWindowRun(bad), undefined);
  });
});

describe("pane.open の中身", () => {
  const p = {
    id: "o1",
    workspace: "review",
    new: true,
    name: "reviewer",
    dir: "/src",
    argv: ["/bin/claude"],
  };
  it("形が合えばそのまま、違えば undefined", () => {
    assert.deepEqual(parsePaneOpen({ ...p, other: 1 }), p);
    for (const bad of [null, { ...p, argv: [1] }, { id: "o2" }])
      assert.equal(parsePaneOpen(bad), undefined);
  });
});

describe("db.propose の中身", () => {
  const p = { id: "d1", connection: "shop", variant: "prod", sql: "SELECT 1" };
  it("形が合えばそのまま（変種は無くてもよい）、違えば undefined", () => {
    assert.deepEqual(parseDbPropose(p), p);
    const { variant: _, ...plain } = p;
    assert.deepEqual(parseDbPropose(plain), plain);
    for (const bad of [
      null,
      { id: "d3", connection: "shop" },
      { ...p, variant: 1 },
    ])
      assert.equal(parseDbPropose(bad), undefined);
  });
});

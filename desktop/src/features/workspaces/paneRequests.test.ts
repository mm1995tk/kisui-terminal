// ペインの中のコマンドの頼みの読み方（paneRequests.ts）のテスト
import { describe, expect, it } from "vitest";

import {
  parseDbPropose,
  parsePaneOpen,
  parsePaneRelay,
  parseWindowRun,
} from "./paneRequests.ts";

describe("pane.relay の中身", () => {
  it("形が合えば、知っている項目だけを取り出す", () => {
    expect(
      parsePaneRelay({
        id: "r1",
        machine: "dev",
        request: { cmd: "send", to: "foo", text: "hi", other: 1 },
      }),
    ).toStrictEqual({
      id: "r1",
      machine: "dev",
      request: { cmd: "send", to: "foo", text: "hi" },
    });
    expect(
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
    ).toStrictEqual({
      cmd: "open-tab",
      workspace: "w",
      new: true,
      name: "n",
      argv: ["/bin/sh"],
    });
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
      expect(parsePaneRelay(n), JSON.stringify(n)).toBeUndefined();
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
    expect(got?.pane).toBe("t4");
    expect(got?.ancestry).toStrictEqual([
      { server: "sid", pane: "t1" },
      { pane: "t4" },
      { pane: "t5" },
    ]);
    const old = parsePaneRelay({
      id: "r2",
      machine: "dev",
      request: { cmd: "list" },
    });
    expect(old?.pane).toBeUndefined();
    expect(old?.ancestry).toBeUndefined();
  });
});

describe("window.run の中身", () => {
  it("形が合えば、知っている項目だけを取り出す。違えば undefined", () => {
    expect(
      parseWindowRun({
        id: "x1",
        pane: "t1",
        tab: "w1",
        command: "tab.rename",
        args: { tab: "a" },
        extra: 1,
      }),
    ).toStrictEqual({
      id: "x1",
      pane: "t1",
      tab: "w1",
      command: "tab.rename",
      args: { tab: "a" },
    });
    // pane と tab は、無ければ空
    expect(
      parseWindowRun({ id: "x1", command: "tab.list", args: {} }),
    ).toStrictEqual({
      id: "x1",
      pane: "",
      tab: "",
      command: "tab.list",
      args: {},
    });
    for (const bad of [
      null,
      { command: "tab.list", args: {} },
      { id: "x1", args: {} },
      { id: "x1", command: "tab.list" },
      { id: "x1", command: "tab.list", args: [] },
      { id: "x1", command: "tab.list", args: "a" },
    ])
      expect(parseWindowRun(bad)).toBeUndefined();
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
    expect(parsePaneOpen({ ...p, other: 1 })).toStrictEqual(p);
    for (const bad of [null, { ...p, argv: [1] }, { id: "o2" }])
      expect(parsePaneOpen(bad)).toBeUndefined();
  });
});

describe("db.propose の中身", () => {
  const p = { id: "d1", connection: "shop", variant: "prod", sql: "SELECT 1" };
  it("形が合えばそのまま（変種は無くてもよい）、違えば undefined", () => {
    expect(parseDbPropose(p)).toStrictEqual(p);
    const { variant: _, ...plain } = p;
    expect(parseDbPropose(plain)).toStrictEqual(plain);
    for (const bad of [
      null,
      { id: "d3", connection: "shop" },
      { ...p, variant: 1 },
    ])
      expect(parseDbPropose(bad)).toBeUndefined();
  });
});

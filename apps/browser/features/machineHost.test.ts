import { describe, it } from "node:test";
import assert from "node:assert/strict";

import { LOCAL } from "#gui/features/sessions/shell.ts";
import { hostNames, openedAt, placeOf } from "./machineHost.ts";

const names = hostNames([
  { target: LOCAL, label: "local" },
  { target: "me@dev.example.com", label: "dev-vm" },
  { target: "db", label: "db" },
]);
const DEV = "me@dev.example.com";

describe("hostNames", () => {
  it("名前を、ホストに書ける字にする。手元のマシンには付けない", () => {
    const of = (label: string) =>
      hostNames([
        { target: LOCAL, label: "local" },
        { target: "x", label },
      ]).get("x");
    assert.equal(of("dev-vm"), "dev-vm");
    assert.equal(of("Dev_VM 2"), "dev-vm-2");
    assert.equal(of("me@ip-10-0-1-2.internal"), "me-ip-10-0-1-2-internal");
    assert.match(of("a".repeat(200))!, /^a{40}$/);
    assert.match(of("開発用")!, /^machine-[a-z0-9]+$/);
    assert.equal(names.has(LOCAL), false);
  });
  it("同じ字になる 2 台は、行き先で見分ける。並びが変わっても同じ名前", () => {
    const a = { target: "a", label: "dev vm" };
    const b = { target: "b", label: "dev-vm" };
    const x = hostNames([a, b]);
    const y = hostNames([b, a]);
    assert.notEqual(x.get("a"), x.get("b"));
    assert.match(x.get("a")!, /^dev-vm-/);
    assert.equal(x.get("a"), y.get("a"));
    assert.equal(x.get("b"), y.get("b"));
  });
});

describe("placeOf", () => {
  it("ssh 先のタブの localhost 系は、そのマシンの名前を付けて見せる", () => {
    for (const h of ["localhost", "127.0.0.1", "[::1]", "0.0.0.0"]) {
      const url = `http://${h}:3000/a?b=1#c`;
      assert.deepEqual(placeOf(DEV, url, names), {
        target: DEV,
        url,
        shown: "http://dev-vm.localhost:3000/a?b=1#c",
      });
    }
    assert.equal(
      placeOf(DEV, "http://app.localhost:3000/", names).shown,
      "http://app.dev-vm.localhost:3000/",
    );
  });
  it("マシンの名前の付いた URL は、どのマシンのタブでも、そのマシンを指す", () => {
    for (const target of [LOCAL, DEV, "db"]) {
      assert.deepEqual(
        placeOf(target, "http://dev-vm.localhost:3000/x", names),
        {
          target: DEV,
          url: "http://localhost:3000/x",
          shown: "http://dev-vm.localhost:3000/x",
        },
      );
      assert.deepEqual(
        placeOf(target, "https://app.dev-vm.localhost/", names),
        {
          target: DEV,
          url: "https://app.localhost/",
          shown: "https://app.dev-vm.localhost/",
        },
      );
    }
  });
  it("手元のタブの localhost と、localhost 系でない URL は、そのまま", () => {
    for (const [target, url] of [
      [LOCAL, "http://localhost:3000/"],
      [LOCAL, "http://app.localhost:3000/"],
      [DEV, "https://example.com/"],
      [DEV, "http://dev-vm:3000/"],
      // 中継の届かないループバックのアドレス（殻が断る）
      [DEV, "http://127.0.0.2:3000/"],
      ["gone", "http://localhost:3000/"],
    ] as const)
      assert.deepEqual(placeOf(target, url, names), {
        target,
        url,
        shown: url,
      });
  });
});

it("openedAt は、手元の待ち受けの URL を、見せる URL と同じホストにする", () => {
  assert.equal(
    openedAt(
      "http://dev-vm.localhost:3000/a?b=1#c",
      "http://127.0.0.1:23456/a?b=1#c",
    ),
    "http://dev-vm.localhost:23456/a?b=1#c",
  );
});

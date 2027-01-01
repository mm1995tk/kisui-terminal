import { describe, it } from "node:test";
import assert from "node:assert/strict";

import { LOCAL } from "#desktop/features/sessions/native.ts";
import {
  hostNames,
  openedAt,
  placeOf,
  shownOn,
  writtenNames,
} from "./machineHost.ts";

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
  it("同じ字になるマシンを足しても、前からあるマシンの名前は変わらない", () => {
    const a = { target: "a", label: "dev vm" };
    const b = { target: "b", label: "dev-vm" };
    assert.equal(hostNames([a]).get("a"), "dev-vm");
    const both = hostNames([a, b]);
    assert.equal(both.get("a"), "dev-vm");
    assert.match(both.get("b")!, /^dev-vm-[a-z0-9]+$/);
    // 足した名前が、前に並ぶマシンの名前と同じでも、重ならない
    const c = { target: "c", label: both.get("b")! };
    assert.equal(new Set(hostNames([c, a, b]).values()).size, 3);
    // native 側に渡す名前は、どれも、読むときと同じマシンを指す
    const three = hostNames([c, a, b]);
    const written = writtenNames(three);
    assert.equal(new Set(written.map((w) => w.name)).size, written.length);
    for (const { name, target } of written)
      assert.equal(
        placeOf(LOCAL, `http://${name}.localhost:3000/`, three).target,
        target,
      );
    // 前のマシンを外したあとも、字を足した名前の URL が使える
    const url = `http://app.${both.get("b")}.localhost:3000/`;
    assert.deepEqual(placeOf(LOCAL, url, hostNames([b])), {
      target: "b",
      url: "http://app.localhost:3000/",
      shown: "http://app.dev-vm.localhost:3000/",
    });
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
      // 中継の届かないループバックのアドレス（native 側が断る）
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

it("shownOn は、URL の区切りを、ほかのマシンの名前として読まない", () => {
  assert.equal(
    shownOn(DEV, "http://db.localhost:3000/", names),
    "http://db.dev-vm.localhost:3000/",
  );
  assert.equal(
    shownOn(LOCAL, "http://db.localhost:3000/", names),
    "http://db.localhost:3000/",
  );
});

it("openedAt は、手元の待ち受けの URL を、見せる URL と同じホストにする", () => {
  assert.equal(
    openedAt(
      "http://dev-vm.localhost:3000/a?b=1#c",
      "http://127.0.0.1:23456/a?b=1#c",
    ),
    "http://dev-vm.localhost:23456/a?b=1#c",
  );
  // 名前の付かないものは、待ち受けのまま
  assert.equal(
    openedAt("http://[::]:3000/", "http://127.0.0.1:23456/"),
    "http://127.0.0.1:23456/",
  );
});

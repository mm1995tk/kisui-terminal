import { describe, expect, it } from "vitest";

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
    expect(of("dev-vm")).toBe("dev-vm");
    expect(of("Dev_VM 2")).toBe("dev-vm-2");
    expect(of("me@ip-10-0-1-2.internal")).toBe("me-ip-10-0-1-2-internal");
    expect(of("a".repeat(200))!).toMatch(/^a{40}$/);
    expect(of("開発用")!).toMatch(/^machine-[a-z0-9]+$/);
    expect(names.has(LOCAL)).toBe(false);
  });
  it("同じ字になるマシンを足しても、前からあるマシンの名前は変わらない", () => {
    const a = { target: "a", label: "dev vm" };
    const b = { target: "b", label: "dev-vm" };
    expect(hostNames([a]).get("a")).toBe("dev-vm");
    const both = hostNames([a, b]);
    expect(both.get("a")).toBe("dev-vm");
    expect(both.get("b")!).toMatch(/^dev-vm-[a-z0-9]+$/);
    // 足した名前が、前に並ぶマシンの名前と同じでも、重ならない
    const c = { target: "c", label: both.get("b")! };
    expect(new Set(hostNames([c, a, b]).values()).size).toBe(3);
    // native 側に渡す名前は、どれも、読むときと同じマシンを指す
    const three = hostNames([c, a, b]);
    const written = writtenNames(three);
    expect(new Set(written.map((w) => w.name)).size).toBe(written.length);
    for (const { name, target } of written)
      expect(
        placeOf(LOCAL, `http://${name}.localhost:3000/`, three).target,
      ).toBe(target);
    // 前のマシンを外したあとも、字を足した名前の URL が使える
    const url = `http://app.${both.get("b")}.localhost:3000/`;
    expect(placeOf(LOCAL, url, hostNames([b]))).toStrictEqual({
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
      expect(placeOf(DEV, url, names)).toStrictEqual({
        target: DEV,
        url,
        shown: "http://dev-vm.localhost:3000/a?b=1#c",
      });
    }
    expect(placeOf(DEV, "http://app.localhost:3000/", names).shown).toBe(
      "http://app.dev-vm.localhost:3000/",
    );
  });
  it("マシンの名前の付いた URL は、どのマシンのタブでも、そのマシンを指す", () => {
    for (const target of [LOCAL, DEV, "db"]) {
      expect(
        placeOf(target, "http://dev-vm.localhost:3000/x", names),
      ).toStrictEqual({
        target: DEV,
        url: "http://localhost:3000/x",
        shown: "http://dev-vm.localhost:3000/x",
      });
      expect(
        placeOf(target, "https://app.dev-vm.localhost/", names),
      ).toStrictEqual({
        target: DEV,
        url: "https://app.localhost/",
        shown: "https://app.dev-vm.localhost/",
      });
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
      expect(placeOf(target, url, names)).toStrictEqual({
        target,
        url,
        shown: url,
      });
  });
});

it("shownOn は、URL の区切りを、ほかのマシンの名前として読まない", () => {
  expect(shownOn(DEV, "http://db.localhost:3000/", names)).toBe(
    "http://db.dev-vm.localhost:3000/",
  );
  expect(shownOn(LOCAL, "http://db.localhost:3000/", names)).toBe(
    "http://db.localhost:3000/",
  );
});

it("openedAt は、手元の待ち受けの URL を、見せる URL と同じホストにする", () => {
  expect(
    openedAt(
      "http://dev-vm.localhost:3000/a?b=1#c",
      "http://127.0.0.1:23456/a?b=1#c",
    ),
  ).toBe("http://dev-vm.localhost:23456/a?b=1#c");
  // 名前の付かないものは、待ち受けのまま
  expect(openedAt("http://[::]:3000/", "http://127.0.0.1:23456/")).toBe(
    "http://127.0.0.1:23456/",
  );
});

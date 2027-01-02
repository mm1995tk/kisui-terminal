import { describe, expect, it } from "vitest";

import { type ClipboardLike, OsClipboard } from "./osClipboard.ts";

function fakeClipboard(initial = "") {
  let text = initial;
  let allow = true;
  const cb: ClipboardLike = {
    writeText: async (t) => {
      if (!allow) throw new Error("NotAllowedError");
      text = t;
    },
    readText: async () => text,
  };
  return {
    cb,
    get text() {
      return text;
    },
    set allow(v: boolean) {
      allow = v;
    },
  };
}

describe("OsClipboard", () => {
  it("書けたら OS のクリップボードに入り、読むとそれが返る", async () => {
    const f = fakeClipboard("old");
    const c = new OsClipboard(() => f.cb);
    await c.write("new");
    expect(f.text).toBe("new");
    expect(c.unwritten).toBeUndefined();
    expect(await c.read()).toBe("new");
  });

  it("断られたら覚えておき、flush で書き直す。覚えている間の貼り付けはその文字", async () => {
    const f = fakeClipboard("old");
    const errors: unknown[] = [];
    const c = new OsClipboard(
      () => f.cb,
      (e) => errors.push(e),
    );
    f.allow = false;
    await c.write("copied");
    expect(f.text).toBe("old");
    expect(c.unwritten).toBe("copied");
    expect(errors.length).toBe(1);
    expect(await c.read()).toBe("copied");

    f.allow = true;
    await c.flush();
    expect(f.text).toBe("copied");
    expect(c.unwritten).toBeUndefined();
  });

  it("discard したら書き直さず、OS のクリップボードの内容を貼る", async () => {
    const f = fakeClipboard("old");
    const c = new OsClipboard(() => f.cb);
    f.allow = false;
    await c.write("copied");
    f.allow = true;
    // ウィンドウを離れている間に、ほかのアプリでコピーした
    c.discard();
    await f.cb.writeText("other");
    await c.flush();
    expect(f.text).toBe("other");
    expect(c.unwritten).toBeUndefined();
    expect(await c.read()).toBe("other");
  });

  it("クリップボードが無ければ、読むと空", async () => {
    const c = new OsClipboard(() => undefined);
    expect(await c.read()).toBe("");
  });
});

describe("OsClipboard.write の戻り値", () => {
  it("書けたら true、断られたら false", async () => {
    const f = fakeClipboard();
    const c = new OsClipboard(() => f.cb);
    expect(await c.write("a")).toBe(true);
    f.allow = false;
    expect(await c.write("b")).toBe(false);
  });
});

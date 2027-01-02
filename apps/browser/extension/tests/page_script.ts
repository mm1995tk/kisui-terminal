// ページの中で動くスクリプト（page.js）：パスキーが通ったことだけを知らせ、ページから見える値は変えない。
// ページと、パスキーの管理の拡張機能（1Password など）が navigator.credentials を置き換えるのを真似る。
import { describe, expect, it } from "vitest";

import { read, run, settle } from "./support/extension.ts";

/**
 * Firefox の Navigator と CredentialsContainer の形をしたページ（navigator.credentials は Navigator.prototype の getter、
 * get / create は prototype の関数）。credentials は、その結果（id）と、page.js の知らせの数を返す。
 */
function page() {
  const ctx = { events: 0 };
  const go = run(ctx);
  go(`
    class CredentialsContainer {}
    CredentialsContainer.prototype.get = function (o) {
      return o && o.fail ? Promise.reject(new Error("NotAllowed")) : Promise.resolve({ id: "native" });
    };
    CredentialsContainer.prototype.create = function () { return Promise.resolve({ id: "native" }); };
    const container = new CredentialsContainer();
    class Navigator {}
    Object.defineProperty(Navigator.prototype, "credentials", { get() { return container; }, configurable: true, enumerable: true });
    var navigator = new Navigator();
    class CustomEvent { constructor(type) { this.type = type; } }
    var document = { dispatchEvent(e) { if (e.type === "kisui-terminal-passkey-success") events++; } };
  `);
  return {
    go,
    /** page.js を動かす */
    load: () => void go(read("page.js")),
    /** 式 code（credentials の呼び出し）の結果の id（断られたら "refused"）と、その間に届いた知らせの数 */
    async call(code = "navigator.credentials.get({ publicKey: {} })") {
      const before = ctx.events;
      const id = await go(code).then(
        (c: { id: string }) => c.id,
        () => "refused",
      );
      await settle(1);
      return [id, ctx.events - before];
    },
  };
}

/** パスキーの管理の拡張機能の関数：自分でパスキーを出し、もとの関数を呼ばない */
const manager = `(o) => Promise.resolve({ id: "manager" })`;

it.each([
  ["get({ publicKey: {} })", "native", 1],
  ["create({ publicKey: {} })", "native", 1],
  ["get({ password: true })", "native", 0], // パスキーでない
  ["get({ publicKey: {}, fail: true })", "refused", 0],
])("パスキーが通ったときだけ知らせる：%s", async (code, id, events) => {
  const p = page();
  p.load();
  expect(await p.call(`navigator.credentials.${code}`)).toStrictEqual([
    id,
    events,
  ]);
});

it("ページから見える値は、読むたびに変わらない", () => {
  const p = page();
  p.load();
  for (const v of ["navigator.credentials", "navigator.credentials.get"])
    expect(p.go(`${v} === ${v}`), v).toBe(true);
});

describe("パスキーの管理の拡張機能が置き換えても知らせる", () => {
  it.each([
    ["代入", `navigator.credentials.get = ${manager};`],
    [
      "入れ物への Object.defineProperty",
      `Object.defineProperty(navigator.credentials, "get", { value: ${manager}, configurable: true, writable: true });`,
    ],
    [
      "CredentialsContainer.prototype の置き換え",
      `Object.getPrototypeOf(navigator.credentials).get = ${manager};`,
    ],
    [
      "Navigator.prototype.credentials の置き換え",
      `{ const own = { get: ${manager}, create: ${manager} };
         Object.defineProperty(Object.getPrototypeOf(navigator), "credentials", { get() { return own; }, configurable: true }); }`,
    ],
  ])("%s（先に入っても、後から入っても）", async (_, install) => {
    for (const first of [true, false]) {
      const p = page();
      if (first) p.go(install);
      p.load();
      if (!first) p.go(install);
      expect(await p.call(), `先に入る：${first}`).toStrictEqual([
        "manager",
        1,
      ]);
    }
  });

  it("こちらの包みを呼び戻されても、1 回だけ知らせる（page.js が 2 回入っても）", async () => {
    const p = page();
    p.load();
    p.go(`{ const prev = navigator.credentials.get;
            navigator.credentials.get = function (o) { return prev.call(this, o); }; }`);
    p.load();
    expect(await p.call()).toStrictEqual(["native", 1]);
  });

  it("ほかの拡張機能の accessor が、こちらの getter を呼び戻しても止まる", async () => {
    const p = page();
    p.load();
    p.go(`{ const c = navigator.credentials;
            const d = Object.getOwnPropertyDescriptor(c, "get");
            Object.defineProperty(c, "get", {
              get() { const prev = d.get.call(this); return function (o) { return prev.call(this, o); }; },
              configurable: true,
            }); }`);
    expect(await p.call()).toStrictEqual(["native", 1]);
  });
});

it("受け手が入れ物そのものでない呼び方（Object.create・Proxy）も、今までどおり動かす", async () => {
  const p = page();
  p.load();
  expect(
    await p.call(`Object.create(navigator.credentials).get({ publicKey: {} })`),
  ).toStrictEqual(["native", 1]);
  // ほかの拡張機能が代入した後も、Proxy から読むと代入された関数が呼ばれる
  p.go(`navigator.credentials.get = ${manager};`);
  expect(
    await p.call(`new Proxy(navigator.credentials, {}).get({ publicKey: {} })`),
  ).toStrictEqual(["manager", 1]);
});

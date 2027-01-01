import assert from "node:assert/strict";
import { registerHooks } from "node:module";
import { describe, it } from "node:test";

import type { DbRef } from "#desktop/features/workspaces/model.ts";
import type { DbCatalog } from "#desktop/infrastructure/rpc/protocol.ts";

// node では solid-js がサーバー用（反応しない作り）に解決されるので、ブラウザー用に向け直す
registerHooks({
  resolve: (specifier, context, nextResolve) =>
    nextResolve(
      specifier === "solid-js" ? "solid-js/dist/solid.js" : specifier,
      context,
    ),
});
const { createRoot, createSignal } = await import("solid-js");
const { createDbTree } = await import("./treeController.ts");
const { PasswordCancelled, PasswordNeeded } = await import("./model.ts");
type Deps = Parameters<typeof createDbTree>[0];

const ref = (id: string): DbRef => ({
  kind: "db",
  id,
  target: "local",
  connection: "shop",
});
const CATALOG: DbCatalog = {
  schemas: [{ name: "public", tables: [] }],
  defaultSchema: "public",
  truncated: false,
};
const settle = () => new Promise((r) => setTimeout(r));

/** Tab に DB の Pane d1・d2 を並べ、木の持ち物を作る。answer は db.schema の答え。 */
function setup(opts: {
  focused?: string;
  machine?: "up" | "starting" | "down";
  answer?: (ask: boolean) => Promise<DbCatalog>;
}) {
  const asked: string[] = [];
  const [focused, focus] = createSignal(opts.focused);
  const [machine, setMachine] = createSignal(opts.machine ?? "up");
  const unused = () => assert.fail("not used");
  const deps: Deps = {
    store: undefined,
    refOf: ref,
    sessionFor: () => {
      if (machine() !== "up") throw new Error("not connected");
      return {
        request: async () => ({
          connections: [{ name: "shop", kind: "postgres" }],
          problems: [],
        }),
      } as unknown as ReturnType<Deps["sessionFor"]>;
    },
    request: (async (r: DbRef, _m: string, _p: unknown, ask = true) => {
      if (machine() !== "up") throw new Error("not connected");
      asked.push(ask ? `${r.id} ask` : r.id);
      return opts.answer ? opts.answer(ask) : CATALOG;
    }) as Deps["request"],
    shownDbTab: () => {
      const id = focused();
      return id === undefined ? undefined : { id };
    },
    visibleDbTabs: () => [ref("d1"), ref("d2")],
    machineOf: machine,
    chooseTable: unused,
    runPreview: unused,
    isRunning: () => false,
    cancelQuery: unused,
    schemaSupported: () => true,
    schemaUnsupported: () => false,
    fail: unused,
  };
  const { tree, dispose } = createRoot((dispose) => ({
    dispose,
    tree: createDbTree(deps),
  }));
  /** 送った db.schema（ask は、パスワードを人に聞いてよいもの）。読むと空になる */
  const sent = async () => {
    await settle();
    return asked.splice(0);
  };
  return { tree, focus, setMachine, sent, dispose };
}

describe("スキーマの一覧を、出したら自分で聞く", () => {
  it("キーを向けていない Pane の分も、押さなくても聞く", async () => {
    const s = setup({});
    assert.deepEqual(await s.sent(), ["d1", "d2"]);
    assert.equal(s.tree.catalogOf("d1").catalog, CATALOG);
    assert.equal(s.tree.catalogOf("d2").catalog, CATALOG);
    s.focus("d1");
    assert.deepEqual(await s.sent(), []);
    s.dispose();
  });

  it("起動の直後は、マシンにつながるのを待って聞く", async () => {
    const s = setup({ machine: "starting" });
    assert.deepEqual(await s.sent(), []);
    assert.equal(s.tree.catalogOf("d1").error, undefined);
    s.setMachine("up");
    assert.deepEqual(await s.sent(), ["d1", "d2"]);
    s.dispose();
  });

  it("つながっていなければ理由を出し、つながったら聞き直す", async () => {
    const s = setup({ machine: "down", focused: "d1" });
    assert.deepEqual(await s.sent(), []);
    assert.equal(s.tree.catalogOf("d1").error, "not connected");
    s.setMachine("up");
    assert.deepEqual(await s.sent(), ["d1 ask", "d2"]);
    assert.equal(s.tree.catalogOf("d1").error, undefined);
    assert.equal(s.tree.catalogOf("d1").catalog, CATALOG);
    s.dispose();
  });

  it("パスワードは、キーを向けた Pane の分だけ、向けたときに 1 度聞く", async () => {
    const s = setup({
      answer: (ask) =>
        Promise.reject(ask ? new PasswordCancelled() : new PasswordNeeded()),
    });
    assert.deepEqual(await s.sent(), ["d1", "d2"]);
    assert.ok(s.tree.catalogOf("d1").error);
    s.focus("d1");
    assert.deepEqual(await s.sent(), ["d1 ask"]);
    // やめたら、行き来しても、もう聞かない（「読み直す」で聞く）
    s.focus(undefined);
    s.focus("d1");
    assert.deepEqual(await s.sent(), []);
    void s.tree.reloadCatalog("d1");
    assert.deepEqual(await s.sent(), ["d1 ask"]);
    s.dispose();
  });

  it("聞かずに読んでいる間にキーを向けても、パスワードを聞く", async () => {
    let refuse = () => {};
    const s = setup({
      answer: (ask) =>
        ask
          ? Promise.resolve(CATALOG)
          : new Promise((_, no) => {
              const was = refuse;
              refuse = () => (was(), no(new PasswordNeeded()));
            }),
    });
    assert.deepEqual(await s.sent(), ["d1", "d2"]);
    s.focus("d2");
    assert.deepEqual(await s.sent(), []);
    refuse();
    assert.deepEqual(await s.sent(), ["d2 ask"]);
    assert.equal(s.tree.catalogOf("d2").catalog, CATALOG);
    s.dispose();
  });

  it("DB が断ったら、理由を出したままにし、自分では繰り返さない", async () => {
    const s = setup({ answer: () => Promise.reject(new Error("refused")) });
    assert.deepEqual(await s.sent(), ["d1", "d2"]);
    assert.equal(s.tree.catalogOf("d1").error, "refused");
    s.focus("d1");
    s.setMachine("down");
    s.setMachine("up");
    assert.deepEqual(await s.sent(), []);
    s.dispose();
  });
});

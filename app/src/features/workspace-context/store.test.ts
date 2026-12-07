// Workspace context（#607）の持ち物（store.ts）の、読むのと書き換えるのが重なったときの動き。
import assert from "node:assert/strict";
import { registerHooks } from "node:module";
import { describe, it } from "node:test";

import type { ContextItem } from "./items.ts";
import type { WorkspaceContextOs } from "./store.ts";

// node では solid-js がサーバー用（反応しない作り）に解決されるので、ブラウザー用に向け直す
registerHooks({
  resolve: (specifier, context, nextResolve) =>
    nextResolve(
      specifier === "solid-js" ? "solid-js/dist/solid.js" : specifier,
      context,
    ),
});
const { createWorkspaceContext } = await import("./store.ts");

const GID = "g0123456789";
const url = (u: string): ContextItem => ({ kind: "url", url: u, title: "" });
const A = url("https://a.example/");
const B = url("https://b.example/");
const C = url("https://c.example/");

/** 覚える先の偽物。load は、呼んだときの中身を、release を呼ぶまで返さない（遅い読み取り）。 */
function slowOs(initial: ContextItem[]) {
  const saved: Record<string, ContextItem[]> = { [GID]: initial };
  const waiting: (() => void)[] = [];
  let slow = false;
  const os: WorkspaceContextOs = {
    load: () => {
      const snapshot = structuredClone(saved);
      if (!slow) return Promise.resolve(snapshot);
      return new Promise((resolve) => waiting.push(() => resolve(snapshot)));
    },
    save: async (workspace, items) => {
      if (items.length > 0) saved[workspace] = [...items];
      else delete saved[workspace];
    },
  };
  return {
    os,
    saved,
    setSlow: (v: boolean) => (slow = v),
    release: () => waiting.splice(0).forEach((f) => f()),
  };
}

const settle = () => new Promise<void>((r) => setTimeout(r, 0));

function start(os: WorkspaceContextOs) {
  return createWorkspaceContext({
    os,
    current: () => ({ id: GID, name: "w", machine: "@local" }),
    machines: () => [],
    machineOf: () => undefined,
    openUrl: async () => {},
    openDir: async () => {},
    copyToClipboard: async () => {},
    setFocusError: () => {},
    cannot: () => {},
    focusTerminal: () => {},
  });
}

describe("Workspace context の持ち物", () => {
  it("読んでいる間に消したものは、あとから届いた古い読み取りで戻らない", async () => {
    const fake = slowOs([A, B]);
    const ctx = start(fake.os);
    ctx.openDialog();
    await settle();
    assert.deepEqual(ctx.items(), [A, B]);

    // 開き直すと、前の一覧を出したまま読み直す。その返事が届く前に A を消す
    ctx.closeDialog();
    fake.setSlow(true);
    ctx.openDialog();
    assert.equal(await ctx.remove(A), undefined);
    assert.deepEqual(ctx.items(), [B]);
    fake.release();
    await settle();
    assert.deepEqual(ctx.items(), [B]);

    // 続けて足しても、消した A は覚え直されない
    assert.equal(await ctx.add(C), undefined);
    assert.deepEqual(fake.saved[GID], [B, C]);
  });

  it("書き換えていなければ、読み直したものを出す", async () => {
    const fake = slowOs([A]);
    const ctx = start(fake.os);
    ctx.openDialog();
    await settle();
    ctx.closeDialog();
    fake.saved[GID] = [A, B];
    ctx.openDialog();
    await settle();
    assert.deepEqual(ctx.items(), [A, B]);
  });

  it("消すのが断られたものは、重ねて行った次の書き換えでも消えない", async () => {
    const saved: Record<string, ContextItem[]> = { [GID]: [A, B, C] };
    // 1 回目の save は、finish を呼ぶまで待ってから断る。2 回目からは覚える
    let failFirst: (() => void) | undefined;
    let calls = 0;
    const ctx = start({
      load: async () => structuredClone(saved),
      save: (workspace, items) => {
        if (calls++ === 0)
          return new Promise((_, reject) => {
            failFirst = () => reject(new Error("disk full"));
          });
        saved[workspace] = [...items];
        return Promise.resolve();
      },
    });
    ctx.openDialog();
    await settle();

    const first = ctx.remove(A);
    const second = ctx.remove(B);
    await settle();
    failFirst?.();
    assert.match((await first) ?? "", /disk full/);
    assert.equal(await second, undefined);
    assert.deepEqual(saved[GID], [A, C]);
    assert.deepEqual(ctx.items(), [A, C]);
  });

  it("itemsOf は、Dialog を開いていなくても、ファイルから読み直したそのワークスペースの項目を返す", async () => {
    const fake = slowOs([A]);
    const ctx = start(fake.os);
    assert.deepEqual(await ctx.itemsOf(GID), [A]);
    assert.deepEqual(await ctx.itemsOf("gzzzzzzzzzz"), []);
    // ファイルが変わっていれば、前に読んだものではなく、今のものを返す
    fake.saved[GID] = [A, B];
    assert.deepEqual(await ctx.itemsOf(GID), [A, B]);
  });

  it("itemsOf は、書き換えの途中なら、済むのを待ってから読む", async () => {
    const saved: Record<string, ContextItem[]> = { [GID]: [A, B] };
    let finish: (() => void) | undefined;
    const ctx = start({
      load: async () => structuredClone(saved),
      save: (workspace, items) =>
        new Promise((resolve) => {
          finish = () => {
            saved[workspace] = [...items];
            resolve();
          };
        }),
    });
    ctx.openDialog();
    await settle();
    const removing = ctx.remove(A);
    const reading = ctx.itemsOf(GID);
    await settle();
    finish?.();
    assert.equal(await removing, undefined);
    assert.deepEqual(await reading, [B]);
  });

  it("itemsOf は、読めなければ断る（前に読んだものでは答えない）", async () => {
    let fail = false;
    const ctx = start({
      load: async () => {
        if (fail) throw new Error("disk");
        return { [GID]: [A] };
      },
      save: async () => {},
    });
    assert.deepEqual(await ctx.itemsOf(GID), [A]);
    fail = true;
    await assert.rejects(ctx.itemsOf(GID), /disk/);
  });
});

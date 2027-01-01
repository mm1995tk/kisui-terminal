import assert from "node:assert/strict";
import { test } from "node:test";

import type { ContextItem } from "../workspace-context/items.ts";
import { GLOBAL } from "../workspace-context/items.ts";
import { addPage } from "../workspaces/membership.ts";
import {
  addEmptyWorkspace,
  dbKey,
  EMPTY_GWS,
  type GwsState,
} from "../workspaces/model.ts";
import { createAppContexts, NO_CONTEXT } from "./context.ts";

const URL_ITEM: ContextItem = {
  kind: "url",
  url: "https://example.com/spec",
  title: "Spec",
};
const PATH_ITEM: ContextItem = {
  kind: "path",
  machine: "dev",
  path: "/work",
  title: "",
};
const MEMO: ContextItem = { kind: "memo", id: "m1", title: "secret memo" };
const OTHER: ContextItem = {
  kind: "url",
  url: "https://example.com/other",
  title: "",
};

function gws(): GwsState {
  let s = addEmptyWorkspace(EMPTY_GWS, "main", "g1");
  s = addEmptyWorkspace(s, "side", "g2");
  return addPage(s, "g1", {
    kind: "db",
    id: "d1",
    target: "dev",
    connection: "shop",
  });
}

test("App は、自分のいるワークスペースのコンテキストと Global context を読める。メモと、ほかのワークスペースのものは入らない", () => {
  const items: Record<string, ContextItem[]> = {
    g1: [URL_ITEM, MEMO, PATH_ITEM],
    g2: [OTHER],
    [GLOBAL]: [OTHER],
  };
  const contextOf = createAppContexts({
    sessions: { machines: () => [{ target: "dev", label: "Dev VM" }] },
    gws,
    itemsNow: (gid) => items[gid] ?? [],
  });
  const c = contextOf(dbKey("d1"));
  assert.equal(c.workspace, "main");
  assert.deepEqual(
    c.items.map((i) => (i.kind === "url" ? i.url : i.path)),
    ["https://example.com/spec", "/work"],
  );
  assert.deepEqual(
    c.global.map((i) => i.kind === "url" && i.url),
    ["https://example.com/other"],
  );
});

test("どのワークスペースにも無い中身には、何も渡さない", () => {
  const contextOf = createAppContexts({
    sessions: { machines: () => [] },
    gws,
    itemsNow: () => [URL_ITEM],
  });
  assert.equal(contextOf(dbKey("gone")), NO_CONTEXT);
});

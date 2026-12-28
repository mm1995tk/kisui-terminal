import assert from "node:assert/strict";
import { describe, it } from "node:test";

import { createFieldPort } from "./fieldPort.ts";
import type { AppSession } from "./link.ts";

const HANDLERS = { onUp() {}, onMessages() {}, onDown() {}, onExit() {} };
const settled = () => new Promise<void>((done) => setImmediate(done));

describe("createFieldPort", () => {
  it("始めるたびに新しい id で開き、送るものと終えることには field を付けない", async () => {
    const said: unknown[] = [];
    const s = {
      state: { kind: "connected" },
      onState: () => () => {},
      onApp: () => () => {},
      request: async (method: string, params: object) => {
        said.push([method, params]);
        return { pid: 1, received: 0, view: 3 };
      },
      notifyApp: (method: string, params: object) =>
        said.push([method, params]),
    } as unknown as AppSession;
    let id = 0;
    const field = { app: "editor", name: "query.sql" };
    const port = createFieldPort(
      () => s,
      field,
      () => `${++id}`,
    );
    port.send(["捨てる"]);
    const stop = port.start(HANDLERS);
    port.send(["a"]);
    await settled();
    stop();
    port.start(HANDLERS);
    await settled();
    const at = { workspaceId: "", id: "field-1" };
    assert.deepEqual(said, [
      ["app.open", { ...at, field }],
      ["app.send", { ...at, messages: ["a"] }],
      ["app.leave", { ...at, view: 3 }],
      ["app.open", { workspaceId: "", id: "field-2", field }],
    ]);
  });
});

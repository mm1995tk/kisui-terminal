// App の中の欄（views/modules/apps/text_field.ts）の App とやりとりする口。
//
// 欄の App は、どのワークスペースのペインでもなく、この Window の画面のために動く。字は画面が持つので、手元のマシンの kisui serve に
// 頼み、見るのをやめるか、接続が切れたら終わる。start するたびに、新しい App を始める。

import { createAppPort, type AppSession } from "./link.ts";
import type { AppPort } from "./port.ts";

/** 欄として動かす App。 */
export interface FieldApp {
  /** App の名前 */
  app: string;
  /** ファイルの名前（色付けの種類を決める。その名前のファイルは読まない） */
  name: string;
}

/** 欄 field の App とやりとりする口。session は、手元のマシンの接続。 */
export function createFieldPort(
  session: () => AppSession | undefined,
  field: FieldApp,
  newId: () => string = () => crypto.randomUUID(),
): AppPort {
  let port: AppPort | undefined;
  return {
    start(handlers) {
      const p = createAppPort(session(), {
        workspaceId: "",
        id: `field-${newId()}`,
        field,
      });
      port = p;
      const stop = p.start(handlers);
      return () => {
        stop();
        if (port === p) port = undefined;
      };
    },
    send: (messages) => port?.send(messages),
  };
}

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;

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
      expect(said).toStrictEqual([
        ["app.open", { ...at, field }],
        ["app.send", { ...at, messages: ["a"] }],
        ["app.leave", { ...at, view: 3 }],
        ["app.open", { workspaceId: "", id: "field-2", field }],
      ]);
    });
  });
}

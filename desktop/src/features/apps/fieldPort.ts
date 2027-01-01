// App の中の欄（views/modules/apps/textField.ts）の App とやりとりする口。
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

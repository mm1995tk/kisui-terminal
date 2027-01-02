// App が受け持つコマンド（browser.*・db.*）を、App に渡す口。コマンドの名前とキーの割り当ては kisui の表（commands/commands.ts）にあり、
// 何をするかは App が決める。

import type { Command, CommandId } from "../commands/commands.ts";

/** 名前が `<App の種類>.` で始まるコマンド。 */
export type AppCommand<Kind extends string> = Command & {
  id: Extract<CommandId, `${Kind}.${string}`>;
};

/** App の種類ごとの、コマンドを受け持つもの。 */
export interface AppCommandRunners {
  browser: (c: AppCommand<"browser">) => void;
  db: (c: AppCommand<"db">) => void;
}

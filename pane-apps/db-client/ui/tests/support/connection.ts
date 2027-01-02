// DB の接続（db.connections の答えの 1 つ）と、それを書いた手元の PC の設定の見本。
import { LOCAL } from "#desktop/features/sessions/native.ts";
import type { DbConnection } from "#desktop/infrastructure/rpc/protocol.ts";
import {
  emptyFields,
  type LocalDbConnections,
  type LocalDbEntry,
} from "../../features/connection_form.ts";
import type { DbChoice } from "../../features/connections.ts";

/** PostgreSQL の接続 shop。違う所だけを over に書く。 */
export const dbConnection = (
  over: Partial<DbConnection> = {},
): DbConnection => ({
  name: "shop",
  kind: "postgres",
  host: "db.example",
  port: 5432,
  user: "app",
  database: "shop",
  readOnly: false,
  ...over,
});

/** 接続を選ぶ Dialog の行。手元の PC（target を渡せば、そのマシン）の接続 name。 */
export const dbChoice = (
  name: string,
  over: { target?: string; variant?: string } = {},
): DbChoice => ({
  target: over.target ?? LOCAL,
  machine: over.target ?? LOCAL,
  color: "#000",
  connection: dbConnection({ name, variant: over.variant ?? "" }),
});

const localEntry = (
  name: string,
  over: Partial<LocalDbEntry> = {},
): LocalDbEntry => ({
  ...emptyFields(),
  name,
  user: "app",
  editable: true,
  overrides: false,
  ...over,
});

/**
 * 手元の PC の設定：config.local.toml に dev・hand（Dialog で入れないキーを書いた項目）・shop（config.toml の上書き）、
 * config.toml に prod。
 */
export const localDb: LocalDbConnections = {
  local: [
    localEntry("dev"),
    localEntry("hand", { editable: false }),
    localEntry("shop", { overrides: true }),
  ],
  fixed: ["prod"],
};

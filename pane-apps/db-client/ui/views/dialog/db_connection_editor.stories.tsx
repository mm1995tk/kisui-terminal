// この PC の DB の接続を足す・直す Dialog（connection.tsx の DbConnectionEditor。接続を選ぶ Dialog の a・e）を、アプリと同じ部品・CSS・字・翻訳で出す。
// 操作は Storybook の Actions に出る。
import type { Meta, StoryObj } from "storybook-solidjs-vite";
import { fn } from "storybook/test";
import type { DbConnForm } from "../../features/connection-controller.ts";
import { editErrorLines, emptyFields } from "../../features/connection_form.ts";
import { DbConnectionEditor } from "./connection.tsx";

type Args = {
  mode: DbConnForm["mode"];
  /** 書けなかった理由を出す */
  rejected?: boolean;
  onSubmit: () => void;
  onCancel: () => void;
};

const filled = {
  ...emptyFields(),
  name: "shop",
  host: "db.example.com",
  user: "app",
  database: "shop",
  tls: "verify",
  tlsCa: "~/certs/ca.pem",
  readOnly: true,
};

const meta = {
  title: "main_window/db/DbConnectionEditor",
  args: { mode: "add", onSubmit: fn(), onCancel: fn() },
  render: (args) => (
    <DbConnectionEditor
      form={{
        mode: args.mode,
        name: args.mode === "add" ? undefined : "shop",
        fields: args.mode === "add" ? emptyFields() : filled,
        busy: false,
        errors: args.rejected
          ? editErrorLines({
              kind: "invalid",
              detail: [
                { key: "port", code: "config.err.port", args: [] },
                { key: "host", code: "gui.db.hosturl", args: [] },
              ],
            })
          : [],
      }}
      onSubmit={args.onSubmit}
      onCancel={args.onCancel}
    />
  ),
} satisfies Meta<Args>;

export default meta;
type Story = StoryObj<typeof meta>;

/** a：足す（空の入力欄）。 */
export const Add: Story = {};

/** e：直す（今の値が入る。TLS が verify なので認証局の欄も出る）。 */
export const Edit: Story = { args: { mode: "edit" } };

/** 書けなかった理由を、kisui と同じキーと理由で出している。 */
export const Rejected: Story = { args: { mode: "edit", rejected: true } };

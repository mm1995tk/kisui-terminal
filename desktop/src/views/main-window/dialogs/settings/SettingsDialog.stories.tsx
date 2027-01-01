// 設定の Dialog（SettingsDialog.tsx。Cmd+,）と、その Shortcut の Dialog（ShortcutsDialog.tsx）を、アプリと同じ部品・CSS・字・翻訳で出す。
// 見本の設定を持ち（settingsSample.ts）、変えると、その場で値と「変更済み」の印が替わる。
import type { JSX } from "solid-js";
import type { Meta, StoryObj } from "storybook-solidjs-vite";
import { fn } from "storybook/test";

import type { SettingId } from "../../../../features/settings/settings.ts";
import { T } from "../../../../i18n/index.ts";
import { KeyListDialog } from "../../../modules/commands/KeyListDialog.tsx";
import { SettingsDialog } from "./SettingsDialog.tsx";
import { createSettingsSample, SOUNDS } from "./settingsSample.ts";
import { ShortcutsDialog } from "./ShortcutsDialog.tsx";

function Demo(props: {
  /** 書けないことにする設定 */
  refuse?: SettingId;
  /** 開く前に、再起動がいる設定を変えておく */
  pending?: boolean;
}): JSX.Element {
  const s = createSettingsSample((id, v) =>
    id === props.refuse
      ? T("termSettings.err.notDir", { path: String(v) })
      : undefined,
  );
  if (props.pending) void s.write("ui-language", "en");
  return (
    <>
      <SettingsDialog
        written={s.written}
        started={s.started}
        sounds={SOUNDS}
        others={{
          shortcuts: T("settings.now.shortcuts", { n: s.added() }),
          machines: T("settings.now.machines", { n: 2 }),
          mascot: "tako",
          db: T("settings.now.db", { n: 1 }),
        }}
        onWrite={s.write}
        onOpen={fn()}
        onRestart={fn()}
        onCancel={fn()}
      />
      <KeyListDialog />
    </>
  );
}

function Shortcuts(): JSX.Element {
  const s = createSettingsSample();
  return (
    <>
      <ShortcutsDialog
        shortcuts={s.shortcuts()}
        commands={s.commands}
        writeKey={s.writeKey}
        onWrite={s.writeShortcut}
        onCancel={fn()}
      />
      <KeyListDialog />
    </>
  );
}

const meta = {
  title: "main-window/dialogs/settings/SettingsDialog",
  component: Demo,
} satisfies Meta<typeof Demo>;

export default meta;
type Story = StoryObj<typeof meta>;

/** 開いたところ。 */
export const Default: Story = {};

/** 再起動しないと効かない設定を変えたところ（一覧の下に知らせ、`R` で再起動を聞く）。 */
export const NeedsRestart: Story = { args: { pending: true } };

/** 書けない値を入れたとき（「始めるフォルダ」に何か入れると、理由が入力欄の下に出る）。 */
export const Refused: Story = { args: { refuse: "server.start_dir" } };

/** Shortcut の Dialog（`a` でキーを押して足す・Enter で操作を選び直す・`d` で消す）。 */
export const ShortcutList: Story = { render: () => <Shortcuts /> };

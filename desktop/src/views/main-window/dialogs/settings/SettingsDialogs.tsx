// 設定の画面の Dialog を並べる：設定の Dialog と、その「Shortcuts」の行から開く Shortcut の Dialog。開いているかと値は features/settings/ が持つ。
// マシン・キャラクター・DB の接続の Dialog は、もとからあるものを開く（onOpen。page.tsx）。
import {
  createEffect,
  createResource,
  createSignal,
  Show,
  type JSX,
} from "solid-js";

import {
  commandChoices,
  writeKey,
} from "../../../../features/commands/commands.ts";
import { IS_MAC } from "../../../../features/commands/guiKeys.ts";
import type { SettingsStore } from "../../../../features/settings/controller.ts";
import { T } from "../../../../i18n/index.ts";
import { SettingsDialog, type OtherDialog } from "./SettingsDialog.tsx";
import { ShortcutsDialog } from "./ShortcutsDialog.tsx";

/** 設定の画面の Dialog。開いていなければ何も出さない。 */
export function SettingsDialogs(props: {
  settings: SettingsStore;
  /** ほかの Dialog で変えるものの、今の様子（行の右に出す） */
  now: {
    machines: () => number;
    /** キャラクターを替えると変わる値（名前を読み直すため） */
    mascot: () => unknown;
    mascotName: () => Promise<string | undefined>;
    dbConnections: () => Promise<number | undefined>;
  };
  /** onOpen で開く Dialog（マシン・キャラクター）を出している */
  covered: boolean;
  onOpen: (dialog: Exclude<OtherDialog, "shortcuts">) => void;
}): JSX.Element {
  // 持ち物は作り直さないので、1 回だけ取り出す
  const { settings } = props;
  const [shortcuts, setShortcuts] = createSignal(false);
  /** ここから開いた Dialog を出している（ほかの所から開いたものは、下に隠れる理由にしない） */
  const [sent, setSent] = createSignal(false);
  createEffect(() => {
    if (!props.covered) setSent(false);
  });
  const [mascot] = createResource(
    () => settings.opened() && [props.now.mascot()],
    () => props.now.mascotName(),
  );
  const [db] = createResource(settings.opened, () => props.now.dbConnections());
  return (
    <Show when={settings.opened()}>
      <SettingsDialog
        written={settings.written()}
        started={settings.started()}
        sounds={settings.sounds()}
        others={{
          shortcuts: T("settings.now.shortcuts", {
            n: settings.addedShortcuts(),
          }),
          machines: T("settings.now.machines", { n: props.now.machines() }),
          mascot: mascot() ?? T("settings.now.none"),
          db: T("settings.now.db", { n: db() ?? 0 }),
        }}
        behind={shortcuts() || (sent() && props.covered)}
        onWrite={settings.write}
        onOpen={(d) => {
          if (d === "shortcuts") return setShortcuts(true);
          props.onOpen(d);
          setSent(true);
        }}
        onRestart={settings.restart}
        onCancel={settings.close}
      />
      <Show when={shortcuts()}>
        <ShortcutsDialog
          shortcuts={settings.shortcuts()}
          commands={commandChoices()}
          writeKey={(e) => writeKey(e, IS_MAC)}
          onWrite={settings.writeShortcut}
          onCancel={() => setShortcuts(false)}
        />
      </Show>
    </Show>
  );
}

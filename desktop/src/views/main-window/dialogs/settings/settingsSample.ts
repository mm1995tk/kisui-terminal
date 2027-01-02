// 設定の Dialog の見本のデータ（Storybook）。2 つのファイルに書いてある値を持ち、書く・消すを、native 側と同じ決まりのうち主なものだけ確かめて行う。
import { createStore, reconcile } from "solid-js/store";

import { setBrowserEnabled } from "../../../../features/commands/commands.ts";
import {
  commandChoices,
  listShortcuts,
  setUserShortcuts,
  writeKey,
} from "../../../../features/commands/shortcuts.ts";
import type {
  SettingId,
  SettingValue,
  Written,
} from "../../../../features/settings/settings.ts";

export const SOUNDS = [
  "Basso",
  "Blow",
  "Bottle",
  "Frog",
  "Funk",
  "Glass",
  "Hero",
  "Morse",
  "Ping",
  "Pop",
  "Purr",
  "Sosumi",
  "Submarine",
  "Tink",
];

type Values = Partial<Record<SettingId, Written>>;
type Shortcuts = { key: string; command: string; source: number }[];

const VALUES = (): Values => ({
  "ui-language": { base: "ja" },
  "gui.panes.gap": { base: 10 },
  "gui.browser.enabled": { local: true },
  "server.start_dir": { local: "~/work" },
});
const SHORTCUTS = (): Shortcuts => [
  { key: "Ctrl+Alt+N", command: "workspace.new", source: 0 },
];

/** 見本の設定。started は、開いたとき（起動したとき）の値。wrong は、書けないときの理由（無ければ書ける）。 */
export function createSettingsSample(
  wrong: (id: SettingId, v: SettingValue) => string | undefined = () =>
    undefined,
) {
  const [written, setWritten] = createStore<Values>(VALUES());
  const started: Partial<Record<SettingId, SettingValue>> = {
    "ui-language": "ja",
    "gui.browser.enabled": true,
  };
  const [state, setState] = createStore({
    raw: SHORTCUTS(),
    shown: [] as ReturnType<typeof listShortcuts>,
  });
  const show = () => {
    setBrowserEnabled(true);
    setUserShortcuts(state.raw, true);
    setState("shown", reconcile(listShortcuts(true), { key: "key" }));
  };
  show();
  return {
    written,
    started,
    shortcuts: () => state.shown,
    added: () => state.raw.filter((s) => s.command !== "none").length,
    commands: commandChoices(),
    writeKey: (e: Parameters<typeof writeKey>[0]) => writeKey(e, true),
    async write(id: SettingId, v: SettingValue | null) {
      const why = v === null ? undefined : wrong(id, v);
      if (why) return why;
      setWritten(id, { ...written[id], local: v ?? undefined });
      return undefined;
    },
    async writeShortcut(key: string, command: string | null) {
      const rest = state.raw.filter((s) => s.key !== key || s.source === 0);
      setState(
        "raw",
        command === null ? rest : [...rest, { key, command, source: 1 }],
      );
      show();
      return undefined;
    },
    restart() {
      for (const id of ["ui-language", "gui.browser.enabled"] as const) {
        const w = written[id];
        started[id] = w?.local ?? w?.base;
      }
      setWritten("ui-language", { ...written["ui-language"] });
      setWritten("gui.browser.enabled", { ...written["gui.browser.enabled"] });
    },
  };
}

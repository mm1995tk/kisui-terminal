import assert from "node:assert/strict";
import { afterEach, describe, it } from "node:test";

import { setUserShortcuts, shortcutCommand } from "../commands/commands.ts";
import type { Problem } from "../problem.ts";
import {
  createSettings,
  settingError,
  type SettingsFile,
  type SettingsOs,
} from "./controller.ts";
import type { SettingId, SettingValue } from "./settings.ts";

afterEach(() => setUserShortcuts([], true));

/** native 側の代わり。config.local.toml に書いたことにする。 */
function start(file: SettingsFile, os: Partial<SettingsOs> = {}) {
  const problems: (Problem | null)[] = [];
  const told: [SettingId, SettingValue | undefined][] = [];
  const settings = createSettings({
    mac: true,
    setFocusError: (p) => problems.push(p),
    changed: (id, v) => told.push([id, v]),
    os: {
      read: async () => structuredClone(file),
      write: async (id, value) => {
        const { base } = file.values[id] ?? {};
        file.values[id] = { base, local: value ?? undefined };
        return structuredClone(file);
      },
      writeShortcut: async (key, command) => {
        file.shortcuts = file.shortcuts.filter((s) => s.key !== key);
        if (command) file.shortcuts.push({ key, command, source: 1 });
        return structuredClone(file);
      },
      sounds: async () => ["Ping"],
      restart: async () => {},
      ...os,
    },
  });
  return { settings, problems, told };
}

const cmdE = {
  key: "e",
  code: "KeyE",
  ctrlKey: false,
  altKey: false,
  shiftKey: true,
  metaKey: true,
};

describe("設定の画面の持ち物", () => {
  it("開いたときに読み、書くと、値と「変わった」を知らせる。消すと config.toml の値に戻る", async () => {
    const { settings, told } = start({
      values: { "gui.sidebar.tabs-height": { base: 30 } },
      shortcuts: [],
    });
    await settings.open();
    assert.equal(settings.opened(), true);
    assert.deepEqual(settings.sounds(), ["Ping"]);
    assert.equal(
      await settings.write("gui.sidebar.tabs-height", 50),
      undefined,
    );
    assert.equal(settings.written()["gui.sidebar.tabs-height"]?.local, 50);
    await settings.write("gui.sidebar.tabs-height", null);
    assert.deepEqual(told, [
      ["gui.sidebar.tabs-height", 50],
      ["gui.sidebar.tabs-height", 30],
    ]);
  });

  it("起動したときの値を、開き直しても覚えている（再起動がいるかを決める）", async () => {
    const { settings } = start({ values: {}, shortcuts: [] });
    await settings.open();
    await settings.write("ui-language", "ja");
    settings.close();
    await settings.open();
    assert.equal(settings.started()["ui-language"], "en");
    assert.equal(settings.written()["ui-language"]?.local, "ja");
  });

  it("設定ファイルを読めなければ、開かずに理由を知らせる", async () => {
    const { settings, problems } = start(
      { values: {}, shortcuts: [] },
      {
        read: async () => {
          throw { kind: "file", detail: "config.toml:1: oops" };
        },
      },
    );
    await settings.open();
    assert.equal(settings.opened(), false);
    assert.match(problems[0]?.error ?? "", /config\.toml:1: oops/);
  });

  it("書けなければ、理由を返し、値は替えない", async () => {
    const { settings, told } = start(
      { values: {}, shortcuts: [] },
      {
        write: async () => {
          throw { kind: "notdir", detail: "~/none" };
        },
      },
    );
    await settings.open();
    assert.match(
      (await settings.write("server.start_dir", "~/none")) ?? "",
      /~\/none/,
    );
    assert.deepEqual(told, []);
  });

  it("Shortcut は、書いたらすぐに効き、消したらすぐに戻る", async () => {
    const { settings } = start({ values: {}, shortcuts: [] });
    await settings.open();
    assert.equal(shortcutCommand(cmdE, true), null);
    await settings.writeShortcut("Cmd+Shift+E", "workspace.new");
    assert.deepEqual(shortcutCommand(cmdE, true), { id: "workspace.new" });
    assert.equal(settings.addedShortcuts(), 1);
    assert.ok(settings.shortcuts().some((s) => s.key === "Cmd+Shift+E"));
    await settings.writeShortcut("Cmd+Shift+E", null);
    assert.equal(shortcutCommand(cmdE, true), null);
  });
});

describe("書けなかった理由の文", () => {
  it("native 側のどの種類も、値か場所を入れた文になる", () => {
    for (const kind of ["notdir", "notexec", "notfile", "suffix", "file"])
      assert.match(settingError({ kind, detail: "/x" }), /\/x/, kind);
    for (const id of [
      "gui.window.image",
      "gui.context.preview",
      "server.start_dir",
      "server.shell",
      "gui.browser.passkey_sites",
    ])
      assert.ok(!settingError({ kind: "form", detail: id }).includes(id), id);
    assert.match(settingError("boom"), /boom/);
  });
});

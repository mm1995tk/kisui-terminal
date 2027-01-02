// 設定の画面（SettingsDialog.tsx・ShortcutsDialog.tsx）の持ち物。開いたときに 2 つの設定ファイルを読み、変えたものを config.local.toml に書く。
// 書いたあとの効かせ方：
// - 読むたびに見る設定（通知の音・メモのプレビュー・ターミナルの始め方）は、書くだけでよい。
// - Shortcut は、ここで入れ替える。
// - Pane のすき間と背景の画像は、どの Window にも要るので、native 側が知らせ、各 Window の画面が読み直す（index.tsx）。
// - タブの一覧の高さは、Main Window の画面に渡す（changed）。
// - 残り（言語・内蔵ブラウザ）は、再起動がいる（settings.ts の restart）。
import { createSignal } from "solid-js";

import { T } from "../../i18n/index.ts";
import {
  listShortcuts,
  setUserShortcuts,
  type UserShortcut,
} from "../commands/commands.ts";
import type { ReportProblem } from "../problem.ts";
import {
  settingSections,
  valueOf,
  type SettingId,
  type SettingValue,
  type Written,
} from "./settings.ts";
import type { Problem } from "../problem.ts";

/** 設定の画面に出すもの（native 側の config_settings.rs の Settings）。 */
export interface SettingsFile {
  /** 2 つのファイルに書いてある値。どちらにも書いていない設定は無い */
  values: Partial<Record<SettingId, Written>>;
  /** 設定で足した Shortcut（GuiConfig の shortcuts と同じ形） */
  shortcuts: UserShortcut[];
}

/** native 側が書けなかった理由（config_settings.rs の SettingError）。 */
export interface SettingError {
  kind: "form" | "notdir" | "notexec" | "notfile" | "suffix" | "file";
  /** form は設定の名前、file は場所を含む説明、ほかは書こうとした値 */
  detail: string;
}

/** 設定の画面が、外（Tauri の native 側）に頼むこと。書けなければ SettingError で reject する。 */
export interface SettingsOs {
  read(): Promise<SettingsFile>;
  /** config.local.toml に書く（null なら、そこから消す）。書いたあとの read と同じものを返す */
  write(id: SettingId, value: SettingValue | null): Promise<SettingsFile>;
  /** config.local.toml の [gui.shortcuts] に書く（null なら、そこから消す） */
  writeShortcut(key: string, command: string | null): Promise<SettingsFile>;
  /** 選べる通知の音の名前 */
  sounds(): Promise<string[]>;
  /** kisui-terminal を再起動する */
  restart(): Promise<void>;
}

/** 設定ごとの、書き方が違うときの文。書いていない設定（決まった値から選ぶもの）は、画面からは起きない。 */
const FORM_ERRORS: Partial<Record<SettingId, Parameters<typeof T>[0]>> = {
  "gui.window.image": "settings.err.image",
  "gui.context.preview": "settings.err.preview",
  "server.start_dir": "termSettings.err.startDir",
  "server.shell": "termSettings.err.shell",
  "gui.browser.passkey_sites": "settings.err.passkey",
};

/** native 側が書けなかった理由を、画面に出す文にする（native 側から来たもの以外も受ける）。 */
export function settingError(e: unknown): string {
  if (typeof e !== "object" || e === null || !("kind" in e))
    return T("settings.err.write", { error: String(e) });
  const { kind, detail } = e as SettingError;
  switch (kind) {
    case "form": {
      const key = FORM_ERRORS[detail as SettingId];
      return key ? T(key) : T("settings.err.write", { error: String(detail) });
    }
    case "notdir":
      return T("termSettings.err.notDir", { path: detail });
    case "notexec":
      return T("termSettings.err.notExec", { path: detail });
    case "notfile":
      return T("settings.err.notFile", { path: detail });
    case "suffix":
      return T("settings.err.suffix", { site: detail });
    default:
      return T("settings.err.write", { error: String(detail) });
  }
}

/** createSettings が返す、設定の画面の持ち物。 */
export type SettingsStore = ReturnType<typeof createSettings>;

/** 設定の画面の持ち物を作る。 */
export function createSettings(deps: {
  os: SettingsOs;
  mac: boolean;
  setFocusError: ReportProblem;
  /** 設定 id の、今効く値が変わった（書いていなければ undefined） */
  changed: (id: SettingId, value: SettingValue | undefined) => void;
}) {
  const { os, mac } = deps;
  const items = settingSections([]).flatMap((s) => s.items);
  const [file, setFile] = createSignal<SettingsFile>({
    values: {},
    shortcuts: [],
  });
  const [sounds, setSounds] = createSignal<readonly string[]>([]);
  const [opened, setOpened] = createSignal(false);
  /** 起動したときの値（再起動がいるかを、今の値と比べて決める） */
  const started = os.read().then(
    (f) => valuesOf(f),
    () => undefined,
  );
  const [atStart, setAtStart] = createSignal<
    Partial<Record<SettingId, SettingValue>>
  >({});

  function valuesOf(f: SettingsFile) {
    const out: Partial<Record<SettingId, SettingValue>> = {};
    for (const s of items) out[s.id] = valueOf(s, f.values[s.id] ?? {});
    return out;
  }

  /** 設定の Dialog を開く。設定ファイルを読めなければ、開かずに理由を知らせる。 */
  async function open() {
    try {
      const [f, names, start] = await Promise.all([
        os.read(),
        os.sounds().catch(() => []),
        started,
      ]);
      setFile(f);
      setSounds(names);
      setAtStart(start ?? valuesOf(f));
      setOpened(true);
    } catch (e) {
      deps.setFocusError({
        title: T("settings.err.read"),
        error: settingError(e),
      });
    }
  }

  /** 設定を 1 つ書く（null なら消す）。書けなかったら、理由を返す。 */
  async function write(
    id: SettingId,
    value: SettingValue | null,
  ): Promise<string | undefined> {
    try {
      const f = await os.write(id, value);
      setFile(f);
      deps.changed(id, f.values[id]?.local ?? f.values[id]?.base);
    } catch (e) {
      return settingError(e);
    }
  }

  /** Shortcut を 1 つ書き（null なら消す）、すぐに効かせる。書けなかったら、理由を返す。 */
  async function writeShortcut(
    key: string,
    command: string | null,
  ): Promise<string | undefined> {
    try {
      const f = await os.writeShortcut(key, command);
      // 書いてある Shortcut の間違いは、起動のときに知らせてある
      setUserShortcuts(f.shortcuts, mac);
      setFile(f);
    } catch (e) {
      return settingError(e);
    }
  }

  return {
    opened,
    open,
    close: () => setOpened(false),
    /** 2 つのファイルに書いてある値 */
    written: () => file().values,
    started: atStart,
    sounds,
    write,
    /** この OS の Shortcut の全部（既定のものと、設定で足したもの） */
    shortcuts: () => {
      file();
      return listShortcuts(mac);
    },
    /** 設定で足した Shortcut の数（既定の Shortcut を消しているだけのものは除く） */
    addedShortcuts: () =>
      file().shortcuts.filter((s) => s.command !== "none").length,
    writeShortcut,
    restart: () =>
      void os.restart().catch((e: unknown) =>
        deps.setFocusError({
          title: T("settings.err.restart"),
          error: String(e),
        }),
      ),
  };
}

if (import.meta.vitest) {
  const { afterEach, describe, expect, it } = import.meta.vitest;
  const { shortcutCommand } = await import("../commands/commands.ts");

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
      expect(settings.opened()).toBe(true);
      expect(settings.sounds()).toStrictEqual(["Ping"]);
      expect(
        await settings.write("gui.sidebar.tabs-height", 50),
      ).toBeUndefined();
      expect(settings.written()["gui.sidebar.tabs-height"]?.local).toBe(50);
      await settings.write("gui.sidebar.tabs-height", null);
      expect(told).toStrictEqual([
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
      expect(settings.started()["ui-language"]).toBe("en");
      expect(settings.written()["ui-language"]?.local).toBe("ja");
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
      expect(settings.opened()).toBe(false);
      expect(problems[0]?.error ?? "").toMatch(/config\.toml:1: oops/);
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
      expect(
        (await settings.write("server.start_dir", "~/none")) ?? "",
      ).toMatch(/~\/none/);
      expect(told).toStrictEqual([]);
    });

    it("Shortcut は、書いたらすぐに効き、消したらすぐに戻る", async () => {
      const { settings } = start({ values: {}, shortcuts: [] });
      await settings.open();
      expect(shortcutCommand(cmdE, true)).toBeNull();
      await settings.writeShortcut("Cmd+Shift+E", "workspace.new");
      expect(shortcutCommand(cmdE, true)).toStrictEqual({
        id: "workspace.new",
      });
      expect(settings.addedShortcuts()).toBe(1);
      expect(
        settings.shortcuts().some((s) => s.key === "Cmd+Shift+E"),
      ).toBeTruthy();
      await settings.writeShortcut("Cmd+Shift+E", null);
      expect(shortcutCommand(cmdE, true)).toBeNull();
    });
  });

  describe("書けなかった理由の文", () => {
    it("native 側のどの種類も、値か場所を入れた文になる", () => {
      for (const kind of ["notdir", "notexec", "notfile", "suffix", "file"])
        expect(settingError({ kind, detail: "/x" }), kind).toMatch(/\/x/);
      for (const id of [
        "gui.window.image",
        "gui.context.preview",
        "server.start_dir",
        "server.shell",
        "gui.browser.passkey_sites",
      ])
        expect(
          !settingError({ kind: "form", detail: id }).includes(id),
          id,
        ).toBeTruthy();
      expect(settingError("boom")).toMatch(/boom/);
    });
  });
}

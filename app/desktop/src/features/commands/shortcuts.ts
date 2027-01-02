// Shortcut（リーダーを通さず 1 回で押せるキー）。コマンドの表（commands.ts）の既定のものと、設定ファイルで足したもの
// （[gui.shortcuts]。docs/key-design.md の 4.3）を合わせて、今効くものを決める。設定の画面が並べる一覧と、書き方もここ。
// 押したキーを Shortcut として受けるのは key_route.ts。DOM には触らない。

import { isComposingKey } from "#support/ui/ime.ts";
import { T } from "../../i18n/index.ts";
import {
  isLeaderKey,
  LEADER,
  LEADER_SHORTCUT,
  outsideLeaves,
  shortcutOf,
  type Command,
  type Leaf,
  type Node,
} from "./commands.ts";
import type { KeyLike } from "./gui_keys.ts";
import {
  isKey,
  isModifierOnly,
  matchSpec,
  parseSpec,
  type KeySpec,
} from "./keyspec.ts";

interface ShortcutEntry {
  spec: string;
  command: Command;
  inPane: boolean;
  /** 内蔵ブラウザのタブを出しているときだけ受ける（葉の shortcutInBrowser） */
  inBrowser: boolean;
  /** 押しっぱなしの繰り返しを受けるか（葉の repeat） */
  repeat: boolean;
}

/** 葉の既定の Shortcut（この OS のもの）を集める。 */
function collect(
  list: readonly Node[],
  mac: boolean,
  out: ShortcutEntry[],
): ShortcutEntry[] {
  for (const n of list) {
    if (n.type === "group") {
      collect(n.children, mac, out);
      continue;
    }
    const spec = shortcutOf(n.shortcut, mac);
    if (spec)
      out.push({
        spec,
        command: n.run,
        inPane: !!n.shortcutInPane,
        inBrowser: !!n.shortcutInBrowser,
        repeat: !!n.repeat,
      });
  }
  return out;
}

/** 設定で足した Shortcut か、使えるコマンド（outsideLeaves）が替わったら、作り直す */
const shortcutCache = new Map<
  boolean,
  {
    leaves: readonly Leaf[];
    list: { spec: KeySpec; entry: ShortcutEntry }[];
  }
>();

/** この OS の Shortcut。ブラウザを出しているときだけのもの（inBrowser）を先に並べる（同じキーのほかの Shortcut より先に受けるため）。 */
export function shortcuts(mac: boolean) {
  const leaves = outsideLeaves();
  let v = shortcutCache.get(mac);
  if (v?.leaves !== leaves) {
    // 同じキーは、設定で足した Shortcut が既定のものに勝つ
    // 木の葉と、木の外の葉（ペインの直接の操作など）の両方
    const all = collect([...LEADER, ...leaves], mac, [])
      .map((entry) => ({ spec: parseSpec(entry.spec), entry }))
      .filter(({ spec }) => !userEntries.some((u) => sameSpec(u.spec, spec)));
    const user = userEntries.flatMap((u) =>
      u.command
        ? [
            {
              spec: u.spec,
              entry: {
                spec: u.text,
                command: u.command,
                inPane: false,
                inBrowser: false,
                repeat: u.repeat,
              },
            },
          ]
        : [],
    );
    const list = [
      ...all.filter(({ entry }) => entry.inBrowser),
      ...all.filter(({ entry }) => !entry.inBrowser),
      ...user,
    ];
    v = { leaves, list };
    shortcutCache.set(mac, v);
  }
  return v.list;
}

/** 内蔵ブラウザのページに渡す、ページにキーがあっても受けるキー（browser.rs の KeySpec）。 */
export interface InterceptKey extends KeySpec {
  /** リーダー（押したあとのキーも続けて受ける） */
  enter: boolean;
}

/** ページにキーがある間も受けるキー：リーダーと、すべての Shortcut。 */
export function interceptKeys(mac: boolean): InterceptKey[] {
  const leader = shortcutOf(LEADER_SHORTCUT, mac);
  return [
    ...(leader ? [{ ...parseSpec(leader), enter: true }] : []),
    ...shortcuts(mac).map(({ spec }) => ({ ...spec, enter: false })),
  ];
}

/**
 * e が当たる、リーダーを通さない Shortcut のコマンド。無ければ null。
 * ブラウザを出しているときだけの Shortcut（shortcutInBrowser）は見ない（route が受ける）。
 */
export function shortcutCommand(e: KeyLike, mac: boolean): Command | null {
  for (const { spec, entry } of shortcuts(mac))
    if (!entry.inBrowser && matchSpec(e, spec)) return entry.command;
  return null;
}

// ---- 設定ファイルで足す Shortcut ----

/** 設定ファイルに書いた Shortcut 1 つ（native 側の ConfigShortcut）。command は「コマンドの名前」か「名前:引数」、既定の Shortcut を消すなら none。 */
export interface UserShortcut {
  key: string;
  command: string;
  /** どのファイルに書いたか（0 が config.toml、1 が config.local.toml）。省くと 0 */
  source?: number;
}

interface UserEntry {
  /** 書いたとおりのキー（`?` の一覧に出す） */
  text: string;
  spec: KeySpec;
  /** 動かすコマンド。無ければ（none）、同じキーの既定の Shortcut を消すだけ */
  command?: Command;
  repeat: boolean;
  /** 一覧で行を決める鍵（`id` か `id:引数`） */
  name?: string;
  /** どのファイルに書いたか（大きいほど後で、同じキーならそちらが勝つ） */
  source: number;
}

let userEntries: UserEntry[] = [];

/** コマンドの名前（`id` か `id:引数`）。 */
export function commandName(c: Command): string {
  return c.arg === undefined ? c.id : `${c.id}:${c.arg}`;
}

/** 木の中の葉を、コマンドの名前で引けるようにしたもの。 */
function leavesByName(list: readonly Node[], out = new Map<string, Leaf>()) {
  for (const n of list) {
    if (n.type === "group") leavesByName(n.children, out);
    else if (!out.has(commandName(n.run))) out.set(commandName(n.run), n);
  }
  return out;
}

const MODIFIER_NAMES: Record<string, string> = {
  cmd: "Cmd",
  command: "Cmd",
  ctrl: "Ctrl",
  control: "Ctrl",
  shift: "Shift",
  alt: "Alt",
  option: "Alt",
};

/** 書いたキーを parseSpec の書き方にそろえる（修飾キーの大文字小文字・別名を許す）。読めなければ throw。 */
function parseUserKey(text: string): KeySpec {
  let s = text.trim();
  // キーが + 自身（"Ctrl++"）のとき
  const keyIsPlus = s.endsWith("+");
  if (keyIsPlus) s = s.slice(0, -1).replace(/\+$/, "");
  const parts = s === "" ? [] : s.split("+");
  const keyPart = keyIsPlus ? "+" : (parts.pop() ?? "");
  if (!keyPart) throw new Error(T("shortcut.err.noKey"));
  const mods = parts.map((m) => {
    const name = MODIFIER_NAMES[m.trim().toLowerCase()];
    if (!name) throw new Error(T("shortcut.err.modifier", { m }));
    return name;
  });
  let name = keyPart;
  if (keyPart.length > 1) {
    name = KEY_NAMES[keyPart.toLowerCase()];
    if (!name) throw new Error(T("shortcut.err.key", { key: keyPart }));
  }
  const spec = parseSpec([...mods, name].join("+"));
  if (!spec.ctrl && !spec.alt && !spec.meta)
    throw new Error(T("shortcut.err.needModifier"));
  return spec;
}

/** キーの名前（最後の部分）。大文字小文字を問わず、この書き方にそろえる。1 文字は字・数字・記号。 */
const KEY_NAMES: Record<string, string> = {
  enter: "Enter",
  tab: "Tab",
  escape: "Escape",
  esc: "Escape",
  backspace: "Backspace",
  space: "Space",
  arrowleft: "ArrowLeft",
  left: "ArrowLeft",
  arrowright: "ArrowRight",
  right: "ArrowRight",
  arrowup: "ArrowUp",
  up: "ArrowUp",
  arrowdown: "ArrowDown",
  down: "ArrowDown",
  ...Object.fromEntries(
    Array.from({ length: 12 }, (_, i) => [`f${i + 1}`, `F${i + 1}`]),
  ),
};

/** 同じキーに当たるか。+ と = は同じキーで、Shift も見ない（matchSpec と同じ） */
function sameSpec(a: KeySpec, b: KeySpec): boolean {
  const plus = (s: KeySpec) => s.key === "+" || s.key === "=";
  return (
    a.ctrl === b.ctrl &&
    a.alt === b.alt &&
    a.meta === b.meta &&
    (plus(a) ? plus(b) : a.key === b.key && a.shift === b.shift)
  );
}

/**
 * 設定ファイルの Shortcut を受け入れる。読めたものだけを使い、読めなかったものの理由を返す（呼んだ側が Notice に出す。起動は止めない）。
 * 同じキーの既定の Shortcut は、設定のほうが勝つ（既定の Shortcut を消すだけなら command に none）。
 * setBrowserEnabled のあとに呼ぶ（内蔵ブラウザを使わないときの browser.* は、使えるコマンドに入らない）。
 */
export function setUserShortcuts(list: UserShortcut[], mac: boolean): string[] {
  const problems: string[] = [];
  const leaves = leavesByName([...LEADER, ...outsideLeaves()]);
  const out: UserEntry[] = [];
  const leader = parseSpec(shortcutOf(LEADER_SHORTCUT, mac) ?? "Ctrl+Shift+K");
  for (const { key, command, source = 0 } of list) {
    const where = `gui.shortcuts."${key}"`;
    let spec: KeySpec;
    try {
      spec = parseUserKey(key);
    } catch (e) {
      problems.push(`${where}: ${e instanceof Error ? e.message : String(e)}`);
      continue;
    }
    if (sameSpec(spec, leader)) {
      problems.push(`${where}: ${T("shortcut.err.leader")}`);
      continue;
    }
    let entry: UserEntry;
    if (command === "none") {
      entry = { text: key, spec, repeat: false, source };
    } else {
      const leaf = leaves.get(command);
      if (!leaf) {
        problems.push(`${where}: ${T("shortcut.err.noCommand", { command })}`);
        continue;
      }
      entry = {
        text: key,
        spec,
        command: leaf.run,
        repeat: !!leaf.repeat,
        name: command,
        source,
      };
    }
    // 同じキーは、後のファイル（config.local.toml）が勝つ。同じファイルに 2 回書いたら間違い
    const at = out.findIndex((o) => sameSpec(o.spec, spec));
    if (at < 0) out.push(entry);
    else if (out[at].source === source)
      problems.push(`${where}: ${T("shortcut.err.twice")}`);
    else if (out[at].source < source) out[at] = entry;
  }
  userEntries = out;
  shortcutCache.clear();
  return problems;
}

/** 葉 n の、この OS の既定の Shortcut。設定で同じキーを書いてあれば、もう効かないので undefined。 */
export function defaultShortcut(n: Leaf, mac: boolean): string | undefined {
  const own = shortcutOf(n.shortcut, mac);
  return own && !userEntries.some((u) => sameSpec(u.spec, parseSpec(own)))
    ? own
    : undefined;
}

/** コマンド name（commandName の書き方）に、設定で足した Shortcut（書いたとおりのキー）。 */
export function addedShortcuts(name: string): string[] {
  return userEntries.filter((u) => u.name === name).map((u) => u.text);
}

/** 設定の画面（Shortcuts の Dialog）に並べる Shortcut 1 つ。 */
export interface ListedShortcut {
  /** 書いたとおりのキー */
  key: string;
  /** コマンドの名前。既定の Shortcut を消しているだけなら none */
  command: string;
  /** 操作の名前（`?` の一覧と同じ） */
  label: string;
  /** どこで決めたか。無ければ既定の Shortcut */
  source?: number;
}

/** この OS の Shortcut を、既定のものと設定で足したものを合わせて並べる（既定のものが先）。 */
export function listShortcuts(mac: boolean): ListedShortcut[] {
  const leaves = leavesByName([...LEADER, ...outsideLeaves()]);
  const label = (name: string) => leaves.get(name)?.label ?? "";
  // 同じキーが、ブラウザを出している間だけ別の操作になるものは、1 行にまとめる（設定で同じキーを書くと、両方に代わるため）
  const byDefault: { key: string; command: string; label: string }[] = [];
  for (const e of collect([...LEADER, ...outsideLeaves()], mac, [])) {
    const command = commandName(e.command);
    const same = byDefault.find((d) => d.key === e.spec);
    if (same) same.label += ` / ${label(command)}`;
    else byDefault.push({ key: e.spec, command, label: label(command) });
  }
  return [
    ...byDefault.filter(({ key }) => {
      const spec = parseSpec(key);
      return !userEntries.some((u) => sameSpec(u.spec, spec));
    }),
    ...userEntries.map((u) => {
      const was = byDefault.find((d) => sameSpec(parseSpec(d.key), u.spec));
      const name = u.name ?? "none";
      return {
        key: u.text,
        command: name,
        label: u.name ? label(u.name) : (was?.label ?? ""),
        source: u.source,
      };
    }),
  ];
}

/** Shortcut を付けられるコマンドの名前と、操作の名前。 */
export function commandChoices(): { command: string; label: string }[] {
  return [...leavesByName([...LEADER, ...outsideLeaves()])].map(
    ([command, l]) => ({ command, label: l.label }),
  );
}

/**
 * 押したキーを、設定ファイルに書く書き方（"Cmd+Shift+D"）にする。修飾キーだけを押している間は null。
 * Shortcut にできないキー（修飾キーが無い・リーダーと同じ）は、理由を error に入れて返す。
 */
export function writeKey(
  e: KeyLike,
  mac: boolean,
): { key: string; error?: string } | null {
  if (isComposingKey(e) || isModifierOnly(e)) return null;
  const c = e.code ?? "";
  // Option や Shift で字が替わるキーは、物理キーの字で書く（字のまま打てるなら、その字。配列が違うと、物理キーの字とは違う）
  const letter = /^[a-z]$/i.test(e.key)
    ? e.key
    : (/^Key([A-Z])$/.exec(c)?.[1] ?? /^Digit(\d)$/.exec(c)?.[1]);
  // + と = は、Shift の有る無しを見ないので（matchSpec）、= だけで書く
  const plus = !letter && isKey(e, "=");
  const name = plus ? "=" : (letter ?? (c === "Space" ? "Space" : e.key));
  const key = [
    e.metaKey && "Cmd",
    e.ctrlKey && "Ctrl",
    e.altKey && "Alt",
    e.shiftKey && !plus && "Shift",
    name.length === 1 ? name.toUpperCase() : name,
  ]
    .filter(Boolean)
    .join("+");
  let spec: KeySpec;
  try {
    spec = parseUserKey(key);
  } catch (err) {
    return { key, error: err instanceof Error ? err.message : String(err) };
  }
  if (isLeaderKey(e, mac)) return { key, error: T("shortcut.err.leader") };
  // 設定に、同じキーを別の書き方（"ctrl+n"）で書いてあれば、その書き方で書く（2 つに分かれないように）
  const same = userEntries.find((u) => sameSpec(u.spec, spec));
  return { key: same?.text ?? key };
}

if (import.meta.vitest) {
  const { afterEach, describe, expect, it } = import.meta.vitest;
  const { setBrowserEnabled } = await import("./commands.ts");
  const { press } = await import("../../../tests/support/keys.ts");

  const reset = () => {
    setBrowserEnabled(false);
    setUserShortcuts([], false);
  };
  afterEach(reset);

  const run = (keys: string, mac = false) => shortcutCommand(press(keys), mac);

  it("既定の Shortcut は、リーダーの木の葉（中の段も）と、木の外の葉のもの。この OS のものだけが効く", () => {
    for (const [mac, other, id] of [
      ["Cmd+Shift+W", "Ctrl+Shift+W", "workspace.switch"],
      ["Cmd+0", "Ctrl+0", "scale"],
      ["Cmd+r", "Ctrl+Shift+R", "pane.resize"],
    ] as const) {
      expect(run(mac, true)?.id).toBe(id);
      expect(run(other)?.id).toBe(id);
      expect(run(other, true)).toBeNull();
      expect(run(mac)).toBeNull();
    }
  });

  it("shortcutCommand は、ブラウザを出している間だけの Shortcut を見ない（リサイズモードを出る Cmd+R が取られない）", () => {
    setBrowserEnabled(true);
    expect(run("Cmd+r", true)?.id).toBe("pane.resize");
    expect(run("Cmd+f", true)).toBeNull();
  });

  it("内蔵ブラウザのページには、リーダー（続くキーも受ける）と、すべての Shortcut を渡す。ページのコピー・貼り付けは渡さない", () => {
    setBrowserEnabled(true);
    setUserShortcuts([{ key: "Ctrl+Alt+N", command: "workspace.new" }], true);
    const keys = interceptKeys(true);
    expect(keys.filter((k) => k.enter)).toStrictEqual([
      { ...parseSpec("Cmd+K"), enter: true },
    ]);
    for (const s of ["Cmd+Shift+W", "Cmd+D", "Cmd+F", "Ctrl+Alt+N"])
      expect(keys).toContainEqual({ ...parseSpec(s), enter: false });
    for (const s of ["Cmd+C", "Cmd+V"])
      expect(keys).not.toContainEqual({ ...parseSpec(s), enter: false });
  });

  describe("設定で足す Shortcut（[gui.shortcuts]）", () => {
    it.each([
      ["Ctrl+Alt+N", "workspace.new", "Ctrl+Alt+n"],
      // 修飾キーとキーの名前は、大文字小文字を問わず、別名でもよい
      ["control+option+n", "workspace.new", "Ctrl+Alt+n"],
      ["Ctrl+Alt+enter", "workspace.new", "Ctrl+Alt+Enter"],
      ["Ctrl+Alt+Left", "workspace.new", "Ctrl+Alt+ArrowLeft"],
      ["Ctrl+Alt+f5", "workspace.new", "Ctrl+Alt+F5"],
      // 引数
      ["Alt+J", "pane.focus:down", "Alt+j"],
      ["Ctrl+Alt+1", "workspace.nth:0", "Ctrl+Alt+1"],
      // + と = は同じキーで、Shift を見ない
      ["Ctrl++", "tab.new", "Ctrl+="],
      ["Ctrl+Shift++", "tab.new", "Ctrl+="],
      ["Ctrl+=", "tab.new", "Ctrl+Shift++"],
    ])("%s = %s は、%s で動く", (key, command, keys) => {
      expect(setUserShortcuts([{ key, command }], false)).toStrictEqual([]);
      const got = run(keys);
      expect(got && commandName(got)).toBe(command);
    });

    it.each([
      ["Ctrl+Alt+X", "nothing.here", /nothing\.here/],
      ["Hyper+X", "workspace.new", /Hyper/],
      ["Ctrl+Alt+Foo", "workspace.new", /Foo/],
      ["", "workspace.new", new RegExp(T("shortcut.err.noKey"))],
      // 修飾キーが無い・Shift だけでは、字が打てなくなる
      ["Shift+J", "workspace.new", /Shift\+J/],
      ["Ctrl+Shift+K", "workspace.new", new RegExp(T("shortcut.err.leader"))],
      // 内蔵ブラウザを使わないときの browser.*
      ["Ctrl+Alt+B", "browser.back", /browser\.back/],
    ])(
      "%s = %s は、理由を返し、ほかの Shortcut は使う",
      (key, command, why) => {
        const problems = setUserShortcuts(
          [
            { key, command },
            { key: "Ctrl+Alt+Y", command: "clipboard.history" },
          ],
          false,
        );
        expect(problems).toStrictEqual([expect.stringMatching(why)]);
        expect(run("Ctrl+Alt+y")?.id).toBe("clipboard.history");
      },
    );

    it("既定の Shortcut に勝つ。none なら、既定の Shortcut を消すだけ", () => {
      setUserShortcuts(
        [
          { key: "Ctrl+Shift+D", command: "pane.close" },
          { key: "Ctrl+Shift+E", command: "none" },
        ],
        false,
      );
      expect(run("Ctrl+Shift+D")).toStrictEqual({ id: "pane.close" });
      expect(run("Ctrl+Shift+E")).toBeNull();
    });

    it("同じキーを別の書き方で 2 つのファイルに書いたら、後のファイルが勝つ。同じファイルなら間違い", () => {
      const problems = setUserShortcuts(
        [
          { key: "Ctrl+Alt+N", command: "workspace.new", source: 0 },
          { key: "ctrl+alt+n", command: "workspace.close", source: 1 },
          { key: "Ctrl+Alt+M", command: "workspace.new", source: 0 },
          { key: "control+alt+m", command: "workspace.close", source: 0 },
        ],
        false,
      );
      expect(problems).toStrictEqual([
        expect.stringContaining(T("shortcut.err.twice")),
      ]);
      expect(run("Ctrl+Alt+n")?.id).toBe("workspace.close");
      expect(run("Ctrl+Alt+m")?.id).toBe("workspace.new");
    });
  });

  describe("設定の画面の Shortcut の一覧", () => {
    const find = (key: string) =>
      listShortcuts(true).filter((s) => s.key === key);

    it("既定のものと、設定で足したものを並べる。消した既定のものは、何を消しているかが分かる", () => {
      const split = find("Cmd+D")[0]!.label;
      setUserShortcuts(
        [
          { key: "Ctrl+Alt+N", command: "workspace.new", source: 0 },
          { key: "Cmd+D", command: "none", source: 1 },
        ],
        true,
      );
      expect(find("Cmd+,")).toStrictEqual([
        { key: "Cmd+,", command: "settings.open", label: T("leader.settings") },
      ]);
      expect(find("Ctrl+Alt+N")).toMatchObject([
        { command: "workspace.new", source: 0 },
      ]);
      expect(find("Cmd+D")).toStrictEqual([
        { key: "Cmd+D", command: "none", label: split, source: 1 },
      ]);
    });

    it("ブラウザのときだけ別の操作になるキーも、1 行にまとめる", () => {
      setBrowserEnabled(true);
      const keys = listShortcuts(true).map((s) => s.key);
      expect(keys).toStrictEqual([...new Set(keys)]);
      expect(find("Cmd+R")[0]?.label).toMatch(/ \/ /);
    });

    it("選べる操作は、どれも名前があり、設定に書ける", () => {
      setBrowserEnabled(true);
      const list = commandChoices();
      expect(list.filter((c) => c.label === "")).toStrictEqual([]);
      const written = list.map((c, i) => ({
        key: `Ctrl+Alt+${String.fromCharCode(0x4e00 + i)}`,
        command: c.command,
      }));
      expect(setUserShortcuts(written, false)).toStrictEqual([]);
    });
  });

  describe("writeKey（押したキーを、設定の書き方にする）", () => {
    it.each<[string, string | undefined, string]>([
      ["Cmd+Shift+D", undefined, "Cmd+Shift+D"],
      ["Cmd+,", "Comma", "Cmd+,"],
      ["Ctrl+Space", undefined, "Ctrl+Space"],
      // Option を押すと字が替わるキーは、物理キーの字にする（Option+Space は、Mac では空白でない字）
      ["Ctrl+Alt+˜", "KeyN", "Ctrl+Alt+N"],
      ["Alt+\u00a0", "Space", "Alt+Space"],
      ["Alt+¡", "Digit1", "Alt+1"],
      // 字のまま打てるなら、物理キーの字（QWERTY の Q の所）でなく、その字
      ["Ctrl+a", "KeyQ", "Ctrl+A"],
      // + と = は同じキー
      ["Cmd+=", "Equal", "Cmd+="],
      ["Cmd+Shift++", "Equal", "Cmd+="],
    ])("%s（物理キー %s）は %s", (keys, code, want) => {
      const e = press(keys, code ? { code } : {});
      expect(writeKey(e, true)).toStrictEqual({ key: want });
    });

    it("修飾キーだけを押している間は null。Shortcut にできないキーは、理由を添える", () => {
      expect(writeKey(press("Cmd+Meta"), true)).toBeNull();
      expect(writeKey(press("a"), true)).toStrictEqual({
        key: "A",
        error: T("shortcut.err.needModifier"),
      });
      expect(writeKey(press("Cmd+k"), true)).toStrictEqual({
        key: "Cmd+K",
        error: T("shortcut.err.leader"),
      });
    });

    it("設定に別の書き方で書いてあるキーは、その書き方のまま書く", () => {
      setUserShortcuts([{ key: "ctrl+alt+n", command: "tab.new" }], true);
      expect(writeKey(press("Ctrl+Alt+n"), true)).toStrictEqual({
        key: "ctrl+alt+n",
      });
    });
  });
}

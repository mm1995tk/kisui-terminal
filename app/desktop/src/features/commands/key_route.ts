// キーの受け方：打ったキー 1 つを、リーダー（押したあとのキーも）・Shortcut として受けるか、ターミナルに届けるか。
// Main Window と Detached Window の、画面のキーの処理（views/ の keys.ts）が使う。
// 何のキーで何を動かすかは、コマンドの表（commands.ts）と、そこから作る Shortcut（shortcuts.ts）にある。
// DOM には触らない。

import { isComposingKey } from "#support/ui/ime.ts";
import {
  childrenAt,
  isLeaderKey,
  type Command,
  type Node,
  type Path,
} from "./commands.ts";
import type { KeyLike } from "./gui_keys.ts";
import { isModifierOnly, matchSpec } from "./keyspec.ts";
import { shortcuts } from "./shortcuts.ts";

/** キーを受ける状態。leader は、リーダーに入っているときの木の中の位置（入っていなければ null）。 */
export interface RouterState {
  leader: Path | null;
  /**
   * リーダーを最後のキーで出た直後。そのキーを押しっぱなしにして出る繰り返し（repeat）を、ターミナルに送らないために捨てる。
   * 次の押し直し（repeat でない keydown）か keyup で解く。
   */
  swallow: boolean;
  /** リーダーを Esc で出たとき付く（ほかの出方では付かない）。次にリーダーに入るまで残る。キーの処理（views/main_window/keys.ts）は、リーダーを出たときにだけ読んで、閉じ方を画面のキャラクターに伝える */
  escaped?: boolean;
}

/** リーダーに入っておらず、繰り返しも捨てていない、初めの状態。 */
export const IDLE: RouterState = { leader: null, swallow: false };

/** キーを受けるときの周りの様子。 */
export interface Env {
  mac: boolean;
  /** ダイアログが出ている（リーダーに入らない） */
  dialogOpen: boolean;
  /** リサイズモードの中（リーダーに入らない） */
  resizeMode: boolean;
  /** キーがペインに向いているか、どこにも向いていない（shortcutInPane の Shortcut を受ける条件） */
  inPane: boolean;
  /** 内蔵ブラウザのタブを出している（shortcutInBrowser の Shortcut を受ける条件。リサイズモードの中は受けない） */
  browser?: boolean;
  /** リーダーの木。省くと Main Window のもの（LEADER）。Detached Window は、その Window でできる操作だけの木（detachedLeader）を渡す */
  tree?: Node[];
  /** 偽なら、リーダーを通さない Shortcut を受けない（リーダーのキーだけを受ける）。省くと受ける。Detached Window は、自分の Shortcut の受け方を持つ。Main Window は、設定の画面で Shortcut にするキーを待つ間だけ偽にする */
  shortcuts?: boolean;
}

/** route の結果。consume なら、呼んだ側は preventDefault と stopPropagation をして、ターミナルに送らない。 */
export type Routed =
  | { consume: false; state: RouterState }
  | { consume: true; state: RouterState; run?: Command; repeat?: boolean };

/**
 * キー 1 つをどう受けるか。リーダーに入っていないときは、リーダーのキー・Shortcut に当たるものだけを受け、ほかは一切受けない
 * （shj やシェルにそのまま届く）。リーダーに入っている間は、すべてのキーを受ける（一覧に無いキーは捨てて出る）。
 */
export function route(state: RouterState, e: KeyLike, env: Env): Routed {
  if (state.leader) return inLeader(state, state.leader, e, env);

  if (state.swallow) {
    if (e.repeat) return { consume: true, state };
    state = IDLE;
  }
  if (isComposingKey(e)) return { consume: false, state };

  const canEnter = !env.dialogOpen && !env.resizeMode;
  if (isLeaderKey(e, env.mac)) {
    if (!canEnter) return { consume: false, state };
    return e.repeat
      ? { consume: true, state }
      : { consume: true, state: { leader: [], swallow: false } };
  }
  if (env.shortcuts === false) return { consume: false, state };
  for (const { spec, entry } of shortcuts(env.mac)) {
    if (!matchSpec(e, spec)) continue;
    if (entry.inBrowser && (!env.browser || env.resizeMode)) continue;
    if (entry.inPane && !env.inPane) return { consume: false, state };
    return {
      consume: true,
      state,
      run: entry.command,
      repeat: entry.repeat,
    };
  }
  return { consume: false, state };
}

function inLeader(
  state: RouterState,
  path: Path,
  e: KeyLike,
  env: Env,
): Routed {
  const stay = { consume: true as const, state };
  const out = {
    consume: true as const,
    state: { leader: null, swallow: true },
  };
  if (isModifierOnly(e)) return stay;
  const list = childrenAt(path, env.tree) ?? [];
  const node = nodeFor(list, e);
  const leafNode = node?.type === "leaf" ? node : undefined;
  // 押しっぱなしの繰り返しは、続けて押せる葉のほかは捨てる（出ない。入るときのキーの繰り返しで、すぐ出てしまわないように）
  if (e.repeat && !leafNode?.repeat) return stay;
  if (isLeaderKey(e, env.mac)) return out;
  if (e.key === "Escape")
    return { consume: true, state: { ...out.state, escaped: true } };
  if (e.key === "Backspace" && !e.ctrlKey && !e.metaKey && !e.altKey)
    return path.length === 0
      ? out
      : { consume: true, state: { leader: path.slice(0, -1), swallow: false } };
  if (!node) return out;
  if (node.type === "group")
    return {
      consume: true,
      state: { leader: [...path, node.key], swallow: false },
    };
  return {
    consume: true,
    run: node.run,
    repeat: node.repeat,
    state: node.repeat ? state : out.state,
  };
}

/** keyup：押しっぱなしの繰り返しを捨てるのをやめる。 */
export function afterKeyUp(state: RouterState): RouterState {
  return state.swallow ? { ...state, swallow: false } : state;
}

/**
 * 一覧の中で、キー e に当たるもの。キーは修飾キー無し（Shift だけは許す）。
 * 打った字（e.key）で探す。字が分からないとき（かな漢字変換中などで key が Process・Unidentified になる）だけ、
 * 物理キー（e.code）で探す。AZERTY など QWERTY 以外の配列で、別の字の葉に当たらないようにするため。
 */
function nodeFor(list: Node[], e: KeyLike): Node | undefined {
  if (e.ctrlKey || e.metaKey || e.altKey) return undefined;
  const unknown = isComposingKey(e) || e.key === "Unidentified";
  const find = (by: "key" | "code") =>
    list.find((n) =>
      n.type === "group"
        ? matchLeaderKey(n.key, e, by)
        : n.keys.some((k) => matchLeaderKey(k, e, by)),
    );
  // Shift を押しているときは、大文字の葉（`J` `K`）を先に探す。小文字の葉は Shift を押していても当たるので、後にしないと大文字の葉に届かない
  const upper = e.shiftKey
    ? list.find(
        (n) =>
          n.type === "leaf" &&
          n.keys.some(
            (k) =>
              /^[A-Z]$/.test(k) &&
              (e.key === k || (unknown && e.code === `Key${k}`)),
          ),
      )
    : undefined;
  return upper ?? find("key") ?? (unknown ? find("code") : undefined);
}

function matchLeaderKey(k: string, e: KeyLike, by: "key" | "code"): boolean {
  if (by === "code") {
    const c = e.code ?? "";
    if (/^[a-z]$/.test(k)) return c === `Key${k.toUpperCase()}`;
    if (/^[0-9]$/.test(k))
      return !e.shiftKey && (c === `Digit${k}` || c === `Numpad${k}`);
    if (k === "-") return c === "Minus" || c === "NumpadSubtract";
    if (k === "=" || k === "+") return c === "Equal" || c === "NumpadAdd";
    return false;
  }
  // 字は Shift を押していても（Caps Lock でも）当たる。記号は、その記号そのもの（`?` は Shift+/）
  if (/^[a-z]$/.test(k)) return e.key.toLowerCase() === k;
  if (/^[0-9]$/.test(k)) return !e.shiftKey && e.key === k;
  return e.key === k;
}

if (import.meta.vitest) {
  const { afterEach, describe, expect, it } = import.meta.vitest;
  const { detachedLeader, LEADER, leaderKeyName, setBrowserEnabled } =
    await import("./commands.ts");
  const { setUserShortcuts } = await import("./shortcuts.ts");
  const { composing, press } = await import("../../../tests/support/keys.ts");

  const OS = [
    ["Mac", true],
    ["Linux", false],
  ] as const;

  afterEach(() => {
    setBrowserEnabled(false);
    setUserShortcuts([], false);
  });

  /** リーダーのキーを押す。more は、変換中・押したままなど */
  const leader = (mac: boolean, more: Partial<KeyLike> = {}) =>
    press(leaderKeyName(mac).replace("Cmd+K", "Cmd+k"), more);

  /** keys（空白で区切る。L はリーダーのキー）を順に押して、動かしたコマンドと、ターミナルに届いたキーの数を返す。 */
  function type(
    keys: string | KeyLike[],
    { from = IDLE, ...over }: Partial<Env> & { from?: RouterState } = {},
  ) {
    const env: Env = {
      mac: false,
      dialogOpen: false,
      resizeMode: false,
      inPane: true,
      ...over,
    };
    const events =
      typeof keys === "string"
        ? keys.split(" ").map((k) => (k === "L" ? leader(env.mac) : press(k)))
        : keys;
    let state = from;
    const runs: Command[] = [];
    let passed = 0;
    for (const e of events) {
      const r = route(state, e, env);
      state = r.state;
      if (!r.consume) passed++;
      else if (r.run) runs.push(r.run);
    }
    return { state, runs, passed };
  }

  describe("リーダー", () => {
    it.each(OS)("%s のリーダーのキーだけで入る", (_, mac) => {
      expect(type("L", { mac }).state.leader).toStrictEqual([]);
      const other = type([leader(!mac)], { mac });
      expect(other.state.leader).toBeNull();
      expect(other.passed).toBe(1);
    });

    it("葉のキーで、表のコマンドを動かして出る。続けて押せる葉は、動かしても出ない（表の全部の葉）", () => {
      const walk = (list: Node[], path: string[]) => {
        for (const n of list) {
          if (n.type === "group") {
            expect(type(["L", ...path, n.key].join(" ")).state).toStrictEqual({
              leader: [...path, n.key],
              swallow: false,
            });
            walk(n.children, [...path, n.key]);
            continue;
          }
          for (const k of n.keys) {
            const r = type(["L", ...path, k].join(" "));
            expect(r.runs, k).toStrictEqual([n.run]);
            expect(r.state.leader, k).toStrictEqual(n.repeat ? path : null);
            expect(r.passed).toBe(0);
          }
        }
      };
      walk(LEADER, []);
      expect(type("L v - -").runs).toStrictEqual([
        { id: "scale", arg: "out" },
        { id: "scale", arg: "out" },
      ]);
    });

    it.each([
      // Esc で出たときだけ、画面のキャラクターに伝える印（escaped）が付く
      ["L Escape", null, true],
      ["L x Escape", null, true],
      // Backspace は一段戻り、一番上では出る
      ["L x Backspace", [], undefined],
      ["L Backspace", null, undefined],
      // リーダーのキーをもう 1 度
      ["L L", null, undefined],
      ["L x L", null, undefined],
      // 一覧に無いキーと、修飾キーを重ねた字
      ["L q", null, undefined],
      ["L Tab", null, undefined],
      ["L Ctrl+y", null, undefined],
      ["L Cmd+y", null, undefined],
      ["L Alt+y", null, undefined],
      // 修飾キーだけでは出ない（Shift を押して ? を打てる）
      ["L Shift", [], undefined],
    ])(
      "%s：案内の位置は %j。何も動かさず、ターミナルにも届かない",
      (keys, at, escaped) => {
        const r = type(keys);
        expect(r).toMatchObject({ runs: [], passed: 0 });
        expect(r.state.leader).toStrictEqual(at);
        expect(r.state.escaped).toBe(escaped);
      },
    );

    it("変換中・Dialog・リサイズモードの中では入らず、キーはそのまま届く", () => {
      for (const e of [
        leader(false, { isComposing: true }),
        leader(false, { keyCode: 229 }),
      ])
        expect(type([e])).toMatchObject({ state: IDLE, passed: 1 });
      for (const over of [{ dialogOpen: true }, { resizeMode: true }])
        expect(type("L", over)).toMatchObject({ state: IDLE, passed: 1 });
    });

    it("押しっぱなしの繰り返しでは、入ってすぐ出ず、出たあとターミナルにも届かない。離すか、押し直すと届く", () => {
      const held = (k: string) => press(k, { repeat: true });
      expect(
        type([leader(false), leader(false, { repeat: true }), press("y")]).runs,
      ).toStrictEqual([{ id: "clipboard.history" }]);
      const left = type([leader(false), press("q"), held("q")]);
      expect(left.passed).toBe(0);
      expect(type([press("q")], { from: left.state }).passed).toBe(1);
      const up = afterKeyUp(left.state);
      expect(type([held("q")], { from: up }).passed).toBe(1);
    });

    it("打った字で探す（AZERTY の q は、物理キーが KeyA でも a に当たらない）。かな漢字変換中など、字が分からないときだけ物理キーで探す", () => {
      const at = (path: string[], e: KeyLike) =>
        type([e], { from: { leader: path, swallow: false } }).runs;
      expect(at([], press("q", { code: "KeyA" }))).toStrictEqual([]);
      expect(at([], press("a", { code: "KeyQ" }))).toStrictEqual([
        { id: "app.window" },
      ]);
      const ime = (code: string, more: Partial<KeyLike> = {}) =>
        press("Process", { code, isComposing: true, ...more });
      for (const [path, code, id] of [
        [["i"], "KeyD", "notice.dismiss"],
        [["v"], "Digit0", "scale"],
        [["v"], "Minus", "scale"],
        [["v"], "Equal", "scale"],
      ] as const)
        expect(at([...path], ime(code))[0]?.id, code).toBe(id);
      // Shift を押していれば、大文字の葉
      expect(at([], ime("KeyB", { shiftKey: true }))).toStrictEqual([
        { id: "sidebar.resize" },
      ]);
      expect(at([], ime("Digit1"))).toStrictEqual([]);
    });
  });

  /** shijimi-editor の README の「Keys」にあるキーと、シェルでよく使うキー（docs/key-design.md の 8 章） */
  const TERMINAL = `
    Space Shift+Space : ? + h j k l Enter Escape Backspace Tab F1
    Ctrl+k Ctrl+p Ctrl+b Ctrl+e Ctrl+g Ctrl+\` Ctrl+j Ctrl+s Ctrl+w Ctrl+Tab Ctrl+\\ Ctrl+1 Ctrl+2
    Ctrl+q Ctrl+o Ctrl+i Ctrl+c Ctrl+x Ctrl+z Ctrl+f Ctrl+d Ctrl+r Ctrl+h Ctrl+m Ctrl+/ Ctrl+-
    Alt+r Alt+a Alt+i Alt+c Alt+1 Alt+ArrowLeft Alt+ArrowRight Ctrl+Alt+d Ctrl+Alt+u
    Ctrl+Shift+Z Ctrl+Shift+V Ctrl+Shift+C Ctrl+Shift+Home Ctrl+Shift+End
    Ctrl+Shift+ArrowLeft Ctrl+Shift+ArrowRight Ctrl+Shift+ArrowUp Ctrl+Shift+ArrowDown
  `
    .trim()
    .split(/\s+/)
    .map((k): [string, KeyLike] => [k, press(k)]);
  TERMINAL.push(["Ctrl+_", press("Ctrl+Shift+_", { code: "Minus" })]);

  it.each(OS)(
    "%s：リーダーの外では、シェルと shj のキーがターミナルに届く",
    (_, mac) => {
      const more = mac
        ? "Ctrl+Shift+M Cmd+1 Cmd+9 Cmd+Alt+ArrowLeft Cmd+Alt+ArrowRight"
        : "Cmd+w";
      for (const [name, e] of [
        ...TERMINAL,
        ...more.split(" ").map((k) => [k, press(k)] as const),
      ])
        expect(type([e], { mac }), name).toStrictEqual({
          state: IDLE,
          runs: [],
          passed: 1,
        });
      // リーダーを出たあとも同じ
      expect(type("L Escape Space h", { mac }).passed).toBe(2);
    },
  );

  describe("Shortcut", () => {
    it("コマンドを動かす。押しっぱなしの繰り返しを受けるかは、葉のとおり（設定で足したものも）", () => {
      setUserShortcuts(
        [{ key: "Ctrl+Alt+J", command: "pane.focus:down" }],
        false,
      );
      for (const [keys, run, repeat] of [
        ["Ctrl+Shift+D", { id: "pane.split", arg: "right" }, false],
        ["Ctrl+=", { id: "scale", arg: "in" }, true],
        ["Ctrl+Alt+j", { id: "pane.focus", arg: "down" }, true],
      ] as const)
        expect(
          route(IDLE, press(keys, { repeat: true }), {
            mac: false,
            dialogOpen: false,
            resizeMode: false,
            inPane: true,
          }),
        ).toStrictEqual({ consume: true, state: IDLE, run, repeat });
      for (const e of composing("Ctrl+Shift+D"))
        expect(type([e]).passed).toBe(1);
    });

    it("Cmd+W は、キーがペインに向いていない所（入力欄・Dialog）では受けない", () => {
      const mac = true;
      expect(type("Cmd+w", { mac }).runs).toStrictEqual([{ id: "pane.close" }]);
      expect(type("Cmd+w", { mac, inPane: false }).passed).toBe(1);
    });

    it.each(OS)(
      "%s：ブラウザを出している間だけ、読み込み直す・ページ内検索・ページの大きさになる。リサイズモードの中は、ほかの Shortcut のまま",
      (_, mac) => {
        const mod = mac ? "Cmd" : "Ctrl";
        const reload = mac ? "Cmd+r" : "Ctrl+Shift+R";
        const ids = (over: Partial<Env>) =>
          [reload, `${mod}+=`, `${mod}+f`].map(
            (k) => type(k, { mac, ...over }).runs[0]?.id,
          );
        const usual = ["pane.resize", "scale", undefined];
        // 内蔵ブラウザを使わない設定
        expect(ids({ browser: true })).toStrictEqual(usual);
        setBrowserEnabled(true);
        expect(ids({ browser: true })).toStrictEqual([
          "browser.reload",
          "browser.zoomIn",
          "browser.find",
        ]);
        expect(ids({})).toStrictEqual(usual);
        expect(ids({ browser: true, resizeMode: true })).toStrictEqual(usual);
      },
    );
  });

  it("Detached Window（#614）は、自分の木のキーだけを受け、リーダーを通さない Shortcut は受けない", () => {
    const over = { tree: detachedLeader(false), shortcuts: false };
    expect(type("L d", over).runs).toStrictEqual([{ id: "tab.detach" }]);
    expect(type("L a", over)).toMatchObject({ runs: [], passed: 0 });
    expect(type("Ctrl+Shift+D", over).passed).toBe(1);
  });
}

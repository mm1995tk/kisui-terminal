import { assert, afterAll, beforeAll, describe, expect, it } from "vitest";
import { T } from "../../i18n/index.ts";

import {
  afterKeyUp,
  childrenAt,
  commandChoices,
  detachedLeader,
  helpRows,
  interceptKeys,
  IDLE,
  LEADER,
  leaderKeyName,
  listShortcuts,
  menuRows,
  outsideLeaves,
  route,
  setBrowserEnabled,
  setUserShortcuts,
  shortcutCommand,
  writeKey,
  type Command,
  type Env,
  type Node,
  type RouterState,
} from "./commands.ts";
import type { KeyLike } from "./guiKeys.ts";
import { matchSpec, parseSpec } from "./keyspec.ts";

const MAC = true;
const LINUX = false;

function key(k: string, mods = "", code?: string): KeyLike {
  return {
    key: k,
    code:
      code ??
      (k.length === 1 && /[a-z]/i.test(k) ? `Key${k.toUpperCase()}` : ""),
    ctrlKey: mods.includes("c"),
    shiftKey: mods.includes("s"),
    altKey: mods.includes("a"),
    metaKey: mods.includes("m"),
  };
}

const env = (mac: boolean, over: Partial<Env> = {}): Env => ({
  mac,
  dialogOpen: false,
  resizeMode: false,
  inPane: true,
  ...over,
});

/** リーダーを押す（この OS のキー）。 */
const LEADER_KEY = (mac: boolean) =>
  mac ? key("k", "m", "KeyK") : key("K", "cs", "KeyK");

/** キーを順に押して、動かしたコマンドと、受けなかった（ターミナルに届く）キーの数を返す。 */
function press(mac: boolean, keys: KeyLike[], e: Partial<Env> = {}) {
  let state: RouterState = IDLE;
  const runs: Command[] = [];
  const passed: KeyLike[] = [];
  for (const k of keys) {
    const r = route(state, k, env(mac, e));
    state = r.state;
    if (!r.consume) passed.push(k);
    else if (r.run) runs.push(r.run);
  }
  return { state, runs, passed };
}

function treeLeaves(
  list: Node[],
  path: string[] = [],
): { path: string[]; node: Node }[] {
  return list.flatMap((n) => [
    { path: [...path, n.type === "group" ? n.key : n.keys[0]], node: n },
    ...(n.type === "group" ? treeLeaves(n.children, [...path, n.key]) : []),
  ]);
}

/** 今使う木の葉とグループと、木の外の葉（Shortcut だけの操作。path は ["(Shortcut だけ)"]）。 */
function leaves(): { path: string[]; node: Node }[] {
  return [
    ...treeLeaves(LEADER),
    ...outsideLeaves().map((node) => ({ path: ["(Shortcut だけ)"], node })),
  ];
}

/** ノードの既定の Shortcut（この OS のもの）。Shortcut を持つのは葉だけ。 */
const shortcutOn = (node: Node, mac: boolean): string | undefined =>
  node.type === "leaf"
    ? mac
      ? node.shortcut?.mac
      : node.shortcut?.other
    : undefined;

describe("コマンドの表", () => {
  it("同じ一覧の中で、キーが重ならない", () => {
    const check = (list: Node[], where: string) => {
      const seen = new Set<string>();
      for (const n of list) {
        for (const k of n.type === "group" ? [n.key] : n.keys) {
          expect(seen.has(k), `${where} で ${k} が重なっている`).toBe(false);
          seen.add(k);
        }
        if (n.type === "group") {
          expect(n.children.length > 0, `${n.label} が空`).toBeTruthy();
          check(n.children, `${where} ${n.key}`);
        }
      }
    };
    check(LEADER, "1 段目");
  });

  it("Shortcut は OS ごとに重ならず、リーダーのキーとも重ならない", () => {
    for (const mac of [MAC, LINUX]) {
      const seen = new Map<string, string>();
      seen.set(leaderKeyName(mac), "リーダー");
      for (const { path, node } of leaves()) {
        const s = shortcutOn(node, mac);
        if (!s) continue;
        expect(
          seen.has(s),
          `${s}（${path.join(" ")}）が ${seen.get(s)} と重なっている`,
        ).toBe(false);
        seen.set(s, path.join(" "));
      }
    }
  });

  it("Linux の Shortcut は Ctrl+Shift+字か、何も奪わない Ctrl+=・Ctrl+0・Ctrl+, だけ（Super・Ctrl 単独・Alt は使わない）", () => {
    for (const { node } of leaves()) {
      const s = shortcutOn(node, LINUX);
      if (!s) continue;
      expect(
        /^Ctrl\+Shift\+[A-Z]$/.test(s) ||
          ["Ctrl+=", "Ctrl+0", "Ctrl+,"].includes(s),
        s,
      ).toBeTruthy();
    }
    expect(leaderKeyName(LINUX)).toMatch(/^Ctrl\+Shift\+K$/);
    expect(leaderKeyName(MAC)).toBe("Cmd+K");
  });

  it("キーの定義の、docs/key-design.md の表のとおりの並び（#51 のキーはまだ無い。#93 は場所のキーで、ここには足さない）", () => {
    const rows = helpRows(MAC).map((r) => r.path.join(" "));
    expect(rows).toStrictEqual([
      // 空の行は、層の見出し（Window・Workspace・Tab・App）
      "",
      "b",
      "B",
      "m",
      "g",
      "y",
      "v",
      "v + =",
      "v -",
      "v 0",
      "i",
      "i u",
      "i d",
      "i g",
      "i o",
      "i f",
      "c",
      "c s",
      "c r",
      ",",
      "?",
      "",
      "w",
      "t",
      "n",
      "r",
      "R",
      "",
      "p",
      "f",
      "d",
      "",
      "a",
      "x",
      "x p",
      "x c",
      "x s",
      "x i",
      // 木の外の、Shortcut だけの操作（見出しの行と、Mac で既定の Shortcut がある 5 つ）。リーダーのあとに押すキーは無い
      "",
      "",
      "",
      "",
      "",
      "",
    ]);
  });

  it("旧 d のグループ（DB のタブの操作）は木に無い（#458）。d は Detached Window へ移す・戻す葉（#614）。DB のタブの操作のコマンドは木の外に残り、設定の Shortcut で使える", () => {
    for (const mac of [MAC, LINUX]) {
      for (const k of ["t", "r", "e", "h", "s", "j", "]", "x", "p"]) {
        const r = press(mac, [LEADER_KEY(mac), key("d"), key(k)]);
        expect(r.runs, k).toStrictEqual([{ id: "tab.detach" }]);
        expect(r.state.leader).toBeNull();
      }
    }
    const ids = (list: Node[]): string[] =>
      list.flatMap((n) => (n.type === "leaf" ? [n.run.id] : ids(n.children)));
    const tree = ids(LEADER);
    const outside = outsideLeaves().map((l) => l.run.id);
    for (const id of [
      "db.tree",
      "db.refresh",
      "db.export",
      "db.history",
      "db.view",
      "db.page",
      "db.result",
      "db.closeResult",
      "db.elevate",
      "db.elevateEnd",
    ] as const) {
      expect(tree.includes(id), id).toBe(false);
      expect(outside.includes(id), id).toBe(true);
    }
    // 既定の Shortcut は無いので、`?` の一覧にも出ない
    expect(helpRows(MAC).some((r) => r.label === T("leader.db.history"))).toBe(
      false,
    );
  });

  it("p はペインの Dialog、a はキーを向けているペインの App の Dialog を開く、1 つずつの葉。既定の Shortcut（Cmd+Shift+P / Ctrl+Shift+P）は p だけ", () => {
    for (const [k, id, shortcut] of [
      ["p", "tab.panes", { mac: "Cmd+Shift+P", other: "Ctrl+Shift+P" }],
      ["a", "app.window", undefined],
    ] as const) {
      const n = LEADER.find((x) => x.type === "leaf" && x.keys.includes(k));
      assert(n && n.type === "leaf");
      expect(n.run).toStrictEqual({ id });
      expect(n.shortcut).toStrictEqual(shortcut);
      expect(childrenAt([k])).toBeUndefined();
      for (const mac of [MAC, LINUX]) {
        const r = press(mac, [LEADER_KEY(mac), key(k)]);
        expect(r.runs).toStrictEqual([{ id }]);
        expect(r.state.leader).toBeNull();
      }
    }
  });

  it("1 段目のキーは、どれも層を持ち、層ごとに続けて並ぶ", () => {
    const keysOf = (n: Node) => (n.type === "group" ? n.key : n.keys[0]);
    const layers = new Map<string | undefined, string[]>();
    for (const n of LEADER)
      layers.set(n.layer, [...(layers.get(n.layer) ?? []), keysOf(n)]);
    expect([...layers]).toStrictEqual([
      ["window", ["b", "B", "m", "g", "y", "v", "i", "c", ",", "?"]],
      ["workspace", ["w", "t", "n", "r", "R"]],
      ["tab", ["p", "f", "d"]],
      ["app", ["a", "x"]],
    ]);
    expect(
      LEADER.map((n) => n.layer).filter((l, i, all) => l !== all[i - 1]),
    ).toStrictEqual(["window", "workspace", "tab", "app"]);
  });

  it("案内と `?` の一覧は、層が替わる所に見出しを出す", () => {
    const titles = ["Window", "Workspace", "Tab", "App"];
    const rows = menuRows([], LINUX);
    expect(
      rows.flatMap((r) => (r.heading ? [[r.heading, r.keys]] : [])),
    ).toStrictEqual([
      ["Window", "b"],
      ["Workspace", "w"],
      ["Tab", "p"],
      ["App", "a"],
    ]);
    // 一段下の一覧には、見出しは無い
    expect(menuRows(["x"], LINUX).every((r) => !r.heading)).toBeTruthy();
    const help = helpRows(LINUX).filter((r) => r.heading);
    expect(help.map((r) => r.label).slice(0, 4)).toStrictEqual(titles);
    expect(help.every((r) => r.path.length === 0)).toBeTruthy();
  });

  it("Dialog の無い App では、案内に a を出さず、App の見出しは次の行に付く", () => {
    const rows = menuRows([], LINUX, LEADER, (c) => c.id === "app.window");
    expect(rows.some((r) => r.keys === "a")).toBe(false);
    expect(rows.find((r) => r.keys === "x")?.heading).toBe("App");
  });

  it("表示の大きさの Shortcut は、ブラウザを出している間はページに、ほかでは画面全体に効く。リーダーの v はいつも画面全体", () => {
    for (const [mac, k] of [
      [MAC, key("=", "m", "Equal")],
      [LINUX, key("=", "c", "Equal")],
    ] as const) {
      expect(press(mac, [k]).runs).toStrictEqual([{ id: "scale", arg: "in" }]);
      setBrowserEnabled(true);
      try {
        expect(press(mac, [k], { browser: true }).runs).toStrictEqual([
          { id: "browser.zoomIn" },
        ]);
        expect(
          press(mac, [LEADER_KEY(mac), key("v"), key("-")], { browser: true })
            .runs,
        ).toStrictEqual([{ id: "scale", arg: "out" }]);
      } finally {
        setBrowserEnabled(false);
      }
    }
  });

  it("ペイン 1 つずつの操作は木に無い（ペインの Dialog がする）。h j k l も木に無い（#597 で外した）", () => {
    for (const mac of [MAC, LINUX]) {
      // Cmd+Shift+P / Ctrl+Shift+P は、ペインの Dialog を直接開く（#597）。ターミナルには届かない
      const P = mac ? key("P", "ms", "KeyP") : key("P", "cs", "KeyP");
      const direct = press(mac, [P]);
      expect(direct.runs).toStrictEqual([{ id: "tab.panes" }]);
      expect(direct.passed.length).toBe(0);
    }
    const ids = (list: Node[]): string[] =>
      list.flatMap((n) => (n.type === "leaf" ? [n.run.id] : ids(n.children)));
    const inTree = new Set(ids(LEADER));
    for (const id of [
      "pane.split",
      "pane.swap",
      "pane.close",
      "pane.zoom",
      "pane.resize",
    ])
      expect(inTree.has(id as Command["id"]), id).toBe(false);
    // 隣のペインへ移る h j k l は木に無い（#597）
    expect(inTree.has("pane.focus")).toBe(false);
  });

  it("木の外の操作のうち Shortcut があるものは、`?` の一覧の最後に、見出しの行を付けて並ぶ", () => {
    const tail = (mac: boolean) => {
      const rows = helpRows(mac);
      const at = rows.findIndex((r) => r.label === T("leader.direct.group"));
      return rows.slice(at).map((r) => [r.label, r.shortcut ?? "", r.group]);
    };
    expect(tail(MAC)).toStrictEqual([
      [T("leader.direct.group"), "", true],
      [T("leader.pane.split.right"), "Cmd+D", false],
      [T("leader.pane.split.down"), "Cmd+Shift+D", false],
      [T("leader.pane.close"), "Cmd+W", false],
      [T("leader.pane.zoom"), "Cmd+Shift+Enter", false],
      [T("leader.pane.resize"), "Cmd+R", false],
    ]);
    // Linux には、ペインを閉じる Shortcut が無い（行も出ない）
    expect(tail(LINUX)).toStrictEqual([
      [T("leader.direct.group"), "", true],
      [T("leader.pane.split.right"), "Ctrl+Shift+D", false],
      [T("leader.pane.split.down"), "Ctrl+Shift+E", false],
      [T("leader.pane.zoom"), "Ctrl+Shift+M", false],
      [T("leader.pane.resize"), "Ctrl+Shift+R", false],
    ]);
  });

  it("w はグループではなく、Workspace switcher を開く 1 つの葉（#296）。その下にほかの操作は無く、Cmd+1〜9 も無い", () => {
    const w = LEADER.find((n) => n.type === "leaf" && n.keys.includes("w"));
    assert(w && w.type === "leaf");
    expect(w.run).toStrictEqual({ id: "workspace.switch" });
    expect(w.shortcut).toStrictEqual({
      mac: "Cmd+Shift+W",
      other: "Ctrl+Shift+W",
    });
    expect(childrenAt(["w"])).toBeUndefined();
    for (const mac of [MAC, LINUX])
      expect(
        helpRows(mac).some((r) => r.shortcut && /\+[1-9]$/.test(r.shortcut)),
      ).toBe(false);
  });
});

describe("リーダー", () => {
  for (const mac of [MAC, LINUX]) {
    const L = LEADER_KEY(mac);
    const os = mac ? "Mac" : "Linux";

    it(`${os}：リーダーを押すと入り、次のキーで動き、行ったら出る`, () => {
      const r = press(mac, [L, key("x"), key("p")]);
      expect(r.runs).toStrictEqual([{ id: "proxy.panel" }]);
      expect(r.state.leader).toBeNull();
      expect(r.passed).toStrictEqual([]);
    });

    it(`${os}：グループに入ると、案内の位置が一段下がる`, () => {
      expect(press(mac, [L]).state.leader).toStrictEqual([]);
      expect(press(mac, [L, key("x")]).state.leader).toStrictEqual(["x"]);
      // w と t はグループではなく、Dialog を開く葉（入った先は無く、リーダーを出る）。t は右のタブの列にキーを置いて開く（#454）
      const w = press(mac, [L, key("w")]);
      expect(w.runs).toStrictEqual([{ id: "workspace.switch" }]);
      expect(w.state.leader).toBeNull();
      const t = press(mac, [L, key("t")]);
      expect(t.runs).toStrictEqual([{ id: "workspace.switch", arg: "tab" }]);
      expect(t.state.leader).toBeNull();
    });

    it(`${os}：続けて押せる葉は、行ってもリーダーを出ない`, () => {
      const r = press(mac, [L, key("v"), key("-"), key("-")]);
      expect(r.runs).toStrictEqual([
        { id: "scale", arg: "out" },
        { id: "scale", arg: "out" },
      ]);
      expect(r.state.leader).toStrictEqual(["v"]);
      // 続けて押せない葉は出る
      expect(press(mac, [L, key("y")]).state.leader).toBeNull();
    });

    it(`${os}：Esc で出る。Backspace は一段戻り、一番上では出る`, () => {
      expect(press(mac, [L, key("Escape")]).state.leader).toBeNull();
      expect(
        press(mac, [L, key("x"), key("Backspace")]).state.leader,
      ).toStrictEqual([]);
      expect(press(mac, [L, key("Backspace")]).state.leader).toBeNull();
    });

    it(`${os}：リーダーのキーをもう 1 度押しても出る`, () => {
      expect(press(mac, [L, L]).state.leader).toBeNull();
      expect(press(mac, [L, key("x"), L]).state.leader).toBeNull();
    });

    it(`${os}：一覧に無いキーは捨てて（ターミナルに送らない）出る`, () => {
      const r = press(mac, [L, key("q")]);
      expect(r.state.leader).toBeNull();
      expect(r.runs).toStrictEqual([]);
      expect(r.passed).toStrictEqual([]);
      // 出たあとのキーは、いつもどおりターミナルに届く
      expect(press(mac, [L, key("q"), key("q")]).passed.length).toStrictEqual(
        1,
      );
    });

    it(`${os}：修飾キーだけを押しても出ない（Shift を押して ? を打てる）`, () => {
      const r = press(mac, [L, key("Shift", "s"), key("?", "s", "Slash")]);
      expect(r.runs).toStrictEqual([{ id: "help.keys" }]);
    });

    it(`${os}：Ctrl・Cmd・Option を押した字は一覧のキーに当たらない`, () => {
      expect(press(mac, [L, key("h", "c")]).runs).toStrictEqual([]);
      expect(press(mac, [L, key("h", "m")]).runs).toStrictEqual([]);
      expect(press(mac, [L, key("h", "a")]).runs).toStrictEqual([]);
    });

    it(`${os}：変換中・ダイアログ・リサイズモードの中では入らない`, () => {
      expect(
        press(mac, [{ ...L, isComposing: true }]).state.leader,
      ).toStrictEqual(null);
      // 変換を確定する Enter が keyCode 229 で来たときと同じ見分け方（ime.ts の isComposingKey）
      expect(press(mac, [{ ...L, keyCode: 229 }]).state.leader).toStrictEqual(
        null,
      );
      const d = press(mac, [L], { dialogOpen: true });
      expect(d.state.leader).toBeNull();
      expect(d.passed.length).toBe(1);
      expect(press(mac, [L], { resizeMode: true }).state.leader).toBeNull();
    });

    it(`${os}：入るキーの押しっぱなしの繰り返しで、出てしまわない`, () => {
      const r = press(mac, [L, { ...L, repeat: true }, key("y")]);
      expect(r.runs).toStrictEqual([{ id: "clipboard.history" }]);
    });

    it(`${os}：最後のキーを押しっぱなしにした繰り返しは、ターミナルに送らない。離すと解ける`, () => {
      let s: RouterState = IDLE;
      for (const k of [L, key("q")]) s = route(s, k, env(mac)).state;
      // L のあとは [] の位置なので q は一覧に無い。出て、swallow になる
      const rep = route(s, { ...key("q"), repeat: true }, env(mac));
      expect(rep.consume).toBe(true);
      const up = afterKeyUp(rep.state);
      expect(route(up, key("q"), env(mac)).consume).toBe(false);
      // 押し直せば（repeat でない）、keyup が無くても解ける
      expect(route(rep.state, key("q"), env(mac)).consume).toBe(false);
    });
  }

  it("Cmd+Shift+W / Ctrl+Shift+W は、リーダーを通さずに Workspace switcher を開く。グループに 1 回で入る Shortcut は無い（#457）", () => {
    expect(press(MAC, [key("W", "ms", "KeyW")]).runs).toStrictEqual([
      { id: "workspace.switch" },
    ]);
    const r = press(LINUX, [key("W", "cs", "KeyW")]);
    expect(r.runs).toStrictEqual([{ id: "workspace.switch" }]);
    // Shortcut では、リーダーに入らない
    expect(r.state.leader).toBeNull();
  });

  it("Mac の Cmd+K は Linux では、Linux の Ctrl+Shift+K は Mac ではリーダーに入らない", () => {
    expect(press(LINUX, [LEADER_KEY(MAC)]).state.leader).toBeNull();
    expect(press(MAC, [LEADER_KEY(LINUX)]).state.leader).toBeNull();
  });
});

describe("リーダーを押したとき以外は、キーがターミナル（shj やシェル）に届く", () => {
  // shijimi-editor の README の「Keys」にあるキーと、シェルでよく使うキー（docs/key-design.md の 8 章）。
  const shjKeys: [string, KeyLike][] = [
    ["Space", key(" ", "", "Space")],
    ["Space（Shift）", key(" ", "s", "Space")],
    [":", key(":", "s", "Semicolon")],
    ["F1", key("F1")],
    ["Ctrl+K", key("k", "c", "KeyK")],
    ["Ctrl+P", key("p", "c", "KeyP")],
    ["Ctrl+B", key("b", "c", "KeyB")],
    ["Ctrl+E", key("e", "c", "KeyE")],
    ["Ctrl+G", key("g", "c", "KeyG")],
    ["Ctrl+`", key("`", "c", "Backquote")],
    ["Ctrl+J", key("j", "c", "KeyJ")],
    ["Ctrl+S", key("s", "c", "KeyS")],
    ["Ctrl+W", key("w", "c", "KeyW")],
    ["Ctrl+Tab", key("Tab", "c")],
    ["Ctrl+\\", key("\\", "c", "Backslash")],
    ["Ctrl+1", key("1", "c", "Digit1")],
    ["Ctrl+2", key("2", "c", "Digit2")],
    ["Ctrl+Q", key("q", "c", "KeyQ")],
    ["Alt+R", key("r", "a", "KeyR")],
    ["Alt+A", key("a", "a", "KeyA")],
    ["Alt+I", key("i", "a", "KeyI")],
    ["Alt+C", key("c", "a", "KeyC")],
    ["Alt+←", key("ArrowLeft", "a")],
    ["Alt+→", key("ArrowRight", "a")],
    ["Ctrl+Alt+D", key("d", "ca", "KeyD")],
    ["Ctrl+Alt+U", key("u", "ca", "KeyU")],
    ["Ctrl+O", key("o", "c", "KeyO")],
    ["Ctrl+I", key("i", "c", "KeyI")],
    ["Ctrl+C", key("c", "c", "KeyC")],
    ["Ctrl+X", key("x", "c", "KeyX")],
    ["Ctrl+Z", key("z", "c", "KeyZ")],
    ["Ctrl+F", key("f", "c", "KeyF")],
    ["Ctrl+D", key("d", "c", "KeyD")],
    ["Ctrl+R", key("r", "c", "KeyR")],
    ["Ctrl+H", key("h", "c", "KeyH")],
    ["Ctrl+M", key("m", "c", "KeyM")],
    ["Ctrl+Shift+←（選択）", key("ArrowLeft", "cs")],
    ["Ctrl+Shift+→（選択）", key("ArrowRight", "cs")],
    ["Ctrl+Shift+↑", key("ArrowUp", "cs")],
    ["Ctrl+Shift+↓", key("ArrowDown", "cs")],
    ["Ctrl+Shift+Home", key("Home", "cs")],
    ["Ctrl+Shift+End", key("End", "cs")],
    ["Ctrl+Shift+Z（やり直し）", key("Z", "cs", "KeyZ")],
    ["Ctrl+_", key("_", "cs", "Minus")],
    ["Ctrl+/", key("/", "c", "Slash")],
    ["Ctrl+-（Linux で消した）", key("-", "c", "Minus")],
    ["Ctrl+Shift+V（貼り付け）", key("V", "cs", "KeyV")],
    ["Ctrl+Shift+C（コピー）", key("C", "cs", "KeyC")],
    ["Cmd+Option+←（Mac で消した）", key("ArrowLeft", "ma")],
    ["Cmd+Option+→", key("ArrowRight", "ma")],
    ["Esc", key("Escape")],
    ["Backspace", key("Backspace")],
    ["Tab", key("Tab")],
    ["h", key("h")],
    ["j", key("j")],
    ["k", key("k")],
    ["l", key("l")],
    ["?", key("?", "s", "Slash")],
    ["+", key("+", "s", "Equal")],
    ["Enter", key("Enter")],
  ];

  for (const mac of [MAC, LINUX]) {
    for (const [name, k] of shjKeys) {
      // Linux の Ctrl+Shift+矢印など、Mac でも Ctrl のキーはそのまま届く。Mac で Cmd を含むものだけは別に確かめる
      if (!mac && k.metaKey) continue;
      it(`${mac ? "Mac" : "Linux"}：${name}`, () => {
        const r = press(mac, [k]);
        expect(r.passed.length, "受けてはいけない").toBe(1);
        expect(r.runs).toStrictEqual([]);
        expect(r.state.leader).toBeNull();
      });
    }
  }

  it("リーダーを出たあと（Esc・行った後）は、また届く", () => {
    for (const mac of [MAC, LINUX]) {
      const L = LEADER_KEY(mac);
      const r = press(mac, [L, key("Escape"), key(" ", "", "Space"), key("h")]);
      expect(r.passed.length).toBe(2);
    }
  });

  it("リーダーに入っている間だけ、字をリーダーが受ける", () => {
    const L = LEADER_KEY(LINUX);
    const r = press(LINUX, [key("h"), L, key("h"), key("h")]);
    // 1 つ目の h はターミナルへ。L のあとの h は葉に当たらない（#597 で外した）ので、何も動かさずリーダーを出て、次の h はターミナルへ
    expect(r.passed.length).toBe(2);
    expect(r.runs.length).toBe(0);
  });
});

describe("Shortcut（リーダーを通さずに 1 回で押せるキー）", () => {
  const cmd = (mac: boolean, k: KeyLike) => shortcutCommand(k, mac);

  it("Mac は Cmd のキー", () => {
    expect(cmd(MAC, key("d", "m", "KeyD"))).toStrictEqual({
      id: "pane.split",
      arg: "right",
    });
    expect(cmd(MAC, key("D", "ms", "KeyD"))).toStrictEqual({
      id: "pane.split",
      arg: "down",
    });
    expect(cmd(MAC, key("Enter", "ms"))).toStrictEqual({ id: "pane.zoom" });
    expect(cmd(MAC, key("r", "m", "KeyR"))).toStrictEqual({
      id: "pane.resize",
    });
    expect(cmd(MAC, key("H", "ms", "KeyH"))).toStrictEqual({
      id: "clipboard.history",
    });
    expect(cmd(MAC, key("w", "m", "KeyW"))).toStrictEqual({ id: "pane.close" });
    // Cmd+1〜9 は無い（ワークスペースは、リーダーの w の Workspace switcher で選ぶ。#296）
    expect(cmd(MAC, key("1", "m", "Digit1"))).toBeNull();
    expect(cmd(MAC, key("9", "m", "Digit9"))).toBeNull();
    expect(cmd(MAC, key("0", "m", "Digit0")) !== null).toBe(true);
  });

  it("Mac は表示の大きさの Cmd = + - 0。Shift 付きの + も受ける", () => {
    expect(cmd(MAC, key("=", "m", "Equal"))).toStrictEqual({
      id: "scale",
      arg: "in",
    });
    expect(cmd(MAC, key("+", "ms", "Equal"))).toStrictEqual({
      id: "scale",
      arg: "in",
    });
    expect(cmd(MAC, key("-", "m", "Minus"))).toStrictEqual({
      id: "scale",
      arg: "out",
    });
    expect(cmd(MAC, key("0", "m", "Digit0"))).toStrictEqual({
      id: "scale",
      arg: "reset",
    });
    expect(cmd(MAC, key("_", "ms", "Minus"))).toBeNull();
  });

  it("Linux は Ctrl+Shift+字。表示の大きさは Ctrl+= と Ctrl+0 だけで、Ctrl+- は無い", () => {
    expect(cmd(LINUX, key("D", "cs", "KeyD"))).toStrictEqual({
      id: "pane.split",
      arg: "right",
    });
    expect(cmd(LINUX, key("E", "cs", "KeyE"))).toStrictEqual({
      id: "pane.split",
      arg: "down",
    });
    expect(cmd(LINUX, key("M", "cs", "KeyM"))).toStrictEqual({
      id: "pane.zoom",
    });
    expect(cmd(LINUX, key("R", "cs", "KeyR"))).toStrictEqual({
      id: "pane.resize",
    });
    expect(cmd(LINUX, key("H", "cs", "KeyH"))).toStrictEqual({
      id: "clipboard.history",
    });
    expect(cmd(LINUX, key("=", "c", "Equal"))).toStrictEqual({
      id: "scale",
      arg: "in",
    });
    expect(cmd(LINUX, key("+", "cs", "Equal"))).toStrictEqual({
      id: "scale",
      arg: "in",
    });
    expect(cmd(LINUX, key("0", "c", "Digit0"))).toStrictEqual({
      id: "scale",
      arg: "reset",
    });
    expect(cmd(LINUX, key("-", "c", "Minus"))).toBeNull();
  });

  it("消したキー：Mac の Ctrl+Shift+M、Cmd+Option+矢印、Linux の Ctrl+Shift+矢印・Ctrl+-、Linux の Cmd+W と Ctrl+数字", () => {
    expect(cmd(MAC, key("M", "cs", "KeyM"))).toBeNull();
    expect(cmd(MAC, key("ArrowLeft", "ma"))).toBeNull();
    expect(cmd(MAC, key("ArrowLeft", "cs"))).toBeNull();
    expect(cmd(LINUX, key("ArrowLeft", "cs"))).toBeNull();
    expect(cmd(LINUX, key("-", "c", "Minus"))).toBeNull();
    expect(cmd(LINUX, key("w", "m", "KeyW"))).toBeNull();
    expect(cmd(LINUX, key("W", "cs", "KeyW"))).toStrictEqual({
      id: "workspace.switch",
    });
    expect(cmd(LINUX, key("1", "c", "Digit1"))).toBeNull();
    expect(cmd(LINUX, key("1", "a", "Digit1"))).toBeNull();
  });

  it("route：Shortcut は受けて、コマンドを返す。押しっぱなしの繰り返しは、表示の大きさの + と - だけ", () => {
    const s = IDLE;
    const k = { ...key("d", "m", "KeyD"), repeat: true };
    const r = route(s, k, env(MAC));
    expect(r.consume).toBe(true);
    expect(r.consume && r.repeat).toStrictEqual(false);
    const big = route(s, { ...key("=", "m", "Equal"), repeat: true }, env(MAC));
    expect(big.consume && big.repeat).toStrictEqual(true);
  });

  it("Cmd+W は、キーがペインにも向いていない所（入力欄など）では受けない", () => {
    const k = key("w", "m", "KeyW");
    expect(route(IDLE, k, env(MAC, { inPane: true })).consume).toBe(true);
    expect(route(IDLE, k, env(MAC, { inPane: false })).consume).toBe(false);
  });

  it("リサイズモードの中でも、Cmd+R（出る）は受ける", () => {
    const r = route(
      IDLE,
      key("r", "m", "KeyR"),
      env(MAC, { resizeMode: true }),
    );
    expect(r.consume && r.run).toStrictEqual({ id: "pane.resize" });
  });

  it("かな漢字変換中は受けない", () => {
    const k = { ...key("d", "m", "KeyD"), isComposing: true };
    expect(route(IDLE, k, env(MAC)).consume).toBe(false);
  });
});

describe("案内の一覧（`?`）", () => {
  it("Shortcut は、この OS のものだけを出す", () => {
    const mac = helpRows(MAC);
    const lin = helpRows(LINUX);
    const split = T("leader.pane.split.down");
    expect(mac.find((r) => r.label === split)?.shortcut).toBe("Cmd+Shift+D");
    expect(lin.find((r) => r.label === split)?.shortcut).toBe("Ctrl+Shift+E");
    // ペインを閉じる Shortcut は Mac だけ（Linux には行も無い）
    const close = T("leader.pane.close");
    expect(mac.find((r) => r.label === close)?.shortcut).toBe("Cmd+W");
    expect(lin.find((r) => r.label === close)).toBeUndefined();
    expect(
      lin.find((r) => r.path.join(" ") === "v -")?.shortcut,
    ).toBeUndefined();
    expect(mac.find((r) => r.path.join(" ") === "w")?.shortcut).toBe(
      "Cmd+Shift+W",
    );
  });

  it("案内に出るキーは、すべて実際に受ける（表から作るので、ずれない）", () => {
    const L = LEADER_KEY(MAC);
    for (const { path, node } of treeLeaves(LEADER)) {
      if (node.type !== "leaf") continue;
      const first = node.keys[0];
      // 葉の最初のキーで動くか。`+` と大文字は Shift を伴う
      const press1 = (k: string): KeyLike =>
        k === "?" || k === "+" || /^[A-Z]$/.test(k) ? key(k, "s") : key(k);
      const seq = [
        L,
        ...path.slice(0, -1).map((k) => press1(k)),
        press1(first),
      ];
      const r = press(MAC, seq);
      expect(r.runs, path.join(" ")).toStrictEqual([node.run]);
    }
  });
});

describe("keyspec", () => {
  it("Shortcut の書き方を読み、修飾キーが多くても少なくても当たらない", () => {
    const s = parseSpec("Cmd+Shift+D");
    expect(matchSpec(key("D", "ms", "KeyD"), s)).toBe(true);
    expect(matchSpec(key("d", "m", "KeyD"), s)).toBe(false);
    expect(matchSpec(key("D", "mas", "KeyD"), s)).toBe(false);
    expect(matchSpec(key("D", "cms", "KeyD"), s)).toBe(false);
    expect(() => parseSpec("Super+K")).toThrow();
  });
});

describe("リーダーの中の字の当たり方", () => {
  const L = LEADER_KEY(LINUX);

  it("打った字（key）で探す。AZERTY の q（物理キーは KeyA）は、a の葉に当たらない", () => {
    const r = press(LINUX, [L, key("q", "", "KeyA")]);
    expect(r.runs).toStrictEqual([]);
    expect(r.state.leader).toBeNull();
    // 同じ配列で、字が a なら（物理キーは KeyQ）a の葉
    expect(press(LINUX, [L, key("a", "", "KeyQ")]).runs).toStrictEqual([
      { id: "app.window" },
    ]);
  });

  it("かな漢字変換中など、字が分からないときだけ、物理キーで探す", () => {
    const ime = (code: string): KeyLike => ({
      ...key("Process", "", code),
      isComposing: true,
    });
    expect(press(LINUX, [L, key("i"), ime("KeyD")]).runs).toStrictEqual([
      { id: "notice.dismiss" },
    ]);
    expect(press(LINUX, [L, ime("Digit1")]).runs).toStrictEqual([]);
  });
});

describe("リーダーの案内（menuRows）", () => {
  const keysOf = (path: string[], mac: boolean) =>
    menuRows(path, mac).map((r) => r.keys);

  it("Mac では表示の大きさのグループ（v）を案内に出さず、Linux では出す", () => {
    expect(keysOf([], MAC).includes("v")).toBe(false);
    expect(keysOf([], LINUX).includes("v")).toBe(true);
  });

  it("v の中の案内は、Linux では + - 0 の 3 行", () => {
    expect(menuRows(["v"], LINUX).map((r) => [r.keys, r.label])).toStrictEqual([
      ["+ =", T("leader.scale.in")],
      ["-", T("leader.scale.out")],
      ["0", T("leader.scale.reset")],
    ]);
  });

  it("`?` の一覧（helpRows）には、どの OS でも v の 3 つが載る", () => {
    for (const mac of [MAC, LINUX]) {
      const paths = helpRows(mac).map((r) => r.path.join(" "));
      for (const p of ["v", "v + =", "v -", "v 0"])
        expect(
          paths.includes(p),
          `${mac ? "Mac" : "Linux"} に ${p}`,
        ).toBeTruthy();
    }
  });

  it("t は、案内の板を持たない葉（#454）。旧 t の下のキーは、木にも `?` の一覧にも無い", () => {
    expect(childrenAt(["t"])).toBeUndefined();
    expect(
      helpRows(LINUX).some((r) => r.path[0] === "t" && r.path.length > 1),
    ).toBe(false);
  });

  it("Notice は i のグループ（#456）。a は無く、新しい版に更新する u がある。n の下には無い", () => {
    expect(keysOf(["i"], MAC)).toStrictEqual(["u", "d", "g", "o", "f"]);
    expect(childrenAt(["n"])).toBeUndefined();
    for (const mac of [MAC, LINUX]) {
      // 旧 n u は、Notice の操作を動かさない（n で空のタブを作ってリーダーを出るので、u はリーダーでは受けない）
      expect(
        press(mac, [LEADER_KEY(mac), key("n"), key("u")]).runs,
      ).toStrictEqual([{ id: "tab.create" }]);
      expect(
        press(mac, [LEADER_KEY(mac), key("i"), key("u")]).runs,
      ).toStrictEqual([{ id: "notice.update" }]);
    }
  });

  it("n は、空のタブを作る葉（種類は、空のタブの中で選ぶ）。種類ごとの作るキー（旧 o n・o N・d n）は木に無い", () => {
    for (const mac of [MAC, LINUX]) {
      const r = press(mac, [LEADER_KEY(mac), key("n")]);
      expect(r.runs).toStrictEqual([{ id: "tab.create" }]);
      expect(r.state.leader).toBeNull();
      // d は葉（#614）。押すと動いてリーダーを出る
      const d = press(mac, [LEADER_KEY(mac), key("d"), key("n")]);
      expect(d.runs).toStrictEqual([{ id: "tab.detach" }]);
      expect(d.state.leader).toBeNull();
    }
    const ids = (list: Node[]): string[] =>
      list.flatMap((n) => (n.type === "leaf" ? [n.run.id] : ids(n.children)));
    for (const id of ["browser.new", "browser.incognito", "db.open", "tab.new"])
      expect(ids(LEADER).includes(id), id).toBe(false);
  });

  it("リーダーの 1 段目に h j k l は無い（#597）。Tab も無い", () => {
    const rows = (path: string[]) =>
      menuRows(path, LINUX).map((r) => [r.keys, r.label]);
    expect(!rows([]).some((r) => r[0] === "Tab")).toBeTruthy();
    for (const k of ["h", "j", "k", "l"])
      expect(press(LINUX, [LEADER_KEY(LINUX), key(k)]).runs.length, k).toBe(0);
    // 旧 p のグループ（分ける・入れ替える向き）は無い（#457）
    expect(rows(["p"])).toStrictEqual([]);
  });

  it("`?` の一覧でも、向きと番号の同種の操作は 1 行にまとまり、Shortcut はどのキーのものかを添えて残る。押したときの動きは葉ごとで変わらない", () => {
    const rows = helpRows(MAC);
    const paths = rows.map((r) => r.path.join(" "));
    expect(!paths.includes("h|j|k|l")).toBeTruthy();
    for (const k of ["h", "j", "k", "l"])
      expect(!paths.includes(k), k).toBeTruthy();
    // 番号指定（1–9）の行は、#454 で t の下から無くなり、木のどこにも無い
    expect(!paths.some((p) => /(^| )[1-9]$/.test(p))).toBeTruthy();
    // 案内（menuRows）と一覧（helpRows）で、まとめる行は同じ
    for (const p of [[], ["x"]]) {
      const menu = menuRows(p, MAC)
        .filter((r) => !r.group && /[|]/.test(r.keys))
        .map((r) => [...p, r.keys].join(" "));
      for (const m of menu) expect(paths.includes(m), m).toBeTruthy();
    }
    expect(press(LINUX, [LEADER_KEY(LINUX), key("Tab")]).runs.length).toBe(0);
  });

  it("t は、Workspace switcher を、右のタブの列にキーを置いて開く葉（#454）。後に押したキーは、リーダーでは受けない", () => {
    const r = press(LINUX, [LEADER_KEY(LINUX), key("t")]);
    expect(r.runs).toStrictEqual([{ id: "workspace.switch", arg: "tab" }]);
    expect(r.state.leader).toBeNull();
    // リーダーを出たあとの n は、リーダーの葉には当たらない（Dialog の中のキーとして扱われる）
    expect(
      press(LINUX, [LEADER_KEY(LINUX), key("t"), key("n")]).runs,
    ).toStrictEqual([{ id: "workspace.switch", arg: "tab" }]);
  });

  it("m は、グループではなくマシンのダイアログを開く葉（中の操作はダイアログのキー）", () => {
    const r = press(LINUX, [LEADER_KEY(LINUX), key("m")]);
    expect(r.runs).toStrictEqual([{ id: "machine.dialog" }]);
    expect(r.state.leader).toBeNull();
    expect(keysOf([], MAC).includes("m")).toBe(true);
  });
});

describe("リーダーの閉じ方（キャラクターが案内を押していくかの見分け）", () => {
  for (const [os, mac] of [
    ["mac", true],
    ["linux", false],
  ] as const) {
    const L = LEADER_KEY(mac);
    it(`${os}：Esc で出たときだけ escaped が付く`, () => {
      expect(press(mac, [L, key("Escape")]).state.escaped).toBe(true);
      expect(press(mac, [L, key("x"), key("Escape")]).state.escaped).toBe(true);
    });
    it(`${os}：リーダーのキー・Backspace・一覧に無いキー・操作の実行で出たときは付かない`, () => {
      expect(press(mac, [L, L]).state.escaped).not.toBe(true);
      expect(press(mac, [L, key("Backspace")]).state.escaped).not.toBe(true);
      expect(press(mac, [L, key("F13")]).state.escaped).not.toBe(true);
      expect(press(mac, [L, key("y")]).state.escaped).not.toBe(true);
    });
  }
});

describe("内蔵ブラウザ（#202。設定で有効にしたときだけ）", () => {
  /** 木の外の、ブラウザのコマンドの id（並べた順） */
  const browserIds = () =>
    outsideLeaves()
      .filter((n) => n.run.id.startsWith("browser."))
      .map((n) => n.run.id);

  it("有効にしていなければ、ブラウザのコマンドは Shortcut にも `?` の一覧にも無く、設定の Shortcut にも書けない", () => {
    setBrowserEnabled(false);
    expect(browserIds()).toStrictEqual([]);
    expect(
      !helpRows(MAC).some((r) => r.label === T("leader.browser.reload")),
    ).toBeTruthy();
    // Cmd+R はリサイズモードのまま
    expect(
      press(MAC, [key("r", "m", "KeyR")], { browser: true }).runs,
    ).toStrictEqual([{ id: "pane.resize" }]);
    expect(
      setUserShortcuts([{ key: "Ctrl+Alt+B", command: "browser.back" }], MAC),
    ).toStrictEqual([
      `gui.shortcuts."Ctrl+Alt+B": ${T("shortcut.err.noCommand", { command: "browser.back" })}`,
    ]);
    setUserShortcuts([], MAC);
  });

  it("リーダーの o のグループは無い（#459。ページへの操作は、リーダーの a で開くブラウザのタブの Dialog の中のキー）", () => {
    for (const on of [false, true]) {
      setBrowserEnabled(on);
      expect(childrenAt(["o"])).toBeUndefined();
      expect(!helpRows(MAC).some((r) => r.path[0] === "o")).toBeTruthy();
      expect(!menuRows([], MAC).some((r) => r.keys === "o")).toBeTruthy();
      for (const k of ["u", "h", "b", "B", "x", "R", "j"]) {
        const r = press(MAC, [
          LEADER_KEY(MAC),
          key("o"),
          key(k, /^[A-Z]$/.test(k) ? "s" : ""),
        ]);
        expect(r.runs, `o ${k}`).toStrictEqual([]);
        expect(r.state.leader).toBeNull();
      }
    }
    setBrowserEnabled(false);
  });

  describe("有効にしたとき", () => {
    beforeAll(() => setBrowserEnabled(true));
    afterAll(() => setBrowserEnabled(false));

    it("ブラウザのコマンドは、全部木の外（設定の Shortcut だけ）にある。#459 までのリーダーの o の葉と、#456 までの o n・o N", () => {
      expect(browserIds()).toStrictEqual([
        "browser.new",
        "browser.incognito",
        "browser.url",
        "browser.back",
        "browser.forward",
        "browser.reload",
        "browser.stop",
        "browser.close",
        "browser.external",
        "browser.bookmark",
        "browser.bookmarks",
        "browser.find",
        "browser.zoomIn",
        "browser.zoomOut",
        "browser.zoomReset",
        "browser.copyUrl",
        "browser.devtools",
        "browser.login",
        "browser.rename",
      ]);
      // 続けて押せるのは、戻る・進むと、ページを大きく・小さくする
      const repeat = outsideLeaves()
        .filter((n) => n.run.id.startsWith("browser.") && n.repeat)
        .map((n) => n.run.id);
      expect(repeat).toStrictEqual([
        "browser.back",
        "browser.forward",
        "browser.zoomIn",
        "browser.zoomOut",
      ]);
      // `?` の一覧では、既定の Shortcut を持つ読み込み直す・ページ内検索・ページの大きさだけが、木のあとの「Shortcut だけ」の行に出る
      const outside = helpRows(MAC).filter((r) => r.path.length === 0);
      for (const [label, shortcut] of [
        [T("leader.browser.reload"), "Cmd+R"],
        [T("leader.browser.find"), "Cmd+F"],
        [T("leader.browser.zoomIn"), "Cmd+="],
      ])
        expect(outside.find((r) => r.label === label)?.shortcut, label).toBe(
          shortcut,
        );
      expect(
        !outside.some((r) => r.label === T("leader.browser.back")),
      ).toBeTruthy();
    });

    it("設定の Shortcut に、ブラウザのコマンド（閉じる・名前を変えるも）を書ける（#459 で木から外しても、書いた設定は壊れない）", () => {
      expect(
        setUserShortcuts(
          [
            { key: "Ctrl+Alt+B", command: "browser.bookmark" },
            { key: "Ctrl+Alt+H", command: "browser.back" },
            { key: "Ctrl+Alt+X", command: "browser.close" },
            { key: "Ctrl+Alt+R", command: "browser.rename" },
          ],
          LINUX,
        ),
      ).toStrictEqual([]);
      expect(
        press(LINUX, [
          key("b", "ca"),
          key("h", "ca"),
          key("x", "ca"),
          key("r", "ca"),
        ]).runs,
      ).toStrictEqual([
        { id: "browser.bookmark" },
        { id: "browser.back" },
        { id: "browser.close" },
        { id: "browser.rename" },
      ]);
      setUserShortcuts([], LINUX);
    });

    for (const mac of [MAC, LINUX]) {
      const os = mac ? "Mac" : "Linux";
      const R = mac ? key("r", "m", "KeyR") : key("R", "cs", "KeyR");

      it(`${os}：ブラウザを出している間だけ、Cmd+R / Ctrl+Shift+R は読み込み直す。ほかのときはリサイズモード`, () => {
        expect(press(mac, [R], { browser: true }).runs).toStrictEqual([
          { id: "browser.reload" },
        ]);
        expect(press(mac, [R]).runs).toStrictEqual([{ id: "pane.resize" }]);
        // リサイズモードの中は、出る（リサイズモードのキーを先にする）
        expect(
          press(mac, [R], { browser: true, resizeMode: true }).runs,
        ).toStrictEqual([{ id: "pane.resize" }]);
        // リサイズモードを出るキーの判定（panes.ts）は、ブラウザの Shortcut に取られない
        expect(shortcutCommand(R, mac)?.id).toBe("pane.resize");
      });

      it(`${os}：ブラウザを出している間だけ、${mac ? "Cmd+F" : "Ctrl+F"} はページ内検索（#205）。ほかのときはターミナルに届く`, () => {
        const F = mac ? key("f", "m", "KeyF") : key("f", "c", "KeyF");
        expect(press(mac, [F], { browser: true }).runs).toStrictEqual([
          { id: "browser.find" },
        ]);
        const r = press(mac, [F]);
        expect(r.runs).toStrictEqual([]);
        expect(r.passed.length).toBe(1);
        // リサイズモードの中は受けない
        expect(
          press(mac, [F], { browser: true, resizeMode: true }).runs,
        ).toStrictEqual([]);
        // ページにキーがある間も受ける
        expect(
          interceptKeys(mac).some(
            (k) =>
              k.key === "f" && k.meta === mac && k.ctrl === !mac && !k.shift,
          ),
        ).toBeTruthy();
      });
    }

    it("Shortcut は、ブラウザを出しているときだけのものを除いて OS ごとに重ならない（ブラウザだけのものどうしも重ならない）", () => {
      for (const mac of [MAC, LINUX]) {
        for (const inBrowser of [false, true]) {
          const seen = new Map<string, string>();
          for (const { path, node } of leaves()) {
            if (node.type === "leaf" && !!node.shortcutInBrowser !== inBrowser)
              continue;
            if (node.type === "group") continue;
            const s = shortcutOn(node, mac);
            if (!s) continue;
            expect(seen.has(s), `${s}（${path.join(" ")}）`).toBe(false);
            seen.set(s, path.join(" "));
          }
        }
      }
    });

    it("Linux で Ctrl 単独を使う Shortcut は、ブラウザを出している間だけの Ctrl+F（ページ内検索）だけ", () => {
      for (const { node } of leaves()) {
        const s = shortcutOn(node, LINUX);
        if (
          !s ||
          /^Ctrl\+Shift\+[A-Z]$/.test(s) ||
          ["Ctrl+=", "Ctrl+0", "Ctrl+,"].includes(s)
        )
          continue;
        expect(s).toBe("Ctrl+F");
        expect(node.type === "leaf" && node.shortcutInBrowser).toBeTruthy();
      }
    });

    it("ページに渡すキーは、リーダーとすべての Shortcut（木の外の、ペインの Shortcut も）。リーダーだけが、続くキーも受ける", () => {
      for (const mac of [MAC, LINUX]) {
        const keys = interceptKeys(mac);
        const has = (s: string, enter: boolean) =>
          keys.some(
            (k) =>
              JSON.stringify({ ...parseSpec(s), enter }) === JSON.stringify(k),
          );
        expect(has(mac ? "Cmd+K" : "Ctrl+Shift+K", true)).toBeTruthy();
        expect(has(mac ? "Cmd+Shift+W" : "Ctrl+Shift+W", false)).toBeTruthy();
        // ペインの Dialog の Shortcut（#597）は渡す。続くキーは受けない
        expect(has(mac ? "Cmd+Shift+P" : "Ctrl+Shift+P", false)).toBeTruthy();
        expect(has(mac ? "Cmd+R" : "Ctrl+Shift+R", false)).toBeTruthy();
        expect(has(mac ? "Cmd+D" : "Ctrl+Shift+D", false)).toBeTruthy();
        // Cmd+C・Cmd+V（ページのコピー・貼り付け）は渡さない
        expect(!has(mac ? "Cmd+C" : "Ctrl+Shift+C", false)).toBeTruthy();
        expect(!has(mac ? "Cmd+V" : "Ctrl+Shift+V", false)).toBeTruthy();
      }
    });
  });
});

describe("設定で足す Shortcut（[gui.shortcuts]）", () => {
  afterAll(() => setUserShortcuts([], LINUX));

  it("リーダーから外した h j k l のコマンド（pane.focus。#597）は、設定の Shortcut に足せ、`?` の一覧には Shortcut のある分だけ出る", () => {
    expect(
      setUserShortcuts(
        [
          { key: "Ctrl+Alt+J", command: "pane.focus:down" },
          { key: "Ctrl+Alt+H", command: "pane.focus:left" },
        ],
        LINUX,
      ),
    ).toStrictEqual([]);
    const rows = helpRows(LINUX);
    const of = (label: string) => rows.find((r) => r.label === label)?.shortcut;
    expect(of(T("leader.pane.focus.left"))).toBe("Ctrl+Alt+H");
    expect(of(T("leader.pane.focus.down"))).toBe("Ctrl+Alt+J");
    expect(of(T("leader.pane.focus.up"))).toBeUndefined();
    // 押しっぱなしの繰り返しも受ける（リーダーにあったときの葉と同じ）
    const held = route(IDLE, { ...key("j", "ca"), repeat: true }, env(LINUX));
    expect(held.consume && held.repeat).toBe(true);
    expect(press(LINUX, [key("j", "ca"), key("h", "ca")]).runs).toStrictEqual([
      { id: "pane.focus", arg: "down" },
      { id: "pane.focus", arg: "left" },
    ]);
  });

  it("木の外のペインの操作（#457）は、設定の Shortcut に足せる。既定の Shortcut のある行には並べて出し、無いものは行が増える", () => {
    expect(
      setUserShortcuts(
        [
          { key: "Ctrl+Alt+J", command: "pane.split:down" },
          { key: "Ctrl+Alt+H", command: "pane.split:left" },
          { key: "Ctrl+Alt+S", command: "pane.swap:right" },
          { key: "Ctrl+Alt+A", command: "tab.panes" },
        ],
        LINUX,
      ),
    ).toStrictEqual([]);
    expect(
      press(LINUX, [key("h", "ca"), key("s", "ca"), key("a", "ca")]).runs,
    ).toStrictEqual([
      { id: "pane.split", arg: "left" },
      { id: "pane.swap", arg: "right" },
      { id: "tab.panes" },
    ]);
    const rows = helpRows(LINUX);
    const of = (label: string) => rows.find((r) => r.label === label)?.shortcut;
    expect(of(T("leader.pane.split.down"))).toBe("Ctrl+Shift+E, Ctrl+Alt+J");
    expect(of(T("leader.pane.split.left"))).toBe("Ctrl+Alt+H");
    expect(of(T("leader.pane.swap.right"))).toBe("Ctrl+Alt+S");
    expect(of(T("leader.pane.swap.left"))).toBeUndefined();
    // 木の葉（p）に足した Shortcut は、既定の Shortcut（#597）と並んで、その行に出る
    expect(rows.find((r) => r.path.join(" ") === "p")?.shortcut).toBe(
      "Ctrl+Shift+P, Ctrl+Alt+A",
    );
  });

  it("書いたキーでコマンドを動かし、引数も渡せる。ターミナルに届かない", () => {
    const problems = setUserShortcuts(
      [
        { key: "ctrl+alt+n", command: "workspace.new" },
        { key: "Alt+J", command: "pane.focus:down" },
        { key: "Ctrl++", command: "scale:in" },
      ],
      LINUX,
    );
    expect(problems).toStrictEqual([]);
    const r = press(LINUX, [key("n", "ca"), key("j", "a"), key("+", "c")]);
    expect(r.runs).toStrictEqual([
      { id: "workspace.new" },
      { id: "pane.focus", arg: "down" },
      { id: "scale", arg: "in" },
    ]);
    expect(r.passed.length).toBe(0);
    // 足していないキーは今までどおりターミナルに届く
    expect(press(LINUX, [key("j", "")]).passed.length).toBe(1);
  });

  it("リーダーの木に無いワークスペースのコマンド（#296）も、Shortcut に足せる（引数つきも）。`?` の一覧では、w の下ではなく、最後の Shortcut だけの操作に並ぶ", () => {
    const problems = setUserShortcuts(
      [
        { key: "Ctrl+Alt+1", command: "workspace.nth:0" },
        { key: "Ctrl+Alt+J", command: "workspace.step:next" },
        { key: "Ctrl+Alt+K", command: "workspace.move:up" },
        { key: "Ctrl+Alt+L", command: "workspace.last" },
        { key: "Ctrl+Alt+X", command: "workspace.close" },
        { key: "Ctrl+Alt+R", command: "workspace.rename" },
      ],
      LINUX,
    );
    expect(problems).toStrictEqual([]);
    const r = press(LINUX, [
      key("1", "ca"),
      key("j", "ca"),
      key("k", "ca"),
      key("l", "ca"),
      key("x", "ca"),
      key("r", "ca"),
    ]);
    expect(r.runs).toStrictEqual([
      { id: "workspace.nth", arg: 0 },
      { id: "workspace.step", arg: "next" },
      { id: "workspace.move", arg: "up" },
      { id: "workspace.last" },
      { id: "workspace.close" },
      { id: "workspace.rename" },
    ]);
    const rows = helpRows(LINUX);
    expect(
      !rows.some((r) => r.path[0] === "w" && r.path.length > 1),
    ).toBeTruthy();
    expect(rows.find((r) => r.label === T("leader.ws.close"))?.shortcut).toBe(
      "Ctrl+Alt+X",
    );
  });

  it("同じキーの既定の Shortcut に勝ち、none なら既定の Shortcut を消すだけ", () => {
    expect(
      setUserShortcuts(
        [
          { key: "Ctrl+Shift+D", command: "pane.close" },
          { key: "Ctrl+Shift+E", command: "none" },
        ],
        LINUX,
      ),
    ).toStrictEqual([]);
    expect(press(LINUX, [key("D", "cs")]).runs).toStrictEqual([
      { id: "pane.close" },
    ]);
    expect(press(LINUX, [key("E", "cs")]).passed.length).toBe(1);
    // `?` の一覧：消した・奪われた既定の Shortcut は出ず、足した Shortcut は最初の行に出る
    const rows = helpRows(LINUX);
    const of = (label: string) => rows.find((r) => r.label === label);
    expect(of(T("leader.pane.split.right"))).toBeUndefined();
    expect(of(T("leader.pane.split.down"))).toBeUndefined();
    expect(of(T("leader.pane.close"))?.shortcut).toBe("Ctrl+Shift+D");
  });

  it("間違いは理由を返し、ほかの Shortcut は使う", () => {
    const problems = setUserShortcuts(
      [
        { key: "Ctrl+Alt+X", command: "nothing.here" },
        { key: "Hyper+X", command: "workspace.new" },
        { key: "j", command: "workspace.new" },
        { key: "Ctrl+Shift+K", command: "workspace.new" },
        { key: "Ctrl+Alt+B", command: "browser.new" },
        { key: "Ctrl+Alt+Y", command: "clipboard.history" },
      ],
      LINUX,
    );
    expect(problems.length).toBe(5);
    expect(problems[0]).toMatch(/nothing\.here/);
    expect(problems[1]).toMatch(/Hyper/);
    expect(problems[3].endsWith(T("shortcut.err.leader"))).toBeTruthy();
    // 内蔵ブラウザを使わないときは、browser.* は使えない
    expect(problems[4]).toMatch(/browser\.new/);
    expect(press(LINUX, [key("y", "ca")]).runs).toStrictEqual([
      { id: "clipboard.history" },
    ]);
  });

  it("キーの名前は大文字小文字を問わず受け、無い名前は間違いにする", () => {
    const problems = setUserShortcuts(
      [
        { key: "Ctrl+Alt+enter", command: "workspace.new" },
        { key: "Ctrl+Alt+Left", command: "pane.focus:left" },
        { key: "Ctrl+Alt+Foo", command: "workspace.new" },
      ],
      LINUX,
    );
    expect(problems.length).toBe(1);
    expect(problems[0]).toMatch(/Foo/);
    const r = press(LINUX, [key("Enter", "ca"), key("ArrowLeft", "ca")]);
    expect(r.runs).toStrictEqual([
      { id: "workspace.new" },
      { id: "pane.focus", arg: "left" },
    ]);
  });

  it("同じキーを別の書き方で 2 つのファイルに書いたら、後のファイルが勝つ。同じファイルなら間違い", () => {
    const problems = setUserShortcuts(
      [
        { key: "Ctrl+Alt+N", command: "workspace.new", source: 0 },
        { key: "ctrl+alt+n", command: "workspace.close", source: 1 },
        { key: "Ctrl+Alt+M", command: "workspace.new", source: 0 },
        { key: "control+alt+m", command: "workspace.close", source: 0 },
      ],
      LINUX,
    );
    expect(problems.length).toBe(1);
    expect(press(LINUX, [key("n", "ca")]).runs).toStrictEqual([
      { id: "workspace.close" },
    ]);
    expect(press(LINUX, [key("m", "ca")]).runs).toStrictEqual([
      { id: "workspace.new" },
    ]);
  });

  it("木から外したタブを作るコマンド（#456。旧 o n・o N・d n）も、Shortcut に足せる。browser.* は、内蔵ブラウザが有効なときだけ", () => {
    const list = [
      { key: "Ctrl+Alt+D", command: "db.open" },
      { key: "Ctrl+Alt+B", command: "browser.new" },
      { key: "Ctrl+Alt+I", command: "browser.incognito" },
      { key: "Ctrl+Alt+N", command: "tab.create" },
    ];
    const off = setUserShortcuts(list, LINUX);
    expect(off.length).toBe(2);
    expect(off[0]).toMatch(/browser\.new/);
    expect(off[1]).toMatch(/browser\.incognito/);
    expect(press(LINUX, [key("d", "ca"), key("n", "ca")]).runs).toStrictEqual([
      { id: "db.open" },
      { id: "tab.create" },
    ]);
    setBrowserEnabled(true);
    try {
      expect(setUserShortcuts(list, LINUX)).toStrictEqual([]);
      expect(press(LINUX, [key("b", "ca"), key("i", "ca")]).runs).toStrictEqual(
        [{ id: "browser.new" }, { id: "browser.incognito" }],
      );
    } finally {
      setBrowserEnabled(false);
    }
  });

  it("ページに渡すキーに入る", () => {
    setUserShortcuts([{ key: "Ctrl+Alt+N", command: "workspace.new" }], LINUX);
    expect(
      interceptKeys(LINUX).some(
        (k) => k.ctrl && k.alt && k.key === "n" && !k.enter,
      ),
    ).toBeTruthy();
  });
});

describe("Detached Window のリーダー（#614）", () => {
  const ENV: Partial<Env> = { tree: detachedLeader(true), shortcuts: false };

  it("w t n は Main Window への頼み（n は空のタブを作る）、d はタブを戻す、p はペインの Dialog。それ以外のキーは何も動かさず出る", () => {
    for (const mac of [MAC, LINUX]) {
      const run = (k: string) =>
        press(mac, [LEADER_KEY(mac), key(k)], ENV).runs;
      expect(run("w")).toStrictEqual([{ id: "workspace.switch" }]);
      expect(run("t")).toStrictEqual([{ id: "workspace.switch", arg: "tab" }]);
      expect(run("n")).toStrictEqual([{ id: "tab.create" }]);
      expect(run("d")).toStrictEqual([{ id: "tab.detach" }]);
      expect(run("p")).toStrictEqual([{ id: "tab.panes" }]);
      expect(run("a")).toStrictEqual([]);
      expect(run("x")).toStrictEqual([]);
    }
  });

  it("ペインの Dialog を開けないタブには、p が無い", () => {
    const tree = detachedLeader(false);
    const r = press(LINUX, [LEADER_KEY(LINUX), key("p")], { tree });
    expect(r.runs).toStrictEqual([]);
    expect(menuRows([], LINUX, tree).some((m) => m.keys === "p")).toBe(false);
  });

  it("リーダーを通さない Shortcut は受けない（shortcuts が偽）。リーダーのキーは受ける", () => {
    const r = press(MAC, [key("w", "m")], ENV);
    expect(r.runs).toStrictEqual([]);
    expect(r.passed.length).toBe(1);
    expect(press(MAC, [LEADER_KEY(MAC)], ENV).state.leader).toStrictEqual([]);
  });
});

describe("設定の画面の Shortcut の一覧", () => {
  const ev = (key: string, code: string, extra: Partial<KeyLike> = {}) => ({
    key,
    code,
    ctrlKey: false,
    altKey: false,
    shiftKey: false,
    metaKey: false,
    ...extra,
  });
  const find = (key: string) => listShortcuts(MAC).find((s) => s.key === key);
  const reset = () => {
    setBrowserEnabled(false);
    setUserShortcuts([], MAC);
  };

  it("既定のものと、設定で足したものを並べる。設定で消した既定のものは、消していると分かる", () => {
    try {
      setUserShortcuts(
        [
          { key: "Ctrl+Alt+N", command: "workspace.new", source: 0 },
          { key: "Cmd+D", command: "none", source: 1 },
        ],
        MAC,
      );
      expect(find("Cmd+,")?.command).toBe("settings.open");
      expect(find("Cmd+,")?.source).toBeUndefined();
      expect(find("Ctrl+Alt+N")?.source).toBe(0);
      const off = listShortcuts(MAC).filter((s) => s.key === "Cmd+D");
      expect(off.map((s) => [s.command, s.source])).toStrictEqual([
        ["none", 1],
      ]);
      // 何を消しているかが分かる
      expect(off[0]?.label).not.toBe("");
    } finally {
      reset();
    }
  });

  it("ブラウザのときだけ別の操作になるキーも、1 行にまとめる", () => {
    try {
      setBrowserEnabled(true);
      const keys = listShortcuts(MAC).map((s) => s.key);
      expect(new Set(keys).size).toBe(keys.length);
      expect(find("Cmd+R")?.label ?? "").toMatch(/ \/ /);
    } finally {
      reset();
    }
  });

  it("選べる操作の名前は、どれも設定に書ける", () => {
    const list = commandChoices();
    expect(
      setUserShortcuts(
        list.map((c, i) => ({
          key: `Ctrl+Alt+${String.fromCharCode(0x4e00 + i)}`,
          command: c.command,
        })),
        MAC,
      ),
    ).toStrictEqual([]);
    reset();
    expect(list.every((c) => c.label !== "")).toBeTruthy();
  });

  it("押したキーを、設定の書き方にする", () => {
    const key = (e: KeyLike) => writeKey(e, MAC);
    expect(
      key(ev("D", "KeyD", { metaKey: true, shiftKey: true })),
    ).toStrictEqual({
      key: "Cmd+Shift+D",
    });
    // Option を押すと字が替わるキーは、物理キーの字にする
    expect(key(ev("˜", "KeyN", { ctrlKey: true, altKey: true }))).toStrictEqual(
      {
        key: "Ctrl+Alt+N",
      },
    );
    expect(key(ev(",", "Comma", { metaKey: true }))).toStrictEqual({
      key: "Cmd+,",
    });
    expect(key(ev(" ", "Space", { ctrlKey: true }))).toStrictEqual({
      key: "Ctrl+Space",
    });
    // Option+Space は、Mac では空白でない字になる
    expect(key(ev("\u00a0", "Space", { altKey: true }))).toStrictEqual({
      key: "Alt+Space",
    });
    // 字のまま打てるなら、物理キーの字（QWERTY の Q の所）でなく、その字
    expect(key(ev("a", "KeyQ", { ctrlKey: true }))).toStrictEqual({
      key: "Ctrl+A",
    });
    expect(key(ev("Meta", "MetaLeft", { metaKey: true }))).toBeNull();
    expect(key(ev("a", "KeyA"))?.error).toBeTruthy();
    expect(
      key(ev("k", "KeyK", { metaKey: true }))?.error,
      "リーダー",
    ).toBeTruthy();
  });

  it("+ と = は同じキー。付けた操作は、既定の Shortcut に勝つ", () => {
    try {
      for (const e of [
        ev("+", "Equal", { metaKey: true, shiftKey: true }),
        ev("=", "Equal", { metaKey: true }),
      ]) {
        reset();
        const k = writeKey(e, MAC);
        expect(k).toStrictEqual({ key: "Cmd+=" });
        for (const written of [k?.key ?? "", "Cmd++", "Cmd+Shift++"]) {
          setUserShortcuts([{ key: written, command: "tab.new" }], MAC);
          expect(shortcutCommand(e, MAC), written).toStrictEqual({
            id: "tab.new",
          });
        }
      }
    } finally {
      reset();
    }
  });

  it("設定に別の書き方で書いてあるキーは、その書き方のまま書く", () => {
    try {
      setUserShortcuts([{ key: "ctrl+alt+n", command: "tab.new" }], MAC);
      expect(
        writeKey(ev("n", "KeyN", { ctrlKey: true, altKey: true }), MAC),
      ).toStrictEqual({ key: "ctrl+alt+n" });
    } finally {
      reset();
    }
  });
});

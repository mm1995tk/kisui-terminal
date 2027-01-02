// ペインの Dialog（リーダーの `p`。PanesDialog.tsx。#457）の中のキー。Main Window と Detached Window（#614）の両方が使う。
// 画面の仕組み（Solid）に依らない。決まりは docs/key-design.md。

import { isComposingKey } from "#ui-kit/ime.ts";
import type { KeyLike } from "../../../features/commands/guiKeys.ts";
import {
  placeItem,
  type FooterRow,
} from "../../../features/commands/placeKeys.ts";
import { WHAT_KEYS, type What } from "../../../features/serve-panes/paneMap.ts";
import type { Direction } from "../../../panes/tree.ts";
import { T } from "../../../i18n/index.ts";

/** Dialog の中のキーが表す動き。どれも、地図で選んでいるペインに行う。 */
export type PanesDialogKey =
  /** 選ぶペインを、その向きの隣へ移す（隣が無ければ動かない） */
  | { kind: "select"; dir: Direction }
  /** 選んでいるペインにフォーカスを移して、Dialog を閉じる */
  | { kind: "focus" }
  /** 選んでいるペインを分ける（足すものと向きを待つ間のキーに替わる。splitDirKey） */
  | { kind: "split" }
  /** 選んでいるペインを、自分だけのタブに出す（種類の違うペインと並んでいるとき） */
  | { kind: "leave" }
  /** 選んでいるペインを、その向きの隣と入れ替える */
  | { kind: "swap"; dir: Direction }
  /** 選んでいるペインを浮かせる・浮いているなら元の並びに戻す */
  | { kind: "float" }
  /** 選んでいるペインを閉じる */
  | { kind: "close" }
  /** フォーカスしているペインだけを出す・全部を戻す */
  | { kind: "zoom" }
  /** Dialog を閉じて、リサイズモードに入る */
  | { kind: "resize" }
  /** このタブを、Detached Window へ移す（Detached Window にあるなら、Main Window へ戻す）。Dialog は閉じる */
  | { kind: "detach" }
  /** この Dialog のキーの一覧を出す（`?`） */
  | { kind: "help" };

/** 向きのキー（h j k l と矢印）。向きでなければ undefined。 */
function dirOf(key: string): Direction | undefined {
  switch (key) {
    case "h":
    case "ArrowLeft":
      return "left";
    case "j":
    case "ArrowDown":
      return "down";
    case "k":
    case "ArrowUp":
      return "up";
    case "l":
    case "ArrowRight":
      return "right";
  }
  return undefined;
}

const SWAP: Readonly<Record<string, Direction>> = {
  H: "left",
  J: "down",
  K: "up",
  L: "right",
};

/**
 * Dialog の中のキー（字を打つ入力欄は無いので、字をそのまま使える。Esc は ModalCard が閉じるのに使う）。
 * 選ぶ向きは、Workspace switcher と同じ h j k l（矢印も）。入れ替えは、Workspace switcher の並べ替え（J K）と同じく Shift を足した H J K L。
 * Alt・Cmd・Ctrl を重ねたものと、変換中のキーは受けない。
 */
export function panesDialogKey(e: KeyLike): PanesDialogKey | null {
  if (isComposingKey(e)) return null;
  if (e.ctrlKey || e.metaKey || e.altKey) return null;
  const swap = SWAP[e.key];
  if (swap) return { kind: "swap", dir: swap };
  const dir = dirOf(e.key);
  if (dir) return e.shiftKey ? null : { kind: "select", dir };
  switch (e.key) {
    case "Enter":
      return e.shiftKey ? null : { kind: "focus" };
    case "s":
      return { kind: "split" };
    case "o":
      return { kind: "leave" };
    case "f":
      return { kind: "float" };
    case "x":
      return { kind: "close" };
    case "z":
      return { kind: "zoom" };
    case "r":
      return { kind: "resize" };
    case "d":
      return { kind: "detach" };
    case "?":
      return { kind: "help" };
  }
  return null;
}

/** 字 → 足すもの（paneMap.ts の WHAT_KEYS の逆） */
const WHAT = new Map(
  (Object.entries(WHAT_KEYS) as [What, string][]).map(([w, k]) => [k, w]),
);

/** 分ける向きを待つ間（`s` のあと）のキーが表す動き。 */
export type SplitDirKey =
  /** 足すものを決める（向きを待つのは続く） */
  | { kind: "what"; what: What }
  /** 足す Pane を動かすマシンを、次・前に替える（向きを待つのは続く） */
  | { kind: "machine"; to: "next" | "prev" }
  /** その向きに分ける */
  | { kind: "dir"; dir: Direction }
  /** 分けるのをやめる（Dialog は閉じない） */
  | { kind: "cancel" };

/**
 * 分ける向きを待つ間のキー。向き（h j k l・矢印）と、足すもの（kinds にあるものの字）と、足す Pane のマシン（Tab・Shift+Tab）と、
 * やめる（Esc）だけで、ほかは受けない。
 * Alt・Cmd・Ctrl を重ねたものと、変換中のキー（変換を取り消す Esc を含む）も受けない。Shift は、字で見分ける（B）。
 */
export function splitDirKey(
  e: KeyLike,
  kinds: readonly What[] = [],
): SplitDirKey | null {
  if (isComposingKey(e)) return null;
  if (e.ctrlKey || e.metaKey || e.altKey) return null;
  if (e.key === "Tab")
    return { kind: "machine", to: e.shiftKey ? "prev" : "next" };
  const what = WHAT.get(e.key);
  if (what) return kinds.includes(what) ? { kind: "what", what } : null;
  if (e.shiftKey) return null;
  if (e.key === "Escape") return { kind: "cancel" };
  const dir = dirOf(e.key);
  return dir ? { kind: "dir", dir } : null;
}

/** Dialog の Key footer を決める、Dialog の今の状態。 */
export interface PanesDialogState {
  /** 分ける向きを待っているか（`s` のあと） */
  splitting: boolean;
  /** 分けるときに足せるもの（空なら、ターミナルだけ） */
  kinds: readonly What[];
  /** 選んでいるペインを、自分だけのタブに出せるか */
  canLeave: boolean;
  /** 選んでいるペインに f が効くか。float は浮かせる、dock は元の並びに戻す */
  float?: "float" | "dock";
  /** ペインを出せない間か */
  empty: boolean;
  /** 選んでいるペインに、入れ替えられる隣があるか */
  swappable: boolean;
  /** フォーカスしているペインだけを出す・全部を戻すことができるか */
  canZoom: boolean;
  /** リサイズモードで動かせる境目があるか（見えているペインが 2 つ以上。#706） */
  canResize: boolean;
  /** このタブが Detached Window にあるか（Detached Window の Dialog。`d` の名前が、戻す操作になる） */
  detached: boolean;
}

/**
 * Dialog の Key footer（共通フッタ）に出す、今効く操作。「選んでいるペイン」と「このタブ」の 2 行。
 * 効かない操作は出さない。どの Dialog でも同じ意味のキー（h j k l・Enter・Esc・`?`）は出さない（意味が変わる、分ける向きを待つ間を除く）。
 * - splitting：分ける向きを待っている間。足すものと、向きと、やめる Esc だけ（`?` は効かないので出さない）。マシンを替える Tab は、
 *   ここではなく、マシンの並びの横に出す（PanesDialog.tsx）
 * - empty：ペインを出せない間。効く操作は無いので、見出しだけ
 * ふだんの操作のキーと probes は `?` の一覧の表（placeKeys.ts の termWindow）から引く（placeItem）。このファイルのテストが、出す操作を判定が受けることと、
 * 表の操作がどれも、どこかの状態で Key footer に出ることを確かめる。
 */
export function panesDialogFooter(s: PanesDialogState): FooterRow[] {
  if (!s.empty && s.splitting)
    return [
      ...(s.kinds.length > 0
        ? [
            {
              title: T("termWindow.foot.what"),
              items: [...WHAT]
                .filter(([, what]) => s.kinds.includes(what))
                .map(([k, what]) => ({
                  keys: [k],
                  label: T(`termWindow.keys.what.${what}`),
                  probes: [k],
                })),
            },
          ]
        : []),
      {
        title: T("termWindow.foot.split"),
        items: [
          {
            keys: ["h", "j", "k", "l"],
            label: T("termWindow.keys.splitDir"),
            probes: ["h", "j", "k", "l"],
          },
          {
            keys: ["Esc"],
            label: T("termWindow.keys.splitCancel"),
            probes: ["Escape"],
          },
        ],
      },
    ];
  const item = (keys: string, label: Parameters<typeof T>[0]) =>
    placeItem("termWindow", keys, T(label));
  const on = <V>(cond: boolean, v: V): V[] => (cond ? [v] : []);
  const live = !s.empty;
  return [
    {
      title: T("termWindow.foot.pane"),
      items: [
        ...on(live, item("s", "termWindow.keys.split")),
        ...on(live && s.swappable, item("H J K L", "termWindow.keys.swap")),
        ...on(live && s.canLeave, item("o", "termWindow.keys.leave")),
        ...(live && s.float ? [item("f", `termWindow.keys.${s.float}`)] : []),
        ...on(live, item("x", "termWindow.keys.close")),
      ],
    },
    {
      title: T("termWindow.foot.tab"),
      items: [
        ...on(live && s.canZoom, item("z", "termWindow.keys.zoom")),
        ...on(live && s.canResize, item("r", "termWindow.keys.resize")),
        ...on(
          live,
          item(
            "d",
            s.detached ? "termWindow.keys.attach" : "termWindow.keys.detach",
          ),
        ),
      ],
    },
  ];
}

/**
 * 分けて足す Pane のマシン。undefined なら、足す側のふだんの決め方に任せる。
 * 人が選んだマシン（picked）は、選ぶ欄が消えても（そのマシンが切れて、つながっているマシンが 1 台になった）そのまま渡す。渡さないと、
 * 黙って別のマシンで動く。渡せば、つながっていないことを足す側が伝える。
 */
export function splitTarget(
  picked: string | undefined,
  choosing: boolean,
  own: string | undefined,
): string | undefined {
  return picked ?? (choosing ? own : undefined);
}

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;
  const { COMMON_KEYS, placeKeys } =
    await import("../../../features/commands/placeKeys.ts");

  const key = (k: string, mods: Partial<KeyLike> = {}): KeyLike => ({
    key: k,
    ctrlKey: false,
    shiftKey: false,
    altKey: false,
    metaKey: false,
    ...mods,
  });

  const DIRS = [
    ["h", "ArrowLeft", "left"],
    ["j", "ArrowDown", "down"],
    ["k", "ArrowUp", "up"],
    ["l", "ArrowRight", "right"],
  ] as const;

  describe("ターミナルのタブの Dialog のキー", () => {
    it("h j k l と矢印で、選ぶペインを隣へ移す", () => {
      for (const [letter, arrow, dir] of DIRS)
        for (const k of [letter, arrow])
          expect(panesDialogKey(key(k))).toStrictEqual({ kind: "select", dir });
    });

    it("H J K L（Shift）で、選んでいるペインを隣と入れ替える", () => {
      for (const [letter, , dir] of DIRS)
        expect(
          panesDialogKey(key(letter.toUpperCase(), { shiftKey: true })),
        ).toStrictEqual({ kind: "swap", dir });
      // Shift+矢印は受けない（入れ替えは字だけ）
      expect(panesDialogKey(key("ArrowLeft", { shiftKey: true }))).toBeNull();
    });

    it("Enter はフォーカスを移して閉じ、s は分け、o は外に出し、x は閉じ、z は隠し、r はリサイズモード、? は一覧", () => {
      expect(panesDialogKey(key("Enter"))).toStrictEqual({ kind: "focus" });
      expect(panesDialogKey(key("s"))).toStrictEqual({ kind: "split" });
      expect(panesDialogKey(key("o"))).toStrictEqual({ kind: "leave" });
      expect(panesDialogKey(key("x"))).toStrictEqual({ kind: "close" });
      expect(panesDialogKey(key("z"))).toStrictEqual({ kind: "zoom" });
      expect(panesDialogKey(key("r"))).toStrictEqual({ kind: "resize" });
      expect(panesDialogKey(key("d"))).toStrictEqual({ kind: "detach" });
      expect(panesDialogKey(key("?", { shiftKey: true }))).toStrictEqual({
        kind: "help",
      });
    });

    it("タブを作る・閉じる・名前を変える・移すキーは持たない（Workspace switcher がする）", () => {
      for (const k of ["n", "N", "R", "m", "Tab", "1"])
        expect(panesDialogKey(key(k)), k).toBeNull();
      expect(panesDialogKey(key("Enter", { shiftKey: true }))).toBeNull();
    });

    it("Ctrl・Alt・Cmd を重ねたものと、変換中のキーは受けない", () => {
      for (const k of ["h", "s", "x", "Enter", "H"]) {
        expect(panesDialogKey(key(k, { ctrlKey: true }))).toBeNull();
        expect(panesDialogKey(key(k, { altKey: true }))).toBeNull();
        expect(panesDialogKey(key(k, { metaKey: true }))).toBeNull();
        expect(panesDialogKey(key(k, { isComposing: true }))).toBeNull();
      }
      // macOS：変換を確かめる Enter は isComposing が false で keyCode が 229
      expect(panesDialogKey(key("Enter", { keyCode: 229 }))).toBeNull();
    });

    it("`?` の一覧の表（placeKeys.ts の termWindow）のキーを、判定が受ける", () => {
      for (const r of placeKeys().termWindow.rows)
        for (const p of r.probes)
          expect(
            panesDialogKey(key(p, { shiftKey: /^[A-Z?]$/.test(p) })),
            `${r.keys}: ${p}`,
          ).not.toBeNull();
    });
  });

  describe("分ける向きを待つ間のキー（s のあと）", () => {
    it("h j k l と矢印で、その向きに分ける", () => {
      for (const [letter, arrow, dir] of DIRS)
        for (const k of [letter, arrow])
          expect(splitDirKey(key(k))).toStrictEqual({ kind: "dir", dir });
    });

    it("Esc でやめる。変換を取り消す Esc ではやめない", () => {
      expect(splitDirKey(key("Escape"))).toStrictEqual({ kind: "cancel" });
      expect(splitDirKey(key("Escape", { isComposing: true }))).toBeNull();
      expect(splitDirKey(key("Escape", { keyCode: 229 }))).toBeNull();
    });

    it("足すものを、空のタブと同じ字で決める。足せないものの字は受けない", () => {
      const kinds = ["terminal", "browser", "incognito", "db", "tab"] as const;
      const what = (k: string) =>
        splitDirKey(key(k, { shiftKey: k === "B" }), kinds);
      expect(["t", "b", "B", "d", "m"].map(what)).toStrictEqual(
        kinds.map((w) => ({ kind: "what", what: w })),
      );
      expect(splitDirKey(key("b"), ["terminal", "db"])).toBeNull();
      expect(splitDirKey(key("d"))).toBeNull();
      expect(splitDirKey(key("d", { ctrlKey: true }), kinds)).toBeNull();
    });

    it("Tab で足す Pane のマシンを次に、Shift+Tab で前に替える", () => {
      expect(splitDirKey(key("Tab"))).toStrictEqual({
        kind: "machine",
        to: "next",
      });
      expect(splitDirKey(key("Tab", { shiftKey: true }))).toStrictEqual({
        kind: "machine",
        to: "prev",
      });
      expect(splitDirKey(key("Tab", { ctrlKey: true }))).toBeNull();
    });

    it("ほかのキーと、修飾キーを重ねたものは受けない", () => {
      for (const k of ["s", "x", "Enter", "?", "z"])
        expect(splitDirKey(key(k)), k).toBeNull();
      expect(splitDirKey(key("H", { shiftKey: true }))).toBeNull();
      expect(splitDirKey(key("h", { ctrlKey: true }))).toBeNull();
    });
  });

  describe("panesDialogFooter（Dialog の Key footer の今効く操作。#488）", () => {
    const all: PanesDialogState = {
      splitting: false,
      kinds: ["terminal", "browser", "incognito", "db", "tab"],
      canLeave: true,
      float: "float",
      empty: false,
      swappable: true,
      canZoom: true,
      canResize: true,
      detached: false,
    };
    const shown = (rows: FooterRow[]) =>
      rows.map((r) => [r.title, r.items.map((i) => i.keys.join(" "))]);

    it("全部効くときは、選んでいるペインの行と、このタブの行に、全部の操作を出す", () => {
      expect(shown(panesDialogFooter(all))).toStrictEqual([
        ["Selected pane", ["s", "H J K L", "o", "f", "x"]],
        ["This tab", ["z", "r", "d"]],
      ]);
    });

    it("Detached Window にあるタブでは、d は戻す操作の名前で出る", () => {
      const items = panesDialogFooter({ ...all, detached: true })[1].items;
      expect(items.at(-1)?.label).toStrictEqual("attach");
      expect(panesDialogFooter(all)[1].items.at(-1)?.label).toStrictEqual(
        "detach",
      );
    });

    it("隣が無ければ H J K L を、隠せなければ z を出さない（x は、どのペインでも出す）", () => {
      expect(
        shown(
          panesDialogFooter({
            ...all,
            swappable: false,
            canZoom: false,
          }),
        ),
      ).toStrictEqual([
        ["Selected pane", ["s", "o", "f", "x"]],
        ["This tab", ["r", "d"]],
      ]);
    });

    it("動かせる境目が無ければ（ペインが 1 つ）r を出さない（#706）", () => {
      expect(
        shown(
          panesDialogFooter({
            ...all,
            swappable: false,
            canZoom: false,
            canResize: false,
          }),
        ),
      ).toStrictEqual([
        ["Selected pane", ["s", "o", "f", "x"]],
        ["This tab", ["d"]],
      ]);
    });

    it("分ける向きを待つ間は、足すものと、向きと、やめる Esc だけ。ターミナルしか足せなければ、向きと Esc だけ", () => {
      const split = { ...all, splitting: true };
      expect(shown(panesDialogFooter(split))).toStrictEqual([
        ["What to open", ["t", "b", "B", "d", "m"]],
        ["Split direction", ["h j k l", "Esc"]],
      ]);
      expect(
        shown(panesDialogFooter({ ...split, kinds: ["terminal", "db"] }))[0],
      ).toStrictEqual(["What to open", ["t", "d"]]);
      expect(shown(panesDialogFooter({ ...split, kinds: [] }))).toStrictEqual([
        ["Split direction", ["h j k l", "Esc"]],
      ]);
    });

    it("違う種類のペインと並んでいなければ、o を出さない", () => {
      expect(
        shown(panesDialogFooter({ ...all, canLeave: false }))[0],
      ).toStrictEqual(["Selected pane", ["s", "H J K L", "f", "x"]]);
    });

    it("f は、浮いているペインでは戻す操作の名前になり、浮かせられなければ出さない（#1013）", () => {
      const f = (float: PanesDialogState["float"]) =>
        panesDialogFooter({ ...all, float })[0].items.find(
          (i) => i.keys[0] === "f",
        )?.label;
      expect(f("float")).toBe("float");
      expect(f("dock")).toBe("dock");
      expect(f(undefined)).toBeUndefined();
    });

    it("ペインを出せない間は、効く操作が無いので、見出しだけ", () => {
      for (const splitting of [false, true])
        expect(
          shown(panesDialogFooter({ ...all, empty: true, splitting })),
        ).toStrictEqual([
          ["Selected pane", []],
          ["This tab", []],
        ]);
    });

    it("Key footer に出す操作は、どれも判定が受ける（案内と受けるキーがずれない）", () => {
      for (const r of panesDialogFooter(all))
        for (const i of r.items)
          for (const p of i.probes)
            expect(
              panesDialogKey(key(p, { shiftKey: /^[A-Z?]$/.test(p) })),
              `${i.keys}: ${p}`,
            ).not.toBeNull();
      for (const r of panesDialogFooter({ ...all, splitting: true }))
        for (const i of r.items)
          for (const p of i.probes)
            expect(
              splitDirKey(key(p, { shiftKey: p === "B" }), all.kinds),
              `${i.keys}: ${p}`,
            ).not.toBeNull();
    });

    it("`?` の一覧の表の操作は、どこでも同じキー（h j k l・Enter・Esc・`?`）を除き、どれも Key footer に出る。ふだんの Key footer には、どこでも同じキーを出さない", () => {
      const probes = panesDialogFooter(all).flatMap((r) =>
        r.items.flatMap((i) => i.probes),
      );
      for (const r of placeKeys().termWindow.rows)
        for (const p of r.probes)
          if (!COMMON_KEYS.has(p))
            expect(probes.includes(p), `${r.keys}: ${p}`).toBeTruthy();
      for (const p of probes) expect(!COMMON_KEYS.has(p), p).toBeTruthy();
    });
  });

  it("分ける：選んだマシンが切れて、選ぶ欄が消えても、別のマシンに替えない", () => {
    expect(splitTarget("devbox", false, "local")).toBe("devbox");
    expect(splitTarget("devbox", true, "local")).toBe("devbox");
  });

  it("分ける：マシンを選んでいなければ、分ける Pane のマシンか、ふだんの決め方", () => {
    expect(splitTarget(undefined, true, "local")).toBe("local");
    expect(splitTarget(undefined, false, "local")).toBeUndefined();
  });
}

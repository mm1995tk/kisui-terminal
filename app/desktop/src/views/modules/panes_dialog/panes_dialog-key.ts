// ペインの Dialog（リーダーの `p`。panes_dialog.tsx。#457）の中のキー。Main Window と Detached Window（#614）の両方が使う。
// 画面の仕組み（Solid）に依らない。決まりは docs/key-design.md。

import { isComposingKey } from "#support/ui/ime.ts";
import type { KeyLike } from "../../../features/commands/gui_keys.ts";
import {
  placeItem,
  type FooterRow,
} from "../../../features/commands/place_keys.ts";
import {
  WHAT_KEYS,
  type What,
} from "../../../features/serve_panes/pane_map.ts";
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

/** 字 → 足すもの（pane_map.ts の WHAT_KEYS の逆） */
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
 *   ここではなく、マシンの並びの横に出す（panes_dialog.tsx）
 * - empty：ペインを出せない間。効く操作は無いので、見出しだけ
 * ふだんの操作のキーと probes は `?` の一覧の表（place_keys.ts の termWindow）から引く（placeItem）。このファイルのテストが、出す操作を判定が受けることと、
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
    await import("../../../features/commands/place_keys.ts");
  const { composing, footerKeys, footerProbes, press, presses } =
    await import("../../../../tests/support/keys.ts");

  const DIRS: [string, Direction][] = [
    ["h ArrowLeft", "left"],
    ["j ArrowDown", "down"],
    ["k ArrowUp", "up"],
    ["l ArrowRight", "right"],
  ];

  describe("ペインの Dialog のキー", () => {
    it("h j k l と矢印で隣を選び、H J K L（Shift）で隣と入れ替える。ほかは 1 字ずつの操作", () => {
      for (const [keys, dir] of DIRS) {
        for (const [k, e] of presses(keys))
          expect(panesDialogKey(e), k).toStrictEqual({ kind: "select", dir });
        const letter = keys[0]!.toUpperCase();
        expect(panesDialogKey(press(letter))).toStrictEqual({
          kind: "swap",
          dir,
        });
      }
      const kinds: [string, PanesDialogKey["kind"]][] = [
        ["Enter", "focus"],
        ["s", "split"],
        ["o", "leave"],
        ["f", "float"],
        ["x", "close"],
        ["z", "zoom"],
        ["r", "resize"],
        ["d", "detach"],
        ["?", "help"],
      ];
      for (const [k, kind] of kinds)
        expect(panesDialogKey(press(k)), k).toStrictEqual({ kind });
    });

    it("タブへの操作（Workspace switcher がする）・Ctrl Alt Cmd を重ねたもの・変換中のキーは受けない", () => {
      const others =
        "n N R m Tab 1 Shift+Enter Shift+ArrowLeft Ctrl+h Alt+s Cmd+x Ctrl+H";
      for (const [k, e] of presses(others))
        expect(panesDialogKey(e), k).toBeNull();
      for (const e of composing("Enter")) expect(panesDialogKey(e)).toBeNull();
    });
  });

  describe("分ける向きを待つ間のキー（s のあと）", () => {
    const ALL: What[] = ["terminal", "browser", "incognito", "db", "tab"];

    it("h j k l と矢印でその向きに分け、Tab でマシンを替え、Esc でやめる", () => {
      for (const [keys, dir] of DIRS)
        for (const [k, e] of presses(keys))
          expect(splitDirKey(e), k).toStrictEqual({ kind: "dir", dir });
      expect(["Tab", "Shift+Tab"].map((k) => splitDirKey(press(k)))).toEqual([
        { kind: "machine", to: "next" },
        { kind: "machine", to: "prev" },
      ]);
      expect(splitDirKey(press("Escape"))).toStrictEqual({ kind: "cancel" });
    });

    it("足すものを、空のタブと同じ字で決める。足せないものの字は受けない", () => {
      expect(
        presses("t b B d m").map(([, e]) => splitDirKey(e, ALL)),
      ).toStrictEqual(ALL.map((what) => ({ kind: "what", what })));
      expect(splitDirKey(press("b"), ["terminal", "db"])).toBeNull();
      expect(splitDirKey(press("d"))).toBeNull();
    });

    it("ほかのキー・修飾キーを重ねたもの・変換を取り消す Esc は受けない", () => {
      for (const [k, e] of presses("s x Enter ? z H Ctrl+h Ctrl+d Ctrl+Tab"))
        expect(splitDirKey(e, ALL), k).toBeNull();
      for (const e of composing("Escape")) expect(splitDirKey(e)).toBeNull();
    });
  });

  describe("Key footer の今効く操作（#488）", () => {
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
    const footer = (s: Partial<PanesDialogState> = {}) =>
      panesDialogFooter({ ...all, ...s });

    it("選んでいるペインと、このタブの 2 行。できない操作は出さない", () => {
      const pane = (keys: string[]) => ["Selected pane", keys];
      const tab = (keys: string[]) => ["This tab", keys];
      expect(footerKeys(footer())).toStrictEqual([
        pane(["s", "H J K L", "o", "f", "x"]),
        tab(["z", "r", "d"]),
      ]);
      // ペインが 1 つだけで、浮かせられない
      const alone = {
        swappable: false,
        canLeave: false,
        float: undefined,
        canZoom: false,
        canResize: false,
      };
      expect(footerKeys(footer(alone))).toStrictEqual([
        pane(["s", "x"]),
        tab(["d"]),
      ]);
      // ペインを出せない間は、見出しだけ
      for (const splitting of [false, true])
        expect(footerKeys(footer({ empty: true, splitting }))).toStrictEqual([
          pane([]),
          tab([]),
        ]);
    });

    it("浮いているペインの f と、Detached Window の d は、戻す操作の名前になる（#1013）", () => {
      const label = (key: string, s: Partial<PanesDialogState>) =>
        footer(s)
          .flatMap((r) => r.items)
          .find((i) => i.keys[0] === key)?.label;
      expect([label("f", {}), label("f", { float: "dock" })]).toStrictEqual([
        "float",
        "dock",
      ]);
      expect([label("d", {}), label("d", { detached: true })]).toStrictEqual([
        "detach",
        "attach",
      ]);
    });

    it("分ける向きを待つ間は、足せるものと、向きと、やめる Esc だけ", () => {
      const split = (kinds: What[]) =>
        footerKeys(footer({ splitting: true, kinds }));
      const dirs = ["Split direction", ["h j k l", "Esc"]];
      expect(split(all.kinds as What[])).toStrictEqual([
        ["What to open", ["t", "b", "B", "d", "m"]],
        dirs,
      ]);
      expect(split(["terminal", "db"])).toStrictEqual([
        ["What to open", ["t", "d"]],
        dirs,
      ]);
      expect(split([])).toStrictEqual([dirs]);
    });

    it("出すキーは、どれも判定が受ける。`?` の一覧の表の操作は、どこでも同じキーを除き、どれも出る", () => {
      const shown = footerProbes(footer());
      const table = placeKeys().termWindow.rows.flatMap((r) => r.probes);
      for (const p of [...shown, ...table])
        expect(panesDialogKey(press(p)), p).not.toBeNull();
      for (const p of footerProbes(footer({ splitting: true })))
        expect(splitDirKey(press(p), all.kinds), p).not.toBeNull();
      const own = table.filter((p) => !COMMON_KEYS.has(p));
      expect(new Set(shown)).toStrictEqual(new Set(own));
    });
  });

  it("分ける Pane のマシンは、選んだもの（選ぶ欄が消えても替えない）。選んでいなければ、分ける Pane のマシンか、ふだんの決め方", () => {
    expect(splitTarget("devbox", false, "local")).toBe("devbox");
    expect(splitTarget("devbox", true, "local")).toBe("devbox");
    expect(splitTarget(undefined, true, "local")).toBe("local");
    expect(splitTarget(undefined, false, "local")).toBeUndefined();
  });
}

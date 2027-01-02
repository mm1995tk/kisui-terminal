// マシンのダイアログ（リーダーの m。machine.tsx の MachineDialog）の、画面の仕組み（Solid）に依らない部分。
// 一覧の行の組み立てと、ダイアログの中のキー、操作ができるかの判定。

import { isComposingKey } from "#support/ui/ime.ts";
import { T } from "../../i18n/index.ts";
import type { Health, MachineGroup } from "../workspaces/machine_bands.ts";
import type { KeyLike } from "../commands/gui_keys.ts";
import { listStep } from "../commands/place_keys.ts";
import type { MachineStatus } from "./status.ts";

/** 一覧の 1 行（マシン 1 台）。 */
export interface MachineRow {
  target: string;
  label: string;
  health: Health;
  /** つながりの状態の 1 行（サイドバーの見出しの下と同じ言葉）。つながっていれば「つながっています」 */
  status: string;
  /** 待ち時間の残り（「3 秒後」）。毎秒変わるので、読み上げる status とは分ける */
  countdown?: string;
  /** 状態のツールチップ（理由など） */
  title: string;
  /** そのマシンのターミナルのタブ（マシンの kisui serve のワークスペース）の数 */
  terminalTabs: number;
  /** 名前を変えたり外したり切ったりできるか（「ローカル」はできない） */
  removable: boolean;
  /** config.toml にだけ書いたマシンか。Dialog からは外せず、名前も変えられない */
  fixed: boolean;
  /** 接続（セッション）があるか。切れるのは、あるときだけ */
  hasSession: boolean;
  /** つなぎ直す・今すぐつなぐができるか（無ければ、今は待つだけ） */
  retry?: "now" | "again";
  /** 手元の PC のペインの操作を、時間を決めて許している間の、残りの時間の字（pane_grant.ts。許していなければ無い） */
  grant?: string;
  /** ssh 先のプログラムに、このコンピュータのマイクをいつも許しているか（#717。features/mic/mic.ts） */
  micAlways?: boolean;
}

const healthText = (h: Health): string => T(`health.${h}`);

/**
 * サイドバーの見出しの材料（groups）から、ダイアログの行を作る。
 * statusOf は見出しの下の 1 行（controller.ts の statusOf）。hasSession は、そのマシンの接続があるか。
 */
export function machineRows(
  groups: readonly MachineGroup[],
  statusOf: (target: string) => MachineStatus,
  hasSession: (target: string) => boolean,
  grantOf: (target: string) => string | undefined = () => undefined,
  micAlways: (target: string) => boolean = () => false,
): MachineRow[] {
  return groups.map((g) => {
    const st = statusOf(g.target);
    return {
      target: g.target,
      label: g.label,
      health: g.health,
      status: st.text || healthText(g.health),
      countdown: st.countdown,
      title: st.title,
      terminalTabs: g.bands.length,
      removable: g.removable,
      fixed: g.fixed,
      hasSession: hasSession(g.target),
      retry: st.retry,
      ...(grantOf(g.target) !== undefined ? { grant: grantOf(g.target) } : {}),
      ...(micAlways(g.target) ? { micAlways: true } : {}),
    };
  });
}

/**
 * ダイアログの中の操作。newTab は、今のワークスペースに空のタブを作り、選んだマシンを、そのタブの中に作る Pane のマシンにしておく（Enter。#461）。
 * terminal は、選んだマシンの新しいターミナルが始まるフォルダとシェルを変える Dialog を出す（t。#485。term_defaults.ts）。
 * grant は、選んだマシンのペインに、手元の PC のペインの操作を、時間を決めて許す Dialog を出す（p。pane_grant.ts）。
 * grantEnd は、その許可を時間の前に終える（P）。DB の権限の引き上げ（DB のタブの Dialog の p と P）と同じキー。
 * micForget は、そのマシンにマイクをいつも許したのを取り消す（m。#717。次からまた聞く）。
 */
export type MachineAction =
  | "add"
  | "rename"
  | "remove"
  | "disconnect"
  | "reconnect"
  | "newTab"
  | "terminal"
  | "grant"
  | "grantEnd"
  | "micForget";

/** ダイアログの中のキーが表す動き。 */
export type MachineKey =
  | { kind: "move"; to: "next" | "prev" | "first" | "last" }
  | { kind: "action"; action: MachineAction }
  | { kind: "help" };

/**
 * ダイアログの中のキー（入力欄が無いので、字をそのまま使える。Esc は ModalCard が取り消しに使う）。
 * Alt・Cmd・Ctrl を重ねたものは受けない（Shift は、G と ? の字が出るので受ける。Ctrl+J・Ctrl+K は、ほかの一覧と同じく次・前の行）。
 * Enter は、修飾キーを何も重ねないときだけ受ける（Shift+Enter も受けない）。変換を確定する Enter は受けない（isComposingKey）。
 */
export function machineKey(e: KeyLike): MachineKey | null {
  if (isComposingKey(e)) return null;
  if (e.key === "Enter")
    return e.ctrlKey || e.metaKey || e.altKey || e.shiftKey
      ? null
      : { kind: "action", action: "newTab" };
  const step = listStep(e);
  if (step !== 0) return { kind: "move", to: step === 1 ? "next" : "prev" };
  if (e.ctrlKey || e.metaKey || e.altKey) return null;
  switch (e.key) {
    case "j":
    case "ArrowDown":
      return { kind: "move", to: "next" };
    case "k":
    case "ArrowUp":
      return { kind: "move", to: "prev" };
    case "g":
    case "Home":
      return { kind: "move", to: "first" };
    case "G":
    case "End":
      return { kind: "move", to: "last" };
    case "a":
      return { kind: "action", action: "add" };
    case "r":
      return { kind: "action", action: "rename" };
    case "d":
      return { kind: "action", action: "remove" };
    case "x":
      return { kind: "action", action: "disconnect" };
    case "c":
      return { kind: "action", action: "reconnect" };
    case "t":
      return { kind: "action", action: "terminal" };
    case "p":
      return { kind: "action", action: "grant" };
    case "P":
      return { kind: "action", action: "grantEnd" };
    case "m":
      return { kind: "action", action: "micForget" };
    case "?":
      return { kind: "help" };
  }
  return null;
}

/**
 * 選ぶ行を動かす。次・前は、端では反対の端へ回る（最後の行の次は先頭、先頭の前は最後の行）。
 * 行が無ければ 0。i が並びの外（行が減った直後など）なら、まず並びの中に収めてから動かす。
 */
export function moveRow(
  i: number,
  to: "next" | "prev" | "first" | "last",
  n: number,
): number {
  if (n <= 0) return 0;
  if (to === "first") return 0;
  if (to === "last") return n - 1;
  const at = Math.min(n - 1, Math.max(0, i));
  return (at + (to === "next" ? 1 : -1) + n) % n;
}

/** 行を選び直す。同じマシンが残っていればそれ、消えていれば元の位置（端なら 1 つ前）。 */
export function keepRow(
  rows: readonly { target: string }[],
  target: string | undefined,
  index: number,
): number {
  const i = rows.findIndex((r) => r.target === target);
  if (i >= 0) return i;
  return Math.min(Math.max(0, index), Math.max(0, rows.length - 1));
}

/**
 * 選んだマシンに操作ができるか。できなければ、その理由（ダイアログに出す）。
 * hasWorkspace は、今のワークスペースがあるか（newTab だけが見る。タブは今のワークスペースに作るので、無ければ作れない。
 * 渡し忘れて「ある」側に倒れないよう、既定値は置かない）。
 */
export function canDo(
  row: MachineRow,
  action: Exclude<MachineAction, "add">,
  hasWorkspace: boolean,
): string | null {
  switch (action) {
    case "newTab":
      // つながっていないマシンを、黙ってほかのマシンに替えない（空のタブで選べるのも、つながっているマシンだけ）
      // r でつなぎ直せるときだけ r を案内する（つないでいる最中・待つだけのときは、r も断られる）
      if (row.health !== "up")
        return row.retry
          ? T("machine.cant.newTab.down", { label: row.label })
          : T("machine.cant.newTab.pending", { label: row.label });
      if (!hasWorkspace) return T("machine.cant.newTab.noWorkspace");
      return null;
    case "rename":
    case "remove": {
      if (!row.removable)
        return T(`machine.cant.${action}.local`, { label: row.label });
      if (row.fixed)
        return T(`machine.cant.${action}.fixed`, { label: row.label });
      return null;
    }
    case "terminal":
      // 「ローカル」は [server] に書けるので、変えられる。config.toml にだけあるマシンは、Dialog からは書けない
      if (row.fixed)
        return T("machine.cant.terminal.fixed", { label: row.label });
      return null;
    case "grant":
      // 許す相手は ssh 先のマシン（手元の PC のペインは、何も許さなくても手元の PC に届く）
      if (!row.removable)
        return T("machine.cant.grant.local", { label: row.label });
      return null;
    case "grantEnd":
      if (row.grant === undefined)
        return T("machine.cant.grantEnd.none", { label: row.label });
      return null;
    case "micForget":
      if (!row.micAlways)
        return T("machine.cant.micForget.none", { label: row.label });
      return null;
    case "disconnect":
      if (!row.removable)
        return T("machine.cant.disconnect.local", { label: row.label });
      if (!row.hasSession)
        return T("machine.cant.disconnect.none", { label: row.label });
      return null;
    case "reconnect":
      if (!row.retry)
        return row.health === "up"
          ? T("machine.cant.reconnect.up", { label: row.label })
          : T("machine.cant.reconnect.pending", { label: row.label });
      return null;
  }
}

/** ワークスペースを作るマシンを選ぶ Dialog（リーダーの `w n`。machine.tsx の MachinePicker）の、行の中のキーが表す動き。 */
export type PickerKey =
  | { kind: "move"; to: "next" | "prev" | "first" | "last" }
  | { kind: "choose" }
  | { kind: "help" };

/**
 * 選ぶ Dialog の中のキー（入力欄が無いので、字をそのまま使える。Esc は ModalCard が取り消しに使う）。
 * マシンのダイアログの動かし方（j k g G・矢印・Ctrl+J / Ctrl+K）と `?`（キーの一覧）に、決める Enter を足したもの。
 * 足す・名前を変えるなどの操作のキー（a n d x r t）は受けない。
 */
export function pickerKey(e: KeyLike): PickerKey | null {
  if (isComposingKey(e)) return null;
  if (e.key === "Enter" && !e.ctrlKey && !e.metaKey && !e.altKey && !e.shiftKey)
    return { kind: "choose" };
  const k = machineKey(e);
  return k?.kind === "move" || k?.kind === "help" ? k : null;
}

/** ワークスペースを作れるマシン（つながっているもの）。 */
export function creatableRows(rows: readonly MachineRow[]): MachineRow[] {
  return rows.filter((r) => r.health === "up");
}

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;

  const ev = (key: string, extra: object = {}): KeyLike => ({
    key,
    ctrlKey: false,
    altKey: false,
    metaKey: false,
    shiftKey: false,
    ...extra,
  });
  const CTRL = { ctrlKey: true };
  const META = { metaKey: true };
  const ALT = { altKey: true };
  const SHIFT = { shiftKey: true };
  const COMPOSING = { isComposing: true };

  const row = (over: Partial<MachineRow> = {}): MachineRow => ({
    target: "dev",
    label: "dev",
    health: "up",
    status: "つながっています",
    title: "",
    terminalTabs: 0,
    removable: true,
    fixed: false,
    hasSession: true,
    ...over,
  });

  describe("machineRows", () => {
    const group = (target: string, health: Health): MachineGroup => ({
      target,
      label: target,
      removable: true,
      fixed: false,
      color: "#fff",
      health,
      bands: [],
    });
    const quiet = { text: "", title: "" };

    it("ワークスペースが無いマシンと、つながっていないマシンも、数と状態を持って並ぶ。状態の文が空なら、つながりの様子を言う", () => {
      const rows = machineRows(
        [group("a", "up"), group("b", "down"), group("c", "down")],
        (t) =>
          t === "b" ? { text: "no", title: "boom", retry: "again" } : quiet,
        (t) => t === "a",
      );
      expect(
        rows.map((r) => [r.status, r.title, r.retry, r.hasSession]),
      ).toStrictEqual([
        [T("health.up"), "", undefined, true],
        ["no", "boom", "again", false],
        [T("health.down"), "", undefined, false],
      ]);
      expect(rows[0]!.terminalTabs).toBe(0);
    });

    it("許している間の残りの時間と、マイクをいつも許したことは、そのマシンの行にだけ入る", () => {
      const rows = machineRows(
        [group("a", "up"), group("b", "up")],
        () => quiet,
        () => true,
        (t) => (t === "a" ? "12m" : undefined),
        (t) => t === "b",
      );
      expect(rows.map((r) => [r.grant, r.micAlways])).toStrictEqual([
        ["12m", undefined],
        [undefined, true],
      ]);
    });
  });

  describe("一覧の中のキー", () => {
    const move = (to: string) => ({ kind: "move", to });
    const moves = [
      [ev("j"), "next"],
      [ev("ArrowDown"), "next"],
      [ev("j", CTRL), "next"],
      [ev("k"), "prev"],
      [ev("ArrowUp"), "prev"],
      [ev("k", CTRL), "prev"],
      [ev("g"), "first"],
      [ev("G", SHIFT), "last"],
    ] as const;
    const actions = {
      a: "add",
      r: "rename",
      d: "remove",
      x: "disconnect",
      c: "reconnect",
      t: "terminal",
      p: "grant",
      P: "grantEnd",
      m: "micForget",
      Enter: "newTab",
    };

    it("マシンの Dialog は、移るキー・操作のキー・? を受ける", () => {
      for (const [e, to] of moves)
        expect(machineKey(e), e.key).toStrictEqual(move(to));
      for (const [key, action] of Object.entries(actions))
        expect(machineKey(ev(key)), key).toStrictEqual({
          kind: "action",
          action,
        });
      expect(machineKey(ev("?", SHIFT))).toStrictEqual({ kind: "help" });
      expect(machineKey(ev("z"))).toBeNull();
    });

    it("マシンを選ぶ Dialog は、移るキー・決める Enter・? だけを受ける", () => {
      for (const [e, to] of moves)
        expect(pickerKey(e), e.key).toStrictEqual(move(to));
      expect(pickerKey(ev("Enter"))).toStrictEqual({ kind: "choose" });
      expect(pickerKey(ev("?", SHIFT))).toStrictEqual({ kind: "help" });
      for (const key of Object.keys(actions).filter((k) => k !== "Enter"))
        expect(pickerKey(ev(key)), key).toBeNull();
    });

    it("修飾キーを重ねたものと、変換中のキーは受けない", () => {
      for (const read of [machineKey, pickerKey]) {
        for (const extra of [CTRL, META, ALT, COMPOSING])
          for (const key of ["r", "?", "Enter"])
            expect(
              read(ev(key, extra)),
              JSON.stringify([key, extra]),
            ).toBeNull();
        expect(read(ev("Enter", SHIFT))).toBeNull();
        // macOS で変換を確定する Enter（isComposing が false で keyCode が 229）
        expect(read(ev("Enter", { keyCode: 229 }))).toBeNull();
      }
    });
  });

  describe("選ぶ行", () => {
    it.each([
      [0, "next", 3, 1],
      [1, "prev", 3, 0],
      // 端では反対の端へ回る
      [0, "prev", 3, 2],
      [2, "next", 3, 0],
      [0, "next", 1, 0],
      [1, "first", 3, 0],
      [1, "last", 3, 2],
      [0, "next", 0, 0],
      // 並びの外の位置からは、並びの中に収めてから動かす
      [5, "prev", 3, 1],
      [5, "next", 3, 0],
      [-1, "next", 3, 1],
    ] as const)("%i から %s へ（%i 行）：%i", (i, to, n, want) => {
      expect(moveRow(i, to, n)).toBe(want);
    });

    it("消えた行は、元の位置（端なら 1 つ前）に選び直す", () => {
      const rows = [{ target: "a" }, { target: "b" }];
      expect(keepRow(rows, "b", 0)).toBe(1);
      expect(keepRow(rows, "gone", 5)).toBe(1);
      expect(keepRow([], "gone", 0)).toBe(0);
    });
  });

  describe("canDo", () => {
    const local = { removable: false };
    const fixed = { fixed: true };
    const down = { health: "down", hasSession: false } as const;
    /** 理由の文のキー（machine.cant.…）。できるなら null */
    const cases: [
      string,
      Exclude<MachineAction, "add">,
      Partial<MachineRow>,
      string | null,
    ][] = [
      ["足したマシンの名前は変えられる", "rename", down, null],
      ["足したマシンは外せる", "remove", down, null],
      ["「ローカル」の名前", "rename", local, "rename.local"],
      ["「ローカル」を外す", "remove", local, "remove.local"],
      ["config.toml のマシンの名前", "rename", fixed, "rename.fixed"],
      ["config.toml のマシンを外す", "remove", fixed, "remove.fixed"],
      // ターミナルの始め方は、「ローカル」なら [server] に書ける。つながっていなくても変えられる
      ["「ローカル」のターミナルの始め方", "terminal", local, null],
      ["切れているマシンのターミナルの始め方", "terminal", down, null],
      [
        "config.toml のマシンのターミナルの始め方",
        "terminal",
        fixed,
        "terminal.fixed",
      ],
      ["config.toml のマシンを許す", "grant", { ...fixed, ...down }, null],
      ["許しているマシンを許し直す", "grant", { grant: "5m" }, null],
      ["「ローカル」を許す", "grant", local, "grant.local"],
      ["許している間に終える", "grantEnd", { grant: "5m" }, null],
      ["許していないのに終える", "grantEnd", {}, "grantEnd.none"],
      ["いつも許したマイクを取り消す", "micForget", { micAlways: true }, null],
      ["許していないマイクを取り消す", "micForget", {}, "micForget.none"],
      ["config.toml のマシンを切る", "disconnect", fixed, null],
      ["「ローカル」を切る", "disconnect", local, "disconnect.local"],
      ["つないでいないマシンを切る", "disconnect", down, "disconnect.none"],
      [
        "失敗したマシンをつなぎ直す",
        "reconnect",
        { ...down, retry: "again" },
        null,
      ],
      ["待ち時間中に今すぐつなぐ", "reconnect", { retry: "now" }, null],
      ["つながっているのにつなぎ直す", "reconnect", {}, "reconnect.up"],
      ["つないでいる最中につなぎ直す", "reconnect", down, "reconnect.pending"],
      // タブ作成（#461）。c でつなぎ直せるときだけ、c を案内する
      ["つながっているマシンにタブ", "newTab", { ...local, ...fixed }, null],
      [
        "切れているマシンにタブ",
        "newTab",
        { ...down, retry: "again" },
        "newTab.down",
      ],
      ["つないでいる最中のマシンにタブ", "newTab", down, "newTab.pending"],
    ];
    it.each(cases)("%s（%s）", (_, action, over, why) => {
      expect(canDo(row(over), action, true)).toBe(
        why &&
          T(`machine.cant.${why}` as Parameters<typeof T>[0], { label: "dev" }),
      );
    });

    it("今のワークスペースが無ければ、タブは作れない。つながっていないことを先に言う", () => {
      expect(canDo(row(), "newTab", false)).toBe(
        T("machine.cant.newTab.noWorkspace"),
      );
      expect(canDo(row(down), "newTab", false)).toBe(
        T("machine.cant.newTab.pending", { label: "dev" }),
      );
    });
  });

  it("ワークスペースを作れるのは、つながっているマシンだけ", () => {
    const rows = (["up", "down", "pending"] as const).map((health) =>
      row({ target: health, health }),
    );
    expect(creatableRows(rows).map((r) => r.target)).toStrictEqual(["up"]);
  });
}

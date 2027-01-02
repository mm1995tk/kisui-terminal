// マシンのダイアログ（リーダーの m。MachineDialog.tsx）の、画面の仕組み（Solid）に依らない部分。
// 一覧の行の組み立てと、ダイアログの中のキー、操作ができるかの判定。

import { isComposingKey } from "#ui-kit/ime.ts";
import { T } from "../../i18n/index.ts";
import type { Health, MachineGroup } from "../workspaces/rows.ts";
import type { KeyLike } from "../commands/guiKeys.ts";
import { listStep } from "../commands/placeKeys.ts";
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
  /** 手元の PC のペインの操作を、時間を決めて許している間の、残りの時間の字（paneGrant.ts。許していなければ無い） */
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
 * terminal は、選んだマシンの新しいターミナルが始まるフォルダとシェルを変える Dialog を出す（t。#485。termDefaults.ts）。
 * grant は、選んだマシンのペインに、手元の PC のペインの操作を、時間を決めて許す Dialog を出す（p。paneGrant.ts）。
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

/** ワークスペースを作るマシンを選ぶ Dialog（リーダーの `w n`。MachinePicker.tsx）の、行の中のキーが表す動き。 */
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
  const { statusLine } = await import("./status.ts");
  const { setLang } = await import("../../i18n/index.ts");

  // 日本語の文で確かめる（画面の言葉の既定は英語）
  setLang("ja");

  const ev = (key: string, extra: object = {}) => ({
    key,
    ctrlKey: false,
    altKey: false,
    metaKey: false,
    shiftKey: false,
    ...extra,
  });

  const group = (over: Partial<MachineGroup>): MachineGroup => ({
    target: "dev",
    label: "dev",
    removable: true,
    fixed: false,
    color: "#fff",
    health: "up",
    bands: [],
    ...over,
  });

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
    it("ワークスペースが無いマシンと、つながっていないマシンも、数と状態を持って並ぶ", () => {
      const rows = machineRows(
        [
          group({ target: "local", label: "ローカル", removable: false }),
          group({ target: "a", label: "a", health: "down" }),
        ],
        (t) =>
          t === "a"
            ? { text: "つながりません", title: "boom", retry: "again" }
            : statusLine(undefined),
        (t) => t === "local",
      );
      expect(rows.length).toBe(2);
      expect(rows[0].status).toBe("つながっています");
      expect(rows[0].terminalTabs).toBe(0);
      expect(rows[1].status).toBe("つながりません");
      expect(rows[1].title).toBe("boom");
      expect(rows[1].retry).toBe("again");
      expect(rows[1].hasSession).toBe(false);
    });

    it("状態の文が空でつながっていなければ、「つながっていません」", () => {
      const [r] = machineRows(
        [group({ health: "down" })],
        () => ({ text: "", title: "" }),
        () => false,
      );
      expect(r.status).toBe("つながっていません");
    });
  });

  describe("machineKey", () => {
    it("操作のキー", () => {
      for (const [k, action] of [
        ["a", "add"],
        ["r", "rename"],
        ["d", "remove"],
        ["x", "disconnect"],
        ["c", "reconnect"],
        ["t", "terminal"],
        ["p", "grant"],
      ] as const)
        expect(machineKey(ev(k))).toStrictEqual({ kind: "action", action });
      // P（Shift+p）は、時間の前に終える
      expect(machineKey(ev("P", { shiftKey: true }))).toStrictEqual({
        kind: "action",
        action: "grantEnd",
      });
    });

    it("移るキー（j k / 矢印 / Ctrl+J Ctrl+K / g G）", () => {
      expect(machineKey(ev("j"))).toStrictEqual({ kind: "move", to: "next" });
      expect(machineKey(ev("ArrowUp"))).toStrictEqual({
        kind: "move",
        to: "prev",
      });
      expect(machineKey(ev("j", { ctrlKey: true }))).toStrictEqual({
        kind: "move",
        to: "next",
      });
      expect(machineKey(ev("g"))).toStrictEqual({ kind: "move", to: "first" });
      expect(machineKey(ev("G", { shiftKey: true }))).toStrictEqual({
        kind: "move",
        to: "last",
      });
    });

    it("Enter はタブ作成を始める（#461）。修飾キーを重ねた Enter と、変換を確定する Enter は受けない", () => {
      expect(machineKey(ev("Enter"))).toStrictEqual({
        kind: "action",
        action: "newTab",
      });
      for (const extra of [
        { ctrlKey: true },
        { metaKey: true },
        { altKey: true },
        { shiftKey: true },
        { isComposing: true },
        // macOS で変換を確定する Enter（isComposing が false で keyCode が 229）
        { keyCode: 229 },
      ])
        expect(machineKey(ev("Enter", extra))).toBeNull();
    });

    it("? は一覧。修飾キーを重ねたもの・変換中は受けない", () => {
      expect(machineKey(ev("?", { shiftKey: true }))).toStrictEqual({
        kind: "help",
      });
      for (const extra of [
        { ctrlKey: true },
        { metaKey: true },
        { altKey: true },
        { isComposing: true },
      ])
        expect(machineKey(ev("r", extra))).toBeNull();
      expect(machineKey(ev("z"))).toBeNull();
    });
  });

  describe("moveRow・keepRow", () => {
    it("次・前は 1 つずつ動き、端では反対の端へ回る", () => {
      expect(moveRow(0, "next", 3)).toBe(1);
      expect(moveRow(1, "prev", 3)).toBe(0);
      expect(moveRow(0, "prev", 3)).toBe(2);
      expect(moveRow(2, "next", 3)).toBe(0);
      expect(moveRow(0, "next", 1)).toBe(0);
      expect(moveRow(0, "prev", 1)).toBe(0);
      expect(moveRow(1, "first", 3)).toBe(0);
      expect(moveRow(1, "last", 3)).toBe(2);
      expect(moveRow(0, "next", 0)).toBe(0);
    });

    it("並びの外の位置からは、並びの中に収めてから動かす", () => {
      expect(moveRow(5, "prev", 3)).toBe(1);
      expect(moveRow(5, "next", 3)).toBe(0);
      expect(moveRow(-1, "next", 3)).toBe(1);
    });

    it("消えた行は、元の位置（端なら 1 つ前）に選び直す", () => {
      const rows = [{ target: "a" }, { target: "b" }];
      expect(keepRow(rows, "b", 0)).toBe(1);
      expect(keepRow(rows, "gone", 5)).toBe(1);
      expect(keepRow([], "gone", 0)).toBe(0);
    });
  });

  describe("canDo", () => {
    it("config.toml で決めたマシンと「ローカル」は、名前を変えられず外せない", () => {
      for (const a of ["rename", "remove"] as const) {
        expect(canDo(row({ fixed: true }), a, true) ?? "").toMatch(
          /config\.toml/,
        );
        expect(canDo(row({ removable: false }), a, true) ?? "").toMatch(
          /ローカル/,
        );
        expect(canDo(row(), a, true)).toBeNull();
      }
    });

    it("ターミナルの始め方は、「ローカル」でも変えられる（[server] に書く）。config.toml で決めたマシンは変えられない", () => {
      expect(canDo(row(), "terminal", true)).toBeNull();
      expect(canDo(row({ removable: false }), "terminal", true)).toBeNull();
      // つながっていなくても、設定は変えられる
      expect(canDo(row({ health: "down" }), "terminal", false)).toBeNull();
      expect(canDo(row({ fixed: true }), "terminal", true) ?? "").toMatch(
        /config\.toml/,
      );
    });

    it("手元の PC のペインの操作を許す相手は、ssh 先のマシン。途中で終えられるのは、許している間だけ", () => {
      expect(canDo(row(), "grant", true)).toBeNull();
      expect(canDo(row({ fixed: true }), "grant", true)).toBeNull();
      expect(canDo(row({ health: "down" }), "grant", false)).toBeNull();
      expect(canDo(row({ removable: false }), "grant", true)).not.toBeNull();
      // もう許していても、許し直せる（時間を数え直す）
      expect(canDo(row({ grant: "5m" }), "grant", true)).toBeNull();
      expect(canDo(row({ grant: "5m" }), "grantEnd", true)).toBeNull();
      expect(canDo(row(), "grantEnd", true)).not.toBeNull();
    });

    it("許している間は、行に残りの時間が入る", () => {
      const rows = machineRows(
        [group({})],
        () => ({ text: "", title: "" }),
        () => true,
        (t) => (t === group({}).target ? "12m" : undefined),
      );
      expect(rows[0].grant).toBe("12m");
      expect(
        machineRows(
          [group({})],
          () => ({ text: "", title: "" }),
          () => true,
        )[0].grant,
      ).toBeUndefined();
    });

    it("config.toml で決めたマシンでも、切る・つなぎ直すはできる", () => {
      expect(canDo(row({ fixed: true }), "disconnect", true)).toBeNull();
      expect(
        canDo(
          row({ fixed: true, health: "down", retry: "again" }),
          "reconnect",
          true,
        ),
      ).toBeNull();
    });

    it("切れるのは、足したマシンで、つないでいるものだけ", () => {
      expect(canDo(row({ removable: false }), "disconnect", true)).toBeTruthy();
      expect(
        canDo(row({ hasSession: false }), "disconnect", true),
      ).toBeTruthy();
    });

    it("タブ作成を始められるのは、つながっているマシンで、今のワークスペースがあるときだけ（#461）", () => {
      expect(canDo(row(), "newTab", true)).toBeNull();
      expect(
        canDo(row({ removable: false, fixed: true }), "newTab", true),
      ).toBeNull();
      // r でつなぎ直せるときは r を案内する
      for (const retry of ["now", "again"] as const) {
        const why = canDo(
          row({ health: "down", retry, label: "devbox" }),
          "newTab",
          true,
        );
        expect(why ?? "").toMatch(/devbox はつながっていない/);
        expect(why ?? "").toMatch(/c でつなぎ直せます/);
      }
      // つないでいる最中・待つだけのとき（r も断られる）は、r を案内しない
      for (const health of ["down", "pending"] as const) {
        const why = canDo(row({ health, label: "devbox" }), "newTab", true);
        expect(why ?? "").toMatch(/devbox は今つないでいる最中/);
        expect(why ?? "").not.toMatch(/r で/);
      }
      expect(canDo(row(), "newTab", false) ?? "").toMatch(
        /ワークスペースがありません/,
      );
      // つながっていないことを先に出す（つながっても、ワークスペースが無ければ次の理由が出る）
      expect(
        canDo(row({ health: "down", retry: "again" }), "newTab", false) ?? "",
      ).toMatch(/つながっていない/);
    });

    it("つなぎ直すのは、待ち時間中・失敗・引き継がれたあとだけ", () => {
      expect(canDo(row(), "reconnect", true)).toBeTruthy();
      expect(canDo(row({ retry: "now" }), "reconnect", true)).toBeNull();
    });
  });

  describe("pickerKey / creatableRows（ワークスペースを作るマシンを選ぶ Dialog）", () => {
    it("Enter で決め、j k g G・矢印で動かす。修飾キーを重ねた Enter と変換中は受けない", () => {
      expect(pickerKey(ev("Enter"))).toStrictEqual({ kind: "choose" });
      expect(pickerKey(ev("j"))).toStrictEqual({ kind: "move", to: "next" });
      expect(pickerKey(ev("ArrowUp"))).toStrictEqual({
        kind: "move",
        to: "prev",
      });
      expect(pickerKey(ev("Enter", { shiftKey: true }))).toBeNull();
      expect(pickerKey(ev("Enter", { ctrlKey: true }))).toBeNull();
      expect(pickerKey(ev("Enter", { isComposing: true }))).toBeNull();
      // マシンのダイアログの操作（足す・外すなど）は、この Dialog では受けない
      expect(pickerKey(ev("a"))).toBeNull();
      expect(pickerKey(ev("d"))).toBeNull();
    });

    it("`?` で、キーの一覧を出す（Ctrl を重ねたものは受けない）", () => {
      expect(pickerKey(ev("?", { shiftKey: true }))).toStrictEqual({
        kind: "help",
      });
      expect(pickerKey(ev("?", { ctrlKey: true }))).toBeNull();
    });

    it("作れるのは、つながっているマシンだけ", () => {
      const rows = [
        row({ target: "a", health: "up" }),
        row({ target: "b", health: "down" }),
        row({ target: "c", health: "pending" }),
      ];
      expect(creatableRows(rows).map((r) => r.target)).toStrictEqual(["a"]);
    });
  });
}

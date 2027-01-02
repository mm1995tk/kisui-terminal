import { describe, expect, it } from "vitest";

import {
  canDo,
  creatableRows,
  keepRow,
  machineKey,
  machineRows,
  moveRow,
  pickerKey,
  type MachineRow,
} from "./machineList.ts";
import type { MachineGroup } from "../workspaces/rows.ts";
import { statusLine } from "./status.ts";
import { setLang } from "../../i18n/index.ts";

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
    expect(canDo(row({ hasSession: false }), "disconnect", true)).toBeTruthy();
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

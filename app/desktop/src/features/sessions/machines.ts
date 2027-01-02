// Dialog のマシンの一覧と、その決まり。サイドバーに出るのは「ローカル」と、設定ファイルの [[gui.machines]] のマシンだけ。
// 一覧を持つのは設定ファイル（config.toml に config.local.toml を重ねたもの）で、Dialog で足す・名前を変える・外すと、
// native 側が config.local.toml を書き換える（config_list.rs。config.toml には書かない）。ここは、書く前の確かめと、一覧の組み立てを持つ。
// どのマシンがどのマシンに届いてよいか（`--machine`・`allow_pane_to`）は machine_reach.ts が決める。

import { LOCAL } from "./native.ts";
import { T, inAllLangs } from "../../i18n/index.ts";

/** config.toml にだけ書いたマシンを変えようとしたときの理由。 */
export const fixedReason = (): string => T("machine.fixedReason");

/** 「ローカル」の表示名。 */
export const localLabel = (): string => T("machine.local");

/** 「ローカル」の名前（どの言語のものも。言語を切り替えたあとで、名前が重ならないようにする）。 */
const localLabels = (): string[] => inAllLangs("machine.local");

/** Dialog のマシン 1 台。 */
export interface Machine {
  /** ssh の行き先（~/.ssh/config のホスト名など） */
  target: string;
  /** 付けた名前。無ければ target を出す */
  name?: string;
  /** config.toml にだけ書いたマシン。Dialog からは外せず、名前も変えられない（Dialog は config.toml に書かない） */
  fixed?: boolean;
  /**
   * このマシンのペインが `kisui pane … --machine` で指してよいマシンの名前（設定ファイルの `allow_pane_to`）。
   * 設定ファイルの一覧（fromConfig）だけが付ける。Dialog からは書かない。
   */
  allowPaneTo?: string[];
}

/** `kisui pane … --machine` で、GUI の動く手元の PC を指す名前（予約語。#344）。 */
export const LOCAL_MACHINE = "local";

/** マシンの名前（付けた名前、無ければ ssh の行き先）。`--machine` で選ぶ名前。 */
export const nameOf = (m: { target: string; name?: string }): string =>
  m.name ?? m.target;

/** ssh の引数に渡してよい行き先か（native 側の valid_host と同じ決まり）。理由を返す。よければ undefined。 */
export function targetProblem(t: string): string | undefined {
  if (t === "") return T("machine.err.empty");
  if (t === LOCAL) return T("machine.err.reserved");
  if (t.length > 255) return T("machine.err.long");
  if (t.startsWith("-") || t.startsWith("@")) return T("machine.err.start");
  if (/[\s\p{Cc}]/u.test(t)) return T("machine.err.space");
  return undefined;
}

/** 名前の前後の空白を除く。空なら名前なし。 */
function cleanName(name: string | undefined): string | undefined {
  const n = name?.trim();
  return n ? n : undefined;
}

/**
 * マシンを足す。行き先の前後の空白は除く。使えない行き先・足してある行き先では、理由を返す。
 * 名前は表示の取り違えを避けるため、足してある別のマシンと同じにはできない。
 */
export function addMachine(
  list: Machine[],
  target: string,
  name?: string,
): { machines: Machine[] } | { error: string } {
  const t = target.trim();
  const problem = targetProblem(t);
  if (problem) return { error: problem };
  if (list.some((m) => m.target === t))
    return { error: T("machine.err.added", { label: labelOf(list, t) }) };
  const n = cleanName(name);
  if ((n ?? t) === LOCAL_MACHINE) return { error: T("machine.err.localName") };
  if (n !== undefined && nameTaken(list, n, t))
    return { error: T("machine.err.nameTaken", { name: n }) };
  return {
    machines: [
      ...list,
      n === undefined ? { target: t } : { target: t, name: n },
    ],
  };
}

/** 名前を変える。空にすると行き先の名前に戻る。使えない名前では、理由を返す。 */
export function renameMachine(
  list: Machine[],
  target: string,
  name: string,
): { machines: Machine[] } | { error: string } {
  if (list.some((m) => m.target === target && m.fixed))
    return { error: fixedReason() };
  const n = cleanName(name);
  if ((n ?? target) === LOCAL_MACHINE)
    return { error: T("machine.err.localName") };
  if (n !== undefined && nameTaken(list, n, target))
    return { error: T("machine.err.nameTaken", { name: n }) };
  return {
    machines: list.map((m) =>
      m.target !== target
        ? m
        : n === undefined
          ? { target }
          : { target, name: n },
    ),
  };
}

/** サイドバーに出す名前。付けた名前、無ければ ssh の行き先。「ローカル」はそのまま。 */
export function labelOf(list: Machine[], target: string): string {
  if (target === LOCAL) return localLabel();
  return list.find((m) => m.target === target)?.name ?? target;
}

/** name の名前（付けた名前か行き先）が、target 以外のマシン（と「ローカル」）と重なるか。 */
function nameTaken(list: Machine[], name: string, target: string): boolean {
  if (localLabels().includes(name)) return true;
  return list.some((m) => m.target !== target && (m.name ?? m.target) === name);
}

/** 候補（~/.ssh/config のホスト）を入力で絞る（大文字小文字を区別しない）。 */
export function filterCandidates(
  candidates: string[],
  query: string,
): string[] {
  const q = query.trim().toLowerCase();
  if (q === "") return candidates;
  return candidates.filter((c) => c.toLowerCase().includes(q));
}

/** 設定ファイルに書いたマシン 1 台（Tauri の側が読んで渡す。config.rs の ConfigMachine と同じ形）。 */
export interface ConfigMachine {
  ssh: string;
  name?: string | null;
  /** config.local.toml の項目か（両方のファイルにあれば true）。Window が書き換えられるのは true のマシンだけ */
  local?: boolean;
  /** このマシンの新しいターミナルが始まるフォルダ（start_dir。term_defaults.ts）。書いていなければ無い */
  startDir?: string | null;
  /** このマシンの新しいターミナルのシェル（shell。term_defaults.ts）。書いていなければ無い */
  shell?: string | null;
  /** allow_pane_to：このマシンのペインが `--machine` で指してよいマシンの名前（省くと空） */
  allowPaneTo?: string[] | null;
}

/** サイドバーに出すマシンの一覧（設定ファイルの順）。config.toml にだけ書いたマシンは fixed（Dialog から変えない）。 */
export function fromConfig(config: ConfigMachine[]): Machine[] {
  return config.map((c) => {
    const m: Machine = c.name
      ? { target: c.ssh, name: c.name }
      : { target: c.ssh };
    if (c.allowPaneTo?.length) m.allowPaneTo = c.allowPaneTo;
    return c.local ? m : { ...m, fixed: true };
  });
}

/** native 側が config.local.toml に書けなかった理由（config_list.rs の EditError）。 */
export interface MachineEditError {
  kind:
    | "exists"
    | "missing"
    | "entry"
    | "file"
    | "rejected"
    | "notdir"
    | "notexec";
  /**
   * 足す・変える・外す相手の ssh の行き先（exists・missing）、手元のマシンに書こうとした start_dir（notdir）・shell（notexec）、
   * 設定の間違いと同じ形の説明（ほか）
   */
  detail: string;
}

/** native 側から来た、書けなかった理由（MachineEditError の形）か。 */
export function isMachineEditError(e: unknown): e is MachineEditError {
  return (
    typeof e === "object" &&
    e !== null &&
    "kind" in e &&
    typeof e.kind === "string" &&
    "detail" in e
  );
}

/** native 側が config.local.toml に書けなかった理由を、画面に出す 1 文にする（native 側から来たもの以外も受ける）。 */
export function machineEditError(e: unknown): string {
  if (isMachineEditError(e)) {
    const { kind, detail } = e;
    if (kind === "exists") return T("machine.edit.exists", { ssh: detail });
    if (kind === "missing") return T("machine.edit.missing", { ssh: detail });
    if (kind === "notdir")
      return T("termSettings.err.notDir", { path: detail });
    if (kind === "notexec")
      return T("termSettings.err.notExec", { path: detail });
    return T("machine.edit.failed", { error: String(detail) });
  }
  return T("machine.edit.failed", { error: String(e) });
}

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;
  const { setLang } = await import("../../i18n/index.ts");

  // 日本語の文で確かめる（画面の言葉の既定は英語）
  setLang("ja");

  const refused = (r: object) => "error" in r;

  it("ssh の引数に渡してよい行き先は、空・予約語・- か @ で始まるもの・空白のあるもののほか", () => {
    for (const ok of ["dev", "user@host.example", "a".repeat(255)])
      expect(targetProblem(ok), ok).toBeUndefined();
    for (const bad of [
      "",
      LOCAL,
      "-oProxyCommand=x",
      "@x",
      "a b",
      "a\nb",
      "a".repeat(256),
    ])
      expect(targetProblem(bad), JSON.stringify(bad)).toBeDefined();
  });

  describe("足す・名前を変える", () => {
    const list: Machine[] = [{ target: "dev", name: "開発" }, { target: "db" }];

    it("足すときは前後の空白を除き、空の名前は付けない", () => {
      expect(addMachine([], "  dev ", "  ")).toStrictEqual({
        machines: [{ target: "dev" }],
      });
      expect(addMachine([{ target: "dev" }], "db", " DB ")).toStrictEqual({
        machines: [{ target: "dev" }, { target: "db", name: "DB" }],
      });
    });

    it("使えない行き先・足してある行き先と、ほかのマシンの名前・「ローカル」・local になる名前では足せない", () => {
      for (const [target, name] of [
        ["-x"],
        ["dev"],
        ["z", "開発"],
        ["z", "db"],
        ["z", "ローカル"],
        ["z", "local"],
        ["local"],
      ] as const)
        expect(
          refused(addMachine(list, target, name)),
          `${target} ${name}`,
        ).toBe(true);
      expect(refused(addMachine(list, "z", "dev"))).toBe(false);
      expect(refused(addMachine(list, "local", "home"))).toBe(false);
    });

    it("名前を空にすると行き先に戻る。今の名前のままにもできる", () => {
      expect(renameMachine(list, "dev", "")).toStrictEqual({
        machines: [{ target: "dev" }, { target: "db" }],
      });
      expect(renameMachine(list, "db", "DB")).toStrictEqual({
        machines: [list[0], { target: "db", name: "DB" }],
      });
      expect(renameMachine(list, "dev", "開発")).toStrictEqual({
        machines: list,
      });
    });

    it("重なる名前・local になる名前・config.toml にだけあるマシンの名前は変えられない", () => {
      expect(refused(renameMachine(list, "db", "開発"))).toBe(true);
      expect(refused(renameMachine(list, "db", "local"))).toBe(true);
      const local = [{ target: "local", name: "x" }];
      expect(refused(renameMachine(local, "local", ""))).toBe(true);
      expect(
        renameMachine([{ target: "a", fixed: true }], "a", "新しい"),
      ).toStrictEqual({ error: fixedReason() });
    });
  });

  it("候補を入力で絞る（大文字小文字は区別しない）", () => {
    const c = ["dev-vm", "dev-db", "Prod"];
    expect(filterCandidates(c, "")).toStrictEqual(c);
    expect(filterCandidates(c, " dev")).toStrictEqual(["dev-vm", "dev-db"]);
    expect(filterCandidates(c, "PROD")).toStrictEqual(["Prod"]);
  });

  it("サイドバーに出す名前は、付けた名前、無ければ行き先", () => {
    const list: Machine[] = [{ target: "dev", name: "開発" }, { target: "db" }];
    expect(
      [LOCAL, "dev", "db", "unknown"].map((t) => labelOf(list, t)),
    ).toStrictEqual(["ローカル", "開発", "db", "unknown"]);
  });

  it("設定ファイルの順に並べ、config.toml にだけあるマシンは fixed。allow_pane_to は、書いてあるマシンにだけ付く", () => {
    expect(
      fromConfig([
        { ssh: "dev-vm", name: "dev", allowPaneTo: ["build"] },
        { ssh: "ci", name: null, allowPaneTo: [] },
        { ssh: "mine", name: "my", local: true },
      ]),
    ).toStrictEqual([
      { target: "dev-vm", name: "dev", allowPaneTo: ["build"], fixed: true },
      { target: "ci", fixed: true },
      { target: "mine", name: "my" },
    ]);
  });

  it.each([
    [{ kind: "exists", detail: "a" }, "a は config.local.toml にもうあります"],
    [{ kind: "missing", detail: "a" }, /^a は config.local.toml にありません/],
    [
      { kind: "file", detail: "/x: 書けません" },
      "config.local.toml に書けませんでした：/x: 書けません",
    ],
    [
      { kind: "notdir", detail: "~/none" },
      "~/none というフォルダは、この PC にありません",
    ],
    [
      { kind: "notexec", detail: "~/bin/none" },
      "~/bin/none は、この PC で実行できるファイルではありません",
    ],
    ["boom", "config.local.toml に書けませんでした：boom"],
  ])("native 側が書けなかった理由 %o を 1 文にする", (e, want) => {
    expect(machineEditError(e)).toMatch(want);
  });
}

// マシンのペインの中のコマンドが、どのマシンに届いてよいか。`kisui pane … --machine` と、Window に頼むコマンド（`kisui tab` など）で、
// マシンを指す名前と、設定ファイルの `allow_pane_to`・人が時間を決めて許した間（pane_grant.ts）から決まる範囲。
import { LOCAL_MACHINE, nameOf, type Machine } from "./machines.ts";
import { LOCAL } from "./native.ts";

/**
 * `kisui pane … --machine name` のマシンの行き先。local は手元の PC（LOCAL）。ほかは、名前（付けた名前、無ければ ssh の行き先）が
 * name のマシン。無ければ undefined。名前が local のマシンは、手元の PC と区別できないので選ばない（設定ファイルなら Notice を出す）。
 */
export function machineTarget(
  list: Machine[],
  name: string,
): string | undefined {
  if (name === LOCAL_MACHINE) return LOCAL;
  return list.find((m) => nameOf(m) === name)?.target;
}

/** `--machine` で選べるマシンの名前（local が先）。 */
export function machineNames(list: Machine[]): string[] {
  return [
    LOCAL_MACHINE,
    ...list.map(nameOf).filter((n) => n !== LOCAL_MACHINE),
  ];
}

/**
 * 名前（付けた名前、無ければ ssh の行き先）が local のマシンの ssh の行き先（`--machine` で選べない。Notice に出す）。
 * Window で足したマシンも、設定ファイルに手で書いたマシンも。
 */
export function localNamed(list: Machine[]): string[] {
  return list.filter((m) => nameOf(m) === LOCAL_MACHINE).map((m) => m.target);
}

/**
 * マシン from（ssh の行き先。手元の PC は LOCAL）のペインの `kisui pane … --machine` を、マシン to に中継してよいか。
 * 手元の PC からは、どのマシンにも中継する（そのマシンには、Window がもう ssh でつないでいる）。自分のマシンを指したものも通す。
 * ssh 先のマシンからは、そのマシンの `allow_pane_to`（設定ファイル）に名前のある先にだけ中継する。書いていなければ、どこにも中継しない。
 * 手元の PC（local）は、設定ファイルでは許せない（書いてあっても数えない）。Window の前の人が時間を決めて許している間（granted。
 * pane_grant.ts）だけ中継する：手元の PC にペインを作らせると、そのマシンは手元の PC でコマンドを動かせるので、
 * 書いたまま忘れられる設定には任せない。
 * 中継を頼む通知は ssh 先の serve が作るので、頼んだ serve の言うことではなく、手元の設定で決める。
 */
export function paneRelayAllowed(
  list: Machine[],
  from: string,
  to: string,
  granted = false,
): boolean {
  if (from === LOCAL || from === to) return true;
  if (to === LOCAL) return granted;
  const allowed = list.find((m) => m.target === from)?.allowPaneTo ?? [];
  return allowed.some(
    (name) => name !== LOCAL_MACHINE && machineTarget(list, name) === to,
  );
}

/**
 * Window に頼むコマンド（`kisui tab` など。#511）が、Machine from（ssh の行き先。手元の PC は LOCAL）の Pane から、Machine to の
 * Tab に届いてよいか。決まりは `--machine` と同じ（paneRelayAllowed）：手元の PC の Pane からは、どの Machine の Tab にも届く。
 * リモートの Machine の Pane からは、その Machine の Tab と、その Machine の `allow_pane_to` に名前のある Machine の Tab にだけ届く。
 * 手元の PC の Tab（Browser tab と Database tab は、どれも手元の PC の Tab として扱う）には、Window の前の人が時間を決めて
 * 許している間（grantedLocal。pane_grant.ts）だけ届く（`allow_pane_to` の `local` は数えない）。`[server] pane_reach` は関係しない
 * （Tab は Window のもので、どの Workspace の Tab にも届く）。
 *
 * 例外：`kisui workspace context`（#613）は、この決まりを使わない。頼んだ Machine の Terminal tab が入っているワークスペースの
 * Workspace context（手元の PC に覚えたもの）を、リモートの Machine の Pane も、許し無しで読む。`kisui workspace context add` は、
 * 同じワークスペースに、どの Machine の Pane の頼みも、毎回人に聞いてから足す（理由と決まりは workspace_context/context-commands.ts）。
 * `kisui global-context`（#736）も同じで、読めるのは、ワークスペースに Terminal tab のあるどの Machine の Pane からも。
 */
export function windowReachAllowed(
  list: Machine[],
  from: string,
  to: string,
  grantedLocal: boolean,
): boolean {
  return paneRelayAllowed(list, from, to, grantedLocal);
}

/** Machine target（ssh の行き先。手元の PC は LOCAL）の、CLI での名前（`--machine` で選ぶ名前。手元の PC は local）。 */
export function machineCliName(list: Machine[], target: string): string {
  if (target === LOCAL) return LOCAL_MACHINE;
  const m = list.find((x) => x.target === target);
  return m ? nameOf(m) : target;
}

/**
 * `allow_pane_to` に `local` を書いているマシンの名前（効かないので、Notice に出す）。
 */
export function localInAllowPaneTo(list: Machine[]): string[] {
  return list.filter((m) => m.allowPaneTo?.includes(LOCAL_MACHINE)).map(nameOf);
}

/**
 * `allow_pane_to` に書いてあるが、その名前のマシンが無いもの（書き間違い。Notice に出す）。
 * マシンごとに、そのマシンの名前と、無い名前の一覧。
 */
export function unknownAllowPaneTo(
  list: Machine[],
): { machine: string; names: string[] }[] {
  return list.flatMap((m) => {
    const names = (m.allowPaneTo ?? []).filter(
      (n) => machineTarget(list, n) === undefined,
    );
    return names.length > 0 ? [{ machine: nameOf(m), names }] : [];
  });
}

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;

  /** dev は build と（効かないが）手元の PC を許している。build は何も書いていない。 */
  const machines: Machine[] = [
    {
      target: "dev-vm",
      name: "dev",
      fixed: true,
      allowPaneTo: ["build", "local"],
    },
    { target: "build" },
  ];

  describe("マシンを指す名前", () => {
    it("local は手元の PC。ほかは付けた名前、無ければ ssh の行き先", () => {
      expect(machineNames(machines)).toStrictEqual(["local", "dev", "build"]);
      expect(
        ["local", "dev", "build", "dev-vm", "nope"].map((name) =>
          machineTarget(machines, name),
        ),
      ).toStrictEqual([LOCAL, "dev-vm", "build", undefined, undefined]);
      expect(
        [LOCAL, "dev-vm", "build"].map((t) => machineCliName(machines, t)),
      ).toStrictEqual(["local", "dev", "build"]);
    });

    it("名前が local のマシンは選べず、名前の一覧にも出さない。選べないことを知らせる（名前が無ければ ssh の行き先で見る）", () => {
      const list: Machine[] = [
        { target: "a", name: "local", fixed: true },
        { target: "local" },
        { target: "local2", name: "other" },
      ];
      expect(machineTarget(list, "local")).toBe(LOCAL);
      expect(machineNames(list)).toStrictEqual(["local", "other"]);
      expect(localNamed(list)).toStrictEqual(["a", "local"]);
    });
  });

  // 許しは片方向。手元の PC は、設定に local と書いてあっても、人が時間を決めて許している間（granted）だけ
  it.each([
    [LOCAL, LOCAL, false, true],
    [LOCAL, "dev-vm", false, true],
    [LOCAL, "build", false, true],
    ["dev-vm", "dev-vm", false, true],
    ["build", "build", false, true],
    ["dev-vm", "build", false, true],
    ["build", "dev-vm", false, false],
    ["dev-vm", LOCAL, false, false],
    ["build", LOCAL, false, false],
    ["dev-vm", LOCAL, true, true],
    ["build", LOCAL, true, true],
    ["build", "dev-vm", true, false],
    ["unknown", LOCAL, false, false],
    ["unknown", "build", false, false],
  ])("%s から %s へ（許し %s）届いてよいか：%s", (from, to, granted, want) => {
    expect(paneRelayAllowed(machines, from, to, granted)).toBe(want);
    expect(windowReachAllowed(machines, from, to, granted)).toBe(want);
  });

  it("allow_pane_to の、効かない local と、どのマシンの名前でもない語を知らせる", () => {
    expect(localInAllowPaneTo(machines)).toStrictEqual(["dev"]);
    expect(unknownAllowPaneTo(machines)).toStrictEqual([]);
    const list: Machine[] = [
      // 名前でなく ssh の行き先で書いたもの（dev-vm）も、名前ではない
      { ...machines[0]!, allowPaneTo: ["buld", "build", "dev-vm"] },
      machines[1]!,
    ];
    expect(localInAllowPaneTo(list)).toStrictEqual([]);
    expect(unknownAllowPaneTo(list)).toStrictEqual([
      { machine: "dev", names: ["buld", "dev-vm"] },
    ]);
  });
}

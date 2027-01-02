// マシンのダイアログ（machine.tsx の MachineDialog）の Key footer（共通フッタ）に出す、今効く操作。
// 「選んでいるマシン」の行（Enter・n d x r t のうち、選んでいるマシンにできるもの）と、「マシンの一覧」の行（a）。
// 効かない操作（canDo が理由を返すもの）は出さない。選ぶ・移る・Esc・`?` は、どの Dialog でも同じキーなので出さない。
// Enter だけは、選ぶ Dialog の「決める」ではなく、選んだマシンでターミナルのタブを作り始める操作（このダイアログだけの意味）なので出す。
// キーと probes は `?` の一覧の表（place_keys.ts の machines）から引く（placeItem）。このファイルのテストが、出す操作を machineKey が受けることと、
// 表の操作がどれも（どの Dialog でも同じキーと、同じ操作の別のキーを除き）どこかの状態で Key footer に出ることを確かめる。
import {
  placeItem,
  type FooterItem,
  type FooterRow,
} from "../../../../features/commands/place_keys.ts";
import {
  canDo,
  type MachineAction,
  type MachineRow,
} from "../../../../features/sessions/machine_list.ts";
import { T } from "../../../../i18n/index.ts";

/** 選んでいるマシンへの操作の、表の行の書き方と、名前（i18n のキー）。出す順。 */
const SELECTED: readonly [
  Exclude<MachineAction, "add">,
  string,
  Parameters<typeof T>[0],
][] = [
  ["newTab", "Enter", "machineDialog.keys.newTab"],
  ["rename", "r", "machineDialog.keys.rename"],
  ["remove", "d", "machineDialog.keys.remove"],
  ["disconnect", "x", "machineDialog.keys.disconnect"],
  ["reconnect", "c", "machineDialog.keys.reconnect"],
  ["terminal", "t", "machineDialog.keys.terminal"],
  ["grant", "p", "machineDialog.keys.grant"],
  ["grantEnd", "P", "machineDialog.keys.grantEnd"],
  ["micForget", "m", "machineDialog.keys.micForget"],
];

/**
 * Dialog の Key footer。
 * - renaming：名前を打っている間。キーは入力欄が受けるので、見出しだけ
 * - selected：選んでいるマシン（無ければ undefined。「選んでいるマシン」の行は見出しだけ）
 * - hasWorkspace：今のワークスペースがあるか（Enter のタブ作成が使う。canDo と同じ）
 */
export function machineDialogFooter(s: {
  renaming: boolean;
  selected: MachineRow | undefined;
  hasWorkspace: boolean;
}): FooterRow[] {
  if (s.renaming) return [{ title: T("machineDialog.foot.typing"), items: [] }];
  const row = s.selected;
  const items: FooterItem[] = row
    ? SELECTED.filter(([a]) => canDo(row, a, s.hasWorkspace) === null).map(
        ([, keys, label]) => placeItem("machines", keys, T(label)),
      )
    : [];
  return [
    { title: T("machineDialog.foot.selected"), items },
    {
      title: T("machineDialog.foot.list"),
      items: [placeItem("machines", "a", T("machineDialog.keys.add"))],
    },
  ];
}

if (import.meta.vitest) {
  const { afterEach, describe, expect, it } = import.meta.vitest;
  const { COMMON_KEYS, placeKeys } =
    await import("../../../../features/commands/place_keys.ts");
  const { machineKey } =
    await import("../../../../features/sessions/machine_list.ts");
  const { setLang } = await import("../../../../i18n/index.ts");
  const { footerKeys, footerProbes, press } =
    await import("../../../../../tests/support/keys.ts");

  /** 全部の操作ができるマシン（つながっていて、config.local.toml のマシンで、接続があり、手元の PC のペインの操作を許している） */
  const remote: MachineRow = {
    target: "dev",
    label: "dev",
    health: "up",
    status: "up",
    title: "",
    terminalTabs: 1,
    removable: true,
    fixed: false,
    hasSession: true,
    retry: "now",
    grant: "30m",
    micAlways: true,
  };
  type State = Parameters<typeof machineDialogFooter>[0];
  const footer = (s: Partial<State> = {}) =>
    machineDialogFooter({
      renaming: false,
      selected: remote,
      hasWorkspace: true,
      ...s,
    });

  describe("マシンのダイアログの Key footer の今効く操作（#489）", () => {
    afterEach(() => setLang("en"));

    it("選んでいるマシンの行には、そのマシンにできる操作だけを出す", () => {
      const notGranted = { grant: undefined, micAlways: undefined };
      const local = { ...notGranted, removable: false, retry: undefined };
      const table: [string, Partial<MachineRow>, keys: string][] = [
        ["全部できる", {}, "Enter r d x c t p P m"],
        ["許していない", notGranted, "Enter r d x c t p"],
        ["config.toml だけのマシン", { fixed: true }, "Enter x c p P m"],
        ["手元の PC", local, "Enter t"],
      ];
      for (const [name, row, keys] of table)
        expect(
          footerKeys(footer({ selected: { ...remote, ...row } })),
          name,
        ).toStrictEqual([
          ["Selected machine", keys.split(" ")],
          ["Machine list", ["a"]],
        ]);
      // つながっていなくて、ワークスペースも無い
      const down: MachineRow = { ...remote, health: "down", hasSession: false };
      expect(
        footerKeys(footer({ selected: down, hasWorkspace: false }))[0]![1],
      ).toStrictEqual(["r", "d", "c", "t", "p", "P", "m"]);
    });

    it("マシンが無ければ a だけ。名前を打っている間は見出しだけ", () => {
      expect(footerKeys(footer({ selected: undefined }))).toStrictEqual([
        ["Selected machine", []],
        ["Machine list", ["a"]],
      ]);
      expect(footerKeys(footer({ renaming: true }))).toStrictEqual([
        ["Typing a name", []],
      ]);
    });

    it("見出しは設定の言語で、操作の名前はどの言語でも英語", () => {
      const labels = () => footer().flatMap((r) => r.items.map((i) => i.label));
      const en = labels();
      setLang("ja");
      expect(footer().map((r) => r.title)).toStrictEqual([
        "選んでいるマシン",
        "マシンの一覧",
      ]);
      expect(labels()).toStrictEqual(en);
    });

    it("出すキーは、どれも判定（machineKey）が受ける。`?` の一覧の表の操作は、どこでも同じキーを除き、どれも出る", () => {
      const shown = footerProbes(footer());
      for (const p of shown) expect(machineKey(press(p)), p).not.toBeNull();
      const table = placeKeys().machines.rows.flatMap((r) => r.probes);
      const own = table.filter((p) => !COMMON_KEYS.has(p));
      // Enter は、ここではタブを作る操作なので出す
      expect(new Set(shown)).toStrictEqual(new Set(["Enter", ...own]));
    });
  });
}

// マシンのダイアログ（MachineDialog.tsx）の Key footer（共通フッタ）に出す、今効く操作。
// 「選んでいるマシン」の行（Enter・n d x r t のうち、選んでいるマシンにできるもの）と、「マシンの一覧」の行（a）。
// 効かない操作（canDo が理由を返すもの）は出さない。選ぶ・移る・Esc・`?` は、どの Dialog でも同じキーなので出さない。
// Enter だけは、選ぶ Dialog の「決める」ではなく、選んだマシンでターミナルのタブを作り始める操作（このダイアログだけの意味）なので出す。
// キーと probes は `?` の一覧の表（placeKeys.ts の machines）から引く（placeItem）。このファイルのテストが、出す操作を machineKey が受けることと、
// 表の操作がどれも（どの Dialog でも同じキーと、同じ操作の別のキーを除き）どこかの状態で Key footer に出ることを確かめる。
import {
  placeItem,
  type FooterItem,
  type FooterRow,
} from "../../../../features/commands/placeKeys.ts";
import {
  canDo,
  type MachineAction,
  type MachineRow,
} from "../../../../features/sessions/machineList.ts";
import { T } from "../../../../i18n/index.ts";
import type { KeyLike } from "../../../../features/commands/guiKeys.ts";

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
    await import("../../../../features/commands/placeKeys.ts");
  const { machineKey } =
    await import("../../../../features/sessions/machineList.ts");
  const { setLang } = await import("../../../../i18n/index.ts");

  const key = (k: string, mods: Partial<KeyLike> = {}): KeyLike => ({
    key: k,
    ctrlKey: false,
    shiftKey: false,
    altKey: false,
    metaKey: false,
    ...mods,
  });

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

  const shown = (rows: FooterRow[]) =>
    rows.map((r) => [r.title, r.items.map((i) => i.keys.join(" "))]);

  describe("machineDialogFooter（マシンのダイアログの Key footer の今効く操作。#489）", () => {
    afterEach(() => setLang("en"));

    it("全部効くマシンでは、選んでいるマシンの行に Enter r d x c t p P m を、マシンの一覧の行に a を出す", () => {
      expect(
        shown(
          machineDialogFooter({
            renaming: false,
            selected: remote,
            hasWorkspace: true,
          }),
        ),
      ).toStrictEqual([
        ["Selected machine", ["Enter", "r", "d", "x", "c", "t", "p", "P", "m"]],
        ["Machine list", ["a"]],
      ]);
    });

    it("許していないマシンには P（途中で終える）も m（マイクを許したのを取り消す）も出さない。手元の PC には p も出さない", () => {
      const notGranted: MachineRow = {
        ...remote,
        grant: undefined,
        micAlways: undefined,
      };
      expect(
        shown(
          machineDialogFooter({
            renaming: false,
            selected: notGranted,
            hasWorkspace: true,
          }),
        )[0],
      ).toStrictEqual([
        "Selected machine",
        ["Enter", "r", "d", "x", "c", "t", "p"],
      ]);
    });

    it("効かない操作は出さない（config.toml だけのマシン・つながっていないマシン・ワークスペースが無いとき）", () => {
      const fixed: MachineRow = { ...remote, fixed: true };
      expect(
        shown(
          machineDialogFooter({
            renaming: false,
            selected: fixed,
            hasWorkspace: true,
          }),
        )[0],
      ).toStrictEqual(["Selected machine", ["Enter", "x", "c", "p", "P", "m"]]);
      const down: MachineRow = { ...remote, health: "down", hasSession: false };
      expect(
        shown(
          machineDialogFooter({
            renaming: false,
            selected: down,
            hasWorkspace: false,
          }),
        )[0],
      ).toStrictEqual([
        "Selected machine",
        ["r", "d", "c", "t", "p", "P", "m"],
      ]);
      const local: MachineRow = {
        ...remote,
        removable: false,
        retry: undefined,
        grant: undefined,
        micAlways: undefined,
      };
      expect(
        shown(
          machineDialogFooter({
            renaming: false,
            selected: local,
            hasWorkspace: true,
          }),
        )[0],
      ).toStrictEqual(["Selected machine", ["Enter", "t"]]);
    });

    it("マシンが無ければ、選んでいるマシンの行は見出しだけ。a は効く", () => {
      expect(
        shown(
          machineDialogFooter({
            renaming: false,
            selected: undefined,
            hasWorkspace: true,
          }),
        ),
      ).toStrictEqual([
        ["Selected machine", []],
        ["Machine list", ["a"]],
      ]);
    });

    it("名前を打っている間は、見出しだけ", () => {
      expect(
        shown(
          machineDialogFooter({
            renaming: true,
            selected: remote,
            hasWorkspace: true,
          }),
        ),
      ).toStrictEqual([["Typing a name", []]]);
    });

    it("行の見出しは設定の言語（ja は日本語）、操作の名前はどちらも英語", () => {
      setLang("ja");
      expect(
        shown(
          machineDialogFooter({
            renaming: false,
            selected: remote,
            hasWorkspace: true,
          }),
        ).map(([t]) => t),
      ).toStrictEqual(["選んでいるマシン", "マシンの一覧"]);
      const rows = machineDialogFooter({
        renaming: false,
        selected: remote,
        hasWorkspace: true,
      });
      setLang("en");
      const en = machineDialogFooter({
        renaming: false,
        selected: remote,
        hasWorkspace: true,
      });
      expect(rows.flatMap((r) => r.items.map((i) => i.label))).toStrictEqual(
        en.flatMap((r) => r.items.map((i) => i.label)),
      );
    });

    it("Key footer に出す操作は、どれも machineKey が受ける（案内と受けるキーがずれない）", () => {
      for (const r of machineDialogFooter({
        renaming: false,
        selected: remote,
        hasWorkspace: true,
      }))
        for (const i of r.items)
          for (const p of i.probes)
            expect(
              machineKey(key(p, { shiftKey: /^[A-Z?]$/.test(p) })),
              `${i.keys}: ${p}`,
            ).not.toBeNull();
    });

    it("`?` の一覧の表の操作は、どこでも同じキーと g G（同じ操作の別のキー）を除き、どれも Key footer に出る。Enter のほか、どこでも同じキーは出さない", () => {
      const probes = machineDialogFooter({
        renaming: false,
        selected: remote,
        hasWorkspace: true,
      }).flatMap((r) => r.items.flatMap((i) => i.probes));
      for (const r of placeKeys().machines.rows)
        for (const p of r.probes)
          if (!COMMON_KEYS.has(p))
            expect(probes.includes(p), `${r.keys}: ${p}`).toBeTruthy();
      // Enter は、この Dialog ではタブを作る操作（選ぶ Dialog の「決める」ではない）なので出す
      for (const p of probes)
        expect(p === "Enter" || !COMMON_KEYS.has(p), p).toBeTruthy();
    });
  });
}

import { expect, test } from "vitest";

import { LOCAL } from "./native.ts";
import {
  addMachine,
  filterCandidates,
  fromConfig,
  labelOf,
  LEGACY_KEY,
  loadMachines,
  machineEditError,
  MACHINES_KEY,
  renameMachine,
  targetProblem,
  type Machine,
} from "./machines.ts";
import type { KeyValueStore } from "../keyValueStore.ts";
import { setLang } from "../../i18n/index.ts";

// 日本語の文で確かめる（画面の言葉の既定は英語）
setLang("ja");

function mem(init: Record<string, string> = {}): KeyValueStore & {
  m: Map<string, string>;
} {
  const m = new Map(Object.entries(init));
  return {
    m,
    getItem: (k) => m.get(k) ?? null,
    setItem: (k, v) => void m.set(k, v),
  };
}

test("記録が無い・壊れている・store が無いときは空", () => {
  expect(loadMachines(mem())).toStrictEqual([]);
  expect(loadMachines(mem({ [MACHINES_KEY]: "{" }))).toStrictEqual([]);
  expect(loadMachines(mem({ [MACHINES_KEY]: '{"a":1}' }))).toStrictEqual([]);
  expect(loadMachines(undefined)).toStrictEqual([]);
});

test("前の版の記録を読める。使えない行き先と重なりは捨てる", () => {
  const s = mem({
    [MACHINES_KEY]: JSON.stringify([
      { target: "dev", name: "開発" },
      { target: "db" },
    ]),
  });
  expect(loadMachines(s)).toStrictEqual([
    { target: "dev", name: "開発" },
    { target: "db" },
  ]);
  const raw = JSON.stringify([
    { target: "a" },
    { target: "a", name: "x" },
    { target: "-oProxyCommand=x" },
    { target: LOCAL },
    { target: 1 },
    "b",
  ]);
  expect(loadMachines(mem({ [MACHINES_KEY]: raw }))).toStrictEqual([
    { target: "a" },
  ]);
});

test("足したマシンの記録が無いときだけ、以前の記録を引き継ぐ", () => {
  const legacy = JSON.stringify([LOCAL, "dev", "-x", "db"]);
  expect(loadMachines(mem({ [LEGACY_KEY]: legacy }))).toStrictEqual([
    { target: "dev" },
    { target: "db" },
  ]);
  // 足したマシンの記録があれば（空でも）それを使う
  expect(
    loadMachines(mem({ [LEGACY_KEY]: legacy, [MACHINES_KEY]: "[]" })),
  ).toStrictEqual([]);
});

test("行き先の確かめ", () => {
  expect(targetProblem("dev")).toBeUndefined();
  expect(targetProblem("user@host.example")).toBeUndefined();
  for (const bad of ["", LOCAL, "-oProxyCommand=x", "@x", "a b", "a\nb"]) {
    expect(targetProblem(bad), JSON.stringify(bad)).toBeDefined();
  }
});

test("足す：前後の空白を除き、名前は空なら付けない", () => {
  const r = addMachine([], "  dev ", "  ");
  expect(r).toStrictEqual({ machines: [{ target: "dev" }] });
  const r2 = addMachine([{ target: "dev" }], "db", " DB ");
  expect(r2).toStrictEqual({
    machines: [{ target: "dev" }, { target: "db", name: "DB" }],
  });
});

test("足す：同じ行き先・使えない行き先・名前の重なりは断る", () => {
  const list: Machine[] = [{ target: "dev", name: "開発" }];
  expect("error" in addMachine(list, "dev")).toBeTruthy();
  expect("error" in addMachine(list, "")).toBeTruthy();
  expect("error" in addMachine(list, "-x")).toBeTruthy();
  expect("error" in addMachine(list, "db", "開発")).toBeTruthy();
  expect("error" in addMachine(list, "db", "ローカル")).toBeTruthy();
  expect("machines" in addMachine(list, "db", "dev")).toBeTruthy();
});

test("名前を変える：空にすると行き先に戻る。重なる名前は断る", () => {
  const list: Machine[] = [{ target: "dev", name: "開発" }, { target: "db" }];
  expect(renameMachine(list, "dev", "")).toStrictEqual({
    machines: [{ target: "dev" }, { target: "db" }],
  });
  expect(renameMachine(list, "db", "DB")).toStrictEqual({
    machines: [
      { target: "dev", name: "開発" },
      { target: "db", name: "DB" },
    ],
  });
  expect("error" in renameMachine(list, "db", "開発")).toBeTruthy();
  // 自分の今の名前にはできる
  expect("machines" in renameMachine(list, "dev", "開発")).toBeTruthy();
});

test("候補を入力で絞る（大文字小文字は区別しない）", () => {
  const c = ["dev-vm", "dev-db", "Prod"];
  expect(filterCandidates(c, "")).toStrictEqual(c);
  expect(filterCandidates(c, " dev")).toStrictEqual(["dev-vm", "dev-db"]);
  expect(filterCandidates(c, "PROD")).toStrictEqual(["Prod"]);
  expect(filterCandidates(c, "zzz")).toStrictEqual([]);
});

test("表示名", () => {
  const list: Machine[] = [{ target: "dev", name: "開発" }, { target: "db" }];
  expect(labelOf(list, LOCAL)).toBe("ローカル");
  expect(labelOf(list, "dev")).toBe("開発");
  expect(labelOf(list, "db")).toBe("db");
  expect(labelOf(list, "unknown")).toBe("unknown");
});
const config = [
  { ssh: "dev-vm", name: "dev" },
  { ssh: "build" },
  { ssh: "mine", name: "my", local: true },
];

test("設定ファイルの順に並べ、config.toml にだけあるマシンは fixed", () => {
  expect(fromConfig(config)).toStrictEqual([
    { target: "dev-vm", name: "dev", fixed: true },
    { target: "build", fixed: true },
    { target: "mine", name: "my" },
  ]);
  expect(fromConfig([{ ssh: "a", name: null, local: true }])).toStrictEqual([
    { target: "a" },
  ]);
});

test("config.toml にだけあるマシンは名前を変えられない。config.local.toml のマシンは変えられる", () => {
  const list = fromConfig(config);
  expect("error" in renameMachine(list, "dev-vm", "新しい")).toBeTruthy();
  expect("machines" in renameMachine(list, "mine", "新しい")).toBeTruthy();
});

test("足すときは、設定ファイルの行き先も名前も重ねられない", () => {
  const list = fromConfig(config);
  expect("error" in addMachine(list, "dev-vm")).toBeTruthy();
  expect("error" in addMachine(list, "z", "dev")).toBeTruthy();
  expect("error" in addMachine(list, "z", "my")).toBeTruthy();
  expect("machines" in addMachine(list, "z", "zed")).toBeTruthy();
});

test("native 側が書けなかった理由を 1 文にする", () => {
  expect(machineEditError({ kind: "exists", detail: "a" })).toBe(
    "a は config.local.toml にもうあります",
  );
  expect(machineEditError({ kind: "missing", detail: "a" })).toMatch(
    /^a は config.local.toml にありません/,
  );
  expect(machineEditError({ kind: "file", detail: "/x: 書けません" })).toBe(
    "config.local.toml に書けませんでした：/x: 書けません",
  );
  // 手元のマシンに書こうとした値が、この PC に無い
  expect(machineEditError({ kind: "notdir", detail: "~/none" })).toBe(
    "~/none というフォルダは、この PC にありません",
  );
  expect(machineEditError({ kind: "notexec", detail: "~/bin/none" })).toBe(
    "~/bin/none は、この PC で実行できるファイルではありません",
  );
  expect(machineEditError("boom")).toBe(
    "config.local.toml に書けませんでした：boom",
  );
});

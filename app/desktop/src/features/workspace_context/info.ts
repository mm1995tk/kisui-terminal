// Workspace context の項目を、プログラムに渡す形にする（`kisui workspace context` の答え・許すかを聞く Dialog・App に渡すもの）。
// 保存したファイルは手で書き換えられるので、渡すときにもう一度確かめる（正しい形でないものは出さない。決まりは shape.ts。許す字と
// 1 つずつの空白だけ、など）。全体の大きさにも上限を付ける。

import { machineCliName } from "../sessions/machine_reach.ts";
import { LOCAL } from "../sessions/native.ts";
import type { ContextItem } from "./items.ts";
import { isShownName, pathProblem, titleProblem, urlProblem } from "./shape.ts";

/**
 * `kisui workspace context --json` の項目 1 つ（app/cli/workspace_context.go の contextInfo と同じ形）。
 * 種類を足すとき（メモ。#612）は、kind と、その種類の欄を足す。
 */
export type ContextInfo =
  | {
      kind: "url";
      title: string;
      /** 題がページから取ったもの（利用者が付けた題ではない）なら "page"（items.ts の ContextItem の titleFrom） */
      titleFrom?: "page";
      url: string;
    }
  | {
      kind: "path";
      title: string;
      /**
       * そのパスがある Machine の、CLI での名前（`--machine` で選ぶ名前。手元の PC は local）。
       * unlisted のときは、登録したときの ssh の行き先（`--machine` では選べない）
       */
      machine: string;
      path: string;
      /** その Machine が、今の Machine の一覧に無い（登録したあとで外した）。Window でも、このパスは開けない */
      unlisted?: true;
    };

/** 出す項目の全体の大きさの上限（JSON にしたときのバイト）。超える分は出さず、omitted に数える。 */
const MAX_OUTPUT_BYTES = 256 << 10;

/**
 * 項目 1 つを、出す形にする。出せなければ undefined：題・URL・パス・Machine の名前が正しい形（shape.ts。http・https の URL、
 * 絶対パスか ~・~/…、許す字と 1 つずつの空白だけ、長さ）でないもの。
 * machineName は、Machine（ssh の行き先）の CLI での名前（今の Machine の一覧に無ければ undefined）。一覧に無い Machine のパスは、
 * ssh の行き先を machine に入れ、unlisted の印を付けて出す（その値を `--machine` に使えないことが、読む側に分かるように）。
 */
export function contextInfo(
  item: ContextItem,
  machineName: (target: string) => string | undefined,
): ContextInfo | undefined {
  if (titleProblem(item.title) !== undefined) return undefined;
  if (item.kind === "url") {
    if (urlProblem(item.url) !== undefined) return undefined;
    return {
      kind: "url",
      title: item.title,
      ...(item.titleFrom === "page" && item.title !== ""
        ? { titleFrom: "page" as const }
        : {}),
      url: item.url,
    };
  }
  // メモ（#612）は、まだ出さない（中身を出す形は別に決める。出さなかった数として omitted に数える）
  if (item.kind === "memo") return undefined;
  const listed = machineName(item.machine);
  const machine = listed ?? item.machine;
  if (
    pathProblem(item.path) !== undefined ||
    machine === "" ||
    !isShownName(machine)
  )
    return undefined;
  return {
    kind: "path",
    title: item.title,
    machine,
    path: item.path,
    ...(listed === undefined ? { unlisted: true as const } : {}),
  };
}

/** 項目を、出す形にして並べる（足した順）。出せないものと、全体の上限 max（バイト）を超える分は、出さずに数える。 */
export function contextInfos(
  items: readonly ContextItem[],
  machineName: (target: string) => string | undefined,
  max = MAX_OUTPUT_BYTES,
): { items: ContextInfo[]; omitted: number } {
  const out: ContextInfo[] = [];
  const enc = new TextEncoder();
  let size = 0;
  let omitted = 0;
  let full = false;
  for (const item of items) {
    const info = contextInfo(item, machineName);
    if (info && !full) {
      size += enc.encode(JSON.stringify(info)).length;
      // 上限を超えたら、後ろの小さいものも出さない（途中が抜けた一覧にしない）
      if (size > max) full = true;
    }
    if (!info || full) {
      omitted++;
      continue;
    }
    out.push(info);
  }
  return { items: out, omitted };
}

/** Machine target の CLI での名前（Machine の一覧 machines に無ければ undefined）。 */
export const cliNameOf = (
  machines: Parameters<typeof machineCliName>[0],
  target: string,
): string | undefined =>
  target === LOCAL || machines.some((m) => m.target === target)
    ? machineCliName(machines, target)
    : undefined;

if (import.meta.vitest) {
  const { expect, it } = import.meta.vitest;
  const { dir, memo, url } =
    await import("../../../tests/support/context_os.ts");

  const machines = [{ target: "dev-vm", name: "dev" }, { target: "build" }];
  const infos = (items: ContextItem[], max?: number) =>
    contextInfos(items, (t) => cliNameOf(machines, t), max);

  it("題・URL・Machine の CLI での名前とパスを、足した順に出す。一覧に無い Machine は、ssh の行き先と unlisted の印で出す", () => {
    const page: ContextItem = {
      ...url("https://p.example/", "P"),
      titleFrom: "page",
    } as ContextItem;
    expect(
      infos([
        url("https://a.example/", "A"),
        page,
        dir("dev-vm", "~/app"),
        dir(LOCAL, "/notes", "N"),
        dir("gone-vm", "/old"),
      ]),
    ).toStrictEqual({
      items: [
        { kind: "url", title: "A", url: "https://a.example/" },
        {
          kind: "url",
          title: "P",
          titleFrom: "page",
          url: "https://p.example/",
        },
        { kind: "path", title: "", machine: "dev", path: "~/app" },
        { kind: "path", title: "N", machine: "local", path: "/notes" },
        {
          kind: "path",
          title: "",
          machine: "gone-vm",
          path: "/old",
          unlisted: true,
        },
      ],
      omitted: 0,
    });
  });

  it("正しい形でない項目（手で書き換えたファイル）と、メモ（#612）は出さず、数だけを返す", () => {
    const ok = url("https://a.example/");
    expect(
      infos([
        url("file:///etc/passwd"),
        url("https://a.example/", "moc.live\u202e"),
        dir(LOCAL, "relative/dir"),
        dir(LOCAL, "/tmp/ok", "x\u007f"),
        dir("bad\u001bname", "/tmp/ok"),
        dir("", "/tmp/ok"),
        memo("手順"),
        ok,
      ]),
    ).toStrictEqual({
      items: [{ kind: "url", title: "", url: "https://a.example/" }],
      omitted: 7,
    });
  });

  it("全体の大きさの上限を超える分は出さない（途中を抜かず、後ろを落とす）", () => {
    const small = url("https://s.example/");
    const big = url(`https://example.com/${"a".repeat(600)}`);
    const out = infos([small, big, big, small], 1000);
    expect(out.items.map((i) => i.kind === "url" && i.url)).toStrictEqual(
      [small, big].map((i) => i.kind === "url" && i.url),
    );
    expect(out.omitted).toBe(2);
  });
}

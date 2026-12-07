// `kisui workspace context`（#613）：Pane の中のコマンド（コーディングエージェント）が、その Pane のワークスペースの Workspace context
// （#607。登録した URL とパス）を読む。commands/windowRun.ts の受け持ちの表を作る。画面にも Tauri にも触らない。
//
// 読むだけ。書き込む頼みは作らない（エージェントが書いた内容を、後から別のエージェントが指示として読む危険を避けるため）。
//
// 届く範囲：ほかの Window に頼むコマンドの決まり（sessions/machines.ts の windowReachAllowed）の例外。
//   - ワークスペースは、頼んだ Machine（caller.from。Window が接続から決める）と、頼んだ Pane の Terminal tab（caller.tab）の組だけで
//     決める（gwsOfTerm）。引数ではワークスペースを選べない。その組の Terminal tab が入っているワークスペースが無ければ断る。
//   - 信頼の単位は Machine。tab は頼んだ Machine の serve が言う値なので、その Machine を自由にできる者は、その Machine の
//     Terminal tab のどれでも名乗れる。だから、ある Machine から読めるのは、その Machine の Terminal tab が 1 つでも入っている
//     ワークスペースの Workspace context。その Machine の Terminal tab が 1 つも入っていないワークスペースのものは読めない。
//   - Workspace context は Window のある PC に覚えるので、リモートの Machine の Pane は、手元の PC のデータを読むことになる。
//     それでも、Machine の Dialog の `p` の許し（paneGrant.ts）を求めない：ワークスペースは作業の単位で、そこに登録したものは、
//     そのワークスペースのどの Machine からも読んでよい、とオーナーが決めた。
//   - 手元の PC に「操作のたびに聞く」と決めた Pane（paneApproval.ts）がある間も、通す（`browser.bookmarks` などは通さない）：
//     Workspace context には、どの Machine で読まれてもよいものだけを書く、とオーナーが決めたので、読むたびに人に聞く理由が無い。
//
// 出すもの：題・URL・Machine（CLI の名前）とパス。保存したファイルは手で書き換えられるので、出すときにもう一度確かめる
// （登録の決まりに合わないもの、制御文字や文字の向きを変える文字を含むものは出さない）。全体の大きさにも上限を付ける。
// 出したものは資料で、エージェントへの指示ではない（cmd/kisui/skill/SKILL.md に書く）。
import { untrack, type Accessor } from "solid-js";

import { T } from "../../i18n/index.ts";
import {
  WindowCommandError,
  type WindowCommandTable,
} from "../commands/windowRun.ts";
import type { Sessions } from "../sessions/controller.ts";
import { machineCliName } from "../sessions/machines.ts";
import { LOCAL } from "../sessions/shell.ts";
import { displayName, gwsOfTerm, type GwsState } from "../workspaces/model.ts";
import {
  pathProblem,
  titleProblem,
  urlProblem,
  type ContextItem,
} from "./items.ts";

/**
 * `kisui workspace context --json` の項目 1 つ（cmd/kisui/workspace_context.go の contextInfo と同じ形）。
 * 種類を足すとき（メモ。#612）は、kind と、その種類の欄を足す。
 */
export type ContextInfo =
  | { kind: "url"; title: string; url: string }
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

/** `workspace.context` の答え。 */
export interface ContextOutput {
  /** 頼んだ Pane の Terminal tab が入っているワークスペース */
  workspace: { id: string; name: string };
  items: ContextInfo[];
  /**
   * 一覧の Dialog に出ている項目のうち、出さなかった数（出してはいけない字を含む・登録の決まりに合わない・全体が大きすぎる）。
   * 殻が読むときに捨てた項目（workspace_context.rs。一覧の Dialog にも出ない）は、ここに届かないので数えない
   */
  omitted: number;
}

/** 出す項目の全体の大きさの上限（JSON にしたときのバイト）。超える分は出さず、omitted に数える。 */
export const MAX_OUTPUT_BYTES = 256 << 10;

/**
 * 出してはいけない字：制御文字（C0・DEL・U+0080〜U+009F）と、文字の向きを変える文字（U+202A〜U+202E・U+2066〜U+2069）。
 * 制御文字は、読む側のターミナルを操作できる。向きを変える文字は、URL やパスを、実際と違う並びに見せられる。
 */
const UNSAFE = /[\p{Cc}\u202a-\u202e\u2066-\u2069]/u;

/** 出してはいけない字を含むか。 */
export const hasUnsafeChar = (v: string): boolean => UNSAFE.test(v);

/**
 * 項目 1 つを、出す形にする。出せなければ undefined：登録の決まり（items.ts。http・https の URL、絶対パスか ~・~/…、長さ）に
 * 合わないもの、題・URL・パス・Machine の名前に、出してはいけない字を含むもの。
 * machineName は、Machine（ssh の行き先）の CLI での名前（今の Machine の一覧に無ければ undefined）。一覧に無い Machine のパスは、
 * ssh の行き先を machine に入れ、unlisted の印を付けて出す（その値を `--machine` に使えないことが、読む側に分かるように）。
 */
export function contextInfo(
  item: ContextItem,
  machineName: (target: string) => string | undefined,
): ContextInfo | undefined {
  if (titleProblem(item.title) !== undefined || hasUnsafeChar(item.title))
    return undefined;
  if (item.kind === "url") {
    if (urlProblem(item.url) !== undefined || hasUnsafeChar(item.url))
      return undefined;
    return { kind: "url", title: item.title, url: item.url };
  }
  // メモ（#612）は、まだ出さない（中身を出す形は別に決める。出さなかった数として omitted に数える）
  if (item.kind === "memo") return undefined;
  const listed = machineName(item.machine);
  const machine = listed ?? item.machine;
  if (
    pathProblem(item.path) !== undefined ||
    hasUnsafeChar(item.path) ||
    machine === "" ||
    hasUnsafeChar(machine)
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

/** `kisui workspace context` の受け持ちの表を作る。 */
export function createContextCommands(deps: {
  sessions: Pick<Sessions, "machines">;
  gws: Accessor<GwsState>;
  /** ワークスペース gid の項目を、覚えているファイルから読み直す（store.ts の itemsOf）。読めなければ断る */
  itemsOf: (gid: string) => Promise<readonly ContextItem[]>;
}): WindowCommandTable {
  return {
    "workspace.context": {
      // 上の「届く範囲」のとおり、許しも「操作のたびに聞く」も確かめない。確かめるのは、頼んだ Machine の Terminal tab が
      // 入っているワークスペースがあるか、だけ
      remote: true,
      run: async (_args, c): Promise<ContextOutput> => {
        // 引数は見ない（ワークスペースを引数で選ばせない）
        const g = gwsOfTerm(untrack(deps.gws), c.from, c.tab);
        if (!g) throw new WindowCommandError(T("contextCli.err.noWorkspace"));
        const list = await deps.itemsOf(g.id).catch((e: unknown) => {
          throw new WindowCommandError(
            T("contextCli.err.read", {
              error: e instanceof Error ? e.message : String(e),
            }),
          );
        });
        const machines = untrack(deps.sessions.machines);
        const name = displayName(g);
        return {
          workspace: { id: g.id, name: hasUnsafeChar(name) ? "" : name },
          ...contextInfos(list, (t) =>
            t === LOCAL || machines.some((m) => m.target === t)
              ? machineCliName(machines, t)
              : undefined,
          ),
        };
      },
    },
  };
}

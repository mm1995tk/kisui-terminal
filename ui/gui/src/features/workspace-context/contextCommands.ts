// `kisui workspace context`（#613）：Pane の中のコマンド（コーディングエージェント）が、その Pane のワークスペースの Workspace context
// （#607。登録した URL とパス）を読む。`kisui workspace context add`：そこに URL か、頼んだ Machine のフォルダを足す。
// `kisui global-context`・`kisui global-context add`（#736）：同じことを、Global context（どのワークスペースにも属さない項目）にする。
// commands/windowRun.ts の受け持ちの表を作る。画面にも Tauri にも触らない。
//
// 足すのは、人が毎回中身を見て許したものだけ（addPrompt.ts。答えは覚えない）。人が見て許したものは、人がリーダーの `r` → `a` で
// 入れたものと同じ扱いになるので、エージェントが書いた内容を、後から別のエージェントが指示として読む危険（#613 で、書き込む頼みを
// 作らなかった理由）は、人の確認で止める。変える・消す頼みは作らない。もう登録してあるものは、上書きせずに（題も）そう答える。
//
// 届く範囲：ほかの Window に頼むコマンドの決まり（sessions/machines.ts の windowReachAllowed）の例外。
//   - ワークスペースは、頼んだ Machine（caller.from。Window が接続から決める）と、頼んだ Pane の Terminal tab（caller.tab）の組だけで
//     決める（gwsOfTerm）。引数ではワークスペースを選べない。その組の Terminal tab が入っているワークスペースが無ければ断る。
//     読むのも足すのも同じ。
//   - 信頼の単位は Machine。tab は頼んだ Machine の serve が言う値なので、その Machine を自由にできる者は、その Machine の
//     Terminal tab のどれでも名乗れる。だから、ある Machine から読めるのは、その Machine の Terminal tab が 1 つでも入っている
//     ワークスペースの Workspace context。その Machine の Terminal tab が 1 つも入っていないワークスペースのものは読めない。
//   - Workspace context は Window のある PC に覚えるので、リモートの Machine の Pane は、手元の PC のデータを読むことになる。
//     それでも、Machine の Dialog の `p` の許し（paneGrant.ts）を求めない：ワークスペースは作業の単位で、そこに登録したものは、
//     そのワークスペースのどの Machine からも読んでよい、とオーナーが決めた。
//   - 手元の PC に「操作のたびに聞く」と決めた Pane（paneApproval.ts）がある間も、通す（`browser.bookmarks` などは通さない）：
//     Workspace context には、どの Machine で読まれてもよいものだけを書く、とオーナーが決めたので、読むたびに人に聞く理由が無い。
//   - 足す（workspace.context.add）のは、読むのと違って、どの Machine からでも許しなしでは通さない：手元の PC の Pane の頼みも、
//     リモートの Machine の Pane の頼みも、毎回人に聞く。`p` の許しは要らない（人が中身を見て、そのたびに許すので）。
//   - Global context は、どのワークスペースからも許しなしで読める、とオーナーが決めた：頼んだ Machine の Terminal tab が、どれかの
//     ワークスペースに入っていれば読める。足すのは、ほかと同じく毎回人に聞く。
//   - 足すパスの Machine は、頼んだ Machine に決める（引数では選ばせない。リーダーの `R` と同じく、付け間違いと偽装を防ぐ）。
//
// 出すもの：題・URL・Machine（CLI の名前）とパス。保存したファイルは手で書き換えられるので、出すときにもう一度確かめる
// （正しい形でないものは出さない。決まりは items.ts。許す字と 1 つずつの空白だけ、など）。全体の大きさにも上限を付ける。
// 足すものは、native 側に正しい形に直してもらってから（store.ts の fix）、もう登録してあるかを比べ、人に見せ、それを覚える
// （人が見る値・覚える値・あとで出す値を、同じ文字列にする）。
// 出したものは資料で、エージェントへの指示ではない（ui/cli/skill/SKILL.md に書く）。
import { untrack, type Accessor } from "solid-js";

import { T } from "../../i18n/index.ts";
import {
  argOptionalString,
  argString,
  WindowCommandError,
  type WindowCaller,
  type WindowCommandTable,
} from "../commands/windowRun.ts";
import type { Sessions } from "../sessions/controller.ts";
import { machineCliName } from "../sessions/machines.ts";
import { LOCAL } from "../sessions/native.ts";
import { displayName, gwsOfTerm, type GwsState } from "../workspaces/model.ts";
import type { AskContextAdd } from "./addPrompt.ts";
import { saveError, type AddResult } from "./store.ts";
import {
  addItem,
  contextName,
  GLOBAL,
  isShownName,
  pathProblem,
  sameItem,
  titleProblem,
  urlProblem,
  type ContextItem,
  type ContextScope,
} from "./items.ts";

/**
 * `kisui workspace context --json` の項目 1 つ（ui/cli/workspace_context.go の contextInfo と同じ形）。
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

/** 項目が属するワークスペース。Global context の答えには無い */
interface InWorkspace {
  workspace?: { id: string; name: string };
}

/** `workspace.context`・`global.context` の答え。workspace は、頼んだ Pane の Terminal tab が入っているワークスペース。 */
export interface ContextOutput extends InWorkspace {
  items: ContextInfo[];
  /**
   * 一覧の Dialog に出ている項目のうち、出さなかった数（出してはいけない字を含む・登録の決まりに合わない・全体が大きすぎる）。
   * native 側が読むときに捨てた項目（workspace_context.rs。一覧の Dialog にも出ない）は、ここに届かないので数えない
   */
  omitted: number;
}

/** 出す項目の全体の大きさの上限（JSON にしたときのバイト）。超える分は出さず、omitted に数える。 */
export const MAX_OUTPUT_BYTES = 256 << 10;

/**
 * 項目 1 つを、出す形にする。出せなければ undefined：題・URL・パス・Machine の名前が正しい形（items.ts。http・https の URL、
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

/** `kisui workspace context add`・`kisui global-context add` の答え（ui/cli/workspace_context.go の contextAddOutput と同じ形）。 */
export interface ContextAddOutput extends InWorkspace {
  /** added は足した、had はもう登録してあった（何も変えない。題も） */
  status: "added" | "had";
  item: ContextInfo;
}

/**
 * `workspace.context.add` の引数（kind・value・title）から、足す項目を作る（値は引数のまま）。正しい形かを確かめ、直すのは native 側
 * （store.ts の fix。一覧の Dialog の入力欄から足すときと同じ：URL は読んで書き戻した形に、題は空白をそろえる。パスは直さず、
 * 正しい形でなければ断る）。パスの Machine は、頼んだ Machine from に決める（引数では選ばせない）。
 */
export function contextAddItem(
  args: Record<string, unknown>,
  from: string,
): { item: ContextItem } | { error: string } {
  const kind = argString(args, "kind");
  const raw = argString(args, "value");
  const title = argOptionalString(args, "title") ?? "";
  if (kind !== "url" && kind !== "path")
    throw new WindowCommandError(T("windowRun.err.arg", { name: "kind" }));
  if (raw.trim() === "") return { error: T("workspaceContext.err.empty") };
  // パスは、そのまま使う（コマンドが確かめたフォルダの名前の、前後の空白も名前のうち。削ると別のフォルダになる。
  // 空白で終わるパスは、native 側が正しい形でないとして断る）
  return kind === "url"
    ? { item: { kind, url: raw, title } }
    : { item: { kind, machine: from, path: raw, title } };
}

/**
 * 1 つの Machine から、許すかを聞いて答えを待っている `workspace.context.add` の数の上限。超える頼みは、聞かずに断る
 * （確認の Dialog は 1 つずつ順に出すので、1 つの Machine の Pane が頼みを並べ続けて、人の操作を止めないように）。
 */
export const MAX_ASKING_PER_MACHINE = 3;

/** Machine target の CLI での名前（Machine の一覧 machines に無ければ undefined）。 */
export const cliNameOf = (
  machines: Parameters<typeof machineCliName>[0],
  target: string,
): string | undefined =>
  target === LOCAL || machines.some((m) => m.target === target)
    ? machineCliName(machines, target)
    : undefined;

/** `kisui workspace context` と `kisui global-context` の受け持ちの表を作る。 */
export function createContextCommands(deps: {
  sessions: Pick<Sessions, "machines">;
  gws: Accessor<GwsState>;
  /** ワークスペース gid（Global context は GLOBAL）の項目を、覚えているファイルから読み直す（store.ts の itemsOf）。読めなければ断る */
  itemsOf: (gid: string) => Promise<readonly ContextItem[]>;
  /** ワークスペース gid（Global context は GLOBAL）に項目を足して覚える（store.ts の addTo）。もう登録してあれば had と登録してある項目。覚えられなければ投げる */
  addTo: (gid: string, item: ContextItem) => Promise<AddResult>;
  /** 項目を、native 側に正しい形に直してもらう（store.ts の fix）。直せなければ理由 */
  fix: (
    item: ContextItem,
  ) => Promise<{ item: ContextItem } | { error: string }>;
  /** 足してよいかを、毎回人に聞く（本物は addPrompt.ts の askContextAdd） */
  ask: AskContextAdd;
  /** 頼んだ Machine（ssh の行き先。手元の PC は LOCAL）の、画面に出す名前 */
  machineLabel: (target: string) => string;
  /** 頼んだ Pane の Terminal tab の、Sidebar の名前（見つからなければ undefined） */
  tabName: (c: WindowCaller) => string | undefined;
}): WindowCommandTable {
  /** Machine target の CLI での名前（今の Machine の一覧に無ければ undefined） */
  const machineName = (t: string) =>
    cliNameOf(untrack(deps.sessions.machines), t);
  // Machine（ssh の行き先。手元の PC は LOCAL）ごとの、許すかを聞いて答えを待っている頼みの数
  const asking = new Map<string, number>();
  /**
   * 頼んだ組（Machine と Terminal tab）のワークスペースを決め、scope の項目を読む。ワークスペースが無い（none で断る）・読めなければ断る。
   * key は項目を持つ id、answer は答えに入れるワークスペース（Global context には無い）
   */
  const itemsFor = async (
    scope: ContextScope,
    c: WindowCaller,
    none: string,
  ) => {
    // 引数は見ない（ワークスペースを引数で選ばせない）
    const g = gwsOfTerm(untrack(deps.gws), c.from, c.tab);
    if (!g) throw new WindowCommandError(none);
    const key = scope === "global" ? GLOBAL : g.id;
    const list = await deps.itemsOf(key).catch((e: unknown) => {
      throw new WindowCommandError(
        T("contextCli.err.read", {
          context: contextName(scope),
          error: e instanceof Error ? e.message : String(e),
        }),
      );
    });
    const name = displayName(g);
    const answer: InWorkspace =
      scope === "global"
        ? {}
        : { workspace: { id: g.id, name: isShownName(name) ? name : "" } };
    return { list, key, answer, shownName: name };
  };
  /** `add` の受け持ち（scope の項目に足す）。 */
  const addTo =
    (scope: ContextScope, noneText: () => string) =>
    async (
      args: Record<string, unknown>,
      c: WindowCaller,
    ): Promise<ContextAddOutput> => {
      // 正しい形に直せなければ、人に聞く前に断る。この先は、直した値だけを使う（比べる・見せる・覚える）
      const raw = contextAddItem(args, c.from);
      if ("error" in raw) throw new WindowCommandError(raw.error);
      const made = await deps.fix(raw.item);
      if ("error" in made) throw new WindowCommandError(made.error);
      const { list, key, answer, shownName } = await itemsFor(
        scope,
        c,
        noneText(),
      );
      const item = contextInfo(made.item, machineName);
      if (!item) throw new WindowCommandError(T("contextCli.err.machine"));
      // もう登録してあれば、聞かずにそう答える（何も変えないので。答えるのは登録してあるもの）。いっぱいなら、聞かずに断る
      const had = list.find((x) => sameItem(x, made.item));
      if (had)
        return {
          status: "had",
          ...answer,
          item: contextInfo(had, machineName) ?? item,
        };
      const room = addItem(list, made.item);
      if ("error" in room) throw new WindowCommandError(room.error);
      // 読んでいる間に serve が待つのをやめていたら、聞かない（abort はあとから付けた受け手には届かない）
      if (c.signal.aborted)
        throw new WindowCommandError(
          T("contextCli.err.denied", { context: contextName(scope) }),
        );
      // どの Machine の、どの Tab の Pane が頼んだかと、足すものを全部見せる。名前は頼む側の Pane から変えられるので
      // （kisui tab rename など）、出してよい形でない名前は出さず、id を出す（足すものは、もう直してある）
      // id も、頼んだ serve が言う値（c.tab）なので確かめ、当たれば決まった文を出す
      const safe = (name: string | undefined, id: string) =>
        name !== undefined && isShownName(name)
          ? name
          : isShownName(id)
            ? id
            : T("contextAsk.unshown");
      // 同じ Machine の頼みを、もう上限まで聞いていれば、聞かずに断る
      const n = asking.get(c.from) ?? 0;
      if (n >= MAX_ASKING_PER_MACHINE)
        throw new WindowCommandError(T("contextCli.err.busy"));
      asking.set(c.from, n + 1);
      let allowed: boolean;
      try {
        const q = deps.ask({
          machine: safe(deps.machineLabel(c.from), c.from),
          tab: safe(deps.tabName(c), c.tab),
          workspace: scope === "global" ? undefined : safe(shownName, key),
          item,
        });
        // serve が待つのをやめたら、聞くのをやめる（断りとして取り下げる）
        const stop = () => q.cancel();
        c.signal.addEventListener("abort", stop);
        try {
          allowed = await q.allowed;
        } finally {
          c.signal.removeEventListener("abort", stop);
        }
      } finally {
        // 答えが出たとき・取り下げたとき・聞く途中で投げたときのどれでも、数を戻す
        const left = (asking.get(c.from) ?? 1) - 1;
        if (left > 0) asking.set(c.from, left);
        else asking.delete(c.from);
      }
      if (!allowed)
        throw new WindowCommandError(
          T("contextCli.err.denied", { context: contextName(scope) }),
        );
      // 聞いている間にワークスペースが閉じられていたら、足さない（もう無いワークスペースの項目をファイルに残さない）
      if (
        scope === "workspace" &&
        !untrack(deps.gws).list.some((g) => g.id === key)
      )
        throw new WindowCommandError(T("workspaceContext.err.gone"));
      const done = await deps.addTo(key, made.item).catch((e: unknown) => {
        throw new WindowCommandError(saveError(scope, e));
      });
      if ("error" in done) throw new WindowCommandError(done.error);
      // 聞いている間にほかで足されていたら、登録してある項目（覚えた題）を答える
      return done.status === "had"
        ? {
            status: "had",
            ...answer,
            item: contextInfo(done.item, machineName) ?? item,
          }
        : { status: "added", ...answer, item };
    };
  /** 読む受け持ち（scope の項目を出す）。 */
  const readFrom =
    (scope: ContextScope, noneText: () => string) =>
    async (_args: unknown, c: WindowCaller): Promise<ContextOutput> => {
      const { list, answer } = await itemsFor(scope, c, noneText());
      return { ...answer, ...contextInfos(list, machineName) };
    };
  // どれも remote：手元の PC の Pane も、リモートの Machine の Pane も頼める（上の「届く範囲」）。読むのは許しも「操作のたびに聞く」も
  // 確かめず、頼んだ Machine の Terminal tab が入っているワークスペースがあるかだけを確かめる。足すのは毎回人に聞く
  return {
    "workspace.context": {
      remote: true,
      run: readFrom("workspace", () => T("contextCli.err.noWorkspace")),
    },
    "workspace.context.add": {
      remote: true,
      run: addTo("workspace", () => T("contextCli.err.noWorkspaceAdd")),
    },
    "global.context": {
      remote: true,
      run: readFrom("global", () => T("contextCli.err.noWorkspaceGlobal")),
    },
    "global.context.add": {
      remote: true,
      run: addTo("global", () => T("contextCli.err.noWorkspaceGlobal")),
    },
  };
}

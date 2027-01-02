// 覚えている Workspace context（#607）と Global context（#736）：読む・1 つずつ順に書き換える・正しい形に直してもらう・native 側が片付けたことを知らせる。
// 覚えるのは native 側（Window のある PC のデータのフォルダ）。画面にも Tauri にも触らない：native 側への頼みは SavedContextOs で受け取る。
// Global context は、id が GLOBAL の項目として、同じ所で持つ（native 側は、別のファイルに覚える）。
//
// ワークスペースを閉じても、その Workspace context は消さない（閉じる操作で、確認なしに登録したものを失わないため。
// 閉じたワークスペースの分はファイルに残るが、一覧には出ない）。
import { createSignal, untrack } from "solid-js";

import { T } from "../../i18n/index.ts";
import type { ReportProblem } from "../problem.ts";
import {
  addItem,
  contextName,
  removeItem,
  replaceItem,
  sameItem,
  type ContextItem,
  type ContextScope,
} from "./items.ts";
import {
  fixedFrom,
  fromLoaded,
  tidyFrom,
  type TidyReport,
} from "./native_answers.ts";

/** native 側に頼むこと（本物は infrastructure/tauri/workspace_context.ts）。 */
export interface SavedContextOs {
  /**
   * 覚えた Workspace context（片付けたあとの一覧と、片付けた数。workspace_context.rs の Loaded）。形は fromLoaded が確かめる。
   * 覚えたファイルに、今の決まりに合わない値があれば、native 側が直し、直せないものは外して控えのファイルに書く
   */
  load(): Promise<unknown>;
  /**
   * ワークスペース workspace（Global context は GLOBAL）の項目を丸ごと置き換えて覚える（空なら、そのワークスペースの分を消す）。正しい形でないものがあれば断る
   * （native 側は、ここでは直さない）。答えは、覚える前に読んだファイルを片付けた数（形は tidyFrom が確かめる）
   */
  save(workspace: string, items: readonly ContextItem[]): Promise<unknown>;
  /**
   * 項目を正しい形に直す（URL を読んで書き戻した形にする・題の空白をそろえる。何も覚えない）。答えは、直した項目か、
   * 直せない理由（workspace_context.rs の Fixed。形は fixedFrom が確かめる）
   */
  fix(item: ContextItem): Promise<unknown>;
}

/** 項目を足した結果（addTo）。had は、もう登録してあった（何も変えない。item は登録してある項目）。error は足せなかった理由。 */
export type AddResult = { status: "added" } | AddHad | { error: string };

/** もう登録してあった（AddResult）。 */
interface AddHad {
  status: "had";
  item: ContextItem;
}

/** 足した・直した結果（put・replace）。item は覚えた項目（native 側が直したあとの値）、error は覚えられなかった理由。 */
export type Saved = { item: ContextItem } | { error: string };

/** 覚えられなかった理由（native 側が断った e）を、人に出す文にする。 */
export const saveError = (scope: ContextScope, e: unknown): string =>
  T("workspaceContext.err.save", {
    context: contextName(scope),
    error: errorText(e),
  });

/** 投げられたものの、人に出す文。 */
export const errorText = (e: unknown): string =>
  e instanceof Error ? e.message : String(e);

/** createSavedContext が返す、覚えている項目の持ち物。 */
export type SavedContext = ReturnType<typeof createSavedContext>;

/** 覚えている項目の持ち物を作る。 */
export function createSavedContext(deps: {
  os: SavedContextOs;
  /** native 側が片付けたことを知らせる */
  setFocusError: ReportProblem;
}) {
  const { os, setFocusError } = deps;

  /** 覚えている Workspace context（ワークスペースの id → 項目）。読み終えるまでは undefined */
  const [all, setAll] = createSignal<
    Record<string, ContextItem[]> | undefined
  >();
  /** 読めなかったか（1 度も読めていない間だけ true。読めないまま足すと、覚えていたものを消してしまうので、足させない） */
  const [failed, setFailed] = createSignal(false);

  /** itemsNow のために読み始めたか（読めなかったときに、聞かれるたびに読み直さない） */
  let asked = false;

  /** 書き換えた回数（change のたびに進む）。読んでいる間に書き換えたかを、read が見分ける */
  let edits = 0;

  /** 片付けがまだファイルに書けていないことを、もう知らせたか（読むたびに知らせない） */
  let toldPending = false;

  /**
   * native 側が覚えたファイルを片付けて、外したもの（項目ごと・題だけ）があれば、利用者に右下の知らせで伝える（外した数と、元の値を書いた控えのファイル）。
   * 外した値そのものは出さない（出してはいけない字を含むことがあるため）。直しただけ（何も外していない）なら知らせない。
   * 片付けは、native 側がファイルに書けたら 1 回で済む（次に読むときは、数が 0）。書けていない間（pending）は、読むたびに同じ数が
   * 返るので、1 回だけ知らせる。
   */
  function tell(t: TidyReport, pending: boolean) {
    if (t.dropped + t.untitled === 0) return;
    if (pending && toldPending) return;
    toldPending = pending;
    const counts = { dropped: t.dropped, untitled: t.untitled };
    setFocusError({
      title: T("workspaceContext.tidied.title"),
      error: pending
        ? T("workspaceContext.tidied.pending", counts)
        : T("workspaceContext.tidied.done", {
            ...counts,
            file: t.droppedFile ?? "",
          }),
    });
  }

  /**
   * 覚えているものを読む（一覧を開くたび。読めなければ前のまま）。
   * 読んでいる間に書き換えていたら（足した・消した）、読んだものは書き換える前のものなので捨て、今の一覧を返す
   * （あとから届いた古い一覧で、書き換えたものを画面から消し、次の書き換えでそれを覚えてしまわないように）。
   */
  function read(): Promise<Record<string, ContextItem[]>> {
    const at = edits;
    return os.load().then(
      (v) => {
        setFailed(false);
        const loaded = fromLoaded(v);
        tell(loaded.tidy, loaded.pending);
        const now = untrack(all);
        if (at !== edits && now) return now;
        setAll(loaded.workspaces);
        return loaded.workspaces;
      },
      (e: unknown) => {
        console.warn("workspace context:", e);
        if (untrack(all) === undefined) setFailed(true);
        throw e;
      },
    );
  }

  /**
   * 項目を、native 側に正しい形に直してもらう（URL は読んで書き戻した形に、題は空白をそろえる。パスは直さない）。直せなければ理由。
   * 足す・直す項目は、どれもここを通してから、人に見せて覚える（見せる値と覚える値を、同じ文字列にする）。
   */
  async function fix(
    item: ContextItem,
  ): Promise<{ item: ContextItem } | { error: string }> {
    try {
      return fixedFrom(await os.fix(item));
    } catch (e) {
      return { error: T("workspaceContext.err.fix", { error: errorText(e) }) };
    }
  }

  /** 前の書き換え（足す・消す）が済むのを待つ列 */
  let queue: Promise<unknown> = Promise.resolve();

  /**
   * 書き換えを 1 つずつ順に行う（前のものが、覚え終えるか断られるまで待つ）。次に置き換える一覧も、その中で作る。
   * 重ねて行うと、あとの書き換えが、まだ覚えていない一覧から次の一覧を作り、前のものが断られても、その分まで覚えてしまう
   * （A を消すのが断られたのに、続けて B を消すと、A も消える）。
   */
  function inTurn<R>(f: () => Promise<R>): Promise<R> {
    const p = queue.then(f, f);
    queue = p.catch(() => {});
    return p;
  }

  /**
   * ワークスペース gid の項目を next に書き換えて覚える（inTurn の中で呼ぶ）。書けなければ前の一覧に戻して、理由で断る
   * （書けないものを一覧に残すと、画面とファイルが食い違うため）。
   */
  async function change(gid: string, next: ContextItem[]): Promise<void> {
    edits++;
    const prev = untrack(all) ?? {};
    const now = { ...prev };
    if (next.length > 0) now[gid] = next;
    else delete now[gid];
    setAll(now);
    try {
      const told = tidyFrom(await os.save(gid, next));
      // 覚えている間に読み直しが届いていても、覚えたものを出す
      setAll(now);
      // 覚える前に native 側が片付けたもの（読んだときに書けなかった分）があれば、知らせる
      tell(told, false);
    } catch (e) {
      setAll(prev);
      throw e;
    } finally {
      // 覚えている間に始まった読み取りは、書く前のファイルを読んだかもしれないので、捨てさせる
      edits++;
    }
  }

  /**
   * ワークスペース gid（Global context は GLOBAL）に、項目を足して覚える（一番下に）。もう登録してあれば、書き換えずに had と、登録してある項目を返す
   * （題も上書きしない。答える側が、覚えていない題を見せないように）。
   * 上限を超えるなら、足さずに理由。読めていなければ、先に読んでから足す（読めない・覚えられなければ投げる）。
   * リーダーの `R`（seen.ts）と `kisui workspace context add`（context-commands.ts）が使う。item は、native 側に直してもらったもの（fix）。
   */
  function addTo(gid: string, item: ContextItem): Promise<AddResult> {
    return inTurn(async (): Promise<AddResult> => {
      const loaded = untrack(all) ?? (await read());
      const list = loaded[gid] ?? [];
      const had = list.find((x) => sameItem(x, item));
      if (had) return { status: "had", item: had };
      const next = addItem(list, item);
      if ("error" in next) return next;
      await change(gid, next.list);
      return { status: "added" };
    });
  }

  return {
    /** 覚えている項目（ワークスペースの id → 項目）。読み終えるまでは undefined */
    all,
    /** 読めなかったか（「読めませんでした」と出す） */
    failed,
    read,
    fix,
    addTo,
    /**
     * ワークスペース gid に、項目を足して覚える（native 側に直してもらった値を覚える）。同じものがあれば、題を新しいものにする。
     * 足せなければ、その理由を返す。読めていなければ、先に読んでから足す（覚えていたものを消さないため。読めない・覚えられなければ投げる）。
     */
    async put(gid: string, item: ContextItem): Promise<Saved> {
      const made = await fix(item);
      if ("error" in made) return made;
      return inTurn(async () => {
        const loaded = untrack(all) ?? (await read());
        const next = addItem(loaded[gid] ?? [], made.item);
        if ("error" in next) return next;
        await change(gid, next.list);
        return made;
      });
    },
    /**
     * ワークスペース gid の項目 old を next に置き換えて覚える（場所は変えない。native 側に直してもらった値を覚える）。
     * 置き換えられなければ、その理由を返す（old がもう無い・next がほかの項目と同じものを指す）。覚えられなければ投げる。
     */
    async replace(
      gid: string,
      old: ContextItem,
      next: ContextItem,
    ): Promise<Saved> {
      const made = await fix(next);
      if ("error" in made) return made;
      return inTurn(async () => {
        const r = replaceItem((untrack(all) ?? {})[gid] ?? [], old, made.item);
        if ("error" in r) return r;
        await change(gid, r.list);
        return made;
      });
    },
    /** ワークスペース gid から、項目を消して覚える。覚えられなければ投げる。 */
    remove: (gid: string, item: ContextItem): Promise<void> =>
      inTurn(() =>
        change(gid, removeItem((untrack(all) ?? {})[gid] ?? [], item)),
      ),
    /**
     * ワークスペース gid（Global context は GLOBAL）の、今覚えている項目。signal として読めて、足す・消すたびに替わる（App に渡す。
     * apps/context.ts）。まだ読んでいなければ、最初に聞かれたときに読み始める。読めない間は空
     */
    itemsNow(gid: string): readonly ContextItem[] {
      const now = all();
      if (!now && !asked) {
        asked = true;
        read().catch(() => {});
      }
      return now?.[gid] ?? [];
    },
    /**
     * ワークスペース gid（Global context は GLOBAL）の項目を、覚えているファイルから読み直して返す（`kisui workspace context`。context-commands.ts）。
     * 書き換え（足す・消す）の途中なら、済むのを待ってから読む。読めなければ断る（前に読んだものでは答えない）。
     */
    itemsOf(gid: string): Promise<ContextItem[]> {
      return inTurn(read).then((a) => a[gid] ?? []);
    },
  };
}

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;
  const { GLOBAL } = await import("./items.ts");
  const { fakeContextOs, held, settle, url } =
    await import("../../../tests/support/context_os.ts");

  const GID = "g0123456789";
  const [A, B, C] = ["a", "b", "c"].map((h) =>
    url(`https://${h}.example/`),
  ) as [ContextItem, ContextItem, ContextItem];

  /** list を覚えている所から始める。file は今ファイルに覚えているもの、problems は利用者に知らせたこと */
  function setup(list: ContextItem[]) {
    const { os, saved: file } = fakeContextOs({ [GID]: list });
    const problems: string[] = [];
    const ctx = createSavedContext({
      os,
      setFocusError: (p) => void problems.push(p?.error ?? ""),
    });
    return { os, file, problems, ctx };
  }

  describe("読む", () => {
    it("itemsNow：最初に聞かれたときに読み始め、読めなくても、聞かれるたびには読み直さない（App に渡す）", async () => {
      const { ctx } = setup([A]);
      expect(ctx.itemsNow(GID)).toStrictEqual([]);
      await settle();
      expect(ctx.itemsNow(GID)).toStrictEqual([A]);

      const broken = setup([A]);
      let loads = 0;
      broken.os.load = async () => {
        loads++;
        throw new Error("broken");
      };
      broken.ctx.itemsNow(GID);
      await settle();
      expect(broken.ctx.itemsNow(GID)).toStrictEqual([]);
      expect(broken.ctx.failed()).toBe(true);
      expect(loads).toBe(1);
    });

    it("itemsOf：聞かれるたびにファイルから読み直す。読めなければ断る（前に読んだものでは答えない）", async () => {
      const { ctx, file, os } = setup([A]);
      expect(await ctx.itemsOf(GID)).toStrictEqual([A]);
      expect(await ctx.itemsOf("gzzzzzzzzzz")).toStrictEqual([]);
      file[GID] = [A, B];
      expect(await ctx.itemsOf(GID)).toStrictEqual([A, B]);
      os.load = async () => {
        throw new Error("disk");
      };
      await expect(ctx.itemsOf(GID)).rejects.toThrow(/disk/);
    });

    it("itemsOf は、書き換えの途中なら、済むのを待ってから読む", async () => {
      const { ctx, os } = setup([A, B]);
      await ctx.read();
      const save = held(os.save);
      os.save = save.call;
      const removing = ctx.remove(GID, A);
      const reading = ctx.itemsOf(GID);
      await settle();
      save.release();
      await removing;
      expect(await reading).toStrictEqual([B]);
    });

    it("読んでいる間に消したものは、あとから届いた古い読み取りで戻らず、次に足しても覚え直されない", async () => {
      const { ctx, file, os } = setup([A, B]);
      await ctx.read();
      const old = os.load();
      const slow = held(() => old);
      os.load = slow.call;
      const reading = ctx.read();
      await ctx.remove(GID, A);
      slow.release();
      await reading;
      expect(ctx.itemsNow(GID)).toStrictEqual([B]);
      expect(await ctx.put(GID, C)).toStrictEqual({ item: C });
      expect(file[GID]).toStrictEqual([B, C]);
    });
  });

  describe("書き換える", () => {
    it("消すのが断られたものは、重ねて行った次の書き換えでも消えない", async () => {
      const { ctx, file, os } = setup([A, B, C]);
      await ctx.read();
      const { save } = os;
      const failing = held<Parameters<typeof save>, unknown>(async () => {
        throw new Error("disk full");
      });
      os.save = failing.call;
      const first = ctx.remove(GID, A);
      const second = ctx.remove(GID, B);
      await settle();
      os.save = save;
      failing.release();
      await expect(first).rejects.toThrow(/disk full/);
      await second;
      expect(file[GID]).toStrictEqual([A, C]);
      expect(ctx.itemsNow(GID)).toStrictEqual([A, C]);
    });

    it("put と replace は、native 側が直した項目を覚え、それを返す。replace は場所を変えない", async () => {
      const { ctx, file } = setup([A, B]);
      const [spaced, fixed] = [
        { ...C, title: "  a  b " },
        { ...C, title: "a b" },
      ];
      expect(await ctx.put(GID, spaced)).toStrictEqual({ item: fixed });
      expect(
        await ctx.replace(GID, B, url("https://b2.example/", " B ")),
      ).toStrictEqual({
        item: url("https://b2.example/", "B"),
      });
      expect(file[GID]).toStrictEqual([
        A,
        url("https://b2.example/", "B"),
        fixed,
      ]);
    });

    it("直せない・native 側が答えられない・ほかの項目と同じものになるときは、覚えずに理由を返す", async () => {
      const { ctx, file, os } = setup([A, B]);
      await ctx.read();
      const refused = { error: expect.stringMatching(/./) };
      expect(await ctx.replace(GID, A, B)).toStrictEqual(refused);
      expect(
        await ctx.replace(GID, A, { ...A, title: "a\u0007b" }),
      ).toStrictEqual(refused);
      expect(await ctx.put(GID, url("javascript:alert(1)"))).toStrictEqual(
        refused,
      );
      os.fix = async () => {
        throw new Error("no answer");
      };
      expect(await ctx.put(GID, C)).toStrictEqual({
        error: expect.stringMatching(/no answer/),
      });
      expect(file[GID]).toStrictEqual([A, B]);
    });

    it("addTo（リーダーの R・`kisui workspace context add`）は、もう登録してあるものを、題も書き換えない", async () => {
      const titled = { ...A, title: "前の題" };
      const { ctx, file } = setup([titled]);
      expect(await ctx.addTo(GID, B)).toStrictEqual({ status: "added" });
      expect(await ctx.addTo(GID, { ...A, title: "新しい題" })).toStrictEqual({
        status: "had",
        item: titled,
      });
      expect(file[GID]).toStrictEqual([titled, B]);
    });

    it("ワークスペースと Global context（#736）は、別の一覧。同じ URL を、両方に登録できる", async () => {
      const { ctx, file } = setup([A]);
      for (const item of [A, B]) await ctx.put(GLOBAL, item);
      await ctx.replace(GLOBAL, A, C);
      await ctx.remove(GLOBAL, B);
      expect(file).toStrictEqual({ [GID]: [A], [GLOBAL]: [C] });
    });
  });

  describe("native 側が覚えたファイルを片付けたことを知らせる", () => {
    const droppedFile = "/cfg/dropped.json";

    it("外したものがあれば、数と控えのファイルを知らせる。直しただけなら知らせない", async () => {
      const { ctx, os, problems } = setup([]);
      os.load = async () => ({ fixed: 3 });
      await ctx.read();
      expect(problems).toStrictEqual([]);
      os.load = async () => ({
        fixed: 1,
        dropped: 2,
        untitled: 1,
        droppedFile,
      });
      await ctx.read();
      expect(problems).toStrictEqual([
        expect.stringMatching(/2.*\/cfg\/dropped\.json/s),
      ]);
    });

    it("片付けたものをまだ書けていない間は、1 回だけ知らせる。書けたら、控えのファイルと一緒に知らせる", async () => {
      const { ctx, os, problems } = setup([]);
      os.load = async () => ({ dropped: 2, pending: true });
      for (let i = 0; i < 3; i++) await ctx.read();
      expect(problems.length).toBe(1);
      expect(problems[0]).not.toMatch(/dropped\.json/);
      os.load = async () => ({ dropped: 2, droppedFile });
      await ctx.read();
      expect(problems.slice(1)).toStrictEqual([
        expect.stringMatching(/dropped\.json/),
      ]);
    });

    it("覚えるときに native 側が片付けたものも知らせる", async () => {
      const { ctx, os, problems } = setup([A]);
      os.save = async () => ({ dropped: 1, droppedFile });
      await ctx.put(GID, B);
      expect(problems).toStrictEqual([expect.stringMatching(/dropped\.json/)]);
    });
  });
}

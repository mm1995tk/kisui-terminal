// 1 つのマシンの kisui serve のワークスペース：一覧とフォーカスを持ち、作る・閉じる・名前を変える・フォーカスを移すを頼む。
// 接続（つなぐ・つなぎ直す）は session.ts、一覧の更新の決まりは workspace_list.ts。古い kisui serve との違いは、ここで済ませる。
// Solid などの画面の仕組みには依存しない。

import { T } from "../../i18n/index.ts";
import type {
  GwsTab,
  HelloResult,
  PaneOrigin,
  TermId,
  WorkspaceId,
} from "../../infrastructure/rpc/protocol.ts";
import {
  closeParams,
  refusalOf,
  type CloseForce,
  type CloseRefusal,
} from "./closing.ts";
import type { Connection } from "./connect.ts";
import type { Session } from "./session.ts";
import {
  CLOSE_ON_EXIT_CAPABILITY,
  createParams,
  PANE_CWD_CAPABILITY,
  REQUIRE_DIR_CAPABILITY,
  TERM_DIR_CAPABILITY,
} from "./term_defaults.ts";
import {
  defaultsFor,
  dirRefusal,
  shellChecked,
  type ReadTermDefaults,
} from "./term_start.ts";
import {
  changed,
  connected,
  focused,
  listed,
  listFailed,
  NO_WORKSPACES,
  type WorkspaceList,
} from "./workspace_list.ts";

/** 接続 session の先の kisui serve のワークスペース。つなぎ始める（session.start）前に作る。 */
export class ServeWorkspaces {
  private readonly session: Session;
  private readonly readDefaults?: ReadTermDefaults;
  private list: WorkspaceList = NO_WORKSPACES;
  /** 最後に gws.set で知らせた中身と、その接続（syncGws） */
  private gwsSent?: { conn: Connection; body: string };
  private readonly workspaceHandlers = new Set<
    (w: HelloResult["workspaces"]) => void
  >();
  private readonly focusHandlers = new Set<(id: WorkspaceId | null) => void>();

  /** readDefaults が無ければ、ターミナルの始め方（手元の設定）を付けない。 */
  constructor(session: Session, readDefaults?: ReadTermDefaults) {
    this.session = session;
    this.readDefaults = readDefaults;
    session.on("workspace.changed", (c) => {
      const { focus } = this.list;
      this.list = changed(this.list, c);
      this.emitWorkspaces();
      if (focus !== this.list.focus) this.emitFocus();
    });
    session.onConnect((conn) => {
      this.list = connected(this.list, conn.hello.workspaces);
      return () => {
        this.emitWorkspaces();
        // hello にはフォーカスが無いので、workspace.list で尋ねる
        void this.fetchFocus(conn);
      };
    });
  }

  get workspaces(): HelloResult["workspaces"] {
    return this.list.workspaces;
  }
  /** kisui serve がフォーカスしているワークスペース。知らないうちは null。 */
  get focus(): WorkspaceId | null {
    return this.list.focus;
  }
  /** 今の接続で、kisui serve のフォーカスを尋ね終えたか。focus が null でも、これが true なら「フォーカスしているものが無い」と分かっている。 */
  get focusKnown(): boolean {
    return this.list.focusKnown;
  }

  /** ワークスペースの一覧が変わったとき（つながったとき、workspace.changed）。 */
  onWorkspaces(h: (w: HelloResult["workspaces"]) => void): () => void {
    this.workspaceHandlers.add(h);
    return () => this.workspaceHandlers.delete(h);
  }
  /** kisui serve のフォーカスが分かったとき・変わったとき（つながった後の workspace.list、focusWorkspace、フォーカス先が消えたとき）。 */
  onFocus(h: (id: WorkspaceId | null) => void): () => void {
    this.focusHandlers.add(h);
    return () => this.focusHandlers.delete(h);
  }

  /**
   * workspace.focus を送ってフォーカスを移す。
   * つながっていないとき・shj が断ったときは投げる（フォーカスは変えない）。
   */
  async focusWorkspace(id: WorkspaceId): Promise<void> {
    const conn = this.session.need();
    await conn.client.request("workspace.focus", { id });
    if (this.session.connection !== conn) return;
    const { focus } = this.list;
    this.list = focused(this.list, id);
    if (focus !== id) this.emitFocus();
  }

  /**
   * workspace.create を送る。ワークスペースと、その最初のターミナルができる。
   * dir（絶対パス）があれば、そのフォルダでシェルを始める（無い・フォルダでなければ start_dir。古い kisui serve は dir を無視する）。
   * 手元の設定の、このマシンの始めのフォルダとシェルを付ける（term_defaults.ts。dir があれば、フォルダは dir が勝つ）。
   * from（今のタブのワークスペースの id）があれば、serve は、そのフォーカスしているペインのシェルの cwd で始める（dir より先。
   * from を知らない古い kisui serve は dir を使う）。
   * つながっていないとき・shj が断ったときは投げる。
   */
  async createWorkspace(
    dir?: string,
    cmd?: {
      argv?: string[];
      env?: string[];
      name: string;
      ancestry?: PaneOrigin[];
      /**
       * argv のコマンドが終わったら、ペイン（最後のペインならタブ）を閉じる（Workspace context のメモを書くエディタ）。
       * 無ければ kisui pane open と同じに、終わっても出力と一緒に残る。受けない古い serve には送らない（残るだけ）
       */
      closeOnExit?: boolean;
    },
    from?: WorkspaceId,
  ): Promise<{ id: WorkspaceId; termId: TermId }> {
    const conn = this.session.need();
    // 古い kisui serve は argv・name を知らずにシェルを始めるので、送らずに断る
    if (cmd) this.session.need("workspace.create.command");
    const close =
      cmd?.closeOnExit && this.session.has(CLOSE_ON_EXIT_CAPABILITY)
        ? { closeOnExit: true }
        : {};
    // 渡すものが無いときは、待たずにそのまま送る
    const defaults = defaultsFor(this.session, this.readDefaults);
    if (!defaults) {
      if (!cmd)
        return conn.client.request("workspace.create", {
          ...(dir ? { dir } : {}),
          ...(from ? { from } : {}),
        });
      return conn.client.request("workspace.create", {
        ...(dir ? { dir } : {}),
        ...(cmd.argv?.length ? { argv: cmd.argv } : {}),
        ...(cmd.env?.length ? { env: cmd.env } : {}),
        name: cmd.name,
        ...(cmd.ancestry?.length ? { ancestry: cmd.ancestry } : {}),
        ...close,
      });
    }
    const start = createParams(await defaults);
    return shellChecked(
      conn.client.request("workspace.create", {
        ...start,
        ...(dir ? { dir } : {}),
        ...(from ? { from } : {}),
        ...(cmd?.argv?.length ? { argv: cmd.argv } : {}),
        ...(cmd?.env?.length ? { env: cmd.env } : {}),
        ...(cmd ? { name: cmd.name } : {}),
        ...(cmd?.ancestry?.length ? { ancestry: cmd.ancestry } : {}),
        ...close,
      }),
    );
  }

  /** この接続で、ワークスペース id が消えたと知ったか（workspace.changed の removed。最近の 64 個まで）。 */
  wasRemoved(id: WorkspaceId): boolean {
    return this.list.removed.includes(id);
  }

  /**
   * 今つながっている kisui serve が、workspace.create の requireDir（dir のフォルダでだけ始め、使えなければ断る。#607）を受けるか。
   * 無い（古い）serve は、使えない dir を黙って start_dir に替えるので、Workspace context のパスを開く操作を出さない。
   */
  get canRequireDir(): boolean {
    return this.session.has(REQUIRE_DIR_CAPABILITY);
  }

  /**
   * workspace.create を、dir のフォルダでだけ始める指定（requireDir）で送る（Workspace context のパスを開く。#607）。
   * dir は絶対パスか、~・~/…（kisui serve が、そのマシンのホームに直す）。フォルダでなければ、ほかのフォルダでは始めずに断られる
   * （理由を付けて投げる）。つながっていないとき・古い kisui serve のときも投げる（送らない）。
   */
  async createWorkspaceAt(
    dir: string,
  ): Promise<{ id: WorkspaceId; termId: TermId }> {
    const conn = this.session.need(REQUIRE_DIR_CAPABILITY);
    const defaults = defaultsFor(this.session, this.readDefaults);
    const start = defaults ? createParams(await defaults) : {};
    try {
      return await shellChecked(
        conn.client.request("workspace.create", {
          ...start,
          dir,
          requireDir: true,
        }),
      );
    } catch (e) {
      throw dirRefusal(e, dir, "tab") ?? e;
    }
  }

  /**
   * 今つながっている kisui serve が、term.create の dir（そのフォルダでだけ始めるペインを足し、使えなければ断る。#610）を受けるか。
   * 無い（古い）serve は、dir を無視して、分けるペインの cwd で始めるので、Workspace context のパスをペインで開く操作を出さない。
   */
  get canTermDir(): boolean {
    return this.session.has(TERM_DIR_CAPABILITY);
  }

  /**
   * ワークスペース workspaceId のペイン pane（ターミナル。省くと、フォーカスしているターミナルのペイン）のシェルの、今の作業ディレクトリを
   * kisui serve に聞く（pane.cwd。#610）。つながっていないとき・古い kisui serve のとき・分からないときは投げる。
   * 答えは、そのマシンから来た値（外から来た値）なので、使う側が確かめる。
   */
  async paneCwd(workspaceId: WorkspaceId, pane?: string): Promise<string> {
    const conn = this.session.need(PANE_CWD_CAPABILITY);
    const r = await conn.client.request("pane.cwd", {
      workspaceId,
      ...(pane === undefined ? {} : { pane }),
    });
    // 形の違う答え（文字列でない）は、分からなかったものとして断る
    if (typeof (r as { cwd?: unknown } | null)?.cwd !== "string")
      throw new Error(
        T("err.session.badReply", { machine: this.session.target }),
      );
    return r.cwd;
  }

  /**
   * workspace.close を送る。ターミナルを全部終わらせる。
   * プログラムが動いているときや、保存していない App があるときは busy で断られるので、確かめてから force で送り直せる
   * （closing.ts の closeRefusal）。
   */
  async closeWorkspace(
    id: WorkspaceId,
    force: CloseForce = false,
  ): Promise<void> {
    const conn = this.session.need();
    await conn.client.request("workspace.close", closeParams(id, force));
  }

  /**
   * 閉じる前に確かめること（workspace.closeCheck）。閉じずに聞く。無ければ undefined。聞けなかったとき（古い serve・切れている）も
   * undefined で、そのときは closeWorkspace が断って理由が分かる。
   */
  async closeCheck(id: WorkspaceId): Promise<CloseRefusal | undefined> {
    try {
      const r = await this.session.request("workspace.closeCheck", { id });
      return refusalOf(r.reason);
    } catch {
      return undefined;
    }
  }

  /**
   * workspace.rename を送る。name が空なら、つけた名前を外して自動の名前に戻す。
   * 長すぎる名前などは invalid_params で断られるので、投げる。
   */
  async renameWorkspace(id: WorkspaceId, name: string): Promise<void> {
    const conn = this.session.need();
    await conn.client.request("workspace.rename", { id, name });
  }

  /**
   * このマシンのターミナルのタブそれぞれが入っている、Window のワークスペースの id と名前を、今の接続の serve に知らせる（gws.set。#502）。
   * つながっていない・古い serve（gws.set を知らない）なら何もしない（`kisui pane list` にワークスペースが出ないだけ）。
   * 同じ接続に、前と同じ中身は送らない（つなぎ直したら送り直す）。
   * 送れなかったら忘れるだけで、ここからは送り直さない。次に呼ばれたとき（ワークスペースの記録・タブの一覧・つながりのどれかが
   * 変わったとき）に送り直すので、それまで serve は前の対応を出す。要求に時間切れは無いので、接続が生きたまま落ちるのは serve が
   * 断ったとき（引き継がれたあとの not_owner・形の違い）だけで、同じ中身をすぐ送り直しても同じく断られる。接続が切れて落ちたときは、
   * つなぎ直しで送り直す。
   */
  syncGws(tabs: GwsTab[]): void {
    const conn = this.session.connection;
    if (!conn || !this.session.has("gws.set")) return;
    const body = JSON.stringify(tabs);
    if (this.gwsSent?.conn === conn && this.gwsSent.body === body) return;
    const sent = { conn, body };
    this.gwsSent = sent;
    conn.client.request("gws.set", { tabs }).catch(() => {
      if (this.gwsSent === sent) this.gwsSent = undefined;
    });
  }

  private async fetchFocus(conn: Connection): Promise<void> {
    const mine = () => this.session.connection === conn;
    try {
      const r = await conn.client.request("workspace.list", {});
      if (!mine()) return;
      this.list = listed(this.list, r);
      this.emitWorkspaces();
      this.emitFocus();
    } catch {
      // 切れたなら、つなぎ直してから尋ね直す。フォーカスが分からないだけなら、帯は出せるので、尋ね終えたことにして、
      // ほかのマシンの行に入れるようにする（フォーカスは分からないまま）
      if (!mine()) return;
      this.list = listFailed(this.list);
      this.emitFocus();
    }
  }

  private emitWorkspaces(): void {
    for (const h of [...this.workspaceHandlers]) h(this.list.workspaces);
  }
  private emitFocus(): void {
    for (const h of [...this.focusHandlers]) h(this.list.focus);
  }
}

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;
  const { fakeNative, fast, reconnected, waitFor } =
    await import("../../../tests/support/fake_native.ts");
  const { Session } = await import("./session.ts");

  const settle = () => new Promise((r) => setTimeout(r, 10));

  /** kisui serve につなぎ、フォーカスを尋ね終えるまで待って、use に渡す。 */
  async function connected(
    opts: Partial<Parameters<typeof fakeNative>[0]>,
    use: (c: {
      f: ReturnType<typeof fakeNative>;
      s: Session;
      w: ServeWorkspaces;
      /** 知らされたフォーカス */
      focuses: (WorkspaceId | null)[];
    }) => Promise<void>,
    defaults?: ReadTermDefaults,
  ) {
    const f = fakeNative({ serverIds: ["A"], ...opts });
    const s = new Session(f.api, "h", fast);
    const w = new ServeWorkspaces(s, defaults);
    const focuses: (WorkspaceId | null)[] = [];
    w.onFocus((id) => focuses.push(id));
    s.start();
    await waitFor(s, "connected");
    await settle();
    await use({ f, s, w, focuses });
    await s.close();
  }
  const ids = (w: ServeWorkspaces) => w.workspaces.map((x) => x.id);

  describe("一覧", () => {
    it("状態が connected になったと伝わるときには、もう新しい一覧を読める。別の kisui serve につなぎ直しても同じ", () =>
      connected({ serverIds: ["A", "B"] }, async ({ f, s, w }) => {
        const seen = [ids(w)];
        s.onState((st) => {
          if (st.kind === "connected") seen.push(ids(w));
        });
        f.drop();
        await reconnected(s);
        expect(seen).toStrictEqual([["w-A"], ["w-B"]]);
      }));

    it("変わったら onWorkspaces に渡す", () =>
      connected({}, async ({ f, w }) => {
        const seen: string[][] = [];
        w.onWorkspaces((ws) => seen.push(ws.map((x) => x.id)));
        f.notify("workspace.changed", { removed: ["w-A"] });
        expect(seen).toStrictEqual([[]]);
        expect(w.wasRemoved("w-A")).toBe(true);
      }));
  });

  describe("フォーカス", () => {
    it.each([
      ["フォーカスしているものがある", { focus: "w-A" }, "w-A"],
      // kisui serve が workspaces.json から戻して起動したとき
      ["フォーカスしているものが無い", { focus: null }, null],
      // 接続は切れていないので、尋ね終えたことにする
      ["workspace.list が失敗した", { listFails: true }, null],
    ])("つながると尋ね、分かったことを知らせる：%s", (_, opts, want) =>
      connected(opts, async ({ w, focuses }) => {
        expect(focuses).toStrictEqual([want]);
        expect([w.focus, w.focusKnown]).toStrictEqual([want, true]);
      }),
    );

    it("フォーカス先が消えたら null にする", () =>
      connected({ focus: "w-A" }, async ({ f, focuses }) => {
        f.notify("workspace.changed", { removed: ["w-A"] });
        expect(focuses).toStrictEqual(["w-A", null]);
      }));

    it("返事より先に届いた知らせと、待つ間に移したフォーカスを、古い返事で消さない", async () => {
      let done!: () => void;
      const listWait = new Promise<void>((r) => (done = r));
      await connected({ focus: "w-A", listWait }, async ({ f, w }) => {
        f.notify("workspace.changed", {
          added: [{ id: "new" }],
          removed: ["w-A"],
        });
        await w.focusWorkspace("new");
        done();
        await settle();
        expect(ids(w)).toStrictEqual(["new"]);
        expect([w.focus, w.focusKnown]).toStrictEqual(["new", true]);
      });
    });

    it("workspace.focus が受け付けられたら移す。断られた・つながっていないなら投げて、変えない", () =>
      connected({}, async ({ f, s, w }) => {
        await w.focusWorkspace("w-A");
        expect(f.params("workspace.focus")).toStrictEqual([{ id: "w-A" }]);
        await expect(w.focusWorkspace("nope")).rejects.toThrow(
          /no such workspace/,
        );
        expect(w.focus).toBe("w-A");
        await s.close();
        await expect(w.focusWorkspace("w-A")).rejects.toThrow(
          T("err.session.notConnected", { machine: "h" }),
        );
      }));
  });

  describe("syncGws（#502）", () => {
    const tabs = [{ workspaceId: "w-A", id: "gaaaaaaaaaa", name: "ws1" }];

    it("同じ接続に同じ中身は送らず、つなぎ直したら送り直す", () =>
      connected({ capabilities: ["gws.set"] }, async ({ f, s, w }) => {
        w.syncGws(tabs);
        w.syncGws([...tabs]);
        const renamed = [{ ...tabs[0]!, name: "review" }];
        w.syncGws(renamed);
        f.drop();
        await reconnected(s);
        w.syncGws(renamed);
        await settle();
        expect(f.params("gws.set")).toStrictEqual([
          { tabs },
          { tabs: renamed },
          { tabs: renamed },
        ]);
      }));

    it("印の無い古い serve には、何も送らない", () =>
      connected({}, async ({ f, w }) => {
        w.syncGws(tabs);
        await settle();
        expect(f.params("gws.set")).toStrictEqual([]);
      }));
  });

  describe("createWorkspace", () => {
    const SHELL = "workspace.create.shell";
    const COMMAND = "workspace.create.command";
    const start = { startDir: "~/work", shell: "/bin/fish" };
    const command = { argv: ["/bin/ls"], name: "ls" };

    it.each([
      ["設定の始めるフォルダとシェルを付ける", [SHELL], start],
      ["受けられない古い kisui serve には付けない", [], {}],
    ])("%s。dir と並べて送る（serve は dir を先に使う）", (_, caps, want) =>
      connected(
        { capabilities: [...caps, COMMAND] },
        async ({ f, w }) => {
          await w.createWorkspace();
          await w.createWorkspace("/src", command);
          expect(f.params("workspace.create")[0]).toStrictEqual(want);
          expect(f.params("workspace.create")[1]).toMatchObject({
            ...want,
            dir: "/src",
            ...command,
          });
        },
        async () => start,
      ),
    );

    it("コマンドを受けない古い kisui serve には、送らずに断る", () =>
      connected({}, async ({ f, w }) => {
        await expect(w.createWorkspace("/src", command)).rejects.toThrow(
          T("err.session.tooOld", { machine: "h" }),
        );
        expect(f.params("workspace.create")).toStrictEqual([]);
      }));

    it("kisui serve がシェルを断ったら、直し方を添えた文で投げる", () =>
      connected(
        { capabilities: [SHELL], refuseShell: "/bin/none" },
        async ({ w }) => {
          await expect(w.createWorkspace()).rejects.toThrow(
            T("err.term.shell", { shell: "/bin/none" }),
          );
        },
        async () => start,
      ));
  });
}

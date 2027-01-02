// 1 つのマシンの kisui serve のワークスペース：一覧とフォーカスを持ち、作る・閉じる・名前を変える・フォーカスを移すを頼む。
// 接続（つなぐ・つなぎ直す）は session.ts、一覧の更新の決まりは workspaceList.ts。古い kisui serve との違いは、ここで済ませる。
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
} from "./termDefaults.ts";
import {
  defaultsFor,
  dirRefusal,
  shellChecked,
  type ReadTermDefaults,
} from "./termStart.ts";
import {
  changed,
  connected,
  focused,
  listed,
  listFailed,
  NO_WORKSPACES,
  type WorkspaceList,
} from "./workspaceList.ts";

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
   * 手元の設定の、このマシンの始めのフォルダとシェルを付ける（termDefaults.ts。dir があれば、フォルダは dir が勝つ）。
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
  const { setLang } = await import("../../i18n/index.ts");
  const { connectedId, fakeNative, fast, waitFor } =
    await import("./fakeNative.ts");
  const { Session } = await import("./session.ts");

  // 日本語の文で確かめる（画面の言葉の既定は英語）
  setLang("ja");

  const settle = () => new Promise((r) => setTimeout(r, 10));

  describe("ServeWorkspaces", () => {
    it("別の kisui serve（serverId が違う）へつなぎ直したら、一覧を取り直す", async () => {
      const f = fakeNative({ serverIds: ["A", "B"] });
      const s = new Session(f.api, "h", fast);
      const w = new ServeWorkspaces(s);
      s.start();
      await waitFor(s, (st) => st.kind === "connected");
      f.drop(connectedId(f));
      await waitFor(s, (st) => st.kind === "reconnecting");
      await waitFor(s, (st) => st.kind === "connected");
      await settle();
      expect(w.workspaces).toStrictEqual([{ id: "w-B" }]);
      await s.close();
    });

    it("状態が connected になったと伝わるときには、もう新しい一覧を読める", async () => {
      const f = fakeNative({ serverIds: ["A"] });
      const s = new Session(f.api, "h", fast);
      const w = new ServeWorkspaces(s);
      const seen: string[][] = [];
      s.onState((st) => {
        if (st.kind === "connected") seen.push(w.workspaces.map((x) => x.id));
      });
      s.start();
      await waitFor(s, (st) => st.kind === "connected");
      expect(seen).toStrictEqual([["w-A"]]);
      await s.close();
    });

    it("onWorkspaces は、つながったときと workspace.changed のあとに一覧を渡す", async () => {
      const f = fakeNative({ serverIds: ["A"] });
      const s = new Session(f.api, "h", fast);
      const w = new ServeWorkspaces(s);
      const seen: string[][] = [];
      w.onWorkspaces((ws) => seen.push(ws.map((x) => x.id)));
      s.start();
      await waitFor(s, (st) => st.kind === "connected");
      await new Promise((r) => setTimeout(r, 10));
      // hello の一覧と、フォーカスを尋ねた workspace.list の一覧
      expect(seen).toStrictEqual([["w-A"], ["w-A"]]);
      f.emit(connectedId(f), {
        jsonrpc: "2.0",
        method: "workspace.changed",
        params: { removed: ["w-A"] },
      });
      await new Promise((r) => setTimeout(r, 10));
      expect(seen).toStrictEqual([["w-A"], ["w-A"], []]);
      await s.close();
    });

    it("つながると workspace.list で shj のフォーカスを知り、フォーカス先が消えたら null にする", async () => {
      const f = fakeNative({ serverIds: ["A"], focus: "w-A" });
      const s = new Session(f.api, "h", fast);
      const w = new ServeWorkspaces(s);
      const seen: (string | null)[] = [];
      w.onFocus((id) => seen.push(id));
      s.start();
      await waitFor(s, (st) => st.kind === "connected");
      await new Promise((r) => setTimeout(r, 10));
      expect(w.focus).toBe("w-A");
      f.emit(connectedId(f), {
        jsonrpc: "2.0",
        method: "workspace.changed",
        params: { removed: ["w-A"] },
      });
      await new Promise((r) => setTimeout(r, 10));
      expect(seen).toStrictEqual(["w-A", null]);
      await s.close();
    });

    it("workspace.list の返事より先に届いた知らせと、待つ間に移したフォーカスを、古い返事で消さない", async () => {
      let done!: () => void;
      const f = fakeNative({
        serverIds: ["A"],
        focus: "w-A",
        listWait: new Promise((r) => (done = r)),
      });
      const s = new Session(f.api, "h", fast);
      const w = new ServeWorkspaces(s);
      s.start();
      await waitFor(s, (st) => st.kind === "connected");
      f.emit(connectedId(f), {
        jsonrpc: "2.0",
        method: "workspace.changed",
        params: { added: [{ id: "new" }], removed: ["w-A"] },
      });
      await w.focusWorkspace("new");
      done();
      await new Promise((r) => setTimeout(r, 10));
      expect(w.workspaces.map((x) => x.id)).toStrictEqual(["new"]);
      expect(w.focus).toBe("new");
      expect(w.focusKnown).toBe(true);
      await s.close();
    });

    it("kisui serve が workspaces.json から戻して起動し、フォーカスが無くても、尋ね終えたら focusKnown になり、onFocus に null を知らせる", async () => {
      const f = fakeNative({ serverIds: ["A"], focus: null });
      const s = new Session(f.api, "h", fast);
      const w = new ServeWorkspaces(s);
      const seen: (string | null)[] = [];
      w.onFocus((id) => seen.push(id));
      s.start();
      await waitFor(s, (st) => st.kind === "connected");
      await new Promise((r) => setTimeout(r, 10));
      expect(w.focus).toBeNull();
      expect(w.focusKnown).toBe(true);
      expect(seen).toStrictEqual([null]);
      await s.close();
    });

    it("workspace.list が失敗しても、接続が切れていなければ、尋ね終えたことにして onFocus に知らせる", async () => {
      const f = fakeNative({ serverIds: ["A"], listFails: true });
      const s = new Session(f.api, "h", fast);
      const w = new ServeWorkspaces(s);
      const seen: (string | null)[] = [];
      w.onFocus((id) => seen.push(id));
      s.start();
      await waitFor(s, (st) => st.kind === "connected");
      await new Promise((r) => setTimeout(r, 10));
      expect(w.focus).toBeNull();
      expect(w.focusKnown).toBe(true);
      expect(seen).toStrictEqual([null]);
      await s.close();
    });

    it("focusWorkspace は workspace.focus を送り、受け付けられたらフォーカスを移す", async () => {
      const f = fakeNative({ serverIds: ["A"] });
      const s = new Session(f.api, "h", fast);
      const w = new ServeWorkspaces(s);
      s.start();
      await waitFor(s, (st) => st.kind === "connected");
      await new Promise((r) => setTimeout(r, 10));
      expect(w.focus).toBeNull();
      await w.focusWorkspace("w-A");
      await new Promise((r) => setTimeout(r, 10));
      const sentFocus = f.sent.filter(
        (x) => x.msg.method === "workspace.focus",
      );
      expect(sentFocus.at(-1)!.msg.params).toStrictEqual({ id: "w-A" });
      expect(w.focus).toBe("w-A");

      await expect(w.focusWorkspace("nope")).rejects.toThrow(
        /no such workspace/,
      );
      expect(w.focus, "断られたらフォーカスは変えない").toBe("w-A");
      await s.close();
    });

    it("つながっていないときの focusWorkspace は投げる", async () => {
      const f = fakeNative({ serverIds: ["A"] });
      const s = new Session(f.api, "h", fast);
      const w = new ServeWorkspaces(s);
      await expect(w.focusWorkspace("w-A")).rejects.toThrow(
        /つながっていません/,
      );
    });

    it("syncGws は gws.set で知らせ、同じ接続に同じ中身は送らず、つなぎ直したら送り直す（#502）", async () => {
      const f = fakeNative({
        serverIds: ["A", "A"],
        capabilities: ["gws.set"],
      });
      const s = new Session(f.api, "h", fast);
      const w = new ServeWorkspaces(s);
      s.start();
      await waitFor(s, (st) => st.kind === "connected");
      const tabs = [{ workspaceId: "w-A", id: "gaaaaaaaaaa", name: "ws1" }];
      const sets = () =>
        f.sent
          .filter((x) => x.msg.method === "gws.set")
          .map((x) => x.msg.params);
      w.syncGws(tabs);
      w.syncGws([...tabs]);
      await settle();
      expect(sets()).toStrictEqual([{ tabs }]);
      const renamed = [{ ...tabs[0], name: "review" }];
      w.syncGws(renamed);
      await settle();
      expect(sets()).toStrictEqual([{ tabs }, { tabs: renamed }]);
      f.drop(connectedId(f));
      await waitFor(s, (st) => st.kind === "reconnecting");
      await waitFor(s, (st) => st.kind === "connected");
      w.syncGws(renamed);
      await settle();
      expect(sets()).toStrictEqual([
        { tabs },
        { tabs: renamed },
        { tabs: renamed },
      ]);
      await s.close();
    });

    it("gws.set の印の無い古い serve には、syncGws は何も送らない（#502）", async () => {
      const f = fakeNative({ serverIds: ["A"] });
      const s = new Session(f.api, "h", fast);
      const w = new ServeWorkspaces(s);
      s.start();
      await waitFor(s, (st) => st.kind === "connected");
      w.syncGws([{ workspaceId: "w-A", id: "gaaaaaaaaaa", name: "ws1" }]);
      await settle();
      expect(f.sent.filter((x) => x.msg.method === "gws.set").length).toBe(0);
      await s.close();
    });
  });

  describe("createWorkspace：マシンのターミナルの始め方（始めるフォルダとシェル）", () => {
    const cap = "workspace.create.shell";
    /** つないだマシンのワークスペースと、ワークスペースを作る要求で送った引数。 */
    async function connected(
      capabilities: string[],
      defaults: { startDir?: string; shell?: string } | undefined,
      refuseShell?: string,
    ) {
      const f = fakeNative({ serverIds: ["A"], capabilities, refuseShell });
      let reads = 0;
      const s = new Session(f.api, "h", fast);
      const w = new ServeWorkspaces(
        s,
        defaults &&
          (async () => {
            reads++;
            return defaults;
          }),
      );
      s.start();
      await waitFor(s, (st) => st.kind === "connected");
      const params = (method: string) =>
        f.sent.filter((x) => x.msg.method === method).map((x) => x.msg.params);
      return { s, w, params, reads: () => reads };
    }

    it("workspace.create に、設定の startDir と shell を付ける", async () => {
      const c = await connected([cap], {
        startDir: "~/work",
        shell: "/bin/fish",
      });
      await c.w.createWorkspace();
      expect(c.params("workspace.create")).toStrictEqual([
        { startDir: "~/work", shell: "/bin/fish" },
      ]);
      await c.s.close();
    });

    it("フォルダを明示したら dir も送り、startDir はそのまま付ける（serve は dir を先に使う）", async () => {
      const c = await connected([cap, "workspace.create.command"], {
        startDir: "~/work",
        shell: "/bin/fish",
      });
      await c.w.createWorkspace("/src");
      await c.w.createWorkspace("/src", { argv: ["/bin/ls"], name: "ls" });
      expect(c.params("workspace.create")).toStrictEqual([
        { startDir: "~/work", shell: "/bin/fish", dir: "/src" },
        {
          startDir: "~/work",
          shell: "/bin/fish",
          dir: "/src",
          argv: ["/bin/ls"],
          name: "ls",
        },
      ]);
      await c.s.close();
    });

    it("書いていない項目は空の文字列で送る（serve が、前に渡したシェルを覚えたままにしない）", async () => {
      const c = await connected([cap], {});
      await c.w.createWorkspace();
      expect(c.params("workspace.create")).toStrictEqual([
        { startDir: "", shell: "" },
      ]);
      await c.s.close();
    });

    it("要求のたびに設定を読み直す（設定を変えた次のターミナルから効く）", async () => {
      const c = await connected([cap], { shell: "/bin/fish" });
      await c.w.createWorkspace();
      await c.w.createWorkspace();
      expect(c.reads()).toBe(2);
      await c.s.close();
    });

    it("印の無い古い kisui serve には、startDir も shell も送らず、設定も読まない", async () => {
      const c = await connected(["workspace.create.command"], {
        startDir: "~/work",
        shell: "/bin/fish",
      });
      await c.w.createWorkspace();
      await c.w.createWorkspace("/src", { argv: ["/bin/ls"], name: "ls" });
      expect(c.params("workspace.create")).toStrictEqual([
        {},
        { dir: "/src", argv: ["/bin/ls"], name: "ls" },
      ]);
      expect(c.reads()).toBe(0);
      await c.s.close();
    });

    it("設定を受け取っていない Session は、印があっても何も付けない", async () => {
      const c = await connected([cap], undefined);
      await c.w.createWorkspace();
      expect(c.params("workspace.create")).toStrictEqual([{}]);
      await c.s.close();
    });

    it("kisui serve がシェルを断ったら、直し方を添えた文で投げる", async () => {
      const c = await connected(
        [cap],
        { shell: "~/bin/none" },
        "/home/u/bin/none",
      );
      await expect(c.w.createWorkspace()).rejects.toThrow(
        /\/home\/u\/bin\/none/,
      );
      await expect(c.w.createWorkspace()).rejects.toSatisfy(
        (e: Error) => !e.message.includes("rpc error"),
      );
      await c.s.close();
    });
  });
}

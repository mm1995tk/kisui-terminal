// Window が覚えたパスワード（features/passwords.ts）で、利用者に聞かずに DB の要求を続ける流れ（features/password_request.ts の
// withPassword）。kisui serve は偽物につなぐ。
import { describe, expect, it } from "vitest";

import { ErrorCode, RpcError } from "#desktop/infrastructure/rpc/message.ts";
import type {
  DbConnection,
  Requests,
} from "#desktop/infrastructure/rpc/protocol.ts";
import { withPassword } from "../features/password_request.ts";
import {
  handBackAll,
  passwordKeeper,
  PasswordMemory,
  passwordOwner,
} from "../features/passwords.ts";
import { dbConnection } from "./support/connection.ts";

type RememberParams = Requests["db.remember"]["params"];

const place = { target: "@local", connection: "shop" };

/** kisui serve の役。DB が通すパスワードは right だけ。 */
class FakeServe {
  /** 設定の接続（書き換えられる） */
  config: DbConnection = dbConnection();
  /** Window で打たれて覚えたパスワード（Window の接続が切れると忘れる） */
  kept: string | undefined;
  /** キーチェーンにあるパスワード */
  keychain: string | undefined;
  /** ログインが通ったあとに、要求が断られる理由（db_error の kind） */
  refusal: string | undefined;
  readonly remembers: RememberParams[] = [];
  /** 受けた要求に付いていたパスワード */
  readonly queries: (string | undefined)[] = [];
  readonly right: string;

  constructor(right = "right") {
    this.right = right;
  }

  async remember(p: RememberParams) {
    this.remembers.push(p);
    const c = this.config;
    const same =
      p.connection === c.name &&
      p.kind === c.kind &&
      p.host === c.host &&
      p.port === c.port &&
      p.user === c.user;
    if (same) this.kept = p.password;
    return { remembered: same };
  }

  async query(password: string | undefined) {
    this.queries.push(password);
    const used = password ?? this.kept ?? this.keychain;
    if (used === undefined) throw this.need({ reason: "missing" });
    if (used !== this.right) {
      const found = password === undefined && this.kept === undefined;
      this.kept = undefined;
      throw this.need({
        reason: "rejected",
        ...(found ? { passwordSource: "keychain" } : {}),
      });
    }
    if (this.refusal !== undefined)
      throw new RpcError({
        code: ErrorCode.DbError,
        message: "refused",
        data: { kind: this.refusal },
      });
    this.kept = used;
    return "rows";
  }

  private need(data: object) {
    return new RpcError({
      code: ErrorCode.PasswordRequired,
      message: "password required",
      data,
    });
  }
}

/** Window の役：serve に、手元のマシンの接続 shop の要求を送る。answers は、聞かれたときに順に打つもの（null はやめた）。 */
function fakeWindow(serve: FakeServe, answers: (string | null)[] = []) {
  const memory = new PasswordMemory();
  const asked: string[] = [];
  const keeper = passwordKeeper(memory, place, {
    owner: async () => passwordOwner("@local", serve.config),
    send: (p) => serve.remember(p),
  });
  return {
    memory,
    /** 利用者に聞いた理由 */
    asked,
    remembered: () => memory.find(place)?.password,
    /** 前に、今の行き先で打って通ったことにする */
    remember: (password: string) =>
      memory.remember(passwordOwner("@local", serve.config), password),
    request: () =>
      withPassword(
        (p) => serve.query(p),
        async (reason) => {
          asked.push(reason);
          return answers.shift() ?? null;
        },
        keeper,
      ),
    reconnect: () => handBackAll(memory, "@local", (p) => serve.remember(p)),
  };
}

describe("覚える", () => {
  it("打って通ったパスワードを、行き先と一緒に覚える。通らなかったものは覚えない", async () => {
    const serve = new FakeServe();
    const w = fakeWindow(serve, ["wrong", "right"]);
    expect(await w.request()).toBe("rows");
    expect(w.asked).toStrictEqual(["missing", "rejected"]);
    expect(w.memory.find(place)).toStrictEqual({
      owner: passwordOwner("@local", serve.config),
      password: "right",
    });
  });

  it.each([
    ["DB が文を断ったら、ログインは通ったので覚える", "query", "right"],
    ["つながらなかったら覚えない", "connect", undefined],
    ["取り消したら覚えない", "cancelled", undefined],
  ])("打ったパスワードを送って、%s", async (_, refusal, kept) => {
    const serve = new FakeServe();
    serve.refusal = refusal;
    const w = fakeWindow(serve, ["right"]);
    await expect(w.request()).rejects.toThrow("refused");
    expect(w.remembered()).toBe(kept);
  });
});

describe("覚えたもので、聞かずに続ける", () => {
  it("つなぎ直したら渡し直すので、kisui serve がまた使える", async () => {
    const serve = new FakeServe();
    const w = fakeWindow(serve);
    w.remember("right");
    await w.reconnect();
    expect(serve.kept).toBe("right");
    expect(await w.request()).toBe("rows");
    expect(w.asked).toStrictEqual([]);
  });

  it.each([
    ["どこにも無くて断られた", undefined],
    ["キーチェーンのものが断られた", "stale"],
  ])("%sら、渡し直して、パスワードを付けずに送り直す", async (_, keychain) => {
    const serve = new FakeServe();
    serve.keychain = keychain;
    const w = fakeWindow(serve);
    w.remember("right");
    expect(await w.request()).toBe("rows");
    expect(w.asked).toStrictEqual([]);
    expect(serve.remembers.length).toBe(1);
    expect(serve.queries).toStrictEqual([undefined, undefined]);
  });

  it("渡し直しても missing のままなら、2 度目は渡し直さずに聞く", async () => {
    const serve = new FakeServe();
    // 覚えたと答えたあと、要求が届く前に忘れる
    const remember = serve.remember.bind(serve);
    serve.remember = async (p) => {
      const r = await remember(p);
      serve.kept = undefined;
      return r;
    };
    const w = fakeWindow(serve, ["right"]);
    w.remember("right");
    expect(await w.request()).toBe("rows");
    expect(serve.remembers.length).toBe(1);
    expect(serve.queries).toStrictEqual([undefined, undefined, "right"]);
    expect(w.asked).toStrictEqual(["missing"]);
  });
});

describe("使えなくなったものを捨てる", () => {
  it("渡し直したものを DB が断ったら、捨てて聞く", async () => {
    const serve = new FakeServe("changed");
    const w = fakeWindow(serve, ["changed"]);
    w.remember("old");
    expect(await w.request()).toBe("rows");
    expect(w.asked).toStrictEqual(["rejected"]);
    expect(serve.queries).toStrictEqual([undefined, undefined, "changed"]);
    expect(w.remembered()).toBe("changed");
  });

  it("kisui serve が持っていたものを DB が断ったら、渡し直さずに捨てて聞く。聞く Dialog をやめたら、残らない", async () => {
    const serve = new FakeServe("changed");
    serve.kept = "old"; // つなぎ直したときに渡してある
    const w = fakeWindow(serve, [null]);
    w.remember("old");
    await expect(w.request()).rejects.toThrow();
    expect(serve.remembers).toStrictEqual([]);
    expect(w.asked).toStrictEqual(["rejected"]);
    expect(w.remembered()).toBeUndefined();
  });

  it.each([
    { host: "other.example.com" },
    { port: 6543 },
    { user: "admin" },
    { kind: "mysql" },
  ] as const)(
    "設定の行き先が %j に変わったら、前の行き先のパスワードを送らず、捨てて聞く",
    async (change) => {
      const serve = new FakeServe();
      const w = fakeWindow(serve);
      w.remember("right");
      serve.config = dbConnection(change); // 同じ名前の接続が、別の行き先を指すようになった
      await expect(w.request()).rejects.toThrow();
      expect(w.asked).toStrictEqual(["missing"]); // 聞いた（答えなかった）
      expect(serve.kept).toBeUndefined(); // 渡し直しても、kisui serve は覚えない
      expect(serve.queries).toStrictEqual([undefined]); // 前の行き先のパスワードでは、ログインを試していない
      expect(w.remembered()).toBeUndefined();
    },
  );

  it("別のマシン・別の変種に覚えたものは、使わない", async () => {
    const serve = new FakeServe();
    const w = fakeWindow(serve);
    w.memory.remember(passwordOwner("ssh-host", serve.config), "right");
    w.memory.remember(
      passwordOwner("@local", dbConnection({ variant: "prod" })),
      "right",
    );
    await expect(w.request()).rejects.toThrow();
    expect(serve.remembers).toStrictEqual([]);
    expect(w.asked).toStrictEqual(["missing"]);
  });
});

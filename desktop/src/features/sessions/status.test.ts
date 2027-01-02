import { describe, expect, it } from "vitest";

import type { HelloResult } from "../../infrastructure/rpc/protocol.ts";
import {
  canConnect,
  describeClient,
  handoverFailure,
  stateLabel,
  statusLine,
} from "./status.ts";
import { setLang } from "../../i18n/index.ts";

// 日本語の文で確かめる（画面の言葉の既定は英語）
setLang("ja");

const hello = { shj: { version: "0.7.0" } } as HelloResult;

describe("statusLine", () => {
  it("つながっていれば行を出さず、版はツールチップに出す", () => {
    expect(statusLine({ kind: "connected", hello })).toStrictEqual({
      text: "",
      title: "つながっています（kisui 0.7.0）",
    });
  });

  it("つなぎ直している最中は何回目かを出す（モックの「再接続中（2 回目）」）", () => {
    expect(
      statusLine({ kind: "reconnecting", attempt: 2, max: 5, reason: "EOF" }),
    ).toStrictEqual({ text: "再接続中（2 回目）", title: "EOF" });
  });

  it("待ち時間中は残りの秒数（読み上げる text とは分ける）と、今すぐつなぐボタン", () => {
    expect(
      statusLine(
        {
          kind: "reconnecting",
          attempt: 3,
          max: 5,
          retryAt: 10_500,
          reason: "EOF",
        },
        8_000,
      ),
    ).toStrictEqual({
      text: "再接続中（3 回目）",
      title: "EOF",
      retry: "now",
      countdown: "3 秒後",
    });
    expect(
      statusLine({ kind: "connecting", attempt: 2, max: 5, retryAt: 0 }, 0)
        .retry,
    ).toBe("now");
  });

  it("使い切った・引き継がれたあとは、つなぎ直すボタン", () => {
    expect(statusLine({ kind: "failed", message: "boom" })).toStrictEqual({
      text: "つながりません",
      title: "boom",
      retry: "again",
    });
    expect(statusLine({ kind: "superseded" }).retry).toBe("again");
  });

  it("初めての試みは回数を出さない", () => {
    expect(statusLine({ kind: "connecting", attempt: 1, max: 5 }).text).toBe(
      "つないでいます…",
    );
    expect(statusLine({ kind: "connecting", attempt: 2, max: 5 }).text).toBe(
      "つないでいます…（2 回目）",
    );
  });
});

describe("stateLabel と canConnect", () => {
  it("まだつないでいなければ空で、押せる", () => {
    expect(stateLabel(undefined)).toBe("");
    expect(canConnect(undefined)).toBe(true);
  });

  it("つながっている・つないでいる最中は押せない", () => {
    expect(stateLabel({ kind: "connected", hello })).toBe("接続中");
    expect(canConnect({ kind: "connected", hello })).toBe(false);
    expect(
      canConnect({ kind: "reconnecting", attempt: 1, max: 5, reason: "" }),
    ).toBe(false);
  });

  it("使い切った・引き継がれたあとは押せる（つなぎ直す）", () => {
    expect(canConnect({ kind: "failed", message: "" })).toBe(true);
    expect(canConnect({ kind: "superseded" })).toBe(true);
  });
});

describe("describeClient", () => {
  it("名前と版をつなげ、時刻が読めなければ省く", () => {
    expect(
      describeClient({
        client: {
          name: "kisui-terminal",
          version: "0.7.0",
          kind: "native",
        },
        connectedAt: "nope",
      }),
    ).toBe("kisui-terminal 0.7.0");
  });
});

describe("新しい版への切り替え（#8）", () => {
  it("切り替えている間は「新しい版に切り替えています」を出す", () => {
    expect(
      statusLine({ kind: "connecting", attempt: 1, max: 5, switching: true }),
    ).toStrictEqual({ text: "新しい版に切り替えています…", title: "" });
    expect(
      statusLine(
        {
          kind: "reconnecting",
          attempt: 2,
          max: 5,
          retryAt: 10_500,
          reason: "EOF",
          switching: true,
        },
        8_000,
      ),
    ).toStrictEqual({
      text: "新しい版に切り替えています…",
      title: "EOF",
      retry: "now",
      countdown: "3 秒後",
    });
    expect(
      stateLabel({ kind: "connecting", attempt: 1, max: 5, switching: true }),
    ).toBe("新しい版に切り替えています");
  });

  it("切り替えが断られたら、古い版のまま使っていることと理由を知らせる", () => {
    const st = {
      kind: "connected",
      hello,
      handoverError: "rpc error -32603: exec format error",
    } as const;
    expect(handoverFailure("dev", st)).toStrictEqual({
      title: "dev の kisui を新しい版に切り替えられませんでした",
      text: "古い版の kisui（0.7.0）のまま使い続けます。ペインのシェルと画面はそのままです。",
      error: "rpc error -32603: exec format error",
    });
    expect(statusLine(st).title).toBe(
      "つながっています（古い版の kisui 0.7.0 のまま）",
    );
    expect(
      handoverFailure("dev", { kind: "connected", hello }),
    ).toBeUndefined();
  });
});

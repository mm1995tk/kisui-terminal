// 接続の状態を言葉にする。左の一覧の見出しの下の 1 行（statusLine）と、新しい版への切り替えの失敗（handoverFailure）と、
// リモートを足す Dialog に出す状態（stateLabel）と、引き継いだ GUI の説明（describeClient）。
// 画面の仕組み（Solid）には依存しない。

import { T } from "../../i18n/index.ts";
import type { SessionState } from "./session.ts";
import type { HelloResult } from "../../infrastructure/rpc/protocol.ts";

/** 見出しのそばのボタン。now は待ち時間を飛ばして今すぐ、again は使い切った・引き継がれたあとにつなぎ直す。 */
export type RetryKind = "now" | "again";

/** 見出しの下に出すもの。text が "" なら行を出さない。 */
export interface MachineStatus {
  text: string;
  /** ツールチップ（長い説明） */
  title: string;
  retry?: RetryKind;
  /** 待ち時間の残り（「3 秒後」）。毎秒変わるので、読み上げる text とは分けて出す */
  countdown?: string;
}

const secondsLeft = (at: number, now: number) =>
  Math.max(0, Math.ceil((at - now) / 1000));

/** 左の一覧の見出しの下の短い 1 行（モックの「再接続中（2 回目）」）。つながっていれば ""。 */
export function statusLine(
  s: SessionState | undefined,
  now: number = Date.now(),
): MachineStatus {
  if (!s) return { text: "", title: "" };
  switch (s.kind) {
    case "connecting": {
      if (s.switching) return switchingLine(s, now);
      const n = s.attempt > 1 ? T("status.attempt", { n: s.attempt }) : "";
      if (s.retryAt !== undefined) {
        return {
          text: T("status.connectFailed", { attempt: n }),
          title: s.reason ?? "",
          retry: "now",
          countdown: T("status.retryNow", { n: secondsLeft(s.retryAt, now) }),
        };
      }
      return {
        text: T("status.connecting", { attempt: n }),
        title: s.reason ?? "",
      };
    }
    case "connected":
      return {
        text: "",
        title: s.handoverError
          ? T("status.connected.old", { version: s.hello.shj.version })
          : T("status.connected", { version: s.hello.shj.version }),
      };
    case "reconnecting": {
      if (s.switching) return switchingLine(s, now);
      const text = T("status.reconnecting", {
        attempt: T("status.attempt", { n: s.attempt }),
      });
      if (s.retryAt !== undefined) {
        return {
          text,
          title: s.reason,
          retry: "now",
          countdown: T("status.in", { n: secondsLeft(s.retryAt, now) }),
        };
      }
      return { text, title: s.reason };
    }
    case "needs-install":
      return { text: T("status.noKisui"), title: "" };
    case "installing":
      return { text: T("status.installing"), title: "" };
    case "failed":
      return {
        text: T("status.cannotConnect"),
        title: s.message,
        retry: "again",
      };
    case "superseded": {
      const who = s.by ? describeClient(s.by) : "";
      return {
        text: T("status.superseded"),
        title: who ? T("status.superseded.by", { who }) : "",
        retry: "again",
      };
    }
    case "closed":
      return { text: "", title: "" };
  }
}

/** 新しい版の kisui serve に切り替えている間の言葉（#8） */
export const switching = (): string => T("status.switching");

/** 切り替えている間の 1 行。つなぎ直しに手間取っていれば、理由をツールチップに、待ち時間とボタンを出す。 */
function switchingLine(
  s: Extract<SessionState, { kind: "connecting" | "reconnecting" }>,
  now: number,
): MachineStatus {
  const line = { text: `${switching()}…`, title: s.reason ?? "" };
  if (s.retryAt === undefined) return line;
  return {
    ...line,
    retry: "now",
    countdown: T("status.in", { n: secondsLeft(s.retryAt, now) }),
  };
}

/** リモートを足す Dialog で、つないでいる最中に出す短い状態。まだつないでいなければ ""。 */
export function stateLabel(s: SessionState | undefined): string {
  switch (s?.kind) {
    case undefined:
    case "closed":
      return "";
    case "connected":
      return T("status.label.connected");
    case "connecting":
      return s.switching ? switching() : T("status.label.connecting");
    case "reconnecting":
      return s.switching ? switching() : T("status.label.reconnecting");
    case "needs-install":
      return T("status.noKisui");
    case "installing":
      return T("status.label.installing");
    case "failed":
      return T("status.cannotConnect");
    case "superseded":
      return T("status.superseded");
  }
}

/** もう一度つなぐ意味がある（Dialog の「つなぐ」を押せる）状態か。 */
export function canConnect(s: SessionState | undefined): boolean {
  return (
    s === undefined ||
    s.kind === "closed" ||
    s.kind === "failed" ||
    s.kind === "superseded"
  );
}

/** 引き継いだ GUI を短く言う（「名前 版、HH:MM から」）。読めないところは省き、何も無ければ ""。 */
export function describeClient(
  by: NonNullable<Extract<SessionState, { kind: "superseded" }>["by"]>,
): string {
  const name = [by.client?.name, by.client?.version]
    .filter((x) => typeof x === "string" && x !== "")
    .join(" ");
  const at = new Date(by.connectedAt);
  const time = Number.isNaN(at.getTime())
    ? ""
    : T("client.since", {
        time: at.toLocaleTimeString([], { hour: "2-digit", minute: "2-digit" }),
      });
  return [name, time].filter((x) => x !== "").join(T("client.join"));
}

/**
 * 新しい版への切り替え（server.handover）が断られ、古い版の kisui serve のまま使っているときの知らせの中身。
 * そうでなければ undefined。label はマシンの名前。
 */
export function handoverFailure(
  label: string,
  s: SessionState | undefined,
): { title: string; text: string; error: string } | undefined {
  if (s?.kind !== "connected" || s.handoverError === undefined) return;
  return {
    title: T("status.handover.title", { machine: label }),
    text: T("status.handover.text", { version: s.hello.shj.version }),
    error: s.handoverError,
  };
}

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;
  const { setLang } = await import("../../i18n/index.ts");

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
}

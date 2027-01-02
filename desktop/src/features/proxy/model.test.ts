import { describe, expect, it } from "vitest";

import type {
  ProxyFlow,
  ProxyFlowDetail,
} from "../../infrastructure/rpc/protocol.ts";
import {
  applyFlow,
  browserScope,
  draftFrom,
  flowProgress,
  flowUrl,
  formatDuration,
  formatSize,
  oldestHeld,
  paneScope,
  parseHeaders,
  scopeKey,
  statusKind,
  statusText,
  stepSelection,
} from "./model.ts";

const flow = (id: number, over: Partial<ProxyFlow> = {}): ProxyFlow => ({
  id,
  time: 0,
  method: "GET",
  scheme: "https",
  host: "example.com",
  path: `/${id}`,
  status: 200,
  state: "done",
  reqSize: 0,
  respSize: 10,
  durationMs: 5,
  ...over,
});

describe("プロキシの通信の一覧", () => {
  it("届いた通信を、id の順に足す・同じ id は置き換える", () => {
    let list = applyFlow([], flow(1, { state: "pending", status: 0 }));
    list = applyFlow(list, flow(3));
    list = applyFlow(list, flow(2));
    expect(list.map((f) => f.id)).toStrictEqual([1, 2, 3]);
    list = applyFlow(list, flow(1, { status: 404 }));
    expect(list.map((f) => [f.id, f.status])).toStrictEqual([
      [1, 404],
      [2, 200],
      [3, 200],
    ]);
  });

  it("上限を超えたら、古いものから捨てる", () => {
    let list: ProxyFlow[] = [];
    for (let i = 1; i <= 5; i++) list = applyFlow(list, flow(i), 3);
    expect(list.map((f) => f.id)).toStrictEqual([3, 4, 5]);
  });

  it("選ぶ通信を動かす（端では止まる。選んでいなければ、次はいちばん新しいもの）", () => {
    const list = [flow(4), flow(5), flow(7)];
    expect(stepSelection(list, undefined, "next")).toBe(7);
    expect(stepSelection(list, undefined, "prev")).toBe(4);
    expect(stepSelection(list, 5, "next")).toBe(7);
    expect(stepSelection(list, 7, "next")).toBe(7);
    expect(stepSelection(list, 5, "prev")).toBe(4);
    expect(stepSelection(list, 4, "prev")).toBe(4);
    expect(stepSelection(list, 5, "first")).toBe(4);
    expect(stepSelection(list, 5, "last")).toBe(7);
    // 選んでいた通信が捨てられていたら、選んでいないのと同じ
    expect(stepSelection(list, 1, "next")).toBe(7);
    expect(stepSelection([], 1, "next")).toBeUndefined();
  });

  it("1 行に出す字", () => {
    expect(flowUrl(flow(1, { path: "/a?b=1" }))).toBe(
      "https://example.com/a?b=1",
    );
    expect(formatSize(999)).toBe("999 B");
    expect(formatSize(1536)).toBe("1.5 kB");
    expect(formatSize(2_000_000)).toBe("2.0 MB");
    expect(formatDuration(42)).toBe("42 ms");
    expect(formatDuration(1234)).toBe("1.2 s");
    expect(statusText(flow(1))).toBe("200");
    expect(statusText(flow(1, { status: 0, state: "pending" }))).toBe("…");
    expect(statusText(flow(1, { status: 0, state: "failed" }))).toBe("!");
    expect(statusKind(flow(1, { status: 302 }))).toBe("ok");
    expect(statusKind(flow(1, { status: 404 }))).toBe("warn");
    expect(statusKind(flow(1, { status: 502 }))).toBe("error");
    expect(statusKind(flow(1, { status: 200, state: "failed" }))).toBe("error");
    expect(statusKind(flow(1, { status: 0, state: "pending" }))).toBe(
      "pending",
    );
  });

  it("止めている要求（#411）は、状態の欄に || と出て、進み具合はいちばん手前", () => {
    const held = flow(1, { status: 0, state: "held" });
    expect(statusText(held)).toBe("||");
    expect(statusKind(held)).toBe("held");
    const pending = flow(1, { status: 0, state: "pending" });
    expect(flowProgress(held) < flowProgress(pending)).toBeTruthy();
    expect(
      flowProgress(pending) < flowProgress(flow(1, { state: "pending" })),
    ).toBeTruthy();
    expect(
      flowProgress(flow(1, { state: "pending" })) < flowProgress(flow(1)),
    ).toBeTruthy();
    expect(flowProgress(flow(1, { status: 0, state: "failed" }))).toBe(
      flowProgress(flow(1)),
    );
  });

  it("oldestHeld：止めている要求のうち、いちばん古いもの（除くものは数えない）", () => {
    const list = [
      flow(1),
      flow(2, { status: 0, state: "held" }),
      flow(3, { status: 0, state: "held" }),
    ];
    expect(oldestHeld(list)).toBe(2);
    expect(oldestHeld(list, 2)).toBe(3);
    expect(oldestHeld(list.slice(0, 2), 2)).toBeUndefined();
    expect(oldestHeld([])).toBeUndefined();
  });

  it("scope の名前は、kisui serve との取り決めの形", () => {
    expect(paneScope("t3")).toBe("pane:t3");
    expect(browserScope("tabc")).toBe("browser:tabc");
    expect(scopeKey("@local", "pane:t1")).not.toBe(scopeKey("host", "pane:t1"));
  });
});

describe("書き換えて送り直す（#410）", () => {
  const detail = (over: Partial<ProxyFlowDetail> = {}): ProxyFlowDetail => ({
    ...flow(3, {
      method: "POST",
      host: "api.example.com:8443",
      path: "/v1?x=1",
    }),
    protocol: "HTTP/1.1",
    reqHeaders: [
      ["Accept", "*/*"],
      ["Content-Length", "7"],
      ["Content-Type", "application/json"],
      ["Host", "api.example.com:8443"],
    ],
    respHeaders: [],
    reqBody: { size: 7, text: '{"a":1}' },
    respBody: { size: 0 },
    ...over,
  });

  it("draftFrom：URL とヘッダーと字の本文を下書きにする。URL と同じ Host と Content-Length は出さない", () => {
    expect(draftFrom(detail())).toStrictEqual({
      from: 3,
      method: "POST",
      url: "https://api.example.com:8443/v1?x=1",
      headers: "Accept: */*\nContent-Type: application/json",
      body: { text: '{"a":1}', size: 7 },
    });
  });

  it("draftFrom：止めている要求の、読んでいない本文は、元のまま送る（#411）", () => {
    expect(
      draftFrom(
        detail({ state: "held", reqBodyUnread: true, reqBody: { size: 0 } }),
      ).body,
    ).toStrictEqual({ text: undefined, note: "unread", size: 0 });
    // 読んである本文は、ふつうに書き換えられる
    expect(draftFrom(detail({ state: "held" })).body.text).toBe('{"a":1}');
  });

  it("draftFrom：Host と違う所につないだ通信は、つないだ先を持つ（curl --connect-to）", () => {
    expect(draftFrom(detail({ connectTo: "127.0.0.1:8443" })).connectTo).toBe(
      "127.0.0.1:8443",
    );
    expect(draftFrom(detail()).connectTo).toBeUndefined();
  });

  it("draftFrom：URL と違う Host は残す", () => {
    const d = draftFrom(detail({ reqHeaders: [["Host", "other.example"]] }));
    expect(d.headers).toBe("Host: other.example");
  });

  it("draftFrom：字でない・圧縮した本文は元のまま送り、切れた本文は書いたものを送る", () => {
    expect(
      draftFrom(detail({ reqBody: { size: 9, binary: true } })).body,
    ).toStrictEqual({ text: undefined, note: "binary", size: 9 });
    expect(
      draftFrom(
        detail({
          reqHeaders: [["Content-Encoding", "gzip"]],
          reqBody: { size: 30, text: "decoded" },
        }),
      ).body,
    ).toStrictEqual({ text: undefined, note: "encoded", size: 30 });
    expect(
      draftFrom(
        detail({ reqBody: { size: 300000, text: "abc", truncated: true } }),
      ).body,
    ).toStrictEqual({ text: "", note: "cut", size: 300000 });
    expect(draftFrom(detail({ reqBody: { size: 0 } })).body).toStrictEqual({
      text: "",
      size: 0,
    });
  });

  it("parseHeaders：1 行に 1 つ。空の行は飛ばし、値の中の : は残す", () => {
    expect(
      parseHeaders("Accept: */*\n\n  X-Url :  http://a:1/  \r\nEmpty:"),
    ).toStrictEqual({
      headers: [
        ["Accept", "*/*"],
        ["X-Url", "http://a:1/"],
        ["Empty", ""],
      ],
    });
  });

  it("parseHeaders：名前の無い・空白を含む行は、その行の番号", () => {
    expect(parseHeaders("Accept: */*\nno colon")).toStrictEqual({ badLine: 2 });
    expect(parseHeaders(": v")).toStrictEqual({ badLine: 1 });
    expect(parseHeaders("Bad Name: v")).toStrictEqual({ badLine: 1 });
  });
});

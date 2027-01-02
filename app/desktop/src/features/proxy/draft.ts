// プロキシのパネルで、記録した通信の要求を書き換えて送り直すとき（#410）の下書き。DOM も Tauri も Solid も使わない。
import type { ProxyFlowDetail } from "../../infrastructure/rpc/protocol.ts";
import { flowUrl } from "./model.ts";

/**
 * 書き換える要求の本文。text が字の本文（書き換えて送る）。text が undefined なら、元の本文をそのまま送る（kisui serve が
 * 覚えたもの）。note は、字で書き換えられない理由：binary（字でない）・encoded（要求が圧縮してある）は元の本文をそのまま送る、
 * cut（記録の上限で切れている）は、そのままでは送れないので、書いた本文（空で始まる）を送る。
 * unread は、止めている要求（#411）の本文を kisui serve が読んでいない（大きさが分からない・大きい）。元の本文をそのまま送る。
 */
export interface ProxyDraftBody {
  text: string | undefined;
  note?: "binary" | "encoded" | "cut" | "unread";
  /** 元の本文の大きさ */
  size: number;
}

/** 書き換えている要求。headers は 1 行に 1 つ（`名前: 値`）。 */
export interface ProxyDraft {
  /** 元の通信の id */
  from: number;
  method: string;
  url: string;
  headers: string;
  body: ProxyDraftBody;
  /**
   * URL のホストと違う所につなぐときの、つなぐ先（host:port）。元の通信が Host と違う所につないでいた（curl --connect-to など）
   * ときだけ持つ（空にすると URL のホストにつなぐ）。無ければ undefined
   */
  connectTo?: string;
}

/** 書き換える欄に出さないヘッダー（本文から決まる・URL から決まる）。 */
const DERIVED_HEADERS = new Set(["content-length", "transfer-encoding"]);

/**
 * 記録した通信の中身 d から、書き換える要求の下書きを作る。Host は、URL のホストと同じなら出さない（URL から決まる。違うのは、
 * プロキシに絶対 URL で送った要求の Host が、URL と違うとき）。Host と違う所につないだ通信は、つないだ先を connectTo に持つ。
 * Content-Length・Transfer-Encoding は出さない（本文から決まる）。
 */
export function draftFrom(d: ProxyFlowDetail): ProxyDraft {
  const headers = d.reqHeaders.filter(([name, value]) => {
    const n = name.toLowerCase();
    if (DERIVED_HEADERS.has(n)) return false;
    return !(n === "host" && value === d.host);
  });
  const enc = d.reqHeaders.find(
    ([n]) => n.toLowerCase() === "content-encoding",
  );
  const encoded =
    enc !== undefined &&
    enc[1].trim() !== "" &&
    enc[1].trim().toLowerCase() !== "identity";
  const b = d.reqBody;
  let body: ProxyDraftBody;
  if (d.state === "held" && d.reqBodyUnread)
    body = { text: undefined, note: "unread", size: 0 };
  else if (b.truncated) body = { text: "", note: "cut", size: b.size };
  else if (b.size === 0) body = { text: "", size: 0 };
  else if (encoded) body = { text: undefined, note: "encoded", size: b.size };
  else if (b.text === undefined)
    body = { text: undefined, note: "binary", size: b.size };
  else body = { text: b.text, size: b.size };
  return {
    from: d.id,
    method: d.method,
    url: flowUrl(d),
    headers: headers.map(([n, v]) => `${n}: ${v}`).join("\n"),
    body,
    ...(d.connectTo ? { connectTo: d.connectTo } : {}),
  };
}

/**
 * 欄に書いたヘッダー text を、名前と値の並びにする。空の行は飛ばす。`名前: 値` の形でない行があれば、その行の番号（1 から）。
 */
export function parseHeaders(
  text: string,
): { headers: [string, string][] } | { badLine: number } {
  const headers: [string, string][] = [];
  const lines = text.split(/\r?\n/);
  for (let i = 0; i < lines.length; i++) {
    const line = lines[i]!;
    if (line.trim() === "") continue;
    const at = line.indexOf(":");
    const name = at < 0 ? "" : line.slice(0, at).trim();
    if (name === "" || /\s/.test(name)) return { badLine: i + 1 };
    headers.push([name, line.slice(at + 1).trim()]);
  }
  return { headers };
}

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;

  describe("書き換えて送り直す（#410）", () => {
    const detail = (over: Partial<ProxyFlowDetail> = {}): ProxyFlowDetail => ({
      id: 3,
      time: 0,
      method: "POST",
      scheme: "https",
      host: "api.example.com:8443",
      path: "/v1?x=1",
      status: 200,
      state: "done",
      reqSize: 7,
      respSize: 0,
      durationMs: 5,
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
      expect(parseHeaders("Accept: */*\nno colon")).toStrictEqual({
        badLine: 2,
      });
      expect(parseHeaders(": v")).toStrictEqual({ badLine: 1 });
      expect(parseHeaders("Bad Name: v")).toStrictEqual({ badLine: 1 });
    });
  });
}

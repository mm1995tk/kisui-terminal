// プロキシのパネル（#409）の、通信の一覧の決まり（書き換えて送り直すときは draft.ts）。DOM も Tauri も Solid も使わない。
//
// Pane（ターミナルか、内蔵ブラウザのページ）の HTTP・HTTPS の通信を、そのマシンの kisui serve のプロキシに通して記録する。
// 通す単位（scope）は kisui serve との取り決め（infrastructure/rpc/protocol.ts の proxy.*）：ターミナルは
// "pane:<ターミナルの id>"、ブラウザのページは Window が決める "browser:<タブの id>"。
import type { ProxyFlow, TermId } from "../../infrastructure/rpc/protocol.ts";

/** 画面が持つ通信の数の上限（kisui serve が覚える数と同じ）。超えたら古いものから捨てる。 */
const MAX_FLOWS = 1000;

/** ターミナル term の scope。kisui serve が決める形と同じ。 */
export const paneScope = (term: TermId): string => `pane:${term}`;

/** ブラウザのタブ tab の scope。 */
export const browserScope = (tab: string): string => `browser:${tab}`;

/** マシン target の scope を指すキー（scope はマシンごとに別）。 */
export const scopeKey = (target: string, scope: string): string =>
  JSON.stringify([target, scope]);

/**
 * 一覧 flows（id の順）に、届いた通信 f を入れる。同じ id があれば置き換え、無ければ id の順の場所に足す。
 * max を超えたら古いものから捨てる。
 */
export function applyFlow(
  flows: readonly ProxyFlow[],
  f: ProxyFlow,
  max: number = MAX_FLOWS,
): ProxyFlow[] {
  // ほとんどは末尾（いちばん新しい通信）に当たるので、後ろから探す
  let i = flows.length - 1;
  while (i >= 0 && flows[i]!.id > f.id) i--;
  const next =
    i >= 0 && flows[i]!.id === f.id
      ? [...flows.slice(0, i), f, ...flows.slice(i + 1)]
      : [...flows.slice(0, i + 1), f, ...flows.slice(i + 1)];
  return next.length > max ? next.slice(next.length - max) : next;
}

/** 通信の URL（一覧の 1 行に出す）。 */
export const flowUrl = (f: Pick<ProxyFlow, "scheme" | "host" | "path">) =>
  `${f.scheme}://${f.host}${f.path}`;

/** 本文の大きさの短い書き方（512 B、1.5 kB、2.0 MB）。 */
export function formatSize(n: number): string {
  if (n < 1000) return `${n} B`;
  if (n < 1000 * 1000) return `${(n / 1000).toFixed(1)} kB`;
  return `${(n / 1000 / 1000).toFixed(1)} MB`;
}

/** かかった時間の短い書き方（42 ms、1.2 s）。 */
export function formatDuration(ms: number): string {
  return ms < 1000 ? `${ms} ms` : `${(ms / 1000).toFixed(1)} s`;
}

/** 始まった時刻（時:分:秒）。 */
export function formatTime(ms: number): string {
  const d = new Date(ms);
  const p = (n: number) => String(n).padStart(2, "0");
  return `${p(d.getHours())}:${p(d.getMinutes())}:${p(d.getSeconds())}`;
}

/** 一覧のステータスの欄に出す字。応答がまだなら "…"、応答の無い失敗は "!"、止めている要求（#411）は "||"。 */
export function statusText(f: Pick<ProxyFlow, "status" | "state">): string {
  if (f.state === "held") return "||";
  if (f.status > 0) return String(f.status);
  return f.state === "failed" ? "!" : "…";
}

/** ステータスの色分け（ok：2xx・3xx、warn：4xx、error：5xx と失敗、pending：まだ、held：止めている）。 */
export function statusKind(
  f: Pick<ProxyFlow, "status" | "state">,
): "ok" | "warn" | "error" | "pending" | "held" {
  if (f.state === "held") return "held";
  if (f.state === "failed" || f.status >= 500) return "error";
  if (f.status >= 400) return "warn";
  if (f.status > 0) return "ok";
  return "pending";
}

/**
 * 選んでいる通信（id。無ければ undefined）から、step（next・prev・first・last）で移った先の id。
 * 何も選んでいなければ、next・last はいちばん新しいもの、prev・first はいちばん古いものを選ぶ。通信が無ければ undefined。
 */
export function stepSelection(
  flows: readonly ProxyFlow[],
  selected: number | undefined,
  step: "next" | "prev" | "first" | "last",
): number | undefined {
  if (flows.length === 0) return undefined;
  const last = flows.length - 1;
  const at = flows.findIndex((f) => f.id === selected);
  let to: number;
  if (step === "first") to = 0;
  else if (step === "last") to = last;
  else if (at < 0) to = step === "next" ? last : 0;
  else to = Math.min(last, Math.max(0, at + (step === "next" ? 1 : -1)));
  return flows[to]!.id;
}

/**
 * 通信の進み具合（0：行き先に送る前に止めている、1：応答を待っている、2：応答のヘッダーが来た、3：終わった・失敗した）。
 * 同じ通信の 2 つの知らせのうち、どちらが新しいかを比べるのに使う（通信は進む方向にしか変わらない）。
 */
export function flowProgress(f: Pick<ProxyFlow, "status" | "state">): number {
  if (f.state === "held") return 0;
  if (f.state !== "pending") return 3;
  return f.status > 0 ? 2 : 1;
}

/**
 * 止めている要求（#411）のうち、いちばん古いものの id（except は数えない）。無ければ undefined。
 * 止めた順に 1 つずつ決めていけるよう、パネルが次に選ぶ通信。
 */
export function oldestHeld(
  flows: readonly ProxyFlow[],
  except?: number,
): number | undefined {
  return flows.find((f) => f.state === "held" && f.id !== except)?.id;
}

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;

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
      expect([999, 1536, 2_000_000].map(formatSize)).toStrictEqual([
        "999 B",
        "1.5 kB",
        "2.0 MB",
      ]);
      expect([42, 1234].map(formatDuration)).toStrictEqual(["42 ms", "1.2 s"]);
    });

    it.each<[Pick<ProxyFlow, "status" | "state">, string, string, number]>([
      // 止めている要求（#411）
      [{ status: 0, state: "held" }, "||", "held", 0],
      [{ status: 0, state: "pending" }, "…", "pending", 1],
      [{ status: 200, state: "pending" }, "200", "ok", 2],
      [{ status: 302, state: "done" }, "302", "ok", 3],
      [{ status: 404, state: "done" }, "404", "warn", 3],
      [{ status: 502, state: "done" }, "502", "error", 3],
      [{ status: 200, state: "failed" }, "200", "error", 3],
      [{ status: 0, state: "failed" }, "!", "error", 3],
    ])("状態の欄の字と色と、進み具合：%o", (f, text, kind, progress) => {
      expect([statusText(f), statusKind(f), flowProgress(f)]).toStrictEqual([
        text,
        kind,
        progress,
      ]);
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
      expect(scopeKey("@local", "pane:t1")).not.toBe(
        scopeKey("host", "pane:t1"),
      );
    });
  });
}

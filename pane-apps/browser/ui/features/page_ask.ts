// 内蔵ブラウザのページが出す問い（`alert()`・`confirm()`・`prompt()`）。native 側が、ページを止めて画面に知らせ、人の答えをページに返す
// （pane-apps/browser/native/src/browser_dialog.rs。決まりは docs/design/browser-and-proxy.md の「ページの問い」）。
// DOM も Tauri も使わない。
import { T } from "../i18n/index.ts";

/** ページの問い 1 つ。答えるまで、そのページのスクリプトは止まっている。 */
export interface PageAsk {
  /** native 側が付けた番号。答えるときに指す（使い回さない） */
  id: number;
  /** `alert` は知らせるだけ、`confirm` は OK か Cancel、`prompt` は字を入れる */
  kind: "alert" | "confirm" | "prompt";
  /** 問いを出したフレームのオリジン（ページに埋め込まれた、ほかのサイトのこともある）。分からなければ空 */
  origin: string;
  /** ページが書いた文。字のまま出す */
  message: string;
  /** `prompt()` の初めの値 */
  text: string;
  /** 同じページの 2 つ目からの問いか。そうなら、このページの問いを止めるボタンも出す */
  again: boolean;
}

/** 人の答え。 */
export interface PageAnswer {
  /** OK か。やめたなら false（`confirm()` は false、`prompt()` は null を返す） */
  ok: boolean;
  /** `prompt()` に入れた字（ok のときだけ使う） */
  text: string;
  /** このページの問いを、ページが替わるまで、もう出さないか */
  block: boolean;
}

/** native 側からの、問いが出た・無くなった（null）知らせ。 */
export interface PageAskEvent {
  tab: string;
  ask: PageAsk | null;
  /** 問いにキーを向けるか（ページがキーを持っていたので、native 側が画面に移した） */
  keys: boolean;
}

/** 届いた問いの、オリジンを original（ページの URL を元の URL に戻す関数）で直したもの。中継で開いたページを、元のオリジンで出す。 */
export function withOrigin(
  ask: PageAsk,
  original: (url: string) => string,
): PageAsk {
  try {
    return { ...ask, origin: new URL(original(ask.origin)).origin };
  } catch {
    // オリジンが分からない（空）
    return ask;
  }
}

/** 問いの上に出す、どこからの問いか。ページの文と見分けられるように、kisui-terminal が書く。 */
export function askedBy(ask: Pick<PageAsk, "kind" | "origin">): string {
  const from = ask.origin || T("pageAsk.unknown");
  return ask.kind === "alert"
    ? T("pageAsk.says", { from })
    : T("pageAsk.asks", { from });
}

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;

  describe("askedBy", () => {
    it("問いを出したオリジンを書く。知らせるだけの alert は、問いと書き分ける", () => {
      const origin = "https://example.com";
      const says = askedBy({ kind: "alert", origin });
      const asks = askedBy({ kind: "confirm", origin });
      expect(says).toMatch(/https:\/\/example\.com/);
      expect(asks).toMatch(/https:\/\/example\.com/);
      expect(says).not.toBe(asks);
      expect(askedBy({ kind: "prompt", origin })).toBe(asks);
    });

    it("オリジンが分からなくても、だれの問いかを空のままにしない", () => {
      const got = askedBy({ kind: "confirm", origin: "" });
      expect(got).toBe(
        askedBy({ kind: "confirm", origin: T("pageAsk.unknown") }),
      );
      expect(T("pageAsk.unknown")).not.toBe("");
    });
  });

  describe("withOrigin", () => {
    const ask: PageAsk = {
      id: 1,
      kind: "confirm",
      origin: "http://127.0.0.1:23456",
      message: "消しますか？",
      text: "",
      again: false,
    };

    it("中継の URL を、元のオリジンに直す", () => {
      const got = withOrigin(ask, () => "http://localhost:3000/");
      expect(got).toStrictEqual({ ...ask, origin: "http://localhost:3000" });
    });

    it("オリジンが分からない問いは、そのまま", () => {
      const unknown = { ...ask, origin: "" };
      expect(withOrigin(unknown, (url) => url)).toStrictEqual(unknown);
    });
  });
}

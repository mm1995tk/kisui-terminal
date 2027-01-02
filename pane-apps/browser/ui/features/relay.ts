// 内蔵ブラウザのタブで、リモート（ssh）のマシンの localhost 系の URL を開くときの、中継前と中継後の URL の対応（#203）。
// DOM も Tauri も使わない。
//
// タブは、中継前の元の URL（`http://localhost:3000/`）を覚え、入力欄にもそれを出す。ページ（子の webview）が実際に開くのは、
// native 側が `kisui relay` の中継を用意して返す手元の URL（`http://127.0.0.1:<ポート>/`。open_url.rs の browser_resolve_url）。
// ページが遷移して native 側から届く URL は中継後のものなので、同じ origin なら元の origin に戻してからタブに書く。
// タブの履歴（戻る・進む）には前に使った中継の origin も残るので、対応はタブごとに、これまで使ったものを全部覚える。

/** 中継の origin と、元の origin。 */
export interface Relayed {
  /** ページが実際に開く origin（`http://127.0.0.1:<ポート>`） */
  local: string;
  /** 元の URL の origin（`http://localhost:3000`） */
  original: string;
}

/** 元の URL と、native 側が返した実際に開く URL から、対応を作る。origin が同じ（中継しない）なら null。 */
export function relayedOf(original: string, opened: string): Relayed | null {
  try {
    const a = new URL(original);
    const b = new URL(opened);
    return a.origin === b.origin
      ? null
      : { local: b.origin, original: a.origin };
  } catch {
    return null;
  }
}

/**
 * タブの対応の一覧に r を足す。同じ中継の origin の対応があれば、新しいもので置き換える
 * （同じマシンとポートは同じ待ち受けを使い回すので、ふつうは同じ対応になる）。
 */
export function addRelayed(
  list: readonly Relayed[],
  r: Relayed,
): readonly Relayed[] {
  return [...list.filter((x) => x.local !== r.local), r];
}

/** ページから届いた URL を、元の origin の URL に戻す。どの対応の中継の origin でもなければ、そのまま返す。 */
export function unrelay(
  url: string,
  list: readonly Relayed[] | undefined,
): string {
  if (!list || list.length === 0) return url;
  try {
    const u = new URL(url);
    const r = list.find((x) => x.local === u.origin);
    if (!r) return url;
    const o = new URL(r.original);
    u.protocol = o.protocol;
    // host に port の無い値を入れても port は残るので、hostname と port を別に入れる（port の "" は既定のポート）
    u.hostname = o.hostname;
    u.port = o.port;
    return u.href;
  } catch {
    return url;
  }
}

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;

  const at3000 = {
    local: "http://127.0.0.1:23456",
    original: "http://localhost:3000",
  };

  describe("relayedOf", () => {
    it("中継した（origin が変わった）ときだけ対応を作る", () => {
      expect(
        relayedOf("http://localhost:3000/a", "http://127.0.0.1:23456/a"),
      ).toStrictEqual(at3000);
      const url = "https://example.com/";
      expect(relayedOf(url, url)).toBeNull();
      expect(relayedOf("not a url", "http://127.0.0.1:1/")).toBeNull();
    });
  });

  describe("unrelay", () => {
    /** 元の URL が既定のポート */
    const port80 = {
      local: "http://127.0.0.1:23999",
      original: "http://app.localhost",
    };
    it.each([
      [
        "中継の URL は、元の origin に戻す（パス・クエリ・# は残す）",
        "http://127.0.0.1:23456/x/y?q=1#f",
        "http://localhost:3000/x/y?q=1#f",
      ],
      [
        "元の URL が既定のポートなら、ポートを付けない",
        "http://127.0.0.1:23999/",
        "http://app.localhost/",
      ],
      [
        "ほかの origin は、そのまま",
        "http://127.0.0.1:23457/",
        "http://127.0.0.1:23457/",
      ],
    ])("%s", (_, url, want) => {
      // URL バーでほかの URL に替えたあと、前のページに戻ることもあるので、前の中継も覚えている
      expect(unrelay(url, [at3000, port80])).toBe(want);
    });

    it("対応の無いタブは、そのまま", () => {
      const url = `${at3000.local}/`;
      expect(unrelay(url, undefined)).toBe(url);
    });
  });

  describe("addRelayed", () => {
    it("同じ中継の origin は置き換え、ほかは残す", () => {
      const other = {
        local: "http://127.0.0.1:2",
        original: "http://localhost:4000",
      };
      const moved = { ...at3000, original: "http://127.0.0.1:3000" };
      expect(addRelayed(addRelayed([at3000], other), moved)).toStrictEqual([
        other,
        moved,
      ]);
    });
  });
}

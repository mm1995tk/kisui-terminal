// Tab に置いた App が、自分のことを kisui に知らせるときの形と、知らせを覚えておく所（docs/design/panes.md の「App が kisui に知らせること」）。
// kisui は、App の種類を見ずに、ここに届いたものだけで、Tab の名前を出し、閉じてよいかを聞く。
import { createSignal } from "solid-js";

/** 閉じると失うもの。 */
export interface Held {
  /** 失うものの呼び名。操作の名前（問いの見出し）に入れるので、どの言語の画面でも英語（例：unexecuted SQL） */
  name: string;
  /** 失うものを言う言葉。画面の言語で書き、kisui の文の中に入る（例：まだ実行していない SQL） */
  what: string;
}

/** App が kisui に知らせること。前の知らせは、同じ種類の次の知らせで置き換わる。 */
export type FromApp =
  /** Tab の名前。人が付けた名前があれば、そちらを先に出す */
  | { type: "title"; title: string }
  /** 今閉じると失うもの。無ければ空 */
  | { type: "holds"; holds: readonly Held[] };

/** App 1 つが知らせたこと */
interface AppState {
  title: string;
  holds: readonly Held[];
}

const EMPTY: AppState = { title: "", holds: [] };

/** createAppStates が返す持ち物。 */
export type AppStates = ReturnType<typeof createAppStates>;

/** App の知らせの置き場を作る。App は Tab の key（refKey）で見分ける。 */
export function createAppStates() {
  const [states, setStates] = createSignal<ReadonlyMap<string, AppState>>(
    new Map(),
  );
  const of = (key: string): AppState => states().get(key) ?? EMPTY;
  return {
    /** App key の知らせを受ける。前と同じなら、何も起こさない */
    tell(key: string, m: FromApp): void {
      setStates((all) => {
        const was = all.get(key) ?? EMPTY;
        const next = changed(was, m);
        return next ? new Map(all).set(key, next) : all;
      });
    },
    /** App key の名前（まだ知らせていなければ空）。signal として読める */
    titleOf: (key: string): string => of(key).title,
    /** App key を閉じると失うもの（無ければ undefined）。signal として読める */
    lossOf: (key: string): Held | undefined => of(key).holds[0],
    /** alive に無い App の知らせを忘れる */
    keep(alive: ReadonlySet<string>): void {
      setStates((all) =>
        [...all.keys()].every((k) => alive.has(k))
          ? all
          : new Map([...all].filter(([k]) => alive.has(k))),
      );
    },
  };
}

/** 知らせ m で変わった状態。変わらなければ undefined。 */
function changed(was: AppState, m: FromApp): AppState | undefined {
  switch (m.type) {
    case "title":
      return m.title === was.title ? undefined : { ...was, title: m.title };
    case "holds":
      return sameHolds(m.holds, was.holds)
        ? undefined
        : { ...was, holds: m.holds };
  }
}

const sameHolds = (a: readonly Held[], b: readonly Held[]): boolean =>
  a.length === b.length &&
  a.every((h, i) => h.name === b[i]!.name && h.what === b[i]!.what);

if (import.meta.vitest) {
  const { expect, test } = import.meta.vitest;

  const { createEffect, createRoot } = await import("solid-js");

  const SQL = { name: "unexecuted SQL", what: "まだ実行していない SQL" };

  test("知らせていない App は、名前も失うものも無い", () => {
    const s = createAppStates();
    expect(s.titleOf("a")).toBe("");
    expect(s.lossOf("a")).toBeUndefined();
  });

  test("App ごとに、最後の知らせを覚える", () => {
    const s = createAppStates();
    s.tell("a", { type: "title", title: "shop" });
    s.tell("a", { type: "holds", holds: [SQL] });
    s.tell("b", { type: "title", title: "main" });
    expect(s.titleOf("a")).toBe("shop");
    expect(s.lossOf("a")).toStrictEqual(SQL);
    expect(s.titleOf("b")).toBe("main");
    expect(s.lossOf("b")).toBeUndefined();
    s.tell("a", { type: "holds", holds: [] });
    expect(s.lossOf("a")).toBeUndefined();
    expect(s.titleOf("a")).toBe("shop");
  });

  test("無くなった App の知らせは忘れる", () => {
    const s = createAppStates();
    s.tell("a", { type: "holds", holds: [SQL] });
    s.tell("b", { type: "holds", holds: [SQL] });
    s.keep(new Set(["b"]));
    expect(s.lossOf("a")).toBeUndefined();
    expect(s.lossOf("b")).toStrictEqual(SQL);
  });

  test("同じ知らせがまた来ても、画面を描き直さない", () => {
    createRoot((dispose) => {
      const s = createAppStates();
      let runs = 0;
      createEffect(() => {
        s.lossOf("a");
        runs++;
      });
      queueMicrotask(() => {
        s.tell("a", { type: "holds", holds: [SQL] });
        s.tell("a", { type: "holds", holds: [{ ...SQL }] });
        s.keep(new Set(["a"]));
        expect(runs).toBe(2);
        dispose();
      });
    });
  });
}

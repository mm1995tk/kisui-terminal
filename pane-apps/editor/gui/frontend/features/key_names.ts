// キーの案内の文を、キー 1 つずつに分ける。DOM を使わない。

/** 書き方のそろっていない名前を、ほかの案内と同じ書き方にする。 */
const NAMES: Readonly<Record<string, string>> = {
  tab: "Tab",
  esc: "Esc",
  enter: "Enter",
  space: "Space",
};

/** ^D は Ctrl+D のこと。 */
const nameOf = (key: string): string =>
  NAMES[key] ?? key.replace(/^\^(?=.)/, "Ctrl+");

/** 押し方 1 つ。 */
export interface KeyWay {
  /** 続けて押すキー */
  keys: string[];
  /** 効く所（"y (file tree)" の file tree）。どこでも効くなら空 */
  where: string;
}

/**
 * 案内の中のキー text（"Ctrl+S / Space b s"・"j/k"）を、押し方ごとに分ける。"/" は、ほかの字に挟まれていれば区切り、そうでなければ
 * そのキー。
 */
export function keyWays(text: string): KeyWay[] {
  return text
    .split(" / ")
    .flatMap((way) => {
      const [, keys = "", where = ""] = /^(.*?)(?: \((.+)\))?$/.exec(way)!;
      const ways: string[][] = [[]];
      for (const word of keys.split(" ")) {
        if (!word) continue;
        const [first, ...others] = word.split(/(?<=[^+])\/(?=.)/);
        ways.at(-1)!.push(nameOf(first!));
        for (const other of others) ways.push([nameOf(other)]);
      }
      return ways.map((keys) => ({ keys, where }));
    })
    .filter((way) => way.keys.length > 0);
}

if (import.meta.vitest) {
  const { expect, it } = import.meta.vitest;

  const keys = (text: string) => keyWays(text).map((w) => w.keys);

  it("キーの案内を、押し方ごとに、続けて押すキーに分ける", () => {
    expect(keys("Ctrl+S / Space b s")).toStrictEqual([
      ["Ctrl+S"],
      ["Space", "b", "s"],
    ]);
    expect(keys("j/k")).toStrictEqual([["j"], ["k"]]);
    expect(keys("^D/^U")).toStrictEqual([["Ctrl+D"], ["Ctrl+U"]]);
    expect(keys("tab")).toStrictEqual([["Tab"]]);
    expect(keys("")).toStrictEqual([]);
  });

  it("/ のキーは、区切りと取り違えない", () => {
    expect(keys("/")).toStrictEqual([["/"]]);
    expect(keys("Space /")).toStrictEqual([["Space", "/"]]);
    expect(keys("Ctrl+/")).toStrictEqual([["Ctrl+/"]]);
  });

  it("効く所は、キーと分ける", () => {
    expect(keyWays("Space b y / y (file tree)")).toStrictEqual([
      { keys: ["Space", "b", "y"], where: "" },
      { keys: ["y"], where: "file tree" },
    ]);
  });
}

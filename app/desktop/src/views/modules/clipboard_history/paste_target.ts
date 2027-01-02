// キーが向いているターミナルの欄に、文字を貼る（クリップボードの履歴の Dialog から使う）。
// 欄ごとに TerminalView が paste を登録し、キーが今どの欄の中にあるかで宛先を決める。

interface Entry {
  host: HTMLElement;
  paste: (text: string) => void;
}

const entries = new Set<Entry>();

/** 欄を登録する。返す関数で外す。 */
export function registerPasteTarget(
  host: HTMLElement,
  paste: (text: string) => void,
): () => void {
  const entry = { host, paste };
  entries.add(entry);
  return () => entries.delete(entry);
}

/** いまキーが向いている欄に貼る関数。どの欄にも向いていなければ undefined。 */
export function focusedPasteTarget(
  active: Element | null = document.activeElement,
): ((text: string) => void) | undefined {
  if (!active) return undefined;
  for (const e of entries) if (e.host.contains(active)) return e.paste;
  return undefined;
}

if (import.meta.vitest) {
  const { expect, test } = import.meta.vitest;

  /** contains だけを持つ DOM の代わり。 */
  function fakeHost(inside: object[]): HTMLElement {
    return {
      contains: (n: object) => inside.includes(n),
    } as unknown as HTMLElement;
  }

  test("登録した欄の中の要素なら、その欄の paste を返す", () => {
    const a = {};
    const b = {};
    const pasted: string[] = [];
    const off1 = registerPasteTarget(fakeHost([a]), (t) =>
      pasted.push("1" + t),
    );
    const off2 = registerPasteTarget(fakeHost([b]), (t) =>
      pasted.push("2" + t),
    );
    focusedPasteTarget(b as Element)?.("x");
    focusedPasteTarget(a as Element)?.("y");
    expect(pasted).toStrictEqual(["2x", "1y"]);
    off1();
    off2();
  });

  test("どの欄の中でもなければ undefined", () => {
    const off = registerPasteTarget(fakeHost([]), () => {});
    expect(focusedPasteTarget({} as Element)).toBeUndefined();
    expect(focusedPasteTarget(null)).toBeUndefined();
    off();
  });

  test("登録を外した欄には返さない", () => {
    const a = {};
    const off = registerPasteTarget(fakeHost([a]), () => {});
    off();
    expect(focusedPasteTarget(a as Element)).toBeUndefined();
  });
}

import { popupToDismiss } from "../features/popups.ts";
import type { Popup } from "../../schema/wire.ts";
import type { EditorUi } from "./context.ts";
import type { ToEditor } from "../../schema/wire.ts";

const inside = (e: Event, selector: string) =>
  (e.target as HTMLElement).closest(selector) !== null;

/**
 * 画面のどこかを押した。中の部品がそれを受ける前に、変換している字を確定して送り、キーを受け直し、開いているポップアップ（popups）の外なら、閉じる頼みを送る。
 */
export function pressed(
  e: PointerEvent,
  popups: readonly Popup[],
  ui: Pick<EditorUi, "focus" | "send" | "settle">,
): void {
  ui.settle();
  if (!inside(e, ".ed-selectable")) ui.focus();
  const name = popupToDismiss(popups);
  if (name && !inside(e, ".ed-popup")) ui.send({ t: "dismiss", name });
}

/** 押しても、WebView に文字を選ばせず、フォーカスも移させない。ポップアップの中の文章だけは、WebView の選択で選べる。 */
export function keepFocus(e: MouseEvent): void {
  if (!inside(e, ".ed-selectable")) e.preventDefault();
}

if (import.meta.vitest) {
  const { expect, it } = import.meta.vitest;

  const FIND: Popup = { name: "find", at: { kind: "place", place: "head" } };

  /** selectors の中の所を押して、したことを順に返す。 */
  function press(...selectors: string[]): string[] {
    const did: string[] = [];
    const target = {
      closest: (selector: string) => (selectors.includes(selector) ? {} : null),
    };
    pressed({ target } as unknown as PointerEvent, [FIND], {
      settle: () => did.push("settle"),
      focus: () => did.push("focus"),
      send: (m: ToEditor) => did.push(m.t),
    });
    return did;
  }

  it("変換している字を確定して送ってから、ポップアップを閉じる", () => {
    expect(press()).toStrictEqual(["settle", "focus", "dismiss"]);
    expect(press(".ed-popup")).toStrictEqual(["settle", "focus"]);
    // 中の文章は、WebView の選択で選べるように、フォーカスを受け直さない
    expect(press(".ed-popup", ".ed-selectable")).toStrictEqual(["settle"]);
  });
}

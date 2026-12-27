/** 帯の中の、押されたら自分でキーを受ける部品 */
const TAKES_KEYS = "button, input, textarea, select, a, [tabindex]";

/**
 * Pane の上の端の帯（App の部分の要素が bar）の、部品の無い所を押したか。押したなら、フォーカスを移させずに true を返すので、
 * 呼んだ枠が、その Pane にキーを向ける。App の部品が自分で受けた（preventDefault した）ときは false。
 */
export function pressedBar(e: MouseEvent, bar: HTMLElement | undefined) {
  const at = e.target as Element;
  const head = bar?.parentElement;
  if (e.defaultPrevented || !head?.contains(at)) return false;
  // 枠そのものが tabindex を持つことがあるので、帯の中だけを見る
  const taker = at.closest(TAKES_KEYS);
  if (taker && head.contains(taker)) return false;
  e.preventDefault();
  return true;
}

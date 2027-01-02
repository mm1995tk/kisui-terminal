// 画面に出ている帯（Glass の bar。Pane の上の端の帯）の要素。デスクトップが透けて見える Window では、Window の地
// （modules/window_ground/window_ground.tsx）が場所を測り、後ろに OS のリキッドグラスを敷く。
import { createSignal, onCleanup, type Accessor } from "solid-js";

const [bars, setBars] = createSignal<readonly HTMLElement[]>([]);

/** 今ある帯。 */
export const glassBars: Accessor<readonly HTMLElement[]> = bars;

/** 帯の要素を登録し、部品が外れたら消す。部品の `ref` に渡す。 */
export function glassBarRef(el: HTMLElement): void {
  setBars((all) => [...all, el]);
  onCleanup(() => setBars((all) => all.filter((b) => b !== el)));
}

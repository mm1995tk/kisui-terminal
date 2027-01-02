// リキッドグラスの面。サイドバーの面・Pane の上の端の帯・Dialog・メニュー・案内・知らせなど、どの面もこれを使う（見た目は glass.css だけが決める）。
// 使い分けは docs/design/design-system.md の「リキッドグラス」。
import type { JSX } from "solid-js";

import "./glass.css";

/**
 * 面の種類。plate は地に敷く面（後ろのデスクトップが透ける）、bar は Pane の上の端の帯（同じく透ける。要素を glass_bars.ts に登録する）、
 * float は重ねて出す面、on は plate の上に置く中身（自分では面を描かず、字と線の色だけを合わせる）。
 */
export type GlassKind = "plate" | "bar" | "float" | "on";

/** 要素をリキッドグラスの面にする属性。`<dialog {...glass("float")}>` のように、要素に展開して付ける。small は小さい面（角の丸みが小さい）。 */
export function glass(
  kind: GlassKind,
  size?: "small",
): { "data-glass": GlassKind; "data-size"?: "small" } {
  return size
    ? { "data-glass": kind, "data-size": size }
    : { "data-glass": kind };
}

/** 面だけの箱。要素を選べるときは、これを使う（`dialog` など、決まった要素なら `glass()` を展開する）。 */
export function Glass(
  props: JSX.HTMLAttributes<HTMLDivElement> & {
    kind: GlassKind;
    size?: "small";
  },
): JSX.Element {
  return <div {...props} {...glass(props.kind, props.size)} />;
}

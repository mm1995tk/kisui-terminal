// 札：行や見出しに添える、短い印（種類・状態）。Dialog の行・見出しと、新しいタブのページのタイルに出す。
import type { JSX } from "solid-js";

import "./mark.css";

/**
 * 札。kind は、active なら「出している・フォーカス中」（枠がアクセントの色。マシンの色にするなら、置く所で --mark-active を決める）、
 * alert なら「できなかった・つながっていない」。省くと、種類やふだんの状態。
 */
export function Mark(props: {
  kind?: "active" | "alert";
  children: JSX.Element;
}): JSX.Element {
  return (
    <span class="mark" data-kind={props.kind}>
      {props.children}
    </span>
  );
}

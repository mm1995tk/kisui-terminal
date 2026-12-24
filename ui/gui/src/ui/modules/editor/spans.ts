// 色の付いた文字の並び（Span）の DOM を作る。スクロールの途中でも作るので、Solid の部品にせず、見た目ごとの見本の <span> を写して
// （cloneNode）組み立てる。

import { runsOf } from "../../../features/editor/cells.ts";
import type { Span } from "../../../features/editor/wire.ts";

/** 色の名前から色を引く。"#" で始まるものは色そのもの。無ければ undefined。 */
export function colorOf(
  colors: Readonly<Record<string, string>>,
  name: string | undefined,
): string | undefined {
  if (!name) return undefined;
  return name.startsWith("#") ? name : colors[name];
}

/** text を、幅の決まった区間に分けて el に入れる。 */
function fill(el: HTMLElement, text: string): void {
  const runs = runsOf(text);
  if (runs.every((r) => r.kind === "plain")) {
    el.textContent = text;
    return;
  }
  for (const r of runs) {
    if (r.kind === "plain") {
      el.append(r.s);
      continue;
    }
    const part = document.createElement("span");
    part.className = r.kind === "wide" ? "ed-wide" : `ed-box${r.w}`;
    part.textContent = r.s;
    el.append(part);
  }
}

/** 見た目ごとの <span> の見本を持ち、写して返す。色のテーマが替わったら作り直す。 */
export class SpanMaker {
  readonly colors: Readonly<Record<string, string>>;
  private readonly samples = new Map<string, HTMLSpanElement>();

  constructor(colors: Readonly<Record<string, string>>) {
    this.colors = colors;
  }

  make(s: Span): HTMLSpanElement {
    const look = `${s.fg ?? ""}|${s.bg ?? ""}|${s.b ? "b" : ""}${s.i ? "i" : ""}${s.u ? "u" : ""}${s.x ? "x" : ""}`;
    let sample = this.samples.get(look);
    if (!sample) {
      sample = document.createElement("span");
      const st = sample.style;
      st.color = colorOf(this.colors, s.fg) ?? "";
      st.background = colorOf(this.colors, s.bg) ?? "";
      if (s.b) st.fontWeight = "700";
      if (s.i) st.fontStyle = "italic";
      const line = [s.u && "underline", s.x && "line-through"].filter(Boolean);
      if (line.length > 0) st.textDecoration = line.join(" ");
      this.samples.set(look, sample);
    }
    const el = sample.cloneNode() as HTMLSpanElement;
    fill(el, s.s);
    // 押せるものの印は、押したときに EditorPane が読む
    if (s.url) el.dataset.url = s.url;
    if (s.do) el.dataset.do = s.do;
    return el;
  }

  all(spans: readonly Span[] | null | undefined): HTMLSpanElement[] {
    return (spans ?? []).filter((s) => s.s).map((s) => this.make(s));
  }
}

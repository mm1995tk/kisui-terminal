import {
  createResource,
  createSignal,
  onCleanup,
  Show,
  type JSX,
} from "solid-js";

import { T } from "../../../../i18n/index.ts";
import { baseName } from "../../../../features/terminal/media.ts";
import type { TextPort } from "../../../../features/text-view/port.ts";
import type { ScrollResult } from "../../../../features/text-view/scrollMeter.ts";
import type { ExtraPane } from "../../../../infrastructure/rpc/protocol.ts";
import { Lines } from "./Lines.tsx";
import "./text.css";

/** 見出し。ファイル名と、最後のスクロールのなめらかさ（行が届かなければ、その理由）と、閉じるボタン。 */
function Head(props: {
  path: string;
  result: (ScrollResult & { fetch: number }) | undefined;
  problem: string | undefined;
  onClose: () => void;
}): JSX.Element {
  return (
    <div class="video-head">
      <span class="video-name" title={props.path}>
        {baseName(props.path)}
      </span>
      <Show
        when={props.problem}
        fallback={
          <Show when={props.result}>
            {(r) => (
              <span class="text-meter">
                {T("text.meter", {
                  fps: r().fps,
                  worst: r().worstMs,
                  blank: r().blank,
                  fetch: r().fetch,
                })}
              </span>
            )}
          </Show>
        }
      >
        <span class="text-meter" role="status">
          {props.problem}
        </span>
      </Show>
      <button
        type="button"
        class="video-close"
        aria-label={T("file.closePane", { what: T("file.kind.text") })}
        title={T("button.close")}
        onClick={() => props.onClose()}
      >
        ×
      </button>
    </div>
  );
}

/** 開けなかった理由。 */
const openProblem = (e: unknown) =>
  T("file.fetchFailed", {
    what: T("file.kind.text"),
    reason: e instanceof Error ? e.message : String(e),
  });

/**
 * ファイルを読むだけの、文字のペイン（shj を GUI の画面にする計画の、スクロールの試作）。`kisui open --text <ファイル>` で開く。
 * 行と色は、そのマシンの shj が渡す（features/text-view/port.ts）。スクロールの位置はここが持ち、ピクセル単位で動く。
 * 見出しに、最後のスクロールのなめらかさ（1 秒の更新の回数・いちばん長い間隔・行が間に合わなかった回数）を出す。
 */
export function TextView(props: {
  pane: ExtraPane;
  port: TextPort;
  active?: boolean;
  hidden?: boolean;
  /** ペインの位置（分割の木から決めた、親の中の left・top・width・height） */
  place?: Record<string, string>;
  onFocus?: () => void;
  onClose: () => void;
  /** このペインにキーを向ける関数を受け取る（ペインが無くなるとき undefined で呼ぶ） */
  focusRef?: (focus: (() => void) | undefined) => void;
}): JSX.Element {
  let cell!: HTMLDivElement;
  let scroll: HTMLDivElement | undefined;
  // 口はペインごとに 1 つで、替わらない
  const port = props.port;
  const [opened] = createResource(() => port.open());
  const [result, setResult] = createSignal<ScrollResult & { fetch: number }>();
  const [problem, setProblem] = createSignal<string>();
  props.focusRef?.(() => (scroll ?? cell).focus());
  onCleanup(() => props.focusRef?.(undefined));
  return (
    <div
      class="pane terminal-cell video-cell"
      data-active={props.active ? "" : undefined}
      hidden={props.hidden}
      style={props.place}
      tabindex="-1"
      ref={cell}
      onFocusIn={() => props.onFocus?.()}
      onPointerDown={() => props.onFocus?.()}
    >
      <Head
        path={props.pane.path}
        result={result()}
        problem={problem()}
        onClose={() => props.onClose()}
      />
      <Show
        when={opened.state === "ready" ? opened() : undefined}
        fallback={
          <p class="video-note" role="status">
            {opened.error ? openProblem(opened.error) : ""}
          </p>
        }
      >
        {(o) => (
          <Lines
            port={port}
            opened={o()}
            onScrolled={(r, fetchMs) =>
              setResult({ ...r, fetch: Math.round(fetchMs) })
            }
            onProblem={setProblem}
            scrollRef={(el) => {
              scroll = el;
              // ファイルが届くまでペインが受けていたキー（PageDown など）を、本文に向け直す
              if (document.activeElement === cell) el.focus();
            }}
          />
        )}
      </Show>
    </div>
  );
}

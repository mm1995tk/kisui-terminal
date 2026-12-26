import {
  createEffect,
  createMemo,
  createSignal,
  Show,
  type JSX,
} from "solid-js";

import { halvesOf, headOf } from "../features/heads.ts";
import {
  never,
  type Popup,
  type SplitView,
  type TextView,
  type TreeView,
  type View,
} from "../features/wire.ts";
import { useEditorUi } from "./context.ts";
import { InputRow } from "./InputRow.tsx";
import { SplitPane } from "./SplitPane.tsx";
import { TitleLine } from "./TitleLine.tsx";
import { TextPane } from "./TextPane.tsx";
import type { TextSurface } from "./textSurface.ts";
import { TreePane } from "./TreePane.tsx";

/** 形 view を、その種類の部品で描く。見出しは、置く側が描く。 */
export function Shape(props: {
  view: View;
  ref?: (s: TextSurface | undefined) => void;
  lit?: boolean;
}): JSX.Element {
  // 種類か場所の名前（key）が替わったときだけ、部品を作り直す
  const which = () => {
    const v = props.view;
    switch (v.kind) {
      case "text":
      case "tree":
        return `${v.kind}:${v.key ?? ""}`;
      case "split":
        return `split:${v.border}`;
      case "list":
        // ポップアップの中だけにある
        return undefined;
      default:
        return never(v);
    }
  };
  return (
    <Show when={which()} keyed>
      {(w) =>
        w.startsWith("text:") ? (
          <TextPane view={props.view as TextView} ref={props.ref} />
        ) : w.startsWith("tree:") ? (
          <TreePane view={props.view as TreeView} lit={props.lit} />
        ) : (
          <Halves view={props.view as SplitView} />
        )
      }
    </Show>
  );
}

/** 区画の中を 2 つに分けたもの：本文とプレビュー、差分の左右、ファイルツリーと変更の一覧。 */
function Halves(props: { view: SplitView }): JSX.Element {
  const [first, setFirst] = createSignal<TextSurface>();
  const [second, setSecond] = createSignal<TextSurface>();
  const [held, setHeld] = createSignal(false);
  const diff = createMemo(() => props.view.border === "diff");
  // 差分の左右は、同じ行が横に並んだまま動く
  createEffect(() => {
    const [a, b] = [first(), second()];
    if (diff() && a && b) b.link(a);
  });
  return (
    <SplitPane
      border={props.view.border}
      down={props.view.down}
      onGrab={setHeld}
      first={<Shape view={props.view.first} ref={setFirst} />}
      second={<Shape view={props.view.second} ref={setSecond} lit={held()} />}
    />
  );
}

/** 編集の区画 1 つ：見出し、検索バー（今いる区画だけ）、中身。 */
function Pane(props: {
  view: View;
  active: boolean;
  /** 見出しを、上の端の帯に出しているか */
  onTop?: boolean;
  find: Popup | undefined;
}): JSX.Element {
  const ui = useEditorUi();
  let body!: HTMLDivElement;
  createEffect(() => {
    if (props.active) ui.setRegion(body);
  });
  const head = () => (props.onTop ? undefined : headOf(props.view));
  return (
    <div class="ed-column">
      <Show when={head()}>
        {(h) => (
          <div class="ed-head" data-active={props.active ? "" : undefined}>
            <TitleLine bar={h()} />
          </div>
        )}
      </Show>
      <Show when={props.active && props.find}>
        {(p) => <InputRow popup={p()} />}
      </Show>
      <div class="ed-part" ref={body}>
        <Shape view={props.view} />
      </div>
    </div>
  );
}

/** 編集の場所。2 つに分けていれば、区画を 2 つ並べる。 */
export function MainArea(props: {
  view: View;
  /** 1 つだけの区画の見出しを、上の端の帯に出しているか */
  onTop: boolean;
  find: Popup | undefined;
}): JSX.Element {
  return (
    <Show
      when={halvesOf(props.view)}
      fallback={
        <Pane view={props.view} active onTop={props.onTop} find={props.find} />
      }
    >
      {(v) => (
        <SplitPane
          border="panes"
          first={
            <Pane
              view={v().first}
              active={v().active === 0}
              find={props.find}
            />
          }
          second={
            <Pane
              view={v().second}
              active={v().active === 1}
              find={props.find}
            />
          }
        />
      )}
    </Show>
  );
}

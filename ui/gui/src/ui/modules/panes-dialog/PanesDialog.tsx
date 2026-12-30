import { createMemo, createSignal, For, Show, type JSX } from "solid-js";

import {
  picksMachine,
  selectedPane,
  type PaneCell,
  type PaneMapPort,
  type What,
} from "../../../features/serve-panes/paneMap.ts";
import type { Direction } from "../../../panes/tree.ts";
import { T } from "../../../i18n/index.ts";
import {
  ModalCard,
  CardBody,
  CardText,
  CardTitle,
} from "#ui-kit/components/card/Card.tsx";
import { Badge } from "#ui-kit/components/badge/Badge.tsx";
import { Kbd } from "#ui-kit/components/key-guide/KeyHints.tsx";
import { stepMachine } from "../../../features/sessions/machineStep.ts";
import { KeyFooter } from "#ui-kit/components/key-guide/KeyFooter.tsx";
import "#ui-kit/components/card/card.css";
import {
  splitDirKey,
  splitTarget,
  panesDialogFooter,
  panesDialogKey,
} from "./panesDialogKey.ts";
import styles from "./PanesDialog.module.css";

const DIRECTIONS: readonly Direction[] = ["left", "right", "up", "down"];
const cellId = (id: string) => `terminal-window-pane-${id}`;
const pct = (v: number) => `${v * 100}%`;

/** ペインの種類の名前。 */
function kindLabel({ kind, app }: Pick<PaneCell, "kind" | "app">): string {
  switch (kind) {
    case "terminal":
      return T("termWindow.kind.terminal");
    case "video":
      return T("termWindow.kind.video");
    case "image":
      return T("termWindow.kind.image");
    case "pdf":
      return T("termWindow.kind.pdf");
    case "app":
      return T("termWindow.kind.app", { app: app ?? "" });
    case "browser":
      return T("termWindow.kind.browser");
    case "db":
      return T("termWindow.kind.db");
  }
}

/**
 * ペインの Dialog（リーダーの `p`。どの App にキーがあっても同じ。#457・#753）。今のタブのペインを、画面と同じ配置の
 * 地図として並べ、1 つを選んで操作する（フォーカスを移す・分ける・隣と入れ替える・自分だけのタブに出す・閉じる・フォーカスしているペインだけを
 * 出す・リサイズモードに入る）。分けるときは、足すもの（ターミナル・ブラウザ・DB・別のタブ）を選べる。
 * Workspace switcher と同じく、選ぶだけでは実際のフォーカスは動かない。分ける・入れ替える・閉じる・隠すは押したときに行い、Dialog は開いたまま（結果が地図に出る）。
 * App のペインを閉じるときだけは、閉じる（保存していないものを、App がペインの中で確かめる）。
 * タブを作る・閉じる・名前を変える・移すは、ここには置かない（Workspace switcher。リーダーの `t` `n`）。
 * キーは panesDialogKey.ts、決まりは docs/key-design.md。ペインを 1 回押すと選ぶだけで、ダブルクリックでフォーカスを移す（Enter と同じ）。
 */
export function PanesDialog(props: {
  /** 今出している Tab の Pane の操作 */
  panes: PaneMapPort;
  /** このタブが Detached Window にあるか（Detached Window の Dialog。`d` の名前が、戻す操作になる。#614） */
  detached?: boolean;
  /** このタブを、Detached Window へ移す（Detached Window にあるなら、Main Window へ戻す。Dialog は閉じてから呼ぶ。#614） */
  onDetach: () => void;
  /** この Dialog のキーの一覧（`?`）を出す。渡さなければ、何もしない（キーの一覧の Dialog は Main Window の画面にある） */
  onHelp?: () => void;
  /** マシンの色（今フォーカスがあるペインの印に使う） */
  accent?: string;
  /** 選んだペインにフォーカスを移して閉じる（Enter・ダブルクリック） */
  onFocusPane: (id: string) => void;
  /** Dialog を閉じて、リサイズモードに入る（r） */
  onResize: () => void;
  /**
   * 閉じる（Esc・Dialog の外を押した）。acted は、Dialog の中で操作（分ける・入れ替える・閉じる・隠す）をしたか。
   * していれば、開く前にフォーカスがあった所が、閉じた・隠したペインのことがあるので、呼んだ側が今のペインにキーを向け直す。
   */
  onCancel: (acted: boolean) => void;
}): JSX.Element {
  const cells = createMemo(() => props.panes.panes());
  // 選んでいるペイン。選んでいたペインが無くなったら（閉じた・シェルが終わった）、今フォーカスがあるペインを選び直す
  const [want, setWant] = createSignal<string>();
  const selected = () => selectedPane(cells(), want());
  // 分ける向きを待っている間（s のあと）、足すもの。待っていなければ undefined
  const [adding, setAdding] = createSignal<What>();
  // 足す Pane を動かすマシンとして、人が選んだもの（分ける向きを待っている間）。選べるのは、つながっているマシンが 2 台以上あるとき
  const [picked, setPicked] = createSignal<string>();
  // 選んでいなければ、分ける Pane のマシン
  const machine = () => {
    const id = selected();
    return (
      picked() ??
      (id === undefined ? undefined : props.panes.beside?.machineOf(id))
    );
  };
  const machines = () => {
    const what = adding();
    const all = props.panes.beside?.machines() ?? [];
    return what !== undefined && picksMachine(what) && all.length > 1
      ? all
      : [];
  };
  // できなかった理由（隠せるペインが無い、など）と、次に押すキーの案内。次のキーで消す
  const [note, setNote] = createSignal<string>();
  let acted = false;

  // リサイズモードで動かせる境目があるか（見えているペインが 2 つ以上。隠している間は境目が無い。#706）
  const canResize = () => cells().filter((c) => !c.hidden).length > 1;

  /** Key footer に出す、今効く操作（panesDialogKey.ts の panesDialogFooter） */
  const footer = createMemo(() => {
    const id = selected();
    const c = cells().find((x) => x.id === id);
    return panesDialogFooter({
      splitting: adding() !== undefined,
      kinds: props.panes.beside?.kinds ?? [],
      canLeave: id !== undefined && !!props.panes.beside?.canLeave(id),
      float: props.panes.floatPane
        ? c?.floating
          ? "dock"
          : cells().length > 1
            ? "float"
            : undefined
        : undefined,
      empty: cells().length === 0,
      swappable:
        id !== undefined &&
        DIRECTIONS.some((d) => props.panes.paneNeighbor(id, d) !== undefined),
      canZoom: props.panes.canZoom(),
      canResize: canResize(),
      detached: !!props.detached,
    });
  });

  function close(id: string) {
    const closed = props.panes.closePane(id);
    if (closed) acted = true;
    // App のペインを閉じてよいか、人に聞くことがある。この Dialog が開いたままだと、聞く文が後ろに隠れ、キーも届かない
    if (closed === "asked") props.onFocusPane(id);
  }

  /** 選んでいるペイン id の dir の側に、what を足す。 */
  function split(what: What, dir: Direction, id: string) {
    const { beside } = props.panes;
    // 接続や別のタブを選ぶ Dialog が出るので、先に閉じる（選んだあとは、足したペインにキーが向く）
    if (beside && (what === "db" || what === "tab")) {
      props.onCancel(acted);
      void beside.add(what, dir, id);
      return;
    }
    acted = true;
    const target = splitTarget(picked(), machines().length > 0, machine());
    // 足したペインを選ぶ（足せなかった理由は、右下の Notice に出る）
    void (
      beside
        ? beside.add(what, dir, id, target)
        : props.panes.splitPane(dir, id)
    ).then((added) => {
      if (added !== undefined) setWant(added);
    });
  }

  function onKeyDown(e: KeyboardEvent) {
    const id = selected();
    // ペインを出せない間は、Esc（ModalCard）だけ
    if (id === undefined) return;
    const what = adding();
    if (what !== undefined) {
      const k = splitDirKey(e, props.panes.beside?.kinds);
      if (!k) return;
      // Esc は、分けるのをやめるだけ（Dialog は閉じない。ModalCard に渡さない）
      e.preventDefault();
      if (k.kind === "machine") {
        if (machines().length > 0)
          setPicked(
            stepMachine(
              machines().map((x) => x.target),
              machine(),
              k.to,
            ),
          );
        return;
      }
      if (k.kind === "what") {
        setAdding(k.what);
        setNote(
          T("termWindow.note.split.what", {
            what: T(`termWindow.what.${k.what}`),
          }),
        );
        return;
      }
      if (k.kind === "dir") split(what, k.dir, id);
      setAdding(undefined);
      setNote(undefined);
      return;
    }
    const k = panesDialogKey(e);
    if (!k) return;
    e.preventDefault();
    setNote(undefined);
    switch (k.kind) {
      case "select": {
        const to = props.panes.paneNeighbor(id, k.dir);
        if (to !== undefined) setWant(to);
        break;
      }
      case "focus":
        props.onFocusPane(id);
        break;
      case "split":
        setAdding("terminal");
        setPicked(undefined);
        setNote(T("termWindow.note.split"));
        break;
      case "swap":
        // 場所だけが替わり、選んでいるペイン（id）はそのまま
        setWant(id);
        if (props.panes.swapPane(id, k.dir)) acted = true;
        break;
      case "leave":
        if (props.panes.beside?.canLeave(id)) {
          if (props.panes.beside.leave(id)) acted = true;
        } else setNote(T("termWindow.note.leave"));
        break;
      case "float":
        if (props.panes.floatPane?.(id)) acted = true;
        break;
      case "close":
        close(id);
        break;
      case "zoom":
        if (props.panes.canZoom()) {
          acted = true;
          props.panes.setZoom();
        } else setNote(T("termWindow.note.zoom"));
        break;
      case "resize":
        if (canResize()) props.onResize();
        else setNote(T("termWindow.note.resize"));
        break;
      case "detach":
        props.onCancel(acted);
        props.onDetach();
        break;
      case "help":
        props.onHelp?.();
        break;
    }
  }

  return (
    <ModalCard
      label={T("termWindow.label")}
      width={640}
      closeOnOutside
      onCancel={() => props.onCancel(acted)}
      header={<CardTitle>{T("termWindow.title")}</CardTitle>}
      footer={
        <KeyFooter
          note={
            <>
              <Show when={note()}>
                {(n) => (
                  <CardText role={adding() !== undefined ? "status" : "alert"}>
                    {n()}
                  </CardText>
                )}
              </Show>
              <Show when={machines().length > 0}>
                <div
                  class={styles.machines}
                  role="radiogroup"
                  aria-label={T("emptyTab.machine")}
                >
                  <span class={styles.machinesTitle}>
                    {T("emptyTab.machine")}
                  </span>
                  <For each={machines()}>
                    {(m) => (
                      <button
                        type="button"
                        class={styles.machine}
                        role="radio"
                        tabIndex={-1}
                        aria-checked={machine() === m.target ? "true" : "false"}
                        style={{ "--machine-color": m.color }}
                        // キーは地図に置いたままにする
                        onMouseDown={(e) => e.preventDefault()}
                        onClick={() => setPicked(m.target)}
                      >
                        {m.label}
                      </button>
                    )}
                  </For>
                  <Kbd>Tab</Kbd>
                </div>
              </Show>
            </>
          }
          rows={footer()}
        />
      }
    >
      <Show
        when={cells().length > 0}
        fallback={
          // ペインを出せない（そのタブのマシンにつながっていない）。フォーカスは Dialog そのものにあり、Esc は ModalCard が受ける
          <CardBody>
            <CardText role="status">{T("termWindow.empty")}</CardText>
          </CardBody>
        }
      >
        <div
          class={styles.map}
          role="listbox"
          aria-label={T("termWindow.label")}
          aria-activedescendant={
            selected() === undefined ? undefined : cellId(selected()!)
          }
          tabIndex={0}
          style={props.accent ? { "--pane-accent": props.accent } : undefined}
          onKeyDown={onKeyDown}
          ref={(el) => queueMicrotask(() => el.focus())}
        >
          <For each={cells()}>
            {(c) => (
              <div
                id={cellId(c.id)}
                class={styles.cell}
                role="option"
                aria-selected={selected() === c.id ? "true" : "false"}
                data-hidden={c.hidden ? "" : undefined}
                data-floating={c.floating ? "" : undefined}
                style={{
                  left: pct(c.rect.x),
                  top: pct(c.rect.y),
                  width: pct(c.rect.w),
                  height: pct(c.rect.h),
                }}
                onClick={() => {
                  setNote(undefined);
                  setAdding(undefined);
                  setWant(c.id);
                }}
                onDblClick={() => props.onFocusPane(c.id)}
              >
                <div class={styles.pane}>
                  <span class={styles.name}>
                    {c.title ?? c.file ?? kindLabel(c)}
                  </span>
                  <Show when={c.title !== undefined || c.file !== undefined}>
                    <span class={styles.kind}>{kindLabel(c)}</span>
                  </Show>
                  <Show when={c.machine}>
                    {(m) => <span class={styles.kind}>{m()}</span>}
                  </Show>
                  <span class={styles.marks}>
                    <Show when={c.active}>
                      <Badge kind="active">{T("termWindow.focused")}</Badge>
                    </Show>
                    <Show when={c.floating}>
                      <Badge>{T("termWindow.floating")}</Badge>
                    </Show>
                    <Show when={c.hidden}>
                      <Badge>{T("termWindow.hidden")}</Badge>
                    </Show>
                  </span>
                </div>
              </div>
            )}
          </For>
        </div>
      </Show>
    </ModalCard>
  );
}

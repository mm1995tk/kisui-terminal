// Pane の上の端の帯（PaneHead）と、そこに出す印（マシンの MachineMark・通信の記録の ProxyMark）。
import { children, Show, type JSX } from "solid-js";

import type { PaneFloat } from "../../../panes/app.ts";
import { leaderKeyName } from "../../../features/commands/commands.ts";
import { IS_MAC } from "../../../features/commands/gui_keys.ts";
import { T } from "../../../i18n/index.ts";
import { Kbd } from "#support/ui/components/key_guide/key_guide.tsx";
import styles from "./proxy_mark.module.css";
import { glass } from "#support/ui/components/glass/glass.tsx";
import { glassBarRef } from "#support/ui/components/glass/glass_bars.ts";
import "./pane_head.css";

// Pane の上の端の帯。どのマシンの Pane かを、マシンの色と名前で出す（ターミナル・DB・エディタ）。名前を付けた Pane の名前と、通信を記録している印と、
// Pane の種類ごとの操作（DB の Run）も、同じ帯に出す。出すものが無いターミナルでは、呼ぶ側が帯ごと出さない（views/modules/apps/program_pane.tsx）。

/** 帯に出すマシン（features/sessions/pane_machine.ts が作る） */
interface Machine {
  /** マシンの名前 */
  label: string;
  /** マシンの色 */
  color: string;
}

/** Pane のマシンの、色の丸と名前を入れた札。ブラウザの URL バーにも出す（localhost を、そのマシンにつないでいるとき）。 */
export function MachineMark(props: { machine: Machine }): JSX.Element {
  return (
    <span
      class="pane-head-machine"
      style={{ "--machine-color": props.machine.color }}
      title={props.machine.label}
    >
      {props.machine.label}
    </span>
  );
}

/** Pane の上の端の帯。 */
export function PaneHead(props: {
  /** この Pane のマシン。見分ける相手がいない（マシンが 1 台だけ）なら undefined */
  machine?: Machine;
  /** Pane の名前（kisui pane title） */
  name?: string;
  /**
   * 帯の、App の部分の要素を受け取る。渡すと、残りの幅の全部を App に空け、名前は出さない（app_pane.tsx の AppFrame）。
   * 中に何を描くかは App が決める
   */
  appRef?: (el: HTMLElement) => void;
  /** 名前の代わりに、残りの幅いっぱいに出すもの（エディタの、開いているファイルの行） */
  body?: JSX.Element;
  /** 通信を記録しているか（プロキシに通している） */
  proxied?: boolean;
  /** 場所ごと消すか。浮かせている間は、つかむ所が要るので消さない */
  hidden?: boolean;
  /** 浮かせている間の操作（PaneView の float）。帯をつかんで動かし、右の端に、隠すボタンを出す */
  float?: PaneFloat;
  /** 右の端に出すもの（印・ボタン） */
  children?: JSX.Element;
}): JSX.Element {
  const body = children(() => props.body);
  return (
    <div
      class="pane-head"
      ref={glassBarRef}
      hidden={props.hidden && !props.float}
      data-grab={props.float ? "" : undefined}
      onPointerDown={(e) => props.float?.grab(e)}
      {...glass("bar")}
      style={
        props.machine ? { "--machine-color": props.machine.color } : undefined
      }
    >
      <Show when={props.float}>
        <span class="pane-head-grip" aria-hidden="true" />
      </Show>
      <Show when={props.machine}>{(m) => <MachineMark machine={m()} />}</Show>
      <Show
        when={props.appRef}
        fallback={
          <Show
            when={body()}
            fallback={
              <span class="pane-head-name" title={props.name}>
                {props.name}
              </span>
            }
          >
            {body()}
          </Show>
        }
      >
        {(ref) => <div class="pane-head-app" ref={ref()} />}
      </Show>
      <Show when={props.proxied}>
        <ProxyMark />
      </Show>
      {props.children}
      <Show when={props.float}>
        {(float) => (
          <button
            type="button"
            class="pane-head-hide"
            tabIndex={-1}
            // キーは、隠したあとに向く Pane に任せる
            onMouseDown={(e) => {
              e.preventDefault();
              e.stopPropagation();
            }}
            onClick={() => float().hide()}
          >
            {T("button.hideFloat")}
            <Kbd>{leaderKeyName(IS_MAC)}</Kbd>
            <Kbd>f</Kbd>
          </button>
        )}
      </Show>
    </div>
  );
}

// 通信を記録している（プロキシに通している）Pane に付ける印。ターミナルの欄の上の帯と、内蔵ブラウザの URL バーに出す。

/** 通信を記録している印。 */
function ProxyMark(): JSX.Element {
  return (
    <span class={styles.mark} title={T("proxy.mark.hint")}>
      {T("sidebar.proxied")}
    </span>
  );
}

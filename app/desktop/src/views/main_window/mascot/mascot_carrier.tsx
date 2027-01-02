// リーダーの案内を運ぶキャラクター（実験的）。案内の描画（leader_menu.tsx）とは分けてある。
// キャラクターは設定のフォルダの `mascot/<名前>/` に置き、`[gui] mascot` で選ぶ（mascot.ts・docs/mascot.md）。
// いつどの場面になるかはここが決める。動きは見た目だけで、キーの処理には関わらない（キーはアニメーションを待たずに効く）。
import {
  createEffect,
  createSignal,
  on,
  onCleanup,
  onMount,
  Show,
  type JSX,
} from "solid-js";

import styles from "../commands/leader_menu.module.css";
import {
  outsideDistance,
  startBye,
  startCarry,
  startPush,
  startRest,
} from "./mascot-motion.ts";
import type { LoadedMascot } from "../../../features/mascot/load.ts";
import {
  MASCOT_HEIGHT,
  nextAction,
  peekScene,
  pickVariant,
  pushScene,
  reducedMotion,
  restingScene,
  type CloseReason,
} from "../../../features/mascot/mascot.ts";
import type { MascotStore } from "../../../features/mascot/mascot-store.ts";

/** ダイアログ（`?` のキーの一覧・クリップボードの履歴など）が開いているか。開いていれば、キャラクターはその場ですぐ消える */
const dialogOpen = () => !!document.querySelector("dialog[open]");

/**
 * `open` が true になると、画面の右端から顔を出し、間を置いて、`menu`（案内の要素）を今の位置まで引っ張り出し、一息つく。
 * いつも案内の左隣にいる。`Esc` で閉じたら、案内を左から押して、右の画面の外まで持っていく。それ以外の閉じ方では、その場でさようならを 1 回再生して消える
 * （ダイアログが開いたときは、すぐ消える）。
 */
export function MascotCarrier(props: {
  open: () => boolean;
  /** 閉じた理由。`open` が false になるときに読む */
  closedBy: () => CloseReason;
  menu: () => HTMLElement | undefined;
  /** 今使っているキャラクターの持ち物 */
  store: MascotStore;
}): JSX.Element {
  const mascot = props.store.mascot;
  /** 今出しているコマの画像（null は出していない） */
  const [frame, setFrame] = createSignal<string | null>(null);
  let charEl: HTMLDivElement | undefined;
  let stopTimers: () => void = () => {};
  /** 案内を運んでいる途中か（運び終える前）。この間に `Esc` で閉じたら、押していかずにすぐ消す */
  let carrying = false;

  onMount(() => void props.store.init());
  // 読み直した（`c r`）・選び直した（`c s`）とき、出している動きは、前のキャラクターの画像（読み直すと使えなくなる）なので、止めて消す。
  // 新しい絵は、次にリーダーを開いたときから出る
  createEffect(
    on(
      mascot,
      () => {
        stopTimers();
        stopTimers = () => {};
        carrying = false;
        setFrame(null);
      },
      { defer: true },
    ),
  );
  onCleanup(() => stopTimers());

  /** 一息つく（無ければ運ぶ場面の 1 コマ目で止まる）。しばらく経つと休憩の具体を動かす（startRest） */
  const rest = (m: LoadedMascot) => {
    stopTimers = startRest(m, setFrame, Math.random);
  };

  /** 顔を出し、間を置いて、案内を右の画面の外から今の位置まで引っ張り出す */
  const carry = (m: LoadedMascot) => {
    const menu = props.menu();
    if (!menu) return;
    const { left } = menu.getBoundingClientRect();
    carrying = true;
    stopTimers = startCarry(
      menu,
      () => charEl,
      {
        dx: outsideDistance(window.innerWidth, left),
        width: MASCOT_HEIGHT * m.aspect,
      },
      { peek: peekScene(m), carry: m.carry },
      setFrame,
      () => {
        carrying = false;
        rest(m);
      },
    );
  };

  /**
   * 案内を `Esc` で閉じたとき、案内を左から押して、右の画面の外まで持っていく。閉じた案内の要素は消えるので、見た目の写しを残して動かす。
   * 押していく場面が無ければ、運ぶ場面のコマを使う。写しは押し終えるか、止められる（開き直した）と消す。
   */
  const push = (m: LoadedMascot) => {
    const menu = props.menu();
    const el = charEl;
    if (!menu || !el) {
      setFrame(null);
      return;
    }
    const ghost = menu.cloneNode(true) as HTMLElement;
    ghost.removeAttribute("role");
    ghost.removeAttribute("aria-label");
    ghost.setAttribute("aria-hidden", "true");
    document.body.appendChild(ghost);
    // キャラクターは案内の左にいるので、キャラクターが隠れるまで動かす
    const { left } = el.getBoundingClientRect();
    const stop = startPush(
      ghost,
      () => charEl,
      outsideDistance(window.innerWidth, left),
      pushScene(m),
      setFrame,
      () => {
        ghost.remove();
        setFrame(null);
      },
    );
    stopTimers = () => {
      stop();
      ghost.remove();
    };
  };

  /** 案内を閉じたとき、その場でさようならを 1 回再生して消える。さようならの場面が無ければ、すぐ消える */
  const bye = (m: LoadedMascot) => {
    const scene = pickVariant(m.bye, Math.random());
    if (!scene || dialogOpen()) {
      setFrame(null);
      return;
    }
    stopTimers = startBye(
      () => charEl,
      scene,
      setFrame,
      () => setFrame(null),
      dialogOpen,
    );
  };

  createEffect(
    on(props.open, (isOpen, wasOpen) => {
      stopTimers();
      stopTimers = () => {};
      const m = mascot();
      const action = nextAction({
        isOpen,
        wasOpen,
        hasMascot: m !== null,
        reduced: reducedMotion(),
        shown: frame() !== null,
        closedBy: props.closedBy(),
        carrying,
      });
      carrying = false;
      if (!m || action === "clear") {
        setFrame(null);
        return;
      }
      // さようならの後に残った位置を、新しく出すときは戻す
      if (action !== "bye" && action !== "push" && charEl)
        charEl.style.transform = "";
      if (action === "carry") carry(m);
      // 視差効果を減らすとき: 動かさず、右下（案内の左隣）で一息つく場面の 1 コマ目に止まる
      else if (action === "still") setFrame(restingScene(m).frames[0]);
      else if (action === "push") push(m);
      else bye(m);
    }),
  );

  return (
    <Show when={frame()}>
      {(src) => (
        <div
          ref={(e) => (charEl = e)}
          class={styles.mascot}
          data-overlay=""
          style={{ height: `${MASCOT_HEIGHT}px` }}
          aria-hidden="true"
        >
          <img src={src()} alt="" draggable={false} />
        </div>
      )}
    </Show>
  );
}

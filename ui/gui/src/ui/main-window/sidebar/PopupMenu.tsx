// サイドバーの右クリックのメニュー（Workspace band・「+」のメニュー）。
import { For, onCleanup, onMount, Show, type JSX } from "solid-js";

import { Kbd } from "../../components/KeyHints.tsx";
import { popupMenuKey } from "./popupMenuKey.ts";

/**
 * 右クリックのメニュー（マシンの見出し・Workspace band）。開いたら最初の項目にキーを向ける。
 * 項目を選ぶ・メニューの外を押す・Esc・スクロール（anchor があるときを除く）・Dialog が見えなくなる、のどれかで閉じる。
 * note があれば、項目の下に理由などを出す。
 * 項目に key（字）があれば、右端に Kbd で出し、メニューが開いている間はその字でも決められる（大文字と小文字は別）。
 * anchor を渡すと、その要素のすぐ下に、右端をそろえて出す（x・y は使わない。Workspace switcher の「+」）。anchor を押しても閉じない（押したほうが、開け閉めを決める）。anchor があるときは、スクロールしても閉じず、anchor のすぐ下に置き直す。
 * Dialog の中に出すときは、呼んだ側が Dialog の中に置く（document.body に足すと、showModal した Dialog の下に隠れる）。
 */
export function PopupMenu(props: {
  x?: number;
  y?: number;
  anchor?: HTMLElement;
  /** メニューの名前（読み上げ用） */
  label: string;
  items: {
    label: string;
    run: () => void;
    disabled?: boolean;
    key?: string;
  }[];
  note?: string;
  onClose: () => void;
}): JSX.Element {
  let el!: HTMLDivElement;
  onMount(() => {
    const close = () => props.onClose();
    const down = (e: Event) => {
      const t = e.target as Node;
      if (el.contains(t) || props.anchor?.contains(t)) return;
      // Dialog の背景を押してメニューを閉じるときは、Dialog には渡さない（Dialog まで閉じないように）
      if (t instanceof HTMLDialogElement) e.stopPropagation();
      close();
    };
    const buttons = () => [
      ...el.querySelectorAll<HTMLElement>("[role=menuitem]"),
    ];
    // Dialog の中でも、メニューが先に受ける（捕まえて、受けたキーは Dialog に渡さない）
    const key = (e: KeyboardEvent) => {
      const bs = buttons();
      const k = popupMenuKey(
        e,
        props.items.map((it) => (it.disabled ? undefined : it.key)),
      );
      if (!k) return;
      e.preventDefault();
      e.stopPropagation();
      if (k.kind === "close") close();
      else if (k.kind === "pick") bs[k.index]?.click();
      else {
        const enabled = bs.filter((b) => !(b as HTMLButtonElement).disabled);
        const i = enabled.indexOf(document.activeElement as HTMLElement);
        const step = k.to === "next" ? 1 : -1;
        enabled[(i + step + enabled.length) % enabled.length]?.focus();
      }
    };
    window.addEventListener("pointerdown", down, true);
    window.addEventListener("contextmenu", down, true);
    window.addEventListener("keydown", key, true);
    window.addEventListener("blur", close);
    window.addEventListener("resize", close);
    // 画面の端ではみ出す分だけ、左・上にずらす（anchor があれば、その下に右端をそろえる）
    const place = () => {
      const r = el.getBoundingClientRect();
      const a = props.anchor?.getBoundingClientRect();
      const x = a ? a.right - r.width : (props.x ?? 0);
      const y = a ? a.bottom + 4 : (props.y ?? 0);
      // zoom-outside: メニュー（.machine-menu）は .sidebar の外にあるので、画面の値のまま left・top に書く
      el.style.left = `${Math.max(0, Math.min(x, window.innerWidth - r.width))}px`;
      el.style.top = `${Math.max(0, Math.min(y, window.innerHeight - r.height))}px`;
    };
    place();
    // スクロールしたら閉じる。ただし anchor があるときは閉じず、anchor の動きに合わせて置き直す
    // （開いた直後に、Workspace switcher の一覧が選んだ行を見せるためにスクロールする。それで閉じると、メニューがすぐ消える）
    const scrolled = () => (props.anchor ? place() : close());
    window.addEventListener("scroll", scrolled, true);
    // Dialog を開く（showModal）のと同じ描画で出すときは、Dialog の中の並びが決まってから置き直す
    const frame = props.anchor ? requestAnimationFrame(place) : undefined;
    el.querySelector<HTMLElement>("[role=menuitem]:not(:disabled)")?.focus();
    onCleanup(() => {
      if (frame !== undefined) cancelAnimationFrame(frame);
      window.removeEventListener("pointerdown", down, true);
      window.removeEventListener("contextmenu", down, true);
      window.removeEventListener("keydown", key, true);
      window.removeEventListener("blur", close);
      window.removeEventListener("resize", close);
      window.removeEventListener("scroll", scrolled, true);
    });
  });
  const choose = (run: () => void) => () => {
    run();
    props.onClose();
  };
  return (
    <div
      class="machine-menu"
      role="menu"
      data-overlay=""
      aria-label={props.label}
      ref={el}
      // zoom-outside: .sidebar の外にあるので、クリックした画面の位置のまま置く
      style={{ left: `${props.x ?? 0}px`, top: `${props.y ?? 0}px` }}
    >
      <For each={props.items}>
        {(it) => (
          <button
            type="button"
            role="menuitem"
            class="machine-menu-item"
            disabled={it.disabled}
            onClick={choose(it.run)}
            // 指している項目を選んでいる項目にする（キーと指で、選んでいる項目が 2 つに見えないように）
            onPointerEnter={(e) => {
              if (!it.disabled) e.currentTarget.focus();
            }}
          >
            <span>{it.label}</span>
            <Show when={it.key}>{(k) => <Kbd>{k()}</Kbd>}</Show>
          </button>
        )}
      </For>
      <Show when={props.note}>
        {(n) => <p class="machine-menu-note">{n()}</p>}
      </Show>
    </div>
  );
}

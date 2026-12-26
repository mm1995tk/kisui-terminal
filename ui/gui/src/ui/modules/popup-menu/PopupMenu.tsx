// 右クリックのメニュー。
import { For, onCleanup, onMount, Show, type JSX } from "solid-js";

import { popupMenuKey } from "./popupMenuKey.ts";
import { glass } from "../../components/Glass.tsx";
import "./popup-menu.css";

/**
 * 右クリックのメニュー。開いたら最初の項目にキーを向ける。
 * 項目を選ぶ・メニューの外を押す・Esc・スクロール・Dialog が見えなくなる、のどれかで閉じる。
 * note があれば、項目の下に理由などを出す。
 * Dialog の中に出すときは、呼んだ側が Dialog の中に置く（document.body に足すと、showModal した Dialog の下に隠れる）。
 */
export function PopupMenu(props: {
  x?: number;
  y?: number;
  /** メニューの名前（読み上げ用） */
  label: string;
  items: {
    label: string;
    run: () => void;
    disabled?: boolean;
  }[];
  note?: string;
  onClose: () => void;
}): JSX.Element {
  let el!: HTMLDivElement;
  onMount(() => {
    const close = () => props.onClose();
    const down = (e: Event) => {
      const t = e.target as Node;
      if (el.contains(t)) return;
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
      const k = popupMenuKey(e);
      if (!k) return;
      e.preventDefault();
      e.stopPropagation();
      if (k.kind === "close") close();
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
    // 画面の端ではみ出す分だけ、左・上にずらす
    const r = el.getBoundingClientRect();
    const { x = 0, y = 0 } = props;
    // zoom-outside: メニュー（.popup-menu）は .sidebar の外にあるので、画面の値のまま left・top に書く
    el.style.left = `${Math.max(0, Math.min(x, window.innerWidth - r.width))}px`;
    el.style.top = `${Math.max(0, Math.min(y, window.innerHeight - r.height))}px`;
    window.addEventListener("scroll", close, true);
    el.querySelector<HTMLElement>("[role=menuitem]:not(:disabled)")?.focus();
    onCleanup(() => {
      window.removeEventListener("pointerdown", down, true);
      window.removeEventListener("contextmenu", down, true);
      window.removeEventListener("keydown", key, true);
      window.removeEventListener("blur", close);
      window.removeEventListener("resize", close);
      window.removeEventListener("scroll", close, true);
    });
  });
  const choose = (run: () => void) => () => {
    run();
    props.onClose();
  };
  return (
    <div
      class="popup-menu"
      {...glass("float", "small")}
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
            class="popup-menu-item"
            disabled={it.disabled}
            onClick={choose(it.run)}
            // 指している項目を選んでいる項目にする（キーと指で、選んでいる項目が 2 つに見えないように）
            onPointerEnter={(e) => {
              if (!it.disabled) e.currentTarget.focus();
            }}
          >
            <span>{it.label}</span>
          </button>
        )}
      </For>
      <Show when={props.note}>
        {(n) => <p class="popup-menu-note">{n()}</p>}
      </Show>
    </div>
  );
}

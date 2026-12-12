// Detached Window のキーの受け方（#614）。Main Window のリーダー（Cmd+K / Ctrl+Shift+K）と同じキーで入り、その Window にある
// タブに行える操作だけの木（features/commands/commands.ts の detachedLeader）を使う。リーダーを通さない Shortcut は、タブの中身が
// 自分で受ける（Terminal tab の detachedKeys.ts）。リサイズモードの中は、キーをすべてリサイズモードに渡す。
// キーは、画面（window）の keydown の捕獲で受ける。画面より先に、中身（ターミナルなど）が読む前に取るため。
// 内蔵ブラウザのページにキーがあるときは、殻がキーをこの画面に移して知らせてくる（onPageKey）ので、同じ受け方に渡す。
import { createSignal, onCleanup } from "solid-js";

import {
  afterKeyUp,
  detachedLeader,
  IDLE,
  route,
  type Command,
  type Node,
  type Path,
  type RouterState,
} from "../../features/commands/commands.ts";
import type { KeyLike } from "../../features/commands/guiKeys.ts";
import { resizeKeyName } from "../../features/terminal/resizeKeys.ts";
import type { DetachedRequest } from "../../features/workspaces/detach.ts";
import type { TabControl } from "./tabControl.ts";

/** コマンドを、Main Window への頼みにする（この Window でする操作は、頼まない）。 */
export function requestOf(c: Command): DetachedRequest | undefined {
  if (c.id === "tab.detach") return "attach";
  if (c.id !== "workspace.switch") return undefined;
  return c.arg === "tab" ? "tab" : c.arg === "newTab" ? "newTab" : "workspace";
}

/**
 * Detached Window のキーの処理を作る。Solid の所有者の中で呼ぶ（window の keydown・keyup を聞く）。
 * hasTab が偽の間（タブを持っていない）は、何も受けない。
 */
export function createDetachedKeys(deps: {
  mac: boolean;
  hasTab: () => boolean;
  control: () => TabControl | undefined;
  /** Main Window に頼む（殻が、Main Window を前に出して処理する） */
  request: (op: DetachedRequest) => void;
}) {
  const [state, setState] = createSignal<RouterState>(IDLE);
  const tree = (): Node[] => detachedLeader(!!deps.control()?.openWindow);

  function run(c: Command) {
    if (c.id === "tab.window") {
      deps.control()?.openWindow?.();
      return;
    }
    const op = requestOf(c);
    if (op) deps.request(op);
  }

  /** キー e を受ける。受けたら true（呼んだ側が、preventDefault と stopImmediatePropagation をする）。 */
  function handle(e: KeyLike): boolean {
    if (!deps.hasTab()) return false;
    const c = deps.control();
    if (c?.resizing?.()) {
      // リサイズモードの中は、キーをすべて受ける（Main Window と同じ）
      const name = resizeKeyName(e, deps.mac);
      if (name !== null && !e.repeat) c.resizeKey?.(name);
      return true;
    }
    const was = state();
    const r = route(was, e, {
      mac: deps.mac,
      dialogOpen: c?.modal?.() ?? false,
      resizeMode: false,
      inPane: false,
      tree: tree(),
      shortcuts: false,
    });
    setState(r.state);
    if (r.consume && r.run) run(r.run);
    // リーダーを出た。キーを中身に戻す（葉を押した動きで、中身が別のところにキーを向けたときは、そちらを優先する）
    if (r.consume && was.leader && !r.state.leader && !r.run) c?.refocus?.();
    return r.consume;
  }

  const onKeyDown = (e: KeyboardEvent) => {
    if (!handle(e)) return;
    e.preventDefault();
    e.stopImmediatePropagation();
  };
  const onKeyUp = () => setState((s) => afterKeyUp(s));
  window.addEventListener("keydown", onKeyDown, true);
  window.addEventListener("keyup", onKeyUp, true);
  onCleanup(() => {
    window.removeEventListener("keydown", onKeyDown, true);
    window.removeEventListener("keyup", onKeyUp, true);
  });

  return {
    handle,
    /** リーダーの中の位置（入っていなければ null） */
    leader: (): Path | null => state().leader,
    tree,
  };
}

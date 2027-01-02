// Detached Window のキーの受け方（#614）。Main Window のリーダー（Cmd+K / Ctrl+Shift+K）と同じキーで入り、その Window にある
// タブに行える操作だけの木（features/commands/commands.ts の detachedLeader）を使う。リーダーを通さない Shortcut は、タブの中身が
// 自分で受ける（page.tsx が、app/desktop/src/features/serve_panes/detached_keys.ts で受ける）。リサイズモードの中は、キーをすべてリサイズモードに渡す。
// キーは、画面（window）の keydown の捕獲で受ける。画面より先に、中身（ターミナルなど）が読む前に取るため。
// 内蔵ブラウザのページにキーがあるときは、native 側がキーをこの画面に移して知らせてくる（onPageKey）ので、同じ受け方に渡す。
import { createSignal, onCleanup } from "solid-js";

import {
  detachedLeader,
  type Command,
  type Node,
  type Path,
} from "../../features/commands/commands.ts";
import {
  afterKeyUp,
  IDLE,
  route,
  type RouterState,
} from "../../features/commands/key_route.ts";
import type { KeyLike } from "../../features/commands/gui_keys.ts";
import { resizeKeyName } from "../../features/serve_panes/resize_keys.ts";
import type { DetachedRequest } from "../../features/workspaces/detach.ts";

/** キーの処理が使う、出している Tab の様子と操作。 */
export interface TabControl {
  /** Dialog が出ている（リーダーに入らない） */
  modal: () => boolean;
  /** リサイズモードの中か（中の間は、キーをすべて resizeKey に渡す） */
  resizing: () => boolean;
  /** リサイズモードで key（app/desktop/src/features/serve_panes/resize_keys.ts の resizeKeyName の名前）を押した */
  resizeKey: (key: string) => void;
  /** ペインの Dialog を開けるか（ターミナルのタブ・種類の違う Pane を並べた Tab。開けなければ、リーダーの `p` が出ない） */
  hasPanes: () => boolean;
  /** ペインの Dialog を開く */
  openWindow: () => void;
  /** リーダーを出たあと、キーを Pane に戻す */
  refocus: () => void;
}

/** コマンドを、Main Window への頼みにする（この Window でする操作は、頼まない）。 */
function requestOf(c: Command): DetachedRequest | undefined {
  if (c.id === "tab.detach") return "attach";
  if (c.id === "tab.create") return "newTab";
  if (c.id !== "workspace.switch") return undefined;
  return c.arg === "tab" ? "tab" : "workspace";
}

/**
 * Detached Window のキーの処理を作る。Solid の所有者の中で呼ぶ（window の keydown・keyup を聞く）。
 * hasTab が偽の間（タブを持っていない）は、何も受けない。
 */
export function createDetachedKeys(deps: {
  mac: boolean;
  hasTab: () => boolean;
  control: TabControl;
  /** Main Window に頼む（native 側が、Main Window を前に出して処理する） */
  request: (op: DetachedRequest) => void;
}) {
  const [state, setState] = createSignal<RouterState>(IDLE);
  const c = deps.control;
  const tree = (): Node[] => detachedLeader(c.hasPanes());

  function run(command: Command) {
    if (command.id === "tab.panes") {
      c.openWindow();
      return;
    }
    const op = requestOf(command);
    if (op) deps.request(op);
  }

  /** キー e を受ける。受けたら true（呼んだ側が、preventDefault と stopImmediatePropagation をする）。 */
  function handle(e: KeyLike): boolean {
    if (!deps.hasTab()) return false;
    if (c.resizing()) {
      // リサイズモードの中は、キーをすべて受ける（Main Window と同じ）
      const name = resizeKeyName(e, deps.mac);
      if (name !== null && !e.repeat) c.resizeKey(name);
      return true;
    }
    const was = state();
    const r = route(was, e, {
      mac: deps.mac,
      dialogOpen: c.modal(),
      resizeMode: false,
      inPane: false,
      tree: tree(),
      shortcuts: false,
    });
    setState(r.state);
    if (r.consume && r.run) run(r.run);
    // リーダーを出た。キーを中身に戻す（葉を押した動きで、中身が別のところにキーを向けたときは、そちらを優先する）
    if (r.consume && was.leader && !r.state.leader && !r.run) c.refocus();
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

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;

  describe("Detached Window のコマンドを、Main Window への頼みにする（#614）", () => {
    it("タブを戻す・切り替える・作る", () => {
      expect(requestOf({ id: "tab.detach" })).toBe("attach");
      expect(requestOf({ id: "workspace.switch" })).toBe("workspace");
      expect(requestOf({ id: "workspace.switch", arg: "tab" })).toBe("tab");
      expect(requestOf({ id: "tab.create" })).toBe("newTab");
    });

    it("この Window でする操作や、ほかのコマンドは頼まない", () => {
      expect(requestOf({ id: "tab.panes" })).toBeUndefined();
      expect(requestOf({ id: "pane.close" })).toBeUndefined();
    });
  });
}

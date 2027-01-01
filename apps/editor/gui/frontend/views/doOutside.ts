import type { AppOutside } from "#desktop/views/modules/apps/view.ts";
import type { Shares } from "../features/borders.ts";
import type { Outside } from "../features/store.ts";
import type { ToEditor } from "../../schema/wire.ts";

const reason = (e: unknown) => (e instanceof Error ? e.message : String(e));

/** shj に頼まれたこと o を、画面の外（to.outside）か、この画面のほかの所でする。断られたら、理由を shj に知らせる。 */
export function doOutside(
  o: Outside,
  to: {
    outside: AppOutside;
    send(m: ToEditor): void;
    title(title: string): void;
    folder(name: string): void;
    showSide(): void;
    moveBorders(asked: Shares): void;
  },
): void {
  const { outside, send } = to;
  switch (o.do) {
    case "copy":
      return outside.copy(o.text);
    case "openUrl":
      return void outside.openUrl(o.url, "app").then(
        () => send({ t: "opened", error: "" }),
        (e: unknown) => send({ t: "opened", error: reason(e) }),
      );
    case "readClipboard":
      return void outside.readClipboard().then(
        (text) => send({ t: "clipboard", n: o.n, text, error: "" }),
        (e: unknown) =>
          send({ t: "clipboard", n: o.n, text: "", error: reason(e) }),
      );
    case "terminal":
      return void outside
        .terminal(o.act, o.text, o.env)
        .catch((e) => send({ t: "terminalFailed", error: reason(e) }));
    case "title":
      to.folder(o.folder);
      return to.title(`${o.path}${o.dirty ? " ●" : ""}`);
    case "copied":
      return outside.copied();
    case "showSide":
      return to.showSide();
    case "borders":
      return to.moveBorders(o.shares);
    default:
      return o satisfies never;
  }
}

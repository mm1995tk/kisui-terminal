import {
  createSignal,
  onCleanup,
  Show,
  type ComponentProps,
  type JSX,
} from "solid-js";

import { AppPane } from "../modules/apps/AppPane.tsx";
import type { AppOutside } from "../modules/apps/view.ts";
import { refuseUrl } from "./appUrl.ts";

/** 知らせを出しておく時間（ms）。 */
const NOTE_MS = 6000;

/** Detached Window に置いた App のペイン。URL は開けないので、人がリンクを押したら、ペインの下に少しの間だけ知らせを出す。 */
export function DetachedAppPane(
  props: Omit<ComponentProps<typeof AppPane>, "outside"> & {
    outside: Omit<AppOutside, "openUrl">;
  },
): JSX.Element {
  const [note, setNote] = createSignal("");
  let timer: ReturnType<typeof setTimeout> | undefined;
  onCleanup(() => clearTimeout(timer));
  const tell = (why: string) => {
    setNote(why);
    clearTimeout(timer);
    timer = setTimeout(() => setNote(""), NOTE_MS);
  };
  const outside: AppOutside = { ...props.outside, openUrl: refuseUrl(tell) };
  return (
    <>
      <AppPane {...props} outside={outside} />
      <Show when={note()}>
        <div
          class="detached-app-note"
          style={props.view.place()}
          hidden={props.view.hidden()}
        >
          <p class="detached-note" role="alert">
            {note()}
          </p>
        </div>
      </Show>
    </>
  );
}

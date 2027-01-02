import { Show, type ComponentProps, type JSX } from "solid-js";

import { AppPane } from "../modules/apps/app_pane.tsx";
import type { AppOutside } from "../modules/apps/view.ts";
import { refuseUrl } from "./app_url.ts";
import { createNote } from "./note.ts";

/** Detached Window に置いた App のペイン。URL は開けないので、人がリンクを押したら、ペインの下に少しの間だけ知らせを出す。 */
export function DetachedAppPane(
  props: Omit<ComponentProps<typeof AppPane>, "outside"> & {
    outside: Omit<AppOutside, "openUrl">;
  },
): JSX.Element {
  const { note, tell } = createNote();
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
          <p class="detached-note" data-overlay="" role="alert">
            {note()}
          </p>
        </div>
      </Show>
    </>
  );
}

import {
  createEffect,
  createSignal,
  on,
  onCleanup,
  Show,
  type JSX,
} from "solid-js";

import type { AppEnd, AppPort } from "#desktop/features/apps/port.ts";
import type { AppOutside } from "#desktop/views/modules/apps/view.ts";
import type { TextFieldProps } from "#desktop/views/modules/apps/text_field.ts";
import { Button } from "#support/ui/components/button/button.tsx";
import { FieldLink } from "../features/field_link.ts";
import { T } from "../i18n/index.ts";
import type { FieldMode } from "./context.ts";
import { EditorFrame } from "./editor_view.tsx";

/** 動いていた時間がこれより長ければ、止まっても、黙って始め直す（ms）。短ければ、また止まるとみて、理由を出す */
const RAN_MS = 5000;

/**
 * エディタの画面を、ほかの App の中の入力欄にしたもの（docs/editor/design/gui-screen.md の「欄」）。
 * 字は使う App が持つので、shj が止まっても、始め直せば続きを書ける（取り消しの記録は無くなる）。
 */
export function EditorField(props: TextFieldProps): JSX.Element {
  let host!: HTMLDivElement;
  let focusScreen: (() => void) | undefined;
  let link: FieldLink | undefined;
  const [failed, setFailed] = createSignal<AppEnd>();
  /** 始めた回数。変わると、画面を作り直して、新しい shj を始める */
  const [run, setRun] = createSignal(1);

  const restart = () => {
    // 今の画面は消えるので、キーを新しい画面に渡せるようにする
    if (host.contains(document.activeElement)) host.focus();
    setFailed(undefined);
    setRun((n) => n + 1);
  };
  const port: AppPort = {
    start(h) {
      let since: number | undefined;
      return props.port.start({
        ...h,
        onUp() {
          since ??= performance.now();
          h.onUp();
        },
        onExit(end) {
          h.onExit(end);
          if (since !== undefined && performance.now() - since > RAN_MS)
            return restart();
          if (host.contains(document.activeElement)) host.focus();
          setFailed(end);
        },
      });
    },
    send: (messages) => props.port.send(messages),
  };

  const field: FieldMode = {
    label: props.label,
    placeholder: () => (props.value === "" ? props.placeholder : ""),
    keys: () => props.keys,
    within: () => props.within(),
    onKey: (e) => props.onKey(e),
    link: (send) =>
      (link = new FieldLink(
        {
          value: () => props.value,
          onInput: (text) => props.onInput(text),
          complete: (text, at, explicit) => props.complete(text, at, explicit),
          onEscape: () => props.onEscape(),
        },
        send,
      )),
  };
  createEffect(
    on(
      () => props.value,
      (value) => link?.set(value),
      { defer: true },
    ),
  );
  const outside: AppOutside = {
    copy: (text) => props.onCopy(text),
    readClipboard: () => props.readClipboard(),
    copied() {},
    openUrl: () => Promise.reject(new Error("not in a field")),
    terminal: () => Promise.reject(new Error("not in a field")),
    store: undefined,
  };

  props.ref({
    focus: () => (focusScreen ?? (() => host.focus()))(),
    picked: () => link?.picked() ?? Promise.resolve(undefined),
  });
  onCleanup(() => props.ref(undefined));
  return (
    <div class="ed-field-host" tabindex="-1" ref={host}>
      <Show
        when={!failed() && run()}
        keyed
        fallback={
          <div class="ed-field-failed" role="alert">
            <p>{T("field.failed")}</p>
            <Button onClick={restart}>{T("button.restartApp")}</Button>
            <pre>{failed()?.error}</pre>
          </div>
        }
      >
        <EditorFrame
          field={field}
          port={port}
          bar={() => undefined}
          useBar={() => {}}
          outside={outside}
          focusRef={(f) => {
            focusScreen = f;
            // 描く前に向けられていたキーを受け継ぐ
            if (f && document.activeElement === host) f();
          }}
          closeRef={() => {}}
          onDrawn={() => {}}
          onTitle={() => {}}
        />
      </Show>
    </div>
  );
}

import { createSignal, onCleanup, type Accessor } from "solid-js";

/** 知らせを出しておく時間（ms）。 */
const NOTE_MS = 6000;

/** 少しの間だけ出す知らせ（.detached-note）の持ち物。note は今の文（無ければ ""）で、tell で出す。Solid の所有者の中で呼ぶ。 */
export function createNote(): {
  note: Accessor<string>;
  tell: (text: string) => void;
} {
  const [note, setNote] = createSignal("");
  let timer: ReturnType<typeof setTimeout> | undefined;
  onCleanup(() => clearTimeout(timer));
  return {
    note,
    tell(text) {
      setNote(text);
      clearTimeout(timer);
      timer = setTimeout(() => setNote(""), NOTE_MS);
    },
  };
}

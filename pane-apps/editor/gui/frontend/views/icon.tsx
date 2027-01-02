import type { JSX } from "solid-js";

import { iconFor } from "../features/file_icons.ts";
import { VSCODE_ICONS } from "./vscode_icons.gen.ts";

/** 線の絵。16 × 16 の中の道筋。 */
const PATHS = {
  search: "M7 12.5a5.5 5.5 0 1 0 0-11 5.5 5.5 0 0 0 0 11ZM11 11l3.5 3.5",
  command: "M3 4.5 6.5 8 3 11.5M8.5 12H13",
  branch:
    "M4.5 5.5v5M4.5 5.5a1.75 1.75 0 1 0 0-3.5 1.75 1.75 0 0 0 0 3.5ZM4.5 14a1.75 1.75 0 1 0 0-3.5 1.75 1.75 0 0 0 0 3.5ZM11.5 5.5a1.75 1.75 0 1 0 0-3.5 1.75 1.75 0 0 0 0 3.5ZM11.5 5.5c0 3-4 2.5-6.6 4.6",
  error:
    "M8 14.2A6.2 6.2 0 1 0 8 1.8a6.2 6.2 0 0 0 0 12.4ZM5.8 5.8l4.4 4.4M10.2 5.8l-4.4 4.4",
  warning: "M8 2.2 14.4 13.4H1.6ZM8 6.4v3.4M8 11.4v.3",
  info: "M8 14.2A6.2 6.2 0 1 0 8 1.8a6.2 6.2 0 0 0 0 12.4ZM8 7.4v3.6M8 5v.3",
  copy: "M5.5 5.5v-3h8v8h-3M2.5 5.5h8v8h-8Z",
  check: "M3 8.5l3.2 3.2L13 5",
  up: "M8 13V3M4 7l4-4 4 4",
  down: "M8 3v10M4 9l4 4 4-4",
} as const;

export type IconName = keyof typeof PATHS;

/** 線の絵 1 つ。色は、置いた所の字の色。 */
export function Icon(props: { name: IconName; tone?: string }): JSX.Element {
  return (
    <svg
      class="ed-icon"
      data-tone={props.tone}
      viewBox="0 0 16 16"
      aria-hidden="true"
    >
      <path d={PATHS[props.name]} />
    </svg>
  );
}

/** ファイル名 name の種類の絵（ファイルツリーと同じ）。 */
export function FileIcon(props: { name: string }): JSX.Element {
  const icon = () =>
    VSCODE_ICONS[iconFor(props.name, false, false).name] ??
    VSCODE_ICONS["default-file"]!;
  return (
    <svg
      class="ed-file-icon"
      viewBox={icon().viewBox}
      innerHTML={icon().body}
      aria-hidden="true"
    />
  );
}

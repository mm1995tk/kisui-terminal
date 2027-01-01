import type { JSX } from "solid-js";
import { Dynamic } from "solid-js/web";

import type { Popup, PopupName } from "../../../schema/wire.ts";
import { Completion, Signature } from "./Completion.tsx";
import { Find } from "./Find.tsx";
import { Hover } from "./Hover.tsx";
import { KeyGuide } from "./KeyGuide.tsx";
import { Palette } from "./Palette.tsx";
import { Card, Composer, Context, Point, Proposal, Trust } from "./Reading.tsx";
import { Search } from "./Search.tsx";

/** 状態行に出すので、枠の中には何も出さない（features/popups.ts の onRow）。 */
const OnRow = (): JSX.Element => null;

const BODIES: Readonly<
  Record<PopupName, (props: { popup: Popup }) => JSX.Element>
> = {
  find: Find,
  point: Point,
  completion: Completion,
  hover: Hover,
  signature: Signature,
  card: Card,
  composer: Composer,
  menu: KeyGuide,
  palette: Palette,
  search: Search,
  context: Context,
  proposal: Proposal,
  keys: KeyGuide,
  trust: Trust,
  cmdline: OnRow,
  confirm: OnRow,
};

/** 枠の中身。名前ごとに決まる。 */
export function PopupBody(props: { popup: Popup }): JSX.Element {
  return <Dynamic component={BODIES[props.popup.name]} popup={props.popup} />;
}

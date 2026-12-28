import type { JSX } from "solid-js";

import { textOf } from "../features/listParts.ts";
import type { Bar } from "../../schema/wire.ts";
import { useEditorUi } from "./context.ts";
import { Icon } from "./Icon.tsx";
import { colorOf } from "./spans.ts";

/** 編集の場所の上に出す注意（差分モードで、比べている側がずれているとき）。色は、shj の帯の地の色。 */
export function Caution(props: { bar: Bar }): JSX.Element {
  const ui = useEditorUi();
  // 先頭の印は、絵で出す
  const text = () => textOf(props.bar.left).trim().replace(/^⚠\s*/, "");
  return (
    <div
      class="ed-caution"
      role="status"
      style={{ "--tone": colorOf(ui.spans().colors, props.bar.bg) }}
    >
      <Icon name="warning" />
      <span class="ed-said">{text()}</span>
    </div>
  );
}

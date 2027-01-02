// 選択肢の欄（input.tsx の ChoiceField）を、アプリと同じ CSS・字・翻訳で出す。Dialog の本文（CardBody）の中に置く決まりなので、枠の中に並べて出す。
// 欄をクリックするか Tab で移すと枠に青い縁が付き、選択肢の字か h・l で選べる。
import { createSignal } from "solid-js";
import type { Meta, StoryObj } from "storybook-solidjs-vite";
import { fn } from "storybook/test";

import { T } from "#pane-apps/db-client/ui/i18n/index.ts";
import { CardBody, CardTitle, ModalCard } from "../card/card.tsx";
import { ChoiceField, type ChoiceFieldOption } from "./input.tsx";

const KINDS: ChoiceFieldOption[] = [
  { value: "postgres", key: "p", label: "PostgreSQL" },
  { value: "mysql", key: "m", label: "MySQL" },
];
// 説明は言語を選んだあとに作る（読み込み時に T() を呼ぶと、Storybook の言語を替えても古いまま）。
const tlsOptions = (): ChoiceFieldOption[] =>
  (["prefer", "disable", "require", "verify"] as const).map((m) => ({
    value: m,
    key: m[0]!,
    label: m,
    description: T(`dbConn.tls.${m}`),
  }));

function ChoiceExample(props: {
  tls?: boolean;
  initial: string;
  disabled?: boolean;
}) {
  const [value, setValue] = createSignal(props.initial);
  const options = props.tls ? tlsOptions() : KINDS;
  return (
    <ModalCard
      label={T("dbConn.title.edit")}
      onCancel={fn()}
      header={<CardTitle>{T("dbConn.title.edit")}</CardTitle>}
    >
      <CardBody>
        <ChoiceField
          label={props.tls ? T("dbConn.field.tls") : T("dbConn.field.kind")}
          options={options}
          value={value()}
          pickKey={(e) => options.find((o) => o.key === e.key)?.value ?? null}
          onChange={setValue}
          onEnter={fn()}
          disabled={props.disabled}
        />
      </CardBody>
    </ModalCard>
  );
}

const meta = {
  title: "components/ChoiceField",
  component: ChoiceExample,
  args: { initial: "postgres" },
} satisfies Meta<typeof ChoiceExample>;

export default meta;
type Story = StoryObj<typeof meta>;

/** 説明の無い選択肢（Kind）。 */
export const Default: Story = {};

/** 選んでいるものの説明を、枠の下に出す（TLS）。 */
export const WithDescription: Story = {
  args: { tls: true, initial: "verify" },
};

/** 書いている最中など、止めているとき。 */
export const Disabled: Story = { args: { disabled: true } };

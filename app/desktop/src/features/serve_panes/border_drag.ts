// 動かしている Pane border：動かした割合をすぐ画面に出し、木の持ち主（layouts.ts）に layout.resize を頼む。
// 送るのは Pane border 1 つにつき 1 つずつで、返事を待つ間に動かした分は、最新の 1 つだけ送る。木が追いつくまでの間は、動かした割合を
// 木に重ねて描く。割合を最小の大きさに収めるのは、呼ぶ側（group.ts）。
import type {
  PaneLayout,
  WorkspaceId,
} from "../../infrastructure/rpc/protocol.ts";
import { withRatio } from "../../panes/border.ts";
import type { TermPort } from "./program.ts";

export class BorderDrag {
  private readonly port: Pick<TermPort, "request">;
  private readonly wsId: WorkspaceId;
  private readonly changed: () => void;
  private readonly onError: (message: string) => void;
  /** 木にまだ反映されていない割合（key は Pane border の B 側の左上の欄 id。app/desktop/src/panes/tree.ts） */
  private readonly ratios = new Map<string, number>();
  /** layout.resize を送っている Pane border、送る順番を待っている最新の割合 */
  private readonly sending = new Set<string>();
  private readonly queued = new Map<string, number>();
  private version = 0;

  constructor(
    port: Pick<TermPort, "request">,
    wsId: WorkspaceId,
    /** 重ねる割合が変わった */
    changed: () => void,
    onError: (message: string) => void,
  ) {
    this.port = port;
    this.wsId = wsId;
    this.changed = changed;
    this.onError = onError;
  }

  /** 重ねる割合が変わるたびに進む番号 */
  get rev(): number {
    return this.version;
  }

  /** 木に、動かしている割合を重ねたもの */
  over(tree: PaneLayout | undefined): PaneLayout | undefined {
    for (const [k, r] of this.ratios) tree = withRatio(tree, k, r);
    return tree;
  }

  /** key の Pane border を割合 ratio に動かす。 */
  move(key: string, ratio: number): void {
    this.ratios.set(key, ratio);
    this.version++;
    this.changed();
    this.queued.set(key, ratio);
    this.send(key);
  }

  private send(key: string): void {
    const ratio = this.queued.get(key);
    if (ratio === undefined || this.sending.has(key)) return;
    this.queued.delete(key);
    this.sending.add(key);
    this.port
      .request("layout.resize", { workspaceId: this.wsId, pane: key, ratio })
      .catch((e) =>
        this.onError(`layout.resize: ${e instanceof Error ? e.message : e}`),
      )
      .finally(() => {
        this.sending.delete(key);
        if (this.queued.has(key)) {
          this.send(key);
          return;
        }
        // 返事の前に、変わった木が届いている。重ねていた割合を外す
        this.ratios.delete(key);
        this.version++;
        this.changed();
      });
  }
}

if (import.meta.vitest) {
  const { expect, it } = import.meta.vitest;
  const { fakeTermPort, settle } =
    await import("../../../tests/support/term_port.ts");

  const tree = (ratio: number): PaneLayout => ({
    dir: "right",
    ratio,
    a: { pane: "t1" },
    b: { pane: "t2" },
  });
  function setup() {
    const f = fakeTermPort();
    const errors: string[] = [];
    let changes = 0;
    const drag = new BorderDrag(
      f.port,
      "w1",
      () => changes++,
      (m) => errors.push(m),
    );
    return { f, drag, errors, changes: () => changes };
  }

  it("返事を待たずに画面に出す。待つ間に動かした分は最新の 1 つだけを次に送り、全部に返事が来たら、重ねていた割合を外す", async () => {
    const { f, drag, changes } = setup();
    for (const r of [0.3, 0.4, 0.45]) drag.move("t2", r);
    expect(drag.over(tree(0.5))).toStrictEqual(tree(0.45));
    expect(changes()).toBe(3);
    const sent = [0.3, 0.45].map((ratio) => ({
      method: "layout.resize",
      params: { workspaceId: "w1", pane: "t2", ratio },
    }));
    expect(f.calls).toStrictEqual(sent.slice(0, 1));
    const { rev } = drag;
    await settle();
    expect(f.calls).toStrictEqual(sent);
    expect(drag.over(tree(0.5))).toStrictEqual(tree(0.5));
    expect(drag.rev).not.toBe(rev);
    expect(changes()).toBe(4);
  });

  it("断られたら理由を伝え、重ねていた割合を外す", async () => {
    const { f, drag, errors } = setup();
    f.handlers["layout.resize"] = () => new Error("too small");
    drag.move("t2", 0.3);
    await settle();
    expect(errors).toStrictEqual(["layout.resize: too small"]);
    expect(drag.over(tree(0.5))).toStrictEqual(tree(0.5));
  });
}

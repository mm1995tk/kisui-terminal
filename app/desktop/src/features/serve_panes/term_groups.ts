// 1 つのマシンの、ワークスペース（Terminal tab）ごとの TermGroup。kisui serve の一覧に合わせて、作る・忘れる。
import type { WorkspaceId } from "../../infrastructure/rpc/protocol.ts";
import type { TermEvent } from "../sessions/session.ts";
import {
  TermGroup,
  type KeptReason,
  type RunningPane,
  type TermLayout,
} from "./group.ts";
import type { NewProgram, TermPort } from "./program.ts";

/** 1 つのマシンの、ワークスペースごとの TermGroup。 */
export class TermGroups {
  private readonly port: TermPort;
  private readonly newProgram: NewProgram;
  private readonly onChange: () => void;
  private readonly onError: (message: string) => void;
  private readonly remote: (id: WorkspaceId) => boolean;
  private readonly onKept: (why: KeptReason) => void;
  private readonly onRunning?: (pane: RunningPane) => void;
  private readonly groups = new Map<WorkspaceId, TermGroup>();

  constructor(
    port: TermPort,
    newProgram: NewProgram,
    onChange: () => void,
    onError: (message: string) => void = () => {},
    /** ワークスペース（Terminal tab）を、別の画面（Detached Window の画面）が描いているか（TermGroup の remote） */
    remote: (id: WorkspaceId) => boolean = () => false,
    /** ターミナルでない欄を閉じられなかった（TermGroup の onKept） */
    onKept: (why: KeptReason) => void = () => {},
    /** 閉じようとしたターミナルで、プログラムが動いている（TermGroup の onRunning） */
    onRunning?: (pane: RunningPane) => void,
  ) {
    this.port = port;
    this.newProgram = newProgram;
    this.onKept = onKept;
    this.onRunning = onRunning;
    this.onChange = onChange;
    this.onError = onError;
    this.remote = remote;
  }

  /** そのワークスペースのターミナル。一覧に無ければ undefined。 */
  get(id: WorkspaceId): TermGroup | undefined {
    return this.groups.get(id);
  }

  /** ワークスペースの一覧に合わせる。増えたものは作り、消えたものは忘れる（シェルは shj が終わらせる）。 */
  sync(workspaces: readonly TermLayout[]): void {
    const ids = new Set(workspaces.map((w) => w.id));
    let changed = false;
    for (const id of [...this.groups.keys()]) {
      if (!ids.has(id)) {
        this.groups.delete(id);
        changed = true;
      }
    }
    for (const w of workspaces) {
      const g = this.groups.get(w.id);
      if (g) g.update(w);
      else {
        this.groups.set(
          w.id,
          new TermGroup(
            this.port,
            this.newProgram,
            w,
            this.onChange,
            this.onError,
            () => this.remote(w.id),
            this.onKept,
            this.onRunning,
          ),
        );
        changed = true;
      }
    }
    if (changed) this.onChange();
  }

  /** shj からの通知を、ターミナルを持つグループに渡す。 */
  handle(e: TermEvent): void {
    for (const g of this.groups.values()) g.handle(e);
  }

  /** つなぎ直した。 */
  reconnected(): void {
    for (const g of this.groups.values()) g.reconnected();
  }
}

if (import.meta.vitest) {
  const { expect, it } = import.meta.vitest;
  const { ErrorCode, RpcError } =
    await import("../../infrastructure/rpc/message.ts");
  const { fakeProgram, fakeTermPort, settle } =
    await import("../../../tests/support/term_port.ts");

  const tab = (id: string, ...terms: string[]): TermLayout => ({ id, terms });

  it("ワークスペースごとに持ち、増えたら作り、消えたら忘れる。残るものは同じまま", () => {
    let changes = 0;
    const gs = new TermGroups(
      fakeTermPort().port,
      fakeProgram,
      () => changes++,
    );
    gs.sync([tab("a", "t1")]);
    const a = gs.get("a");
    expect(changes).toBe(1);
    gs.sync([tab("a", "t1", "t3"), tab("b", "t2")]);
    expect(gs.get("a")).toBe(a);
    expect(a?.paneIds).toStrictEqual(["t1", "t3"]);
    expect(gs.get("b")?.paneIds).toStrictEqual(["t2"]);
    gs.sync([tab("b", "t2")]);
    expect(gs.get("a")).toBeUndefined();
  });

  it("知らせを、どのワークスペースのペインにも渡す（自分のものかは、プログラムが見る）", () => {
    const gs = new TermGroups(fakeTermPort().port, fakeProgram, () => {});
    gs.sync([tab("a", "t1"), tab("b", "t2")]);
    const e = { method: "term.exit", params: { termId: "t2" } } as const;
    gs.handle(e as TermEvent);
    for (const id of ["a", "b"])
      expect(gs.get(id)!.list[0]).toMatchObject({ events: [e] });
  });

  it("別の画面が描いているかを、ワークスペースごとに見る。動いているプログラムがあれば、渡した関数で確かめる", async () => {
    const f = fakeTermPort({
      "term.close": () =>
        new RpcError({
          code: ErrorCode.Busy,
          message: "busy",
          data: { reason: "running" },
        }),
    });
    const asked: RunningPane[] = [];
    const gs = new TermGroups(
      f.port,
      fakeProgram,
      () => {},
      undefined,
      (id) => id === "w1",
      undefined,
      (p) => asked.push(p),
    );
    gs.sync([tab("w1", "t1", "t2"), tab("w2", "t5")]);
    await settle();
    expect(f.focus, "w1 は別の画面が描いている").toStrictEqual(["t5"]);
    gs.get("w1")?.closeActive();
    await settle();
    expect(asked.length).toBe(1);
  });
}

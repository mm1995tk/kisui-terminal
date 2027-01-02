// ターミナルに落とされたファイルを、シェルが動いているマシンに置く（term.putFile）。kisui serve の側は pane-apps/terminal/backend/drop.go。
import { T } from "../i18n/index.ts";
import { ErrorCode, RpcError } from "#desktop/infrastructure/rpc/message.ts";
import type { TermId } from "#desktop/infrastructure/rpc/protocol.ts";
import type { TermPort } from "#desktop/features/serve_panes/program.ts";
import { encodeBase64 } from "./base64.ts";

/** 落とせるファイル 1 つの大きさ（MB）。serve の側（pane-apps/terminal/backend/drop.go の maxDropSize）と同じ。 */
const MAX_DROP_MB = 100;
/** 落とされたファイルを分けて送る大きさ（バイト）。同じ接続を使う出力やキーを、長く待たせない大きさにする。 */
const DROP_CHUNK = 512 * 1024;

/**
 * 落とされたファイルを、ターミナル termId のシェルが動いているマシンに置いて、そのパスを返す（term.putFile）。できなければ、人に見せる理由の
 * エラーを投げる。
 */
export async function putFile(
  port: Pick<TermPort, "request">,
  termId: TermId,
  file: File,
): Promise<string> {
  if (file.size > MAX_DROP_MB * 1024 * 1024)
    throw new Error(
      T("terminal.drop.tooLarge", {
        name: file.name,
        max: String(MAX_DROP_MB),
      }),
    );
  let path: string | undefined;
  let at = 0;
  try {
    do {
      const end = Math.min(at + DROP_CHUNK, file.size);
      const data = await file.slice(at, end).arrayBuffer();
      const r = await port.request("term.putFile", {
        termId,
        ...(path === undefined ? { name: file.name } : { path }),
        data: encodeBase64(new Uint8Array(data)),
        ...(end < file.size ? { more: true } : {}),
      });
      path = r.path;
      at = end;
    } while (at < file.size);
  } catch (e) {
    if (e instanceof RpcError && e.code === ErrorCode.MethodNotFound)
      throw new Error(T("terminal.drop.oldServe"));
    throw e;
  }
  return path;
}

if (import.meta.vitest) {
  const { expect, it } = import.meta.vitest;
  const { decodeBase64 } = await import("./base64.ts");
  const { fakeTermPort } =
    await import("../../../../app/desktop/tests/support/term_port.ts");

  /** 始めの要求に /tmp/<name> を返す serve に置いた結果と、送ったもの */
  async function drop(file: File) {
    const f = fakeTermPort({
      "term.putFile": (p) => ({ path: p.path ?? `/tmp/${p.name}` }),
    });
    const path = await putFile(f.port, "t1", file);
    return {
      path,
      sent: f.calls.map(({ params: { data, ...rest } }) => ({
        ...rest,
        length: decodeBase64(data).length,
      })),
    };
  }

  it("分けて順に送り、置いたパスを返す。空のファイルも置く", async () => {
    const head = new Uint8Array(DROP_CHUNK).fill(1);
    expect(await drop(new File([head, "end"], "a.png"))).toStrictEqual({
      path: "/tmp/a.png",
      sent: [
        { termId: "t1", name: "a.png", more: true, length: DROP_CHUNK },
        { termId: "t1", path: "/tmp/a.png", length: 3 },
      ],
    });
    expect(await drop(new File([], "e"))).toStrictEqual({
      path: "/tmp/e",
      sent: [{ termId: "t1", name: "e", length: 0 }],
    });
  });

  it("大きすぎるファイルは送らない。古い serve なら、そう伝える", async () => {
    const f = fakeTermPort({
      "term.putFile": () =>
        new RpcError({ code: ErrorCode.MethodNotFound, message: "no" }),
    });
    const big = { name: "b", size: MAX_DROP_MB * 1024 * 1024 + 1 } as File;
    await expect(putFile(f.port, "t1", big)).rejects.toThrow(
      T("terminal.drop.tooLarge", { name: "b", max: "100" }),
    );
    expect(f.calls).toStrictEqual([]);
    await expect(putFile(f.port, "t1", new File(["a"], "a"))).rejects.toThrow(
      T("terminal.drop.oldServe"),
    );
  });
}

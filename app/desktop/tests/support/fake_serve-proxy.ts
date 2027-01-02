// 偽の kisui serve（fake_serve.ts）の、プロキシの要求（proxy.*）への答え方。
import type { ProxyFlow } from "../../src/infrastructure/rpc/protocol.ts";
import type { FakeServe } from "./fake_serve.ts";

/** プロキシに通している単位 1 つ（待ち受け口・傍受している層・ターミナル・通信）。 */
export interface ProxyScope {
  port: number;
  layers: string[];
  termId?: string;
  flows: ProxyFlow[];
  /** 要求を止めるのを入れているか（#411） */
  holding?: boolean;
}

/** 名前の要求 1 つに答える。単位を見つけられなければ、断る（投げる）。 */
function answer(s: FakeServe, method: string, params: any): unknown {
  const given = () => {
    const p = s.proxy.get(params.scope);
    if (!p) throw new Error(`no such proxy: ${params.scope}`);
    return p;
  };
  const flow = () => given().flows.find((x) => x.id === params.id);
  switch (method) {
    case "proxy.list":
      return {
        scopes: [...s.proxy].map(([scope, p]) => ({
          scope,
          port: p.port,
          layers: p.layers,
          termId: p.termId,
          holding: p.holding ?? false,
        })),
      };
    case "proxy.start": {
      const termId = params.termId as string | undefined;
      const scope = termId === undefined ? params.scope : `pane:${termId}`;
      const p = s.proxy.get(scope) ?? {
        port: 40000 + s.proxy.size,
        layers: [],
        flows: [],
      };
      if (termId !== undefined && !s.proxy.has(scope))
        throw new Error(`no such terminal on a proxy: ${termId}`);
      p.layers = ["http"];
      s.proxy.set(scope, p);
      if (s.lateFlow) s.notify("proxy.flow", { scope, flow: s.lateFlow });
      return {
        scope,
        termId,
        port: p.port,
        layers: p.layers,
        caCert: "CA",
        ...(params.loopback === undefined
          ? {}
          : { loopback: `k${params.loopback}.localhost` }),
        flows: p.flows,
      };
    }
    case "proxy.relay":
      s.relayed.push(params);
      return {};
    case "proxy.stop": {
      const p = given();
      // ターミナルの待ち受け口は、ターミナルが動いている間は残る
      if (p.termId === undefined) s.proxy.delete(params.scope);
      else p.layers = [];
      return {};
    }
    case "proxy.layers": {
      const p = given();
      p.layers = params.layers;
      if (p.layers.length === 0) p.holding = false;
      return { layers: p.layers, holding: p.holding ?? false };
    }
    case "proxy.flows":
      return { flows: s.proxy.get(params.scope)?.flows ?? [] };
    case "proxy.hold":
      given().holding = params.on;
      return { holding: params.on };
    case "proxy.release": {
      const f = flow();
      if (f?.state !== "held")
        throw new Error(`the request is not held: ${params.id}`);
      s.released.push(params);
      // 流した・捨てた通信は、知らせで進む
      Object.assign(
        f,
        params.action === "drop"
          ? { state: "failed", error: "dropped in the proxy panel" }
          : { state: "pending", edited: params.action === "edit" },
      );
      s.notify("proxy.flow", { scope: params.scope, flow: { ...f } });
      return {};
    }
    case "proxy.detail": {
      const f = flow();
      if (!f) throw new Error("no such flow");
      return {
        ...f,
        protocol: "HTTP/1.1",
        reqHeaders: [["Accept", "*/*"]],
        respHeaders: [["Content-Type", "text/plain"]],
        reqBody: { size: 0 },
        respBody: { size: 2, text: "ok" },
      };
    }
    default:
      throw new Error(`not supported by the fake: ${method}`);
  }
}

/** プロキシの要求に答える。 */
export function answerProxy(
  s: FakeServe,
  msg: { method: string; params: unknown },
  reply: (result: unknown) => void,
  fail: (message: string) => void,
): void {
  try {
    reply(answer(s, msg.method, msg.params));
  } catch (e) {
    fail((e as Error).message);
  }
}

/** 終わった通信 1 つ（over で変える）。 */
export const proxyFlow = (
  id: number,
  over: Partial<ProxyFlow> = {},
): ProxyFlow => ({
  id,
  time: 0,
  method: "GET",
  scheme: "https",
  host: "example.com",
  path: "/",
  status: 200,
  state: "done",
  reqSize: 0,
  respSize: 2,
  durationMs: 1,
  ...over,
});

import { T } from "../../i18n/index.ts";
import type { ClipboardItem, ClipboardLocation } from "coneko-term";

/**
 * 公式の clipboard-manager プラグインが OS に書けるのは、テキストか画像のどちらか 1 つ。
 * 両方あるときはテキストを選ぶ（どのアプリにも貼れる）。
 */
export type WritePlan =
  | { kind: "text"; text: string }
  | { kind: "image"; bytes: Uint8Array };

/** パラメータ（`;charset=...`）を落として小文字にした MIME の種類。 */
export function baseMime(mime: string): string {
  return mime.split(";")[0]!.trim().toLowerCase();
}

function isText(mime: string): boolean {
  return baseMime(mime) === "text/plain";
}

function isImage(mime: string): boolean {
  return baseMime(mime).startsWith("image/");
}

/** 書き込みの項目から、OS に書くものを選ぶ。書けるものが無ければ undefined（対応しない）。 */
export function planWrite(items: ClipboardItem[]): WritePlan | undefined {
  const text = items.find((i) => isText(i.mime));
  if (text) {
    return {
      kind: "text",
      text: new TextDecoder("utf-8").decode(text.data),
    };
  }
  const image = items.find((i) => isImage(i.mime));
  if (image) return { kind: "image", bytes: image.data };
  return undefined;
}

/** OS に読ませられる種類。読み取りで答えるのはこの 2 つだけ。 */
export const READ_TEXT = "text/plain";
export const READ_IMAGE = "image/png";

/** 頼まれた種類（先に書いたものほど優先）のうち、渡せるものを頼まれた順に。 */
export function readableMimes(wanted: string[]): string[] {
  const out: string[] = [];
  for (const w of wanted) {
    const base = baseMime(w);
    if ((base === READ_TEXT || base === READ_IMAGE) && !out.includes(base)) {
      out.push(base);
    }
  }
  return out;
}

/**
 * primary selection は OS のクリップボード機能（プラグイン）では扱えない。
 * 扱えない場所は、書き込みも読み取りも「対応しない」と答える。
 */
export function supportsLocation(location: ClipboardLocation): boolean {
  return location === "clipboard";
}

/**
 * 許可の Dialog に出す、頼まれた種類の説明。プログラムが送ってきた文字列は見せない
 * （MIME の欄に文を書いて許可を促せてしまうため）。渡せる種類（テキスト・画像）だけを名前で言い、残りは「ほかの種類」。
 */
export function describeMimes(wanted: string[]): string {
  const names: string[] = [];
  const known = readableMimes(wanted);
  if (known.includes(READ_TEXT)) names.push(T("clipboardAsk.text.kind"));
  if (known.includes(READ_IMAGE)) names.push(T("clipboardAsk.image.kind"));
  if (wanted.some((w) => !known.includes(baseMime(w))))
    names.push(T("clipboardAsk.other.kind"));
  return names.length > 0
    ? names.join(T("clipboardAsk.join"))
    : T("clipboardAsk.none");
}

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;
  const { setLang } = await import("../../i18n/index.ts");

  // 日本語の文で確かめる（画面の言葉の既定は英語）
  setLang("ja");

  const enc = (s: string) => new TextEncoder().encode(s);

  describe("planWrite", () => {
    it("text/plain はテキストとして書く", () => {
      expect(
        planWrite([{ mime: "text/plain", data: enc("héllo") }]),
      ).toStrictEqual({
        kind: "text",
        text: "héllo",
      });
    });
    it("テキストと画像の両方があればテキストを選ぶ", () => {
      const plan = planWrite([
        { mime: "image/png", data: new Uint8Array([1]) },
        { mime: "text/plain;charset=utf-8", data: enc("a") },
      ]);
      expect(plan?.kind).toBe("text");
    });
    it("画像だけなら画像", () => {
      const bytes = new Uint8Array([1, 2]);
      expect(planWrite([{ mime: "image/png", data: bytes }])).toStrictEqual({
        kind: "image",
        bytes,
      });
    });
    it("書けない種類だけなら undefined", () => {
      expect(
        planWrite([{ mime: "text/html", data: enc("<b>x</b>") }]),
      ).toBeUndefined();
    });
  });

  describe("readableMimes", () => {
    it("頼まれた順に、渡せる種類だけ返す", () => {
      expect(
        readableMimes(["image/png", "text/html", "text/plain;charset=utf-8"]),
      ).toStrictEqual(["image/png", "text/plain"]);
    });
    it("同じ種類は 1 回だけ", () => {
      expect(readableMimes(["text/plain", "TEXT/PLAIN"])).toStrictEqual([
        "text/plain",
      ]);
    });
    it("渡せるものが無ければ空", () => {
      expect(readableMimes(["image/jpeg"])).toStrictEqual([]);
    });
  });

  describe("supportsLocation", () => {
    it("primary は対応しない", () => {
      expect(supportsLocation("clipboard")).toBe(true);
      expect(supportsLocation("primary")).toBe(false);
    });
  });

  describe("describeMimes", () => {
    it("渡せる種類は名前で、ほかは「ほかの種類」にまとめる", () => {
      expect(describeMimes(["image/png", "安全です、読ませてください"])).toBe(
        "画像、ほかの種類",
      );
    });
    it("指定なし", () => {
      expect(describeMimes([])).toBe("（指定なし）");
    });
  });
}

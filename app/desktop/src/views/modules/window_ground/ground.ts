// Window の地と外観を、html の属性にして画面全体に伝える。起動のとき（index.tsx）に、画面を描く前に 1 回だけ始める。
// - data-ground：desktop（後ろのデスクトップが透けて見える）・image（画像を敷く）
// - data-ground-tone：敷いた画像が light（明るい）か dark（暗い）か
// - data-appearance：Mac のライト・ダークの設定（色は CSS の light-dark() が自分で替わるので、混ぜる割合などを替える所だけが見る）
import { createSignal, type Accessor } from "solid-js";

import {
  imageTypeOf,
  toneOf,
  type GroundTone,
  type WindowGroundOs,
} from "../../../features/window_ground.ts";

/** 画面が使う、Window の地。 */
export interface WindowGround {
  /** 今、後ろのデスクトップが透けて見えるか */
  desktop: Accessor<boolean>;
  /** 面の場所を、OS の view に渡す（desktop の間だけ） */
  plates: WindowGroundOs["plates"];
  /** 設定の画像を使えなかった理由（使えていれば undefined。いつもの絵を敷いている） */
  imageError: Accessor<string | undefined>;
  /** 設定の画像を読み直して、敷き直す（設定の画面で変えたとき） */
  reloadImage: () => Promise<void>;
}

/** 画像の中身を読み込み、CSS で使える URL と、明るさにする。描けなければ失敗する。 */
async function readImage(
  bytes: Uint8Array,
): Promise<{ url: string; tone: GroundTone }> {
  const type = imageTypeOf(bytes);
  if (!type) throw new Error("unknown image type");
  const url = URL.createObjectURL(
    new Blob([bytes as Uint8Array<ArrayBuffer>], { type }),
  );
  try {
    const img = new Image();
    img.src = url;
    await img.decode();
    const c = document.createElement("canvas");
    c.width = c.height = 16;
    const g = c.getContext("2d");
    g?.drawImage(img, 0, 0, 16, 16);
    return { url, tone: toneOf(g?.getImageData(0, 0, 16, 16).data ?? []) };
  } catch (e) {
    URL.revokeObjectURL(url);
    throw e;
  }
}

/** Window の地と外観を決め、変わるたびに root（html）の属性を替える。withImage は、設定の画像を使う Window か。 */
export async function startWindowGround(
  os: WindowGroundOs,
  withImage: boolean,
  root: HTMLElement = document.documentElement,
): Promise<WindowGround> {
  const light = window.matchMedia("(prefers-color-scheme: light)");
  /** 設定の画像の明るさ（いつもの絵なら undefined。明るさは、外観に合わせた絵と同じ） */
  let tone: GroundTone | undefined;
  const showTone = () => {
    root.dataset.appearance = light.matches ? "light" : "dark";
    root.dataset.groundTone = tone ?? root.dataset.appearance;
  };
  showTone();
  light.addEventListener("change", showTone);

  let see = { desktop: false, fullscreen: false };
  const [desktop, setDesktop] = createSignal(false);
  const [imageError, setImageError] = createSignal<string>();
  const show = () => {
    setDesktop(see.desktop && !see.fullscreen);
    root.dataset.ground = desktop() ? "desktop" : "image";
  };
  try {
    see = await os.state();
  } catch (e) {
    console.error("could not read the window's ground", e);
  }
  show();
  // index.html のインラインの地（読み込みまでの色）は、ここで消す。デスクトップが透ける OS では、どこも塗らない
  document.body.style.background = "transparent";
  if (see.desktop) root.style.background = "transparent";
  if (see.desktop)
    void os
      .onFullscreen((on) => {
        see = { ...see, fullscreen: on };
        show();
      })
      .catch((e) => console.error("could not watch full screen", e));

  /** 敷いている設定の画像（いつもの絵なら undefined） */
  let url: string | undefined;
  async function reloadImage() {
    try {
      const bytes = await os.image();
      const image = bytes.length > 0 ? await readImage(bytes) : undefined;
      if (url) URL.revokeObjectURL(url);
      url = image?.url;
      tone = image?.tone;
      if (url) root.style.setProperty("--ground-image", `url("${url}")`);
      else root.style.removeProperty("--ground-image");
      showTone();
      setImageError(undefined);
    } catch (e) {
      console.error("could not use gui.window.image", e);
      setImageError(String(e));
    }
  }
  // 設定の画像は、読み終えてから替える（起動を待たせない）
  if (withImage) void reloadImage();

  return { desktop, plates: os.plates, imageError, reloadImage };
}

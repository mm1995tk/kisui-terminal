# kisui の Window を GPUI で書く試作

製品ではない。続けるかを決めるための、使い捨ての試作。根の workspace にも、CI にも入れていない。

- `src/main.rs`：Window、左の面、ペインの帯、メニュー、2 つのペインにまたがる一覧（`cmd-k`）
- `src/terminal.rs`：ターミナル（画面の状態は coneko-term の Rust の crate、描くのは GPUI）
- `src/native.rs`：macOS の view（`NSGlassEffectView` と `WKWebView`）を GPUI の `NativeView` で置く
- `bench/`：今の kisui との比べ方

```sh
cd proto/gpui
cargo run --release
```

環境変数は `src/main.rs` の先頭。ブラウザとリキッドグラスは macOS だけ。Linux では、その所が色だけになる。

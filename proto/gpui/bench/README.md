# 今の kisui との比べ方

同じ Mac（か同じ VM）で、Window とターミナルの Pane を同じ大きさにし、同じ字（JetBrains Mono 11px）で測る。

| 測るもの | ターミナルでしておくこと | 測る |
| --- | --- | --- |
| キーを打ってから表示まで | `printf '\e[?25l'; cat`（カーソルの点滅を数えないように隠す） | `measure key <pid> 100` |
| スクロール | `seq 1 5000 \| sed 's/$/ 日本語 The quick brown fox jumps over the lazy dog/'` | `measure scroll <pid> 10` |
| 大量の出力 | `/tmp/big.txt`（20 万行）を `cat` する行を、Enter の手前まで打つ | `measure burst <pid>` |

- `measure` は [measure.swift](measure.swift)。外から画面を見て測るので、どちらにも同じやり方で使える。
- CPU は、測る前と後で、関わるプロセスの `ps -o time=` を引き算する。kisui は、本体・`com.apple.WebKit.*`・`kisui serve` を足す。
- 試作のターミナルは PTY を自分で持ち、kisui は `kisui serve` を通る。キーの遅れには、その差も入る。

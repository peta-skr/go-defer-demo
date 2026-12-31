# go-defer-demo

Goの `defer` について書いたZennの記事のサンプルコード。記事ごとにフォルダを分けている。

go1.27.3（windows/amd64）で動作を確認した。

## 03-compiler-conditions

`defer` の実装方式には `open-coded`、`stack-allocated`、`heap-allocated` の3つがある。コンパイラがどれを選ぶかを、`-d=defer` フラグの出力で確かめる。記事は準備中。

| フォルダ | 確かめること |
|---|---|
| `modes` | ループの内か外か、個数がいくつかで方式が変わること |
| `boundary` | `defer` が8個の関数と9個の関数で方式が変わること |

```sh
cd 03-compiler-conditions
go run -gcflags="-d=defer" ./modes/
go run -gcflags="-d=defer" ./boundary/
```

コンパイラの判定が先に表示され、そのあとにプログラムの出力が続く。

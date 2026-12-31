# go-defer-demo

Goの `defer` が、いつ何を評価し、コンパイラにどの方式で実装され、panicとrecoverでどう動くかを、実行結果とコンパイラの出力で確かめるための小さなサンプル集。Zennの記事に載せたコードをまとめている。

go1.27.3（windows/amd64）で動作を確認した。

## サンプルと記事

| ディレクトリ | 確かめること | 記事 |
|---|---|---|
| `registry` | 引数とクロージャの評価のタイミング、通らなかった `defer`、ループでの登録 | [deferの動き][1] |
| `eval` | 関数値の差し替え、値レシーバとポインタレシーバの違い | [deferの動き][1] |
| `pitfalls` | 経過時間の計測、ループ内の `defer`、`trace()()`、`runtime.Goexit` | [deferの動き][1] |
| `nildefer` | `nil` の関数値を `defer` したときのpanic | [deferの動き][1] |
| `intro` | panicで抜けても後始末が呼ばれること | [deferの動き][1] |
| `otherpanic` | 別のgoroutineのpanicは `main` のrecoverで止まらないこと | [deferの動き][1] |
| `fatal` / `fatalfix` | `log.Fatal` では後始末が呼ばれないことと、その直し方 | [deferの動き][1] |
| `modes` | 3つの実装方式（open-coded / stack-allocated / heap-allocated）の判定 | [3つの実装方式][2] |
| `panicframes` | 方式の違う `defer` が混ざった状態でのpanic | [panicでも実行される仕組み][3] |
| `03-compiler-conditions/modes` | 同じ `defer` でも、ループの内か外か、個数がいくつかで方式が変わること | 準備中 |
| `03-compiler-conditions/boundary` | `defer` が8個と9個で方式が変わること | 準備中 |
| `recover` | recoverが効く場所と、名前付き戻り値の書き換え | 準備中 |

[1]: https://zenn.dev/wakame_atsushi/articles/8c45ac07bac534
[2]: https://zenn.dev/wakame_atsushi/articles/f2f7512d5e0f87
[3]: https://zenn.dev/wakame_atsushi/articles/d2935554b303fd

`03-compiler-conditions` は、コンパイラが方式を選ぶ条件を扱う記事のコードをまとめたフォルダ。

## 動かし方

```sh
go run ./registry
```

`nildefer`、`otherpanic`、`fatal`、`fatalfix`、`panicframes` は、異常終了するところまで含めて確かめるサンプルなので、0以外の終了コードで終わる。

コンパイラがどの方式を選んだかは、次のコマンドで表示できる。

```sh
cd 03-compiler-conditions
go build -gcflags="-d=defer" ./...
```

`go vet ./...` は `pitfalls` の `time.Since` の行を警告する。経過時間を正しく測れない書き方の例として、わざと残している。

package main

import "fmt"

// 関数値そのものも defer 文の時点で評価され、保存される
func reassign() {
	f := func() { fmt.Println("  最初の f") }
	defer f()
	f = func() { fmt.Println("  差し替えた f") }
	fmt.Println("  return 直前の f:")
	f()
}

type counter struct {
	n int
}

func (c counter) byValue() {
	fmt.Println("  値レシーバが見た n:", c.n)
}

func (c *counter) byPointer() {
	fmt.Println("  ポインタレシーバが見た n:", c.n)
}

// レシーバも defer 文の時点で評価され、保存される
// ポインタ変数を別のインスタンスへ向け直しても、保存済みの古いアドレスが使われる
func receiverEvalTiming() {
	p := &counter{n: 1}
	defer p.byPointer()  // このときの p（&counter{n: 1}）が保存される
	p = &counter{n: 999} // 別のインスタンスへ向け直す
	fmt.Println("  return 直前の p.n:", p.n)
}

// 保存された中身が、値レシーバとポインタレシーバで違う
func receiverKind() {
	c := counter{n: 1}
	defer c.byValue()   // counter{n: 1} のコピーが保存される
	defer c.byPointer() // &c が保存される
	c.n = 100
	fmt.Println("  return 直前の n:", c.n)
}

func main() {
	fmt.Println("=== 関数値の差し替え ===")
	reassign()

	fmt.Println("\n=== レシーバの評価タイミング ===")
	receiverEvalTiming()

	fmt.Println("\n=== 保存された中身の違い ===")
	receiverKind()
}

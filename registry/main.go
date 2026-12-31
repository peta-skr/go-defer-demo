package main

import "fmt"

// 引数はその場で評価され、保存される
func evalTiming() {
	i := 0
	defer fmt.Println("defer が見た i:", i) // ここで i の値 0 が保存される
	i = 100
	fmt.Println("return 直前の i:", i)
}

// クロージャの本体が読む変数は保存されない（呼び出し時に読まれる）
// evalTiming と同じ i の動きで、出力が 0 ではなく 100 になる
func closureTiming() {
	i := 0
	defer func() { fmt.Println("クロージャが見た i:", i) }()
	i = 100
}

// defer 文に到達しなければ登録されない
func conditional(register bool) {
	if register {
		defer fmt.Println("  登録された")
	}
	fmt.Println("  本体の処理")
}

// ループで回した回数だけ積まれ、逆順に消化される
func loop() {
	for i := 1; i <= 3; i++ {
		defer fmt.Println("  消化:", i)
	}
	fmt.Println("  ループ終了")
}

func main() {
	fmt.Println("=== 引数の評価タイミング ===")
	evalTiming()

	fmt.Println("\n=== クロージャの中で読む形 ===")
	closureTiming()

	fmt.Println("\n=== 到達しないと登録されない ===")
	fmt.Println("conditional(true):")
	conditional(true)
	fmt.Println("conditional(false):")
	conditional(false)

	fmt.Println("\n=== ループで積まれる ===")
	loop()
}

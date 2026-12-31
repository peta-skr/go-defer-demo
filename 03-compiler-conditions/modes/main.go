package main

// 1つ上のフォルダで go build -gcflags="-d=defer" ./... を実行すると、3方式の判定を表示できる。
// 記事がこのファイルの行番号を引いているので、行をずらさないこと。

import "fmt"

// openCodedCandidate: ループの外にある defer が2個 → open-coded
func openCodedCandidate(x int) {
	defer fmt.Println("A")
	if x > 0 {
		defer fmt.Println("B")
	}
	fmt.Println("body", x)
}

// loopDefer: ループ内の defer → heap-allocated
func loopDefer(n int) {
	for i := 0; i < n; i++ {
		defer fmt.Println("loop", i)
	}
}

// manyDefers: defer が9個（上限の8個を超える）→ stack-allocated
func manyDefers() {
	defer fmt.Println(1)
	defer fmt.Println(2)
	defer fmt.Println(3)
	defer fmt.Println(4)
	defer fmt.Println(5)
	defer fmt.Println(6)
	defer fmt.Println(7)
	defer fmt.Println(8)
	defer fmt.Println(9)
}

func main() {
	openCodedCandidate(1)
	loopDefer(3)
	manyDefers()
}

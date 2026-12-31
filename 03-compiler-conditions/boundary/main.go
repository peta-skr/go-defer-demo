package main

// defer 8個ちょうどと9個の境界を確かめる。
// 1つ上のフォルダで go build -gcflags="-d=defer" ./... を実行すると、
//   exactly8 の全8個 → open-coded defer
//   exactly9 の全9個 → stack-allocated defer（9個目だけでなく全部）
// になることを確認できる。
//
// 記事がこのファイルの行番号を引いているので、
// 行をずらさないこと。

import "fmt"

func exactly8() {
	defer fmt.Println(1)
	defer fmt.Println(2)
	defer fmt.Println(3)
	defer fmt.Println(4)
	defer fmt.Println(5)
	defer fmt.Println(6)
	defer fmt.Println(7)
	defer fmt.Println(8)
	fmt.Println("body8")
}

func exactly9() {
	defer fmt.Println(1)
	defer fmt.Println(2)
	defer fmt.Println(3)
	defer fmt.Println(4)
	defer fmt.Println(5)
	defer fmt.Println(6)
	defer fmt.Println(7)
	defer fmt.Println(8)
	defer fmt.Println(9)
	fmt.Println("body9")
}

func main() {
	exactly8()
	exactly9()
}

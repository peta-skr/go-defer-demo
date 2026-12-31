package main

import "fmt"

// 2つの方式の defer が混ざった状態で panic する。後始末は c → 2 → 1 → 0 の順に呼ばれる
func main() {
	a()
}

func a() {
	for i := 0; i < 3; i++ {
		defer fmt.Println(i) // ループ内なので _defer を使う方式
	}
	c()
}

func c() {
	defer fmt.Println("c") // open-coded
	panic("c で失敗")
}

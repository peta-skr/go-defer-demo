package main

import "fmt"

// panic で抜けても後始末は呼ばれる
func work(n int) {
	defer fmt.Println("後始末")

	fmt.Println("処理開始")
	if n == 0 {
		panic("想定外の入力")
	}
	fmt.Println("処理終了")
}

func main() {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println("recover:", r)
		}
	}()
	work(0)
}

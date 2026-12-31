// 別の goroutine の panic は main の recover では止まらない（プログラムは異常終了する）
package main

import "fmt"

func main() {
	defer func() {
		fmt.Println("main の recover:", recover())
	}()

	go func() {
		panic("別の goroutine の panic")
	}()

	select {} // main をここで待たせる
}

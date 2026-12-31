package main

import "fmt"

func main() {
	var f func()
	defer f() // ここでは panic しない
	fmt.Println("本体の処理")
}

// 関数値が nil のとき、panic は defer 文の実行時ではなく呼び出し時に起きる（プログラムは異常終了する）。
// 記事のコードと行番号をそろえるため、説明のコメントは末尾に置いている（スタックトレースが 9 行目の } を指す）。

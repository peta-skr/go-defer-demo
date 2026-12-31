// 実務で踏みやすい defer の挙動
package main

import (
	"fmt"
	"runtime"
	"time"
)

// 引数で渡した経過時間は defer の行の時点で測られる
func elapsed() {
	start := time.Now()
	defer fmt.Println("  引数で渡した経過時間:", time.Since(start).Round(10*time.Millisecond))
	defer func() {
		fmt.Println("  クロージャで測った経過時間:", time.Since(start).Round(10*time.Millisecond))
	}()
	time.Sleep(50 * time.Millisecond)
}

// ループ内の defer は関数を抜けるまで呼ばれない
func loopResource() {
	for i := 0; i < 3; i++ {
		fmt.Println("  open", i)
		defer fmt.Println("  close", i)
	}
	fmt.Println("  ループ終了")
}

// ループの本体を関数で包むと、1周ごとに後始末が呼ばれる
func loopResourceFixed() {
	for i := 0; i < 3; i++ {
		func() {
			fmt.Println("  open", i)
			defer fmt.Println("  close", i)
		}()
	}
	fmt.Println("  ループ終了")
}

// 関数を返す関数を defer すると、最後の呼び出しだけが遅延される
func trace(name string) func() {
	fmt.Println("  enter", name)
	return func() { fmt.Println("  leave", name) }
}

func traced() {
	defer trace("traced")()
	fmt.Println("  本体の処理")
}

// runtime.Goexit() でも後始末は呼ばれる
func goexit() {
	done := make(chan struct{})
	go func() {
		defer close(done)
		defer fmt.Println("  後始末")
		runtime.Goexit()
		fmt.Println("  ここは実行されない")
	}()
	<-done
}

func main() {
	fmt.Println("=== 経過時間: 引数とクロージャ ===")
	elapsed()
	fmt.Println("\n=== ループ内の defer ===")
	loopResource()
	fmt.Println("\n=== ループの本体を関数で包む ===")
	loopResourceFixed()
	fmt.Println("\n=== 関数を返す関数を defer する ===")
	traced()
	fmt.Println("\n=== runtime.Goexit ===")
	goexit()
}

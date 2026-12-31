package main

import "fmt"

// ---- recover() を呼ぶ場所 ----

func helper() any {
	return recover()
}

// 遅延関数から recover() を直接呼ぶ。受け止める
func direct() {
	defer func() {
		fmt.Println("直接呼ぶ:", recover())
	}()
	panic("boom")
}

// 遅延関数から helper を呼び、その中で recover() を呼ぶ。受け止めない
func viaHelper() {
	defer func() {
		fmt.Println("helper 経由:", helper())
	}()
	panic("boom")
}

// helper そのものを defer する。受け止める
func deferHelper() {
	defer helper()
	panic("boom")
}

// recover() そのものを defer する。受け止めない
func deferRecover() {
	defer recover()
	panic("boom")
}

// stopped は f を呼び、f の中で panic が受け止められたかを返す
func stopped(f func()) (ok bool) {
	defer func() {
		ok = recover() == nil
	}()
	f()
	return
}

// ---- 戻り値の名前 ----

func named() (n int) {
	defer func() {
		n *= 7
	}()
	return 6
}

func unnamed() int {
	n := 6
	defer func() {
		n *= 7
	}()
	return n
}

func namedErr() (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("recovered: %v", r)
		}
	}()
	panic("inner failure")
}

// panic の後ろに return を置けるように、条件を変数にしている
var alwaysTrue = true

func unnamedErr() error {
	var err error
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("recovered: %v", r)
		}
	}()
	if alwaysTrue {
		panic("inner failure")
	}
	return err
}

func main() {
	fmt.Println("=== recover() を呼ぶ場所 ===")
	fmt.Println("受け止めたか:", stopped(direct))
	fmt.Println("受け止めたか:", stopped(viaHelper))
	fmt.Println("defer helper() は受け止めたか:", stopped(deferHelper))
	fmt.Println("defer recover() は受け止めたか:", stopped(deferRecover))

	fmt.Println("\n=== 名前付き戻り値の書き換え ===")
	fmt.Println("named()   =", named())
	fmt.Println("unnamed() =", unnamed())

	fmt.Println("\n=== panic で抜けたときの戻り値 ===")
	fmt.Println("namedErr()   =", namedErr())
	fmt.Println("unnamedErr() =", unnamedErr())
}

package main

import (
	"errors"
	"fmt"
	"log"
)

// 処理と defer を別の関数に移すと、log.Fatal の前に後始末が呼ばれる
func run() error {
	defer fmt.Println("後始末")
	return errors.New("致命的なエラー")
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

// log.Fatal は os.Exit(1) を呼ぶので、後始末は呼ばれない
package main

import (
	"fmt"
	"log"
)

func main() {
	defer fmt.Println("後始末")
	log.Fatal("致命的なエラー")
}

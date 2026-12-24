package main

import (
	"fmt"
	"os"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("用法： weekly-cli <目录>")
		return
	}
	dir := os.Args[1]
	fmt.Println("要分析的目录：", dir)
}

package main

import (
	"flag"
	"fmt"
	"strings"
)

// 简单的小工具：跟世界打个招呼，顺便把传进来的词挨个回显一遍。
// 没传参数就只说一句你好，传了就逐条列出来。
func main() {
	name := flag.String("name", "", "想对谁说你好，不填就默认对世界")
	flag.Parse()

	who := *name
	if who == "" {
		who = "世界"
	}
	fmt.Printf("你好，%s！\n", who)

	args := flag.Args()
	if len(args) == 0 {
		fmt.Println("（没带别的参数，那就到这吧）")
		return
	}

	fmt.Printf("你一共传了 %d 个词：\n", len(args))
	for i, w := range args {
		fmt.Printf("  %d. %s\n", i+1, strings.TrimSpace(w))
	}
}

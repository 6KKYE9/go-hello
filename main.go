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

	for _, line := range greet(flag.Args(), *name) {
		fmt.Println(line)
	}
}

// greet 生成要打印的问候内容，单独抽出来是为了能直接测，不依赖标准输出。
func greet(args []string, name string) []string {
	who := name
	if who == "" {
		who = "世界"
	}
	out := []string{fmt.Sprintf("你好，%s！", who)}

	if len(args) == 0 {
		out = append(out, "（没带别的参数，那就到这吧）")
		return out
	}

	out = append(out, fmt.Sprintf("你一共传了 %d 个词：", len(args)))
	for i, w := range args {
		out = append(out, fmt.Sprintf("  %d. %s", i+1, strings.TrimSpace(w)))
	}
	return out
}

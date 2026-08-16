package main

import (
	"strings"
	"testing"
)

func TestGreet(t *testing.T) {
	cases := []struct {
		name string
		args []string
		who  string
		want []string
	}{
		{"默认对世界", nil, "", []string{"你好，世界！", "（没带别的参数，那就到这吧）"}},
		{"指定名字", nil, "小明", []string{"你好，小明！", "（没带别的参数，那就到这吧）"}},
		{"带参数", []string{"a", "b"}, "", []string{"你好，世界！", "你一共传了 2 个词：", "  1. a", "  2. b"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := greet(c.args, c.who)
			if strings.Join(got, "\n") != strings.Join(c.want, "\n") {
				t.Fatalf("greet(%v,%q)=\n%v\nwant\n%v", c.args, c.who, got, c.want)
			}
		})
	}
}

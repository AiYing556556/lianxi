package main

import (
	"fmt"
	"strings"
)

func main() {
	sentence := "git go map go git go" // 固定输入句子，暂时不用从键盘读取
	words := strings.Fields(sentence)  // 按空白拆成单词切片 []string
	counts := make(map[string]int)     // 创建一个可以写入的空 map：key 是单词，value 是次数

	// TODO 1：遍历 words，每遇到一个单词，就把 counts 里对应的次数加 1
	for _, word := range words {
		counts[word]++
	}

	// TODO 2：输出总单词数 len(words) 和不同单词的种类数 len(counts)
	fmt.Printf("%d\n", len(words))
	fmt.Printf("%d\n", len(counts))

	// TODO 3：遍历 counts，输出每个单词及它出现的次数
	for word, count := range counts {
		fmt.Println(word, count)
	}
}

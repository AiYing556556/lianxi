package main

import (
	"fmt"
	"strings"
)

func countWord(words []string) map[string]int {
	counts := make(map[string]int)
	for _, word := range words {
		counts[word]++
	}
	return counts
}

func main() {
	sentence := "git go map go git go" // 固定输入句子，暂时不用从键盘读取
	words := strings.Fields(sentence)  // 按空白拆成单词切片 []string

	// TODO 1：调用 countWord，把 words 传进去，返回统计好的 map
	counts := countWord(words)

	// TODO 2：输出总单词数 len(words) 和不同单词的种类数 len(counts)
	fmt.Printf("%d\n", len(words))
	fmt.Printf("%d\n", len(counts))

	// TODO 3：遍历 counts，输出每个单词及它出现的次数
	for word, count := range counts {
		fmt.Println(word, count)
	}
}

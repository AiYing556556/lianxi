package main

import (
	"fmt"
	"os"            // 用来读取命令行参数、目录和文件
	"path/filepath" // 用来安全拼接目录和文件名
	"strings"       // 用来判断字符串后缀、统计换行、转换大小写
	"unicode"       // 用来判断一个字符是不是空白字符
)

func countLines(text string) int {
	if text == "" {
		return 0
	}
	lines := strings.Count(text, "\n")
	if !strings.HasSuffix(text, "\n") {
		lines++
	}
	return lines
}

func countChars(text string) int {
	chars := 0
	for _, r := range text {
		if !unicode.IsSpace(r) {
			chars++
		}
	}
	return chars
}

func main() {
	if len(os.Args) < 2 {
		fmt.Println("用法： weekly-cli <目录>")
		return
	}
	dir := os.Args[1]
	entries, err := os.ReadDir(dir)
	if err != nil {
		fmt.Println("读取目录失败:", err)
		return
	}
	fileCount := 0
	totalLines := 0
	totalChars := 0
	for _, entry := range entries { // 遍历目录里的每个条目（文件或子目录）
		if entry.IsDir() { // 如果是子目录，先跳过；我们暂时只看当前目录的文件
			continue
		}
		name := entry.Name() // 取出文件名字符串
		if strings.HasSuffix(strings.ToLower(name), ".md") {
			fullPath := filepath.Join(dir, name)
			data, err := os.ReadFile(fullPath)
			if err != nil {
				fmt.Println("读取文件失败", err)
				continue
			}
			fileCount++
			text := string(data)

			totalLines += countLines(text)
			totalChars += countChars(text)
		}
	}
	fmt.Println("Markdown 文件数", fileCount)
	fmt.Println("总行数：", totalLines)
	fmt.Println("非空白字符数", totalChars)
}

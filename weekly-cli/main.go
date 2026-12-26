package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"unicode"
)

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

			lines := strings.Count(text, "\n")
			if text != "" && !strings.HasSuffix(text, "\n") {
				lines++
			}
			totalLines += lines

			for _, r := range text {
				if !unicode.IsSpace(r) {
					totalChars++
				}
			}
		}

	}
	fmt.Println("Markdown 文件数", fileCount)
	fmt.Println("总行数：", totalLines)
	fmt.Println("非空白字符数", totalChars)
}

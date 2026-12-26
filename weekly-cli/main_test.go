package main // 测试文件和被测代码同属 main 包，可以直接调用包内函数

import "testing" // Go 标准库的测试工具

// 测试 countLines 的行数统计
func TestCountLines(t *testing.T) {
	if got := countLines(""); got != 0 { // 空文本应该是 0 行
		t.Errorf("countLines(空串) = %d, 期望 0", got)
	}
	if got := countLines("hello"); got != 1 { // 没换行的单行算 1 行
		t.Errorf("countLines(\"hello\") = %d, 期望 1", got)
	}
	if got := countLines("hello\n"); got != 1 { // 末尾有换行符仍算 1 行
		t.Errorf("countLines(\"hello\\n\") = %d, 期望 1", got)
	}
	if got := countLines("a\nb"); got != 2 { // 中间换行、末尾没换行：2 行
		t.Errorf("countLines(\"a\\nb\") = %d, 期望 2", got)
	}
	if got := countLines("a\nb\n"); got != 2 { // 两行、末尾有换行：仍是 2 行
		t.Errorf("countLines(\"a\\nb\\n\") = %d, 期望 2", got)
	}
}

// 测试 countChars 的非空白字符统计
func TestCountChars(t *testing.T) {
	if got := countChars(""); got != 0 { // 空串没有字符
		t.Errorf("countChars(空串) = %d, 期望 0", got)
	}
	if got := countChars(" \t\n"); got != 0 { // 空格、制表、换行都不算
		t.Errorf("countChars(空白) = %d, 期望 0", got)
	}
	if got := countChars("你 好 a"); got != 3 { // "你"、"好"、"a" 三个非空白字符
		t.Errorf("countChars(\"你 好 a\") = %d, 期望 3", got)
	}
	if got := countChars("a! b"); got != 3 { // "a"、"!"、"b" 三个非空白字符
		t.Errorf("countChars(\"a! b\") = %d, 期望 3", got)
	}
}

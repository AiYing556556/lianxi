package main

import "fmt"

func main() {
	var n int

	fmt.Println("input the numble of students: ")
	if _, err := fmt.Scan(&n); err != nil || n <= 0 {
		fmt.Println("error")
		return
	}

	scores := make([]int, n)

	fmt.Printf("输入%d名同学得成绩: \n", n)
	for i := 0; i < n; i++ {
		if _, err := fmt.Scan(&scores[i]); err != nil {
			fmt.Println("error")
			return
		}
	}

	sum := 0
	for _, v := range scores {
		sum += v
	}
	fmt.Printf("%d\n", sum)
}

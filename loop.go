package main

import "fmt"

func main() {
	sum := 0
	for i := 0; i < 5; i++ {
		sum = sum + i //เก็บค่าไว้ที่ sum หรือ เขียบนลบรูป sum += i
		fmt.Println("i: ", i, "sum: ", sum)
	}
	fmt.Println("All sum: ", sum)

	//while loop จะใช้แค่
	// for i < 5; เพราะจะเป็น True เสมอ

}

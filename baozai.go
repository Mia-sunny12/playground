package main

import (
	"fmt"
	"math/rand"
	"time"
)

func main() {
	// 设置随机种子，确保每次运行结果不同
	rand.Seed(time.Now().UnixNano())

	fmt.Println("随机选取的7个数字（1-100）：")

	// 循环生成7个随机数
	for i := 0; i < 7; i++ {
		// 生成1-100之间的随机整数
		randomNum := rand.Intn(100) + 1
		fmt.Printf("第%d个数字: %d\n", i+1, randomNum)
	}
}

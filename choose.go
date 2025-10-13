package main

import (
	"fmt"
	"math/rand"
	"time"
)

func main() {
	names := []string{
		"王续烨", "尹伟", "王涵博", "王永泰", "肖之贤",
		"王佶睿", "赵东辉", "朱宾振", "王垚铭", "熊雄",
		"吴彦乔", "夏荣智", "杨朝芬", "赵文", "王福银",
		"殷祥铭", "仝雯静", "佟梓赫", "孙法学", "宋亚泽",
		"闫奥琪", "姚依妍", "张雨辰", "詹俊", "肖良望",
		"杨子俊", "叶文豪", "王桓烨",
	}

	if len(names) < 9 {
		fmt.Println("名单人数不足9人")
		return
	}

	rand.Seed(time.Now().UnixNano())

	selected := make([]string, 0, 9)
	usedIndices := make(map[int]bool)

	for len(selected) < 9 {

		index := rand.Intn(len(names))

		if !usedIndices[index] {
			usedIndices[index] = true
			selected = append(selected, names[index])
		}
	}

	fmt.Println("随机抽取的9人名单：")
	for i, name := range selected {
		fmt.Printf("%d. %s\n", i+1, name)
	}
}

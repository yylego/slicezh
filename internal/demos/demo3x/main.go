package main

import (
	"fmt"

	"github.com/yylego/slicezh"
)

func main() {
	// Demo: Random and mutation operations (随机和变更操作演示)

	// Random selection (随机选择)
	colors := []string{"red", "green", "blue", "yellow", "purple"}
	selectedColor := slicezh.Get随机取个元素(colors)
	fmt.Println("Random selection (随机选择):", selectedColor)

	// Shuffling slice in place (原地打乱切片)
	cards := []string{"A", "2", "3", "4", "5", "6", "7", "8", "9", "10", "J", "Q", "K"}
	fmt.Println("Before shuffling (打乱前):", cards)
	slicezh.Mut随机乱序元素(cards)
	fmt.Println("Shuffled (打乱后):", cards)

	// Reversing slice in place (原地翻转切片)
	sequence := []int{1, 2, 3, 4, 5}
	fmt.Println("Before reversing (翻转前):", sequence)
	slicezh.Mut翻转自身内容(sequence)
	fmt.Println("Reversed (翻转后):", sequence)
	// [5 4 3 2 1]

	// Get reversed new slice without changing the input (获取逆序新切片，不改变输入)
	letters := []string{"a", "b", "c", "d", "e"}
	reversed := slicezh.Get获取逆序新数组(letters)
	fmt.Println("Input unchanged (输入不变):", letters)
	// [a b c d e]
	fmt.Println("Reversed new slice (逆序新切片):", reversed)
	// [e d c b a]

	// Deduplication preserving sequence (保持顺序的去重)
	tags := []string{"go", "rust", "go", "python", "rust", "java", "go"}
	uniqueTags := slicezh.Get元素去重(tags)
	fmt.Println("Input tags (输入标签):", tags)
	fmt.Println("Unique tags (去重标签):", uniqueTags)
	// [go rust python java]

	// Finding elements (查找元素)
	scores := []int{85, 92, 78, 95, 88, 76}
	high, found := slicezh.Get首个满足条件的(scores, func(s int) bool {
		return s >= 90
	})
	if found {
		fmt.Println("First high score (首个高分):", high)
		// 92
	}

	// Contains and In checking (包含检查)
	fmt.Println("Contains 95 (包含95):", slicezh.Contains(scores, 95))
	// true
	fmt.Println("100 in scores (100在分数中):", slicezh.In(100, scores))
	// false
}

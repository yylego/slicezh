package main

import (
	"fmt"

	"github.com/yylego/slicezh"
)

func main() {
	// Demo: Basic slice operations (基础切片操作演示)

	// Filtering slice (过滤切片)
	nums := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	evens := slicezh.Get按条件过滤(nums, func(v int) bool {
		return v%2 == 0
	})
	fmt.Println("Even numbers (偶数):", evens) // [2 4 6 8 10]

	// Find first match (查找首个匹配)
	first, ok := slicezh.Get首个满足条件的(nums, func(v int) bool {
		return v > 5
	})
	fmt.Println("First > 5 (首个大于5):", first, ok) // 6 true

	// Contains check (包含检查)
	fmt.Println("Contains 5 (包含5):", slicezh.Contains(nums, 5)) // true
	fmt.Println("In slice (在切片中):", slicezh.In(5, nums))        // true

	// Reverse slice (翻转切片)
	strs := []string{"a", "b", "c", "d"}
	reversed := slicezh.Get获取逆序新数组(strs)
	fmt.Println("Reversed (逆序):", reversed) // [d c b a]

	// Transform slice (转换切片)
	doubled := slicezh.Get映射转换(nums[:5], func(v int) int {
		return v * 2
	})
	fmt.Println("Doubled (翻倍):", doubled) // [2 4 6 8 10]

	// Remove duplicates (去除重复)
	dups := []int{1, 2, 2, 3, 1, 4, 3, 5}
	unique := slicezh.Get元素去重(dups)
	fmt.Println("Unique (去重):", unique) // [1 2 3 4 5]

	// Slice to map (切片转Map)
	type Person struct {
		Name string
		Age  int
	}
	people := []Person{
		{Name: "Alice", Age: 20},
		{Name: "Bob", Age: 25},
	}
	peopleMap := slicezh.Get映射Map(people, func(p Person) string {
		return p.Name
	})
	fmt.Println("People map (人员映射):", peopleMap)

	// Random element (随机元素)
	random := slicezh.Get随机取个元素(nums)
	fmt.Println("Random element (随机元素):", random)
}

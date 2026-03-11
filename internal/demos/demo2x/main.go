package main

import (
	"fmt"

	"github.com/yylego/slicezh"
)

func main() {
	// Demo: Transform and mapping operations (转换和映射操作演示)

	// Transform int to string (整数转字符串)
	nums := []int{1, 2, 3, 4, 5}
	strs := slicezh.Get映射转换(nums, func(n int) string {
		return fmt.Sprintf("num-%d", n)
	})
	fmt.Println("Transformed (转换后):", strs)
	// [num-1 num-2 num-3 num-4 num-5]

	// Transform struct to value (结构体转值)
	type Product struct {
		Name  string
		Price float64
	}
	products := []Product{
		{Name: "Apple", Price: 1.5},
		{Name: "Banana", Price: 0.8},
		{Name: "Orange", Price: 2.0},
	}

	// Extract names (提取名称)
	names := slicezh.Get映射转换(products, func(p Product) string {
		return p.Name
	})
	fmt.Println("Product names (产品名称):", names)
	// [Apple Banana Orange]

	// Extract prices (提取价格)
	prices := slicezh.Get映射转换(products, func(p Product) float64 {
		return p.Price
	})
	fmt.Println("Product prices (产品价格):", prices)
	// [1.5 0.8 2]

	// Slice to map with struct (结构体切片转Map)
	productMap := slicezh.Get映射Map(products, func(p Product) string {
		return p.Name
	})
	fmt.Println("Product map (产品映射):", productMap)
	// map[Apple:{Apple 1.5} Banana:{Banana 0.8} Orange:{Orange 2}]

	// Chain operations (链式操作)
	// Filtering then transforming (先过滤后转换)
	filtered := slicezh.Get按条件过滤(products, func(p Product) bool {
		return p.Price > 1.0
	})
	expensive := slicezh.Get映射转换(filtered, func(p Product) string {
		return fmt.Sprintf("%s ($%.2f)", p.Name, p.Price)
	})
	fmt.Println("Expensive items (贵价商品):", expensive)
	// [Apple ($1.50) Orange ($2.00)]
}

[![GitHub Workflow Status (branch)](https://img.shields.io/github/actions/workflow/status/yylego/slicezh/release.yml?branch=main&label=BUILD)](https://github.com/yylego/slicezh/actions/workflows/release.yml?query=branch%3Amain)
[![GoDoc](https://pkg.go.dev/badge/github.com/yylego/slicezh)](https://pkg.go.dev/github.com/yylego/slicezh)
[![Coverage Status](https://img.shields.io/coveralls/github/yylego/slicezh/main.svg)](https://coveralls.io/github/yylego/slicezh?branch=main)
[![Supported Go Versions](https://img.shields.io/badge/Go-1.25+-lightgrey.svg)](https://go.dev/)
[![GitHub Release](https://img.shields.io/github/release/yylego/slicezh.svg)](https://github.com/yylego/slicezh/releases)
[![Go Report Card](https://goreportcard.com/badge/github.com/yylego/slicezh)](https://goreportcard.com/report/github.com/yylego/slicezh)

# slicezh

Go语言的 slice 操作函数，以中文编写，使用中文造车轮

---

<!-- TEMPLATE (ZH) BEGIN: LANGUAGE NAVIGATION -->
## 英文说明

[ENGLISH README](README.md)
<!-- TEMPLATE (ZH) END: LANGUAGE NAVIGATION -->

---

## 免责声明

使用中文编写 Go 代码在技术上可行，但在实际工程中极不推荐。这种做法不适用于任何正式或商业场景，采用它的团队或公司可能面临同行的轻视和行业的负面评价，在商业公司中尤其可能成为被业内议论的对象。该项目仅供学习和研究，请勿在正式工程中采用。

---

## 主要特性

🎯 **中文函数名**: 直观的中文命名切片操作
🔄 **过滤与查找**: 按条件过滤元素和查找首个匹配
🔀 **转换映射**: 将元素转换为新类型
🎲 **随机操作**: 随机取元素和打乱顺序
📋 **去除重复**: 去重并保持原始顺序
🗺️ **切片转Map**: 使用自定义键函数转换为 map

## 安装

```bash
go get github.com/yylego/slicezh
```

## 使用方法

### 基础切片操作

此示例演示过滤、查找、翻转、转换和去重等切片操作。

```go
package main

import (
	"fmt"

	"github.com/yylego/slicezh"
)

func main() {
	// 过滤切片
	nums := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	evens := slicezh.Get按条件过滤(nums, func(v int) bool {
		return v%2 == 0
	})
	fmt.Println("过滤偶数:", evens) // [2 4 6 8 10]

	// 查找首个匹配
	first, ok := slicezh.Get首个满足条件的(nums, func(v int) bool {
		return v > 5
	})
	fmt.Println("首个大于5:", first, ok) // 6 true

	// 包含检查
	fmt.Println("包含5:", slicezh.Contains(nums, 5)) // true
	fmt.Println("在切片中:", slicezh.In(5, nums))     // true

	// 翻转切片
	strs := []string{"a", "b", "c", "d"}
	reversed := slicezh.Get获取逆序新数组(strs)
	fmt.Println("逆序:", reversed) // [d c b a]

	// 转换切片
	doubled := slicezh.Get映射转换(nums[:5], func(v int) int {
		return v * 2
	})
	fmt.Println("翻倍:", doubled) // [2 4 6 8 10]

	// 去除重复
	dups := []int{1, 2, 2, 3, 1, 4, 3, 5}
	unique := slicezh.Get元素去重(dups)
	fmt.Println("去重:", unique) // [1 2 3 4 5]

	// 切片转Map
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
	fmt.Println("人员映射:", peopleMap)

	// 随机元素
	random := slicezh.Get随机取个元素(nums)
	fmt.Println("随机元素:", random)
}
```

⬆️ **源码:** [源码](internal/demos/demo1x/main.go)

### 转换和映射操作

此示例展示结构体的高级转换和映射操作。

```go
package main

import (
	"fmt"

	"github.com/yylego/slicezh"
)

func main() {
	// 整数转字符串
	nums := []int{1, 2, 3, 4, 5}
	strs := slicezh.Get映射转换(nums, func(n int) string {
		return fmt.Sprintf("num-%d", n)
	})
	fmt.Println("转换后:", strs) // [num-1 num-2 num-3 num-4 num-5]

	// 结构体转值
	type Product struct {
		Name  string
		Price float64
	}
	products := []Product{
		{Name: "Apple", Price: 1.5},
		{Name: "Banana", Price: 0.8},
		{Name: "Orange", Price: 2.0},
	}

	// 提取名称
	names := slicezh.Get映射转换(products, func(p Product) string {
		return p.Name
	})
	fmt.Println("产品名称:", names) // [Apple Banana Orange]

	// 提取价格
	prices := slicezh.Get映射转换(products, func(p Product) float64 {
		return p.Price
	})
	fmt.Println("产品价格:", prices) // [1.5 0.8 2]

	// 结构体切片转Map
	productMap := slicezh.Get映射Map(products, func(p Product) string {
		return p.Name
	})
	fmt.Println("产品映射:", productMap)

	// 链式操作：先过滤后转换
	filtered := slicezh.Get按条件过滤(products, func(p Product) bool {
		return p.Price > 1.0
	})
	expensive := slicezh.Get映射转换(filtered, func(p Product) string {
		return fmt.Sprintf("%s ($%.2f)", p.Name, p.Price)
	})
	fmt.Println("贵价商品:", expensive) // [Apple ($1.50) Orange ($2.00)]
}
```

⬆️ **源码:** [源码](internal/demos/demo2x/main.go)

## API 参考

| 函数 | 描述 (ZH) | Description (EN) |
|------|-----------|-----------------|
| `Get按条件过滤` | 按条件过滤切片元素 | Returns elements matching condition |
| `Get首个满足条件的` | 返回第一个满足条件的元素 | Finds first element matching condition |
| `Mut翻转自身内容` | 原地翻转切片内容 | Reverses slice in place |
| `Get获取逆序新数组` | 返回逆序的新切片 | Returns new reversed slice |
| `Get随机取个元素` | 随机取一个元素 | Gets random element |
| `Mut随机乱序元素` | 原地随机打乱切片 | Shuffles slice in place |
| `Contains` | 判断切片是否包含值 | Checks if slice contains value |
| `In` | 判断值是否在切片中 | Checks if value is in slice |
| `Get映射Map` | 将切片转换为 map | Converts slice to map |
| `Get映射转换` | 将元素转换为新类型 | Transforms elements to new type |
| `Get元素去重` | 去重并保持原始顺序 | Removes duplicates preserving sequence |

## 示例

### 随机和变更操作

**原地打乱切片:**
```go
cards := []string{"A", "2", "3", "4", "5"}
slicezh.Mut随机乱序元素(cards)
```

**原地翻转切片:**
```go
sequence := []int{1, 2, 3, 4, 5}
slicezh.Mut翻转自身内容(sequence)
// sequence 现在是 [5, 4, 3, 2, 1]
```

**获取逆序新切片，不改变输入:**
```go
letters := []string{"a", "b", "c"}
reversed := slicezh.Get获取逆序新数组(letters)
// letters 不变: [a b c]
// reversed: [c b a]
```

⬆️ **源码:** [源码](internal/demos/demo3x/main.go)

## 命名规范

- `Get` 前缀: 返回新值，不修改原切片
- `Mut` 前缀: 原地修改切片

## 许可证

MIT License - 详见 [LICENSE](LICENSE) 文件

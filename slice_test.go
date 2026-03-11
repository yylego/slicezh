package slicezh_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/yylego/neatjson/neatjsons"
	"github.com/yylego/slicezh"
)

// TestGet按条件过滤 tests filtering elements with condition
// TestGet按条件过滤 测试按条件过滤元素
func TestGet按条件过滤(t *testing.T) {
	results := slicezh.Get按条件过滤([]int{1, 2, 3, 4, 5}, func(value int) bool {
		return value%2 == 0
	})
	t.Log(results)
	require.Equal(t, []int{2, 4}, results)
}

// TestGet首个满足条件的 tests finding first matching element
// TestGet首个满足条件的 测试查找首个匹配元素
func TestGet首个满足条件的(t *testing.T) {
	one, ok := slicezh.Get首个满足条件的([]int{1, 2, 3, 4, 5}, func(value int) bool {
		return value%2 == 0
	})
	require.True(t, ok)
	t.Log(one)
	require.Equal(t, 2, one)
}

// TestMut翻转自身内容 tests in-place slice reversing
// TestMut翻转自身内容 测试原地翻转切片
func TestMut翻转自身内容(t *testing.T) {
	a := []string{"a", "b", "c"}
	slicezh.Mut翻转自身内容(a)
	require.Equal(t, []string{"c", "b", "a"}, a)
}

// TestGet获取逆序新数组 tests creating a reversed new slice
// TestGet获取逆序新数组 测试创建逆序新切片
func TestGet获取逆序新数组(t *testing.T) {
	a := []string{"a", "b", "c"}
	b := slicezh.Get获取逆序新数组(a)
	require.Equal(t, []string{"c", "b", "a"}, b)
	require.Equal(t, []string{"a", "b", "c"}, a)
}

// TestGet随机取个元素 tests random element selection
// TestGet随机取个元素 测试随机取元素
func TestGet随机取个元素(t *testing.T) {
	v := slicezh.Get随机取个元素([]float64{1.0, 2.14, 3.1})
	t.Log(v)
}

// TestMut随机乱序元素 tests in-place shuffling
// TestMut随机乱序元素 测试原地乱序
func TestMut随机乱序元素(t *testing.T) {
	a := []string{"a", "b", "c", "d", "e", "f", "g"}
	slicezh.Mut随机乱序元素(a)
	t.Log(a)
}

// TestContains tests slice contains checking
// TestContains 测试切片包含检查
func TestContains(t *testing.T) {
	require.True(t, slicezh.Contains([]int{1, 2, 3}, 2))
	require.False(t, slicezh.Contains([]int{1, 2, 3}, 4))
}

// TestIn tests value-in-slice checking
// TestIn 测试值在切片中检查
func TestIn(t *testing.T) {
	require.True(t, slicezh.In(2, []int{1, 2, 3}))
	require.False(t, slicezh.In(0, []int{1, 2, 3}))
}

// TestGet映射Map tests slice-to-map conversion
// TestGet映射Map 测试切片转 map
func TestGet映射Map(t *testing.T) {
	type Person struct {
		Name string
		Age  int
	}
	people := []*Person{
		{Name: "杨亦乐", Age: 18},
		{Name: "刘亦菲", Age: 18},
		{Name: "古天乐", Age: 18},
	}
	resMap := slicezh.Get映射Map(people, func(value *Person) string {
		return value.Name
	})
	require.Equal(t, 3, len(resMap))
	t.Log(neatjsons.S(resMap))
}

// TestGet映射转换 tests element-type transformation
// TestGet映射转换 测试元素类型转换
func TestGet映射转换(t *testing.T) {
	nums := []int{1, 2, 3}
	strs := slicezh.Get映射转换(nums, func(n int) string {
		return string(rune('A' - 1 + n))
	})
	t.Log(strs)
	require.Equal(t, []string{"A", "B", "C"}, strs)
}

// TestGet元素去重 tests stable deduplication
// TestGet元素去重 测试稳定去重
func TestGet元素去重(t *testing.T) {
	a := []int{1, 2, 2, 3, 1, 4, 3}
	b := slicezh.Get元素去重(a)
	t.Log(b)
	require.Equal(t, []int{1, 2, 3, 4}, b)
}

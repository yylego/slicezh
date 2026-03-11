// Package utils provides functions used within slicezh package
//
// utils 提供 slicezh 包内部使用的函数
package utils

// Zero returns the zero value of type T
// Uses Go default initialization
//
// Zero 返回类型 T 的零值
// 使用 Go 默认初始化
func Zero[T any]() (x T) {
	return x
}

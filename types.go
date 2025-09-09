package getui

import "cmp"

// 转指针
func Ptr[T cmp.Ordered | bool](v T) *T {
	return &v
}

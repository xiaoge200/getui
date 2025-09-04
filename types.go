package getui

import "cmp"

func Ptr[T cmp.Ordered | bool](v T) *T {
	return &v
}

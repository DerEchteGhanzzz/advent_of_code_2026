package utils

import "strconv"

func ParseInt(s string) int64 {
	var r, e = strconv.ParseInt(s, 10, 64)
	if e != nil {
		panic(e)
	}
	return r
}

type Pair[T, U any] struct {
	A T
	B U
}

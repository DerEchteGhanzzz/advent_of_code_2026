package utils

func Map[A, B any](as []A, f func(A) B) []B {
	var bs []B = make([]B, len(as))
	for idx, a := range as {
		var b = f(a)
		bs[idx] = b
	}
	return bs
}

func Filter[A any](as []A, p func(A) bool) []A {
	var newAs []A = make([]A, 0)
	for _, a := range as {
		var b = p(a)
		if !b {
			continue
		}
		newAs = append(newAs, a)
	}
	return newAs
}

func Freqs[A comparable](ints []A) map[A]int64 {
	var freqs = make(map[A]int64)
	for _, i := range ints {
		var _, ok = freqs[i]
		if !ok {
			freqs[i] = 0
		}
		freqs[i] += 1
	}
	return freqs
}

func Take[A any](as []A, n int) []A {
	var newAs = make([]A, n)
	for i := 0; i < n; i++ {
		if i >= len(as) {
			break
		}
		newAs[i] = as[i]
	}
	return newAs
}

func Drop[A any](as []A, n int) []A {
	if n >= len(as) {
		return make([]A, 0)
	}
	var newAs = make([]A, len(as)-n)
	for i := n; i < len(as); i++ {
		newAs[i] = as[i]
	}
	return newAs
}

func Fold[A, B any](as []A, s B, f func(A, B) B) B {
	for _, a := range as {
		s = f(a, s)
	}
	return s
}

func RemoveAtIdx[T any](ss []T, target int) []T {
	i := 0
	for idx := range ss {
		if idx != target {
			ss[i] = ss[idx]
			i++
		}
	}
	return ss[:i]
}

// removes all occurrences of target in slice
func RemoveElem[T comparable](ss []T, target T) []T {
	i := 0
	for idx := range ss {
		if ss[idx] != target {
			ss[i] = ss[idx]
			i++
		}
	}
	return ss[:i]
}

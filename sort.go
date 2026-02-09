package main

import (
	"fmt"
	"sync"
)

func merge(left, right []int) []int {
	i, j := 0, 0
	res := make([]int, 0, len(left)+len(right))
	for i < len(left) || j < len(right) {
		if j >= len(right) || (i < len(left) && left[i] <= right[j]) {
			res = append(res, left[i])
			i++
		} else {
			res = append(res, right[j])
			j++
		}
	}
	return res
}

func MergeSort(a []int) []int {
	if len(a) < 2 {
		return a
	}

	mid := len(a) / 2

	left := a[:mid]
	right := a[mid:]

	var wg sync.WaitGroup
	wg.Go(func() {
		left = MergeSort(left)
	})
	wg.Go(func() {
		right = MergeSort(right)
	})
	wg.Wait()
	return merge(left, right)
}

func main() {
	a := []int{5, 4, 3, 2, 1}
	fmt.Println(MergeSort(a))
}

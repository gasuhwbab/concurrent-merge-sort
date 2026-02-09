package main

import "testing"

func TestSort(t *testing.T) {
	t.Run("Test MergeSort()", func(t *testing.T) {
		a := []int{5, 4, 3, 2, 1}
		want := []int{1, 2, 3, 4, 5}
		got := MergeSort(a)
		for i := range got {
			if got[i] != want[i] {
				t.Errorf("got[i] = %d, want[i] = %d", got[i], want[i])
			}
		}
	})
}

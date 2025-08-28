package main

import "fmt"

func sort(arr []int) []int {
	if len(arr) <= 1 {
		return arr
	}

	middle := len(arr) / 2
	left := sort(arr[:middle])
	right := sort(arr[middle:])

	return merge(left, right)
}

func merge(left, right []int) []int {
	var sorted_slice []int
	var i, j int

	for i < len(left) && j < len(right) {
		if left[i] < right[j] {
			sorted_slice = append(sorted_slice, left[i])
			i++
		} else {
			sorted_slice = append(sorted_slice, right[j])
			j++
		}
	}

	sorted_slice = append(sorted_slice, left[i:]...)
	sorted_slice = append(sorted_slice, right[j:]...)

	return sorted_slice
}

func main() {
	fmt.Println(sort([]int{61, 38, 1, 35, 23, 617, 34, 78, 12, 3, 6, 13, 1, 0}))
}

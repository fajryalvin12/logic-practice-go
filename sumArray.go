package main

func sumArray(nums []int) int {
	total := 0

	for _, v := range nums {
		total += v
	}

	return total
}
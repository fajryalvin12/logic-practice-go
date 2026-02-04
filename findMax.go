package main

func findMax(nums []int) int {

	max := nums[0]

	for _, v := range nums {
		if v > max {
			max = v
		}
	}

	return max
}

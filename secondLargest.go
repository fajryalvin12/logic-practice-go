package main

func secondLargest(nums []int) int {
	// declare largest value of slice array and the second
	max := nums[0]
	second := nums[1]

	for _, v := range nums {
		if v > max {
			second = max
			max = v
		} else if v > second {
			second = v
		}
	}

	return second
}

package main

func missingNumber(nums []int) int {

	totalActual := 0
	totalMust := 0
	length := len(nums)

	for i := 0; i < length+1; i++ {
		totalMust += i
	}

	for _, val := range nums {
		totalActual += val
	}

	return totalMust - totalActual
}

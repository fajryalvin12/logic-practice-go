package main

func moveZeros(nums []int) {
	var pointer int
	for _, value := range nums {
		if value != 0 {
			nums[pointer] = value
			pointer++
		}
	}

	for i := pointer; i < len(nums); i++ {
		nums[i] = 0
	}

}

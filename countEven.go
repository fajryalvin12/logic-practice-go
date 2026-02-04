package main

func countEven (nums []int) int {
	count := 0

	for _, v := range nums {
		if v%2 == 0 {
			count++
		}
	}

	return count
}
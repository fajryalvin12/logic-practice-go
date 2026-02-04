package main

func filterEven(nums []int) []int {
	var arrEven []int

	for _, v := range nums {
		if v%2 == 0 {
			arrEven = append(arrEven, v)
		}
	}

	return arrEven
}

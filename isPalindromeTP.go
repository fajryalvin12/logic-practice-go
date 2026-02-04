package main

func isPalindromeTP(s string) bool {

	strRune := []rune(s)
	left := 0
	right := len(strRune) - 1

	for left < right {
		if strRune[left] == strRune[right] {
			left++
			right--
		} else {
			return false
		}
	}

	return true

}

package main

func reverseString (str string) string {
	runeStr := []rune(str)

	reversedStr := ""
	for i := len(runeStr) - 1; i >= 0; i-- {
		reversedStr += string(runeStr[i])
	}

	return reversedStr
}
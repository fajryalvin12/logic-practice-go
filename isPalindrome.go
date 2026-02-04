package main 

func isPalindrome (str string) bool {
	runeStr := []rune(str)

	reversedStr := ""
	for i := len(runeStr) - 1; i >= 0; i-- {
		reversedStr += string(runeStr[i])
	}
	
	return reversedStr == str
}
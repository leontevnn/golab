package stringutils

func ReverseString(text string) string {
	var reversed string
	for _, char := range text {
		reversed = string(char) + reversed
	}
	return reversed
}

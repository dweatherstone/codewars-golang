package validbraces

func ValidBraces(str string) bool {
	stack := make([]rune, 0, len(str))
	for _, c := range str {
		switch c {
		case '(', '[', '{':
			stack = append(stack, c)
		default:
			if len(stack) == 0 {
				return false
			}
			top := stack[len(stack) - 1]
			stack = stack[:len(stack) - 1]
			if (c == ')' && top != '(') ||
				(c == ']' && top != '[') ||
				(c == '}' && top != '{') {
					return false
			}
		}
	}
	return len(stack) == 0
}
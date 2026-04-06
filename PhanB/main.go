package main

import "fmt"

func main() {
	fmt.Println(isValid("()[]{}")) // true
	fmt.Println(isValid("(]"))     // false
	fmt.Println(isValid("([{}])")) // true
	fmt.Println(isValid(" "))
	fmt.Println(isValid("<<>>"))
	fmt.Println(isValid("''"))

}
func isValid(s string) bool {
	stack := []rune{}

	m := map[rune]rune{
		')': '(',
		']': '[',
		'}': '{',
	}

	for _, ch := range s {

		if open, ok := m[ch]; ok {
			if len(stack) == 0 {
				return false
			}
			top := stack[len(stack)-1]
			stack = stack[:len(stack)-1]

			if top != open {
				return false
			}
		} else {

			stack = append(stack, ch)
		}
	}

	return len(stack) == 0
}

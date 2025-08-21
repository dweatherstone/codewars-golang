package main

import (
	"fmt"
	"strings"
)

func reverse(s string) string {
	r := []rune(s)
	for i, j := 0, len(r)-1; i < j; i, j = i+1, j-1 {
		r[i], r[j] = r[j], r[i]
	}
	return string(r)
}

func SpinWords(str string) string {
	words := strings.Fields(str)
	for i, w := range words {
		if len(w) >= 5 {
			words[i] = reverse(w)
		}
	}
	return strings.Join(words, " ")
}

func main() {
	fmt.Println(SpinWords("Hey fellow warriors")) // Hey wollef sroirraw
}
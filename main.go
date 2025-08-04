package main

import "fmt"

func main() {
	str := "helloa"
	r := []rune(str)
	vovels := map[rune]bool{
		'a': true,
		'e': true,
		'i': true,
		'o': true,
		'u': true,
	}
	count := 0
	for _, ch := range r {
		if vovels[ch] {
			count++
		}

	}
	fmt.Println(count)

}

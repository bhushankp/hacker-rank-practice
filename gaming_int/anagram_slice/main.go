package main

// you are having slice of one slice of mulitpe strings  so from that you have to group all the anagrams together

import (
	"fmt"
)

//using built in function
// func sortString(s string) string {
//     chars := strings.Split(s, "")    // Convert string to slice of characters
//     sort.Strings(chars)              // Sort the slice
//     return strings.Join(chars, "")   // Join back into a sorted string
// }

// Manual character sort function (no built-ins)
func sortString(s string) string {
	chars := []byte(s)
	for i := 1; i < len(chars); i++ {
		key := chars[i]
		j := i - 1
		for j >= 0 && chars[j] > key {
			chars[j+1] = chars[j]
			j--
		}
		chars[j+1] = key
	}
	return string(chars)
}

func groupAnagrams(words []string) [][]string {
	anagramMap := make(map[string][]string)

	for _, word := range words {
		sorted := sortString(word)
		anagramMap[sorted] = append(anagramMap[sorted], word)
	}

	fmt.Println(anagramMap)

	var result [][]string
	for _, group := range anagramMap {
		result = append(result, group)
	}

	return result
}

func main() {
	input := []string{"bat", "tab", "cat", "act", "tac", "dog"}
	output := groupAnagrams(input)
	fmt.Println(output)
}

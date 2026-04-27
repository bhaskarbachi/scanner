package utils

// takes [][]string append them into one big string
// returns []string
func AppendStringLists(lists ...[]string) []string {
	result := []string{}
	for _, list := range lists {
		result = append(result, list...)
	}
	return result
}

// return string with unique elements in given string
func UniqueStrings(input []string) []string {
	seen := make(map[string]bool)
	result := []string{}

	for _, v := range input {
		if !seen[v] {
			seen[v] = true
			result = append(result, v)
		}
	}
	return result
}

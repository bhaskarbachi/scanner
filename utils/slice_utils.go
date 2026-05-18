package utils

import "slices"

// takes [][]string append them into one big string
// returns []string
func AppendStringLists(multipleLists ...[]string) []string {
	result := []string{}
	for _, list := range multipleLists {
		result = append(result, list...)
	}
	return result
}

// return string with unique elements in given multiple lists
// first it commbine multiple lists into one list with AppendStringLists func
// then find unique symbols with dict ok feature
func UniqueStrings(multipleLists ...[]string) []string {
	//commbine multiple lists into single list
	singleList := AppendStringLists(multipleLists...)

	//find unique symbol (or removing duplicates)
	seen := make(map[string]bool)
	result := []string{}
	for _, v := range singleList {
		if !seen[v] {
			seen[v] = true
			result = append(result, v)
		}
	}
	return result
}

// in list1(primary list) we don't want elemnt to present in list2
// return list1 elements which are not present in list2
func ExcludingCommonElements(primaryList, secondaryList []string) []string {

	var result []string
	for _, val := range primaryList {
		if !slices.Contains(secondaryList, val) {
			result = append(result, val)
		}
	}
	return result
}

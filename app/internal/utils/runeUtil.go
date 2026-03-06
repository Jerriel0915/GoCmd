package utils

import "sort"

// RunesToStrings 将 [][]rune 转换为 []string 并排序
func RunesToStrings(in [][]rune) []string {
	res := make([]string, len(in))
	for i, r := range in {
		res[i] = string(r)
	}
	sort.Strings(res) // 排序以便稳定比较
	return res
}

// StringsToRunes 将 []string 转换为 [][]rune 并排序
func StringsToRunes(in []string) [][]rune {
	res := make([][]rune, len(in))
	for i, r := range in {
		res[i] = []rune(r)
	}
	sort.Slice(res, func(i, j int) bool {
		return res[i][0] < res[j][0]
	})
	return res
}

package utils

import (
	"reflect"
	"sort"
	"testing"
)

// 辅助函数：将 [][]rune 转换为 []string 方便比较
func runesToStrings(in [][]rune) []string {
	res := make([]string, len(in))
	for i, r := range in {
		res[i] = string(r)
	}
	sort.Strings(res) // 排序以便稳定比较
	return res
}

func TestTrie_FindAllMatch(t *testing.T) {
	tests := []struct {
		name   string
		words  []string
		prefix string
		want   []string
		found  bool
	}{
		{
			name:   "基础匹配",
			words:  []string{"apple", "apply", "app", "banana"},
			prefix: "app",
			want:   []string{"app", "apple", "apply"},
			found:  true,
		},
		{
			name:   "无匹配项",
			words:  []string{"apple", "apply"},
			prefix: "b",
			want:   nil,
			found:  false,
		},
		{
			name:   "前缀即是完整单词且无后续",
			words:  []string{"go", "golang", "gopher"},
			prefix: "gopher",
			want:   []string{"gopher"},
			found:  true,
		},
		{
			name:   "空前缀匹配所有",
			words:  []string{"a", "ab", "abc"},
			prefix: "",
			want:   []string{"a", "ab", "abc"},
			found:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			trie := NewTrie()
			for _, w := range tt.words {
				trie.Insert([]rune(w))
			}

			gotRunes, gotFound := trie.FindAllMatch([]rune(tt.prefix))
			if gotFound != tt.found {
				t.Errorf("FindAllMatch() found = %v, want %v", gotFound, tt.found)
			}

			gotStrings := runesToStrings(gotRunes)
			if !tt.found && len(gotStrings) == 0 && len(tt.want) == 0 {
				return
			}
			if !reflect.DeepEqual(gotStrings, tt.want) {
				t.Errorf("FindAllMatch() got = %v, want %v", gotStrings, tt.want)
			}
		})
	}
}

// Benchmark 性能测试
func BenchmarkTrie_FindAllMatch(b *testing.B) {
	trie := NewTrie()
	// 模拟一个较大的词库
	words := []string{"apple", "apply", "application", "aptitude", "app", "applepie", "ball", "bat", "base"}
	for i := 0; i < 1000; i++ {
		for _, w := range words {
			trie.Insert([]rune(w))
		}
	}

	prefix := []rune("app")
	b.ResetTimer() // 重置计时器，排除初始化耗时
	for i := 0; i < b.N; i++ {
		_, _ = trie.FindAllMatch(prefix)
	}
}

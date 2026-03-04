package utils

import "testing"

func TestTrie(t *testing.T) {
	trie := NewTrie()

	// 1. 测试插入与搜索
	trie.Insert("apple")
	trie.Insert("banana")
	trie.Insert("cherry")
	if !trie.Search("apple") {
		t.Error("期望找到 'apple'，但未找到")
	}
	if trie.Search("app") {
		t.Error("不应找到 'app'（它是前缀而非完整单词）")
	}

	// 2. 测试前缀匹配
	if !trie.StartsWith("app") {
		t.Error("期望 'app' 是有效前缀")
	}

	// 3. 测试最佳匹配
	result, match := trie.FindBestMatch("b")
	if !match || result != "banana" {
		t.Error("期望匹配到 'banana'，但未找到")
	}
}

func BenchmarkTrie_Search(b *testing.B) {
	trie := NewTrie()
	trie.Insert("performance")

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		trie.Search("performance")
	}
}

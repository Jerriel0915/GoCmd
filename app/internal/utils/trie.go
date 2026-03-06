package utils

// Trie 前缀树，实现了命令的前缀匹配，由于生命周期持续整个应用，因此不提供单词的删除方法
type Trie struct {
	root *node
}

// NewTrie 初始化新的前缀树
func NewTrie() *Trie {
	return &Trie{root: newNode()}
}

// BatchInsert 批量插入
func (t *Trie) BatchInsert(words ...[]rune) {
	for _, word := range words {
		t.Insert(word)
	}
}

// Insert 插入一个单词
func (t *Trie) Insert(word []rune) {
	node := t.root
	for i := 0; i < len(word); i++ {
		node = node.setNext(word[i])
		if node == nil {
			return
		}
	}
	node.setEnd(true)
}

// Search 匹配单词
func (t *Trie) Search(word []rune) bool {
	node := t.root
	for i := 0; i < len(word); i++ {
		node = node.findNext(word[i])
		if node == nil {
			return false
		}
	}
	return node.isEnd()
}

// StartsWith 是否匹配前缀
func (t *Trie) StartsWith(prefix []rune) bool {
	node := t.root
	for i := 0; i < len(prefix); i++ {
		node = node.findNext(prefix[i])
		if node == nil {
			return false
		}
	}
	return true
}

// FindAllMatch 给定前缀寻找所有的可匹配串
func (t *Trie) FindAllMatch(prefix []rune) ([][]rune, bool) {
	node := t.root
	// 尝试走到 prefix 所在的最后一个节点
	for _, ch := range prefix {
		node = node.findNext(ch)
		if node == nil {
			return nil, false
		}
	}

	var result [][]rune
	// DFS
	t.dfsFindAny(node, append([]rune(nil), prefix...), &result)

	return result, len(result) > 0
}

// dfsFindAny dfs向下寻找所有可匹配的单词
func (t *Trie) dfsFindAny(curr *node, path []rune, result *[][]rune) {
	if curr == nil {
		return
	}

	if curr.end {
		temp := make([]rune, len(path))
		copy(temp, path)
		*result = append(*result, temp)
	}

	for i := 0; i < 26; i++ {
		if curr.next[i] != nil {
			// 向下递归，拼接当前字符
			t.dfsFindAny(curr.next[i], append(path, rune('a'+i)), result)
		}
	}
}

// node 树节点
type node struct {
	// 标记位，标记单词结尾
	end  bool
	next [26]*node
}

// newNode 初始化节点
func newNode() *node {
	return &node{end: false, next: [26]*node{}}
}

// isEnd 是否为终结位置
func (node *node) isEnd() bool {
	return node.end
}

// setEnd 设置终结位置
func (node *node) setEnd(end bool) {
	node.end = end
}

// findNext 寻找下一个节点，找不到时返回 nil
func (node *node) findNext(ch rune) *node {
	if ch < 'a' || ch > 'z' {
		return nil
	}
	return node.next[ch-'a']
}

// setNext 设置下一节点并返回
func (node *node) setNext(ch rune) *node {
	if ch < 'a' || ch > 'z' {
		return nil
	}

	idx := ch - 'a'
	if node.findNext(ch) == nil {
		node.next[idx] = newNode()
	}
	return node.next[idx]
}

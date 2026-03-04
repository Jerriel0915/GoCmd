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
func (t *Trie) BatchInsert(words []string) {
	for _, word := range words {
		t.Insert(word)
	}
}

// Insert 插入一个单词
func (t *Trie) Insert(word string) {
	node := t.root
	for i := 0; i < len(word); i++ {
		node = node.setNext(word[i])
		if node == nil {
			return
		}
	}
	node.setEnd(true)
}

// Search 严格匹配单词
func (t *Trie) Search(word string) bool {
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
func (t *Trie) StartsWith(prefix string) bool {
	node := t.root
	for i := 0; i < len(prefix); i++ {
		node = node.findNext(prefix[i])
		if node == nil {
			return false
		}
	}
	return true
}

// FindBestMatch 给定前缀寻找最佳匹配
func (t *Trie) FindBestMatch(prefix string) (string, bool) {
	node := t.root
	// 尝试走到 prefix 所在的最后一个节点
	for i := 0; i < len(prefix); i++ {
		if node == nil {
			return "", false
		}
		node = node.findNext(prefix[i])
	}
	// DFS
	var result string
	found := t.dfsFindAny(node, prefix, &result)
	return result, found
}

// dfsFindAny dfs向下寻找第一个匹配的单词
func (t *Trie) dfsFindAny(curr *node, currentWord string, result *string) bool {
	if curr.end {
		*result = currentWord
		return true
	}

	for idx, nextNode := range curr.next {
		if nextNode != nil {
			char := byte('a' + idx)
			return t.dfsFindAny(nextNode, currentWord+string(char), result)
		}
	}
	return false
}

// node 树节点
type node struct {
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
func (node *node) findNext(ch byte) *node {
	if ch < 'a' || ch > 'z' {
		return nil
	}
	return node.next[ch-'a']
}

// setNext 设置下一节点并返回
func (node *node) setNext(ch byte) *node {
	if ch < 'a' || ch > 'z' {
		return nil
	}

	idx := ch - 'a'
	if node.findNext(ch) == nil {
		node.next[idx] = newNode()
	}
	return node.next[idx]
}

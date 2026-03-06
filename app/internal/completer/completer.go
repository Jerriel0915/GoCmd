package completer

import (
	"fmt"

	"github.com/codecrafters-io/shell-starter-go/app/internal/utils"
)

type Completer struct {
	trie *utils.Trie
}

func (completer *Completer) Init(commands ...[]rune) {
	completer.trie = utils.NewTrie()
	completer.trie.BatchInsert(commands...)
}

func (completer *Completer) Do(line []rune, pos int) (newLine [][]rune, length int) {
	if completer.trie == nil {
		return nil, 0
	}
	if pos < 0 {
		pos = 0
	}
	if pos > len(line) {
		pos = len(line)
	}
	// 定位到需要补全的单词首位
	start := pos
	for start > 0 && line[start-1] != ' ' {
		start--
	}
	// 提取前缀
	prefix := line[start:pos]

	matches, found := completer.trie.FindAllMatch(prefix)
	// 失配情况
	if !found || len(matches) == 0 {
		fmt.Print("\x07")
		return nil, 0
	}

	suffixes := make([][]rune, 0, len(matches))
	for _, m := range matches {
		if len(m) < len(prefix) {
			continue
		}

		// 补全的命令后添加空格
		suffix := append(m[len(prefix):], ' ')
		if len(suffix) == 0 {
			continue
		}
		suffixes = append(suffixes, suffix)
	}
	if len(suffixes) == 0 {
		return nil, 0
	}
	// 只有一个补全项则直接返回
	if len(suffixes) == 1 {
		return [][]rune{suffixes[0]}, 0
	}

	// 有多个补全项的情况
	common := make([]rune, 0)
	for i := 0; ; i++ {
		var ch rune
		ok := true
		for idx, s := range suffixes {
			if i >= len(s) {
				ok = false
				break
			}
			if idx == 0 {
				ch = s[i]
			} else if s[i] != ch {
				ok = false
				break
			}
		}
		if !ok {
			break
		}
		common = append(common, ch)
	}
	if len(common) > 0 {
		return [][]rune{common}, 0
	}

	return suffixes, 0
}
